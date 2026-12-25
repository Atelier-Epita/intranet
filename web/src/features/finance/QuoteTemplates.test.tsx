import { screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { expect, it, vi } from 'vitest';
import { Permissions } from '../../lib/permissions';
import { mockApi, noContent, page, problem } from '../../test/app';
import { financeBase } from '../../test/financeFixtures';
import { renderWithRouter } from '../../test/router';
import { SettingsPage } from './SettingsPage';

const version = (number: number, current: boolean) => ({
  id: `T${number}`,
  number,
  change_note: number === 1 ? "Modèle d'origine" : '',
  published_at: '2026-12-23T10:00:00Z',
  activated_at: '2026-12-23T10:00:00Z',
  current,
});
const zip = () => new File(['PK'], 'modele.zip', { type: 'application/zip' });

function open(routes: Record<string, unknown>) {
  const api = mockApi({
    ...financeBase,
    'GET /v1/finance/quote-templates': page([version(2, true), version(1, false)]),
    ...routes,
  } as Parameters<typeof mockApi>[0]);
  renderWithRouter(<SettingsPage />, {
    url: '/app/finance/settings',
    permissions: [Permissions.templateManage],
  });
  return api;
}

it('lists the versions without the settings and goes back to an earlier one', async () => {
  const user = userEvent.setup();
  const api = open({ 'POST /v1/finance/quote-templates/T1/restore': version(1, true) });
  const row = (await screen.findByText("Modèle d'origine")).closest('tr') as HTMLElement;
  expect(screen.getAllByText('Utilisée')).toHaveLength(1);
  expect(api.find('GET /v1/finance/settings')).toHaveLength(0);
  await user.click(within(row).getByRole('button', { name: 'Revenir à cette version' }));
  const dialog = await screen.findByRole('dialog');
  await user.click(within(dialog).getByRole('button', { name: 'Revenir à cette version' }));
  await waitFor(() =>
    expect(api.find('POST /v1/finance/quote-templates/T1/restore')).toHaveLength(1),
  );
});

it('shows the Typst error of a refused template, then publishes a new one', async () => {
  const user = userEvent.setup();
  const answers = [
    () => problem(422, 'template_invalid', { detail: 'main.typ:3:1 unknown variable: nope' }),
    () => version(3, true),
  ];
  const api = open({ 'POST /v1/finance/quote-templates': () => answers.shift()?.() });
  await user.click(await screen.findByRole('button', { name: 'Publier une version' }));
  const dialog = await screen.findByRole('dialog');
  const submit = within(dialog).getByRole('button', { name: 'Publier' });
  await user.click(submit);
  expect(within(dialog).getByText('Ce champ est obligatoire.')).toBeInTheDocument();
  await user.upload(dialog.querySelector('input[type=file]') as HTMLInputElement, zip());
  await user.type(within(dialog).getByRole('textbox', { name: 'Modifications' }), 'Logo');
  await user.click(submit);
  expect(await within(dialog).findByText(/unknown variable: nope/)).toBeInTheDocument();
  await user.click(submit);
  await waitFor(() => expect(screen.queryByRole('dialog')).not.toBeInTheDocument());
  const body = api.find('POST /v1/finance/quote-templates')[1]?.body as FormData;
  expect(body.get('change_note')).toBe('Logo');
  expect((body.get('file') as File).name).toBe('modele.zip');
});

it('previews and downloads a version', async () => {
  const user = userEvent.setup();
  vi.stubGlobal(
    'URL',
    Object.assign(URL, { createObjectURL: () => 'blob:x', revokeObjectURL: vi.fn() }),
  );
  const api = open({
    'GET /v1/finance/quote-templates/T2/preview': new Response('%PDF-'),
    'GET /v1/finance/quote-templates/T2/archive': new Response('PK'),
    'POST /v1/finance/quote-templates/preview': new Response('%PDF-'),
  });
  await user.click(
    (await screen.findAllByRole('button', { name: 'Télécharger' }))[0] as HTMLElement,
  );
  await waitFor(() =>
    expect(api.find('GET /v1/finance/quote-templates/T2/archive')).toHaveLength(1),
  );
  await user.click(screen.getAllByRole('button', { name: 'Aperçu' })[0] as HTMLElement);
  expect(await screen.findByTitle('Aperçu du document')).toBeInTheDocument();
  expect(screen.getByText("Devis d'exemple, avec des données fictives.")).toBeInTheDocument();
});

it('asks for a second factor before a version is published', async () => {
  const user = userEvent.setup();
  let steppedUp = false;
  const api = open({
    'POST /v1/finance/quote-templates': () =>
      steppedUp ? version(3, true) : problem(403, 'step_up_required'),
    'POST /v1/auth/step-up/challenge': { methods: ['totp'] },
    'POST /v1/auth/step-up/verify': () => {
      steppedUp = true;
      return noContent();
    },
  });
  await user.click(await screen.findByRole('button', { name: 'Publier une version' }));
  const dialog = await screen.findByRole('dialog');
  await user.upload(dialog.querySelector('input[type=file]') as HTMLInputElement, zip());
  await user.click(within(dialog).getByRole('button', { name: 'Publier' }));
  const stepUp = await screen.findByRole('dialog', { name: 'Valider votre identité' });
  await user.type(
    await within(stepUp).findByRole('textbox', { name: /Code de l'application/ }),
    '123456{Enter}',
  );
  await waitFor(() => expect(screen.queryByRole('dialog')).not.toBeInTheDocument());
  expect(api.find('POST /v1/finance/quote-templates')).toHaveLength(2);
});
