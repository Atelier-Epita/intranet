import { act, screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it } from 'vitest';
import type { DocumentToSign, DocumentVersion, MemberDocument } from '../../api/documentTypes';
import { mockApi, page, problem } from '../../test/app';
import { currentSearch, renderWithRouter } from '../../test/router';
import { DocumentsAdminPage } from './DocumentsAdminPage';
import { DocumentsGate } from './DocumentsGate';
import { DocumentsReminder } from './DocumentsReminder';
import { MyDocumentsPage } from './MyDocumentsPage';

const D = '/v1/members/documents';

const version = (o: Partial<DocumentVersion> = {}): DocumentVersion => ({
  id: 'V1',
  document_id: 'D1',
  number: 1,
  file_id: 'F1',
  sha256: 'x',
  change_note: '',
  requires_signature: true,
  published_at: '2026-10-01T10:00:00Z',
  ...o,
});
const toSign = (o: Partial<DocumentToSign> = {}): DocumentToSign => ({
  id: 'D1',
  title: 'Charte du membre',
  blocking: true,
  current: version(),
  state: 'required',
  pending: false,
  ...o,
});
const signature = {
  id: 'S1',
  version: 1,
  signed_at: '2026-10-02T10:00:00Z',
  file_id: 'F2',
  certificate_file_id: 'F3',
};
const session = {
  token: 't1',
  signing_url: 'https://sign.test/sign/t1',
  qr: 'data:image/png;base64,AA',
};

describe('DocumentsGate', () => {
  function setup(items: DocumentToSign[] | (() => Response), routes = {}, url?: string) {
    const api = mockApi({
      [`GET ${D}/me`]: typeof items === 'function' ? items : page(items),
      ...routes,
    });
    renderWithRouter(
      <DocumentsGate>
        <p>contenu</p>
      </DocumentsGate>,
      { url },
    );
    return api;
  }

  it.each([
    ['everything is signed', [toSign({ state: 'signed', signature })]],
    ['the rest is only reminded', [toSign({ blocking: false })]],
    ['the service is down', () => problem(503, 'unavailable')],
  ])('opens the app when %s', async (_, items) => {
    const api = setup(items);
    await waitFor(() => expect(api.find(`GET ${D}/me`)).toHaveLength(1));
    expect(await screen.findByText('contenu')).toBeVisible();
  });

  it('lets the return from Discord finish the onboarding', async () => {
    const api = setup([toSign()], {}, '/app/profile/discord/callback');
    await waitFor(() => expect(api.find(`GET ${D}/me`)).toHaveLength(1));
    expect(await screen.findByText('contenu')).toBeVisible();
  });

  it('asks to sign, then opens the app', async () => {
    const user = userEvent.setup();
    setup([toSign()], {
      [`POST ${D}/D1/signature`]: toSign({ pending: true }),
      [`GET ${D}/D1/signature`]: session,
      [`POST ${D}/D1/signature/refresh`]: toSign({ state: 'signed', signature }),
    });
    expect(await screen.findByRole('heading', { name: 'Charte du membre' })).toBeVisible();
    expect(screen.queryByText('contenu')).toBeNull();
    await user.click(screen.getByRole('button', { name: 'Signer' }));
    expect(await screen.findByTitle('Signature : Charte du membre')).toBeInTheDocument();
    act(() => {
      window.dispatchEvent(
        new MessageEvent('message', {
          origin: 'https://sign.test',
          data: { action: 'document-completed' },
        }),
      );
    });
    expect(await screen.findByText('contenu')).toBeVisible();
  });

  it('never locks a member out when signing is down', async () => {
    const user = userEvent.setup();
    setup([toSign()], {
      [`POST ${D}/D1/signature`]: () => problem(503, 'signature_unavailable'),
    });
    await user.click(await screen.findByRole('button', { name: 'Signer' }));
    await user.click(await screen.findByRole('button', { name: 'Continuer sans signer' }));
    expect(await screen.findByText('contenu')).toBeVisible();
  });
});

describe('DocumentsReminder', () => {
  it('counts the documents to sign', async () => {
    mockApi({ [`GET ${D}/me`]: page([toSign(), toSign({ id: 'D2', blocking: false })]) });
    renderWithRouter(<DocumentsReminder />);
    expect(await screen.findByText('2 documents attendent votre signature.')).toBeVisible();
  });
});

describe('MyDocumentsPage', () => {
  it('shows what changed and the signed copies', async () => {
    mockApi({
      [`GET ${D}/me`]: page([
        toSign({
          state: 'outdated',
          signature,
          current: version({ number: 2, change_note: 'Horaires du soir' }),
        }),
        toSign({ id: 'D2', title: 'Règlement', state: 'signed', signature }),
      ]),
    });
    renderWithRouter(<MyDocumentsPage />);
    expect(await screen.findByText('Horaires du soir')).toBeVisible();
    expect(screen.getByText('À signer de nouveau')).toBeVisible();
    expect(screen.getAllByRole('button', { name: 'Exemplaire signé' })).toHaveLength(2);
  });

  it('reads the outcome of a request already closed', async () => {
    const api = mockApi({
      [`GET ${D}/me`]: page([toSign({ pending: true })]),
      [`GET ${D}/D1/signature`]: () => problem(409, 'signature_closed'),
      [`POST ${D}/D1/signature/refresh`]: toSign(),
    });
    renderWithRouter(<MyDocumentsPage />);
    await waitFor(() => expect(api.find(`POST ${D}/D1/signature/refresh`)).toHaveLength(1));
    expect(await screen.findByRole('button', { name: 'Signer' })).toBeVisible();
  });
});

describe('DocumentsAdminPage', () => {
  const doc = (o: Partial<MemberDocument> = {}): MemberDocument => ({
    id: 'D1',
    title: 'Charte du membre',
    blocking: true,
    required_version: 0,
    created_at: '2026-10-01T10:00:00Z',
    updated_at: '2026-10-01T10:00:00Z',
    ...o,
  });
  const published = doc({
    current: version(),
    required_version: 1,
    progress: { signed: 1, missing: 2 },
  });

  it('creates a document and publishes its first version', async () => {
    const user = userEvent.setup();
    const api = mockApi({
      [`GET ${D}`]: page([]),
      [`POST ${D}`]: doc(),
      [`GET ${D}/D1`]: doc(),
      'POST /v1/files': { id: 'F1' },
      [`POST ${D}/D1/versions`]: published,
    });
    const { router } = renderWithRouter(<DocumentsAdminPage />, { url: '/app/admin/documents' });
    await user.click(await screen.findByRole('button', { name: 'Nouveau document' }));
    const form = await screen.findByRole('dialog', { name: 'Nouveau document' });
    await user.click(within(form).getByRole('button', { name: 'Enregistrer' }));
    expect(api.find(`POST ${D}`)).toHaveLength(0);
    await user.type(within(form).getByLabelText(/Titre/), 'Charte du membre');
    await user.click(within(form).getByRole('button', { name: 'Enregistrer' }));
    await waitFor(() => expect(currentSearch(router)).toContain('panel=document'));
    expect(api.find(`POST ${D}`)[0]?.body).toEqual({ title: 'Charte du membre', blocking: true });

    await user.click(await screen.findByRole('button', { name: 'Publier une version' }));
    const publish = await screen.findByRole('dialog', { name: 'Publier la version 1' });
    await user.click(within(publish).getByRole('button', { name: 'Publier' }));
    expect(api.find('POST /v1/files')).toHaveLength(0);
    const file = document.querySelector<HTMLInputElement>('input[type="file"]');
    if (!file) throw new Error('no file input');
    await user.upload(file, new File(['%PDF-'], 'charte.pdf', { type: 'application/pdf' }));
    await user.click(within(publish).getByRole('button', { name: 'Publier' }));
    await waitFor(() => expect(api.find(`POST ${D}/D1/versions`)).toHaveLength(1));
    const upload = api.find('POST /v1/files')[0]?.body as FormData;
    expect(upload.get('owner')).toBe('atl:members:*:document/D1');
    expect(api.find(`POST ${D}/D1/versions`)[0]?.body).toEqual({
      file_id: 'F1',
      change_note: '',
      requires_signature: true,
    });
  });

  it('publishes a correction without new signature, follows the signatures and archives', async () => {
    const user = userEvent.setup();
    const api = mockApi({
      [`GET ${D}`]: page([published]),
      [`GET ${D}/D1`]: published,
      [`PATCH ${D}/D1`]: published,
      [`GET ${D}/D1/versions`]: page([version()]),
      [`GET ${D}/D1/signatories`]: (call: { query: URLSearchParams }) =>
        page(
          call.query.get('state') === 'signed'
            ? [{ member_id: 'm1', display_name: 'Ada', signature }]
            : [{ member_id: 'm2', display_name: 'Grace' }],
        ),
      'POST /v1/files': { id: 'F9' },
      [`POST ${D}/D1/versions`]: published,
    });
    renderWithRouter(<DocumentsAdminPage />, {
      url: '/app/admin/documents?panel=document&id=D1',
    });
    expect(await screen.findByText('Grace')).toBeVisible();
    await user.click(screen.getByRole('tab', { name: 'Signé (1)' }));
    expect(await screen.findByText('Ada')).toBeVisible();

    await user.click(screen.getByRole('button', { name: 'Publier une version' }));
    const publish = await screen.findByRole('dialog', { name: 'Publier la version 2' });
    const file = document.querySelector<HTMLInputElement>('input[type="file"]');
    if (!file) throw new Error('no file input');
    await user.upload(file, new File(['%PDF-'], 'charte.pdf', { type: 'application/pdf' }));
    await user.type(
      within(publish).getByRole('textbox', { name: /Ce qui change/ }),
      'Faute corrigée',
    );
    await user.click(within(publish).getByRole('switch', { name: /nouvelle signature/ }));
    await user.click(within(publish).getByRole('button', { name: 'Publier' }));
    await waitFor(() =>
      expect(api.find(`POST ${D}/D1/versions`)[0]?.body).toEqual({
        file_id: 'F9',
        change_note: 'Faute corrigée',
        requires_signature: false,
      }),
    );
    await user.click(await screen.findByRole('button', { name: 'Archiver' }));
    const confirm = await screen.findByRole('dialog', { name: 'Archiver' });
    await user.click(within(confirm).getByRole('button', { name: 'Archiver' }));
    await waitFor(() => expect(api.find(`PATCH ${D}/D1`)[0]?.body).toEqual({ archived: true }));
  });
});
