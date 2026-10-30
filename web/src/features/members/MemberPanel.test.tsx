import { screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { afterEach, describe, expect, it, vi } from 'vitest';
import type { Member } from '../../api/memberTypes';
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
};

const priv = member({
  private: { personal_email: 'g@x.org', phone: '0102030405', birth_date: '2000-01-02' },
});

function setup(
  routes: Record<string, unknown>,
  permissions: string[],
  m: Member = member(),
  meId = 'kc-1',
) {
  const api = mockApi({
    ...base,
    'GET /v1/members/m1': (c: { query: URLSearchParams }) => (c.query.get('private') ? priv : m),
    ...routes,
  });
  const r = renderWithRouter(<MembersPage />, {
    url: '/app/members?panel=member&id=m1',
    permissions: [Permissions.membersRead, ...permissions],
    me: { id: meId },
  });
  return { api, ...r };
}

async function panel() {
  return screen.findByRole('dialog', { name: 'Grace Hopper' });
}

describe('MemberPanel profile', () => {
  it('shows the blame count but not edit controls for ordinary staff', async () => {
    setup({}, [], member({ blame_count: 2 }));
    const dialog = await panel();
    expect(within(dialog).getByText('2 blâmes')).toBeInTheDocument();
    expect(within(dialog).queryByRole('button', { name: 'Ajouter un blâme' })).toBeNull();
  });

  it('allows an administrator to add and correct a blame', async () => {
    const user = userEvent.setup();
    const { api } = setup(
      {
        'POST /v1/members/m1/blames': (c: { body: { delta: number } }) =>
          member({ blame_count: c.body.delta > 0 ? 1 : 0 }),
      },
      [Permissions.blamesManage],
      member({ blame_count: 0 }),
    );
    const dialog = await panel();
    expect(within(dialog).getByRole('button', { name: 'Retirer un blâme' })).toBeDisabled();
    await user.click(within(dialog).getByRole('button', { name: 'Ajouter un blâme' }));
    await waitFor(() => expect(api.find('POST /v1/members/m1/blames')).toHaveLength(1));
    expect(api.find('POST /v1/members/m1/blames')[0]?.body).toEqual({ delta: 1 });
    await user.click(within(dialog).getByRole('button', { name: 'Retirer un blâme' }));
    await waitFor(() => expect(api.find('POST /v1/members/m1/blames')).toHaveLength(2));
    expect(api.find('POST /v1/members/m1/blames')[1]?.body).toEqual({ delta: -1 });
  });

  it('shows the profile, switches tabs and hides restricted sections', async () => {
    const user = userEvent.setup();
    const { router } = setup({ 'GET /v1/members/m1/history': page([]) }, []);
    const dialog = await panel();
    expect(within(dialog).getByText('grace.hopper@atelier.example')).toBeInTheDocument();
    expect(await within(dialog).findByText('Paris')).toBeInTheDocument();
    expect(within(dialog).queryByText('Informations privées')).toBeNull();
    expect(within(dialog).queryByRole('button', { name: 'Modifier' })).toBeNull();
    expect(within(dialog).queryByText('Départ')).toBeNull();
    await user.click(within(dialog).getByRole('tab', { name: 'Historique' }));
    expect(await within(dialog).findByText('Aucun événement.')).toBeInTheDocument();
    expect(currentSearch(router)).toContain('tab=history');
  });

  it('shows the scheduled purge of a leaving member', async () => {
    setup({}, [], member({ deleted_at: '2026-01-01T00:00:00Z', purge_at: '2026-01-16T00:00:00Z' }));
    const dialog = await panel();
    expect(within(dialog).getByText(/effacement prévu le/)).toBeInTheDocument();
  });

  it('reveals private fields on demand, with a passkey step-up when required', async () => {
    const user = userEvent.setup();
    const { api } = setup({}, [Permissions.membersReadPrivate]);
    const dialog = await panel();
    expect(api.find('GET /v1/members/m1').some((c) => c.query.has('private'))).toBe(false);
    await user.click(within(dialog).getByRole('button', { name: /Afficher/ }));
    expect(await within(dialog).findByText('g@x.org')).toBeInTheDocument();
    expect(api.find('GET /v1/members/m1').at(-1)?.query.get('private')).toBe('true');
  });

  it('offers a step-up when the private fields require it', async () => {
    const user = userEvent.setup();
    setup(
      {
        'GET /v1/members/m1': (c: { query: URLSearchParams }) =>
          c.query.get('private') ? problem(403, 'step_up_required') : member(),
      },
      [Permissions.membersReadPrivate],
    );
    const dialog = await panel();
    await user.click(within(dialog).getByRole('button', { name: /Afficher/ }));
    expect(
      await within(dialog).findByRole('link', { name: "Valider avec une clé d'accès" }),
    ).toBeInTheDocument();
  });

  it('changes the status and reports errors', async () => {
    const user = userEvent.setup();
    let fail = false;
    const { api } = setup(
      {
        'PUT /v1/members/m1/status': () =>
          fail ? problem(403, 'forbidden') : member({ status: 'board' }),
      },
      [Permissions.membersUpdate],
    );
    const dialog = await panel();
    const apply = within(dialog).getByRole('button', { name: 'Appliquer' });
    expect(apply).toBeDisabled();
    await user.click(within(dialog).getByRole('button', { name: /Statut/ }));
    await user.click(await screen.findByRole('option', { name: 'Bureau' }));
    fail = true;
    await user.click(apply);
    expect(await within(dialog).findByText(/pas la permission/)).toBeInTheDocument();
    fail = false;
    await user.click(apply);
    await waitFor(() => expect(api.find('PUT /v1/members/m1/status')).toHaveLength(2));
    expect(api.find('PUT /v1/members/m1/status')[1]?.body).toEqual({ status: 'board' });
  });

  it('edits as an administrator and sends only changed fields', async () => {
    const user = userEvent.setup();
    const { api, router } = setup({ 'PATCH /v1/members/m1': member({ pronouns: 'elle' }) }, [
      Permissions.membersUpdate,
    ]);
    const dialog = await panel();
    await user.click(within(dialog).getByRole('button', { name: 'Modifier' }));
    const form = await screen.findByRole('dialog', { name: 'Modifier le profil' });
    expect(currentSearch(router)).toContain('modal=member-edit&member=m1');
    expect(within(form).getByText(/Affichez d'abord les informations privées/)).toBeVisible();
    await user.type(within(form).getByRole('textbox', { name: 'Pronoms' }), 'elle');
    await user.click(await within(form).findByRole('checkbox', { name: 'Vélo' }));
    await user.click(within(form).getByRole('button', { name: 'Enregistrer' }));
    await waitFor(() => expect(api.find('PATCH /v1/members/m1')).toHaveLength(1));
    expect(api.find('PATCH /v1/members/m1')[0]?.body).toEqual({
      pronouns: 'elle',
      poles: ['tech', 'bike'],
    });
    await waitFor(() => expect(currentSearch(router)).toBe('?panel=member&id=m1'));
  });

  it('edits its own revealed private fields and shows server errors', async () => {
    const user = userEvent.setup();
    const { api } = setup(
      {
        'PATCH /v1/members/m1': () =>
          problem(422, 'validation_failed', { fields: { phone: 'phone' } }),
      },
      [],
      member(),
      'm1',
    );
    const dialog = await panel();
    await user.click(within(dialog).getByRole('button', { name: /Afficher/ }));
    await within(dialog).findByText('g@x.org');
    await user.click(within(dialog).getByRole('button', { name: 'Modifier' }));
    const form = await screen.findByRole('dialog', { name: 'Modifier le profil' });
    expect(within(form).queryByRole('textbox', { name: /Prénom/ })).toBeNull();
    const phone = within(form).getByRole('textbox', { name: 'Téléphone' });
    await user.clear(phone);
    await user.type(phone, '+33 6 00 00 00 00');
    await user.click(within(form).getByRole('button', { name: 'Enregistrer' }));
    expect(await within(form).findByText(/Numéro de téléphone invalide/)).toBeInTheDocument();
    expect(api.find('PATCH /v1/members/m1')[0]?.body).toEqual({ phone: '+33 6 00 00 00 00' });
  });
});

describe('MemberPanel departure', () => {
  it('starts a departure after confirmation', async () => {
    const user = userEvent.setup();
    const { api } = setup(
      { 'DELETE /v1/members/m1': member({ deleted_at: '2026-01-01T00:00:00Z' }) },
      [Permissions.membersDelete],
    );
    const dialog = await panel();
    await user.click(within(dialog).getByRole('button', { name: 'Lancer le départ' }));
    const confirm = await screen.findByRole('dialog', { name: 'Lancer le départ' });
    await user.click(within(confirm).getByRole('button', { name: 'Lancer le départ' }));
    await waitFor(() => expect(api.find('DELETE /v1/members/m1')).toHaveLength(1));
    expect(api.find('DELETE /v1/members/m1')[0]?.query.has('force')).toBe(false);
    expect(await within(dialog).findByRole('button', { name: 'Annuler le départ' })).toBeVisible();
  });

  it('restores a leaving member and shows errors', async () => {
    const user = userEvent.setup();
    let fail = true;
    const { api } = setup(
      {
        'POST /v1/members/m1/restore': () => (fail ? problem(409, 'member_not_deleted') : member()),
      },
      [Permissions.membersDelete],
      member({ deleted_at: '2026-01-01T00:00:00Z' }),
    );
    const dialog = await panel();
    await user.click(within(dialog).getByRole('button', { name: 'Annuler le départ' }));
    expect(await within(dialog).findByRole('alert')).toBeInTheDocument();
    fail = false;
    await user.click(within(dialog).getByRole('button', { name: 'Annuler le départ' }));
    await waitFor(() => expect(api.find('POST /v1/members/m1/restore')).toHaveLength(2));
  });

  it('erases immediately only after typing the member name', async () => {
    const user = userEvent.setup();
    const { api, router } = setup({ 'DELETE /v1/members/m1': member({ erased: true }) }, [
      Permissions.membersForceDelete,
    ]);
    const dialog = await panel();
    await user.click(within(dialog).getByRole('button', { name: 'Effacer immédiatement' }));
    const confirm = await screen.findByRole('dialog', { name: 'Effacer immédiatement' });
    const go = within(confirm).getByRole('button', { name: 'Effacer immédiatement' });
    expect(go).toBeDisabled();
    await user.type(within(confirm).getByRole('textbox'), 'Grace Hopper');
    await user.click(go);
    await waitFor(() => expect(api.find('DELETE /v1/members/m1')).toHaveLength(1));
    expect(api.find('DELETE /v1/members/m1')[0]?.query.get('force')).toBe('true');
    await waitFor(() => expect(currentSearch(router)).toBe(''));
  });

  it('is hidden for erased members', async () => {
    setup({}, [Permissions.membersDelete, Permissions.membersUpdate], member({ erased: true }));
    const dialog = await panel();
    expect(within(dialog).queryByText('Départ')).toBeNull();
    expect(within(dialog).queryByRole('button', { name: 'Modifier' })).toBeNull();
  });
});
