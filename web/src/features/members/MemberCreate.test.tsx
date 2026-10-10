import { fireEvent, screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { Permissions } from '../../lib/permissions';
import { mockApi, page, problem } from '../../test/app';
import { member, sites, statuses } from '../../test/fixtures';
import { currentSearch, renderWithRouter } from '../../test/router';
import { MembersPage } from './MembersPage';

afterEach(() => vi.unstubAllGlobals());

const base = {
  'GET /v1/members/statuses': page(statuses),
  'GET /v1/authz/settings/sites': page(sites),
  'GET /v1/members': page([]),
  'GET /v1/members/m1': member(),
};

function open(url: string) {
  return renderWithRouter(<MembersPage />, {
    url,
    permissions: [Permissions.membersRead, Permissions.membersCreate],
  });
}

async function fillNames(dialog: HTMLElement, user: ReturnType<typeof userEvent.setup>) {
  await user.type(within(dialog).getByRole('textbox', { name: 'Prénom' }), 'Grace');
  await user.type(within(dialog).getByRole('textbox', { name: 'Nom' }), 'Hopper');
}

describe('MemberCreateModal', () => {
  it('opens from the header, validates on the client then creates with a one-time password', async () => {
    const user = userEvent.setup();
    const writeText = vi.fn(async () => {});
    Object.defineProperty(navigator, 'clipboard', { value: { writeText }, configurable: true });
    const api = mockApi({
      ...base,
      'POST /v1/members': () =>
        new Response(JSON.stringify({ member: member(), workspace_initial_password: 'S3cret!' }), {
          status: 201,
          headers: { 'Content-Type': 'application/json' },
        }),
    });
    const { router } = open('/app/members');
    await user.click(await screen.findByRole('button', { name: 'Nouveau membre' }));
    const dialog = await screen.findByRole('dialog', { name: 'Nouveau membre' });
    expect(currentSearch(router)).toBe('?modal=member-new');
    await user.type(within(dialog).getByRole('textbox', { name: 'E-mail personnel' }), 'nope');
    await user.click(within(dialog).getByRole('button', { name: 'Nouveau membre' }));
    expect(within(dialog).getAllByText('Ce champ est obligatoire.')).toHaveLength(2);
    expect(within(dialog).getByText('Adresse e-mail invalide.')).toBeInTheDocument();
    expect(api.find('POST /v1/members')).toHaveLength(0);

    await user.clear(within(dialog).getByRole('textbox', { name: 'E-mail personnel' }));
    await fillNames(dialog, user);
    await user.click(await within(dialog).findByRole('checkbox', { name: 'Vélo' }));
    await user.click(await within(dialog).findByRole('checkbox', { name: 'Paris' }));
    await user.click(within(dialog).getByRole('button', { name: /Langue/ }));
    await user.click(await screen.findByRole('option', { name: 'English' }));
    await user.click(within(dialog).getByRole('button', { name: /Statut/ }));
    await user.click(await screen.findByRole('option', { name: 'Bureau' }));
    await user.click(within(dialog).getByRole('button', { name: 'Nouveau membre' }));

    const secret = await screen.findByRole('dialog', { name: 'Mot de passe Workspace initial' });
    expect(api.find('POST /v1/members')[0]?.body).toEqual({
      first_name: 'Grace',
      last_name: 'Hopper',
      locale: 'en',
      poles: ['bike'],
      site_ids: ['paris'],
      status: 'board',
    });
    expect(within(secret).queryByText('S3cret!')).toBeNull();
    await user.click(within(secret).getByRole('button', { name: /Afficher/ }));
    expect(within(secret).getByText('S3cret!')).toBeInTheDocument();
    await user.click(within(secret).getByRole('button', { name: 'Copier' }));
    expect(writeText).toHaveBeenCalledWith('S3cret!');
    await user.click(within(secret).getByRole('button', { name: "J'ai noté le mot de passe" }));
    await waitFor(() => expect(currentSearch(router)).toBe('?panel=member&id=m1'));
  });

  it('shows server field errors next to the inputs', async () => {
    const user = userEvent.setup();
    mockApi({
      ...base,
      'POST /v1/members': () =>
        problem(422, 'validation_failed', { fields: { phone: 'phone', site_ids: 'site' } }),
    });
    open('/app/members?modal=member-new');
    const dialog = await screen.findByRole('dialog', { name: 'Nouveau membre' });
    await fillNames(dialog, user);
    await user.click(within(dialog).getByRole('button', { name: 'Nouveau membre' }));
    expect(await within(dialog).findByText(/Numéro de téléphone invalide/)).toBeInTheDocument();
    expect(within(dialog).getByText(/Identifiant de site invalide/)).toBeInTheDocument();
  });

  it('handles a pending then failed provisioning and retries it', async () => {
    const user = userEvent.setup();
    let retries = 0;
    const api = mockApi({
      ...base,
      'POST /v1/members': { provisioning: { id: 'p1', state: 'pending' } },
      'POST /v1/members/provisionings/p1/retry': () => {
        retries += 1;
        return retries === 1
          ? { provisioning: { id: 'p1', state: 'provisioning_failed', error: 'keycloak_failed' } }
          : problem(409, 'conflict');
      },
    });
    open('/app/members?modal=member-new');
    const dialog = await screen.findByRole('dialog', { name: 'Nouveau membre' });
    await fillNames(dialog, user);
    await user.click(within(dialog).getByRole('button', { name: 'Nouveau membre' }));
    const state = await screen.findByRole('dialog', { name: 'Création des comptes' });
    expect(within(state).getByText(/création des comptes est en cours/)).toBeInTheDocument();
    await user.click(within(state).getByRole('button', { name: 'Relancer la création' }));
    expect(await within(state).findByText(/a échoué \(compte de connexion\)/)).toBeVisible();
    await user.click(within(state).getByRole('button', { name: 'Relancer la création' }));
    expect(await within(state).findByRole('alert')).toBeInTheDocument();
    expect(api.find('POST /v1/members/provisionings/p1/retry')).toHaveLength(2);
  });
});

function csv(size = 20) {
  return new File(['x'.repeat(size)], 'm.csv', { type: 'text/csv' });
}

function upload(dialog: HTMLElement, file: File) {
  const input = dialog.querySelector('input[type="file"]') as HTMLInputElement;
  fireEvent.change(input, { target: { files: [file] } });
}

describe('ImportWizard', () => {
  it('documents the format and rejects files over 1 MiB', async () => {
    const user = userEvent.setup();
    mockApi(base);
    open('/app/members');
    await user.click(await screen.findByRole('button', { name: 'Importer (CSV)' }));
    const dialog = await screen.findByRole('dialog', { name: 'Import CSV' });
    await user.click(within(dialog).getByText('Format attendu du fichier'));
    expect(within(dialog).getByText('personal_email')).toBeInTheDocument();
    upload(dialog, csv(1024 * 1024 + 1));
    expect(await within(dialog).findByText('Le fichier dépasse 1 Mio.')).toBeInTheDocument();
    expect(within(dialog).getByRole('button', { name: 'Vérifier le fichier' })).toBeDisabled();
  });

  it('lists dry-run errors sorted by line', async () => {
    const user = userEvent.setup();
    mockApi({
      ...base,
      'POST /v1/members/import': () =>
        problem(422, 'validation_failed', {
          dry_run: true,
          valid: 0,
          errors: [
            { line: 4, column: 'phone', message: 'phone' },
            { line: 2, message: 'weird' },
          ],
        }),
    });
    open('/app/members?modal=member-import');
    const dialog = await screen.findByRole('dialog', { name: 'Import CSV' });
    upload(dialog, csv());
    await user.click(within(dialog).getByRole('button', { name: 'Vérifier le fichier' }));
    const items = await within(dialog).findAllByRole('listitem');
    const errors = items.filter((li) => li.textContent?.startsWith('Ligne'));
    expect(errors.map((li) => li.textContent)).toEqual([
      'Ligne 2, colonne — : weird',
      expect.stringMatching(/^Ligne 4, colonne phone : Numéro de téléphone invalide/),
    ]);
  });

  it('runs a dry run, imports and reports per-line failures', async () => {
    const user = userEvent.setup();
    const api = mockApi({
      ...base,
      'POST /v1/members/import': (c: { query: URLSearchParams }) =>
        c.query.get('dry_run')
          ? { dry_run: true, valid: 2 }
          : {
              dry_run: false,
              valid: 2,
              lines: [
                { line: 2, member_id: 'm1' },
                { line: 3, error: 'workspace_failed' },
              ],
            },
    });
    const { router } = open('/app/members?modal=member-import');
    const dialog = await screen.findByRole('dialog', { name: 'Import CSV' });
    upload(dialog, csv());
    await user.click(within(dialog).getByRole('button', { name: 'Vérifier le fichier' }));
    expect(await within(dialog).findByText(/2 membres prêts/)).toBeInTheDocument();
    await user.click(within(dialog).getByRole('button', { name: 'Importer 2 membres' }));
    expect(await within(dialog).findByText('1 membre importé.')).toBeInTheDocument();
    expect(within(dialog).getByText('Ligne 3 : échec (workspace_failed).')).toBeInTheDocument();
    expect(api.find('POST /v1/members/import')).toHaveLength(2);
    await user.click(
      within(dialog).getAllByRole('button', { name: 'Fermer' }).at(-1) as HTMLElement,
    );
    await waitFor(() => expect(currentSearch(router)).toBe(''));
  });

  it('reports request errors', async () => {
    const user = userEvent.setup();
    mockApi({ ...base, 'POST /v1/members/import': () => problem(413, 'payload_too_large') });
    open('/app/members?modal=member-import');
    const dialog = await screen.findByRole('dialog', { name: 'Import CSV' });
    upload(dialog, csv());
    await user.click(within(dialog).getByRole('button', { name: 'Vérifier le fichier' }));
    expect(await within(dialog).findByRole('alert')).toBeInTheDocument();
  });
});
