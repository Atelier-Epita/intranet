import { fireEvent, screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { afterEach, describe, expect, it, vi } from 'vitest';
import type { Member } from '../../api/memberTypes';
import { Permissions } from '../../lib/permissions';
import { mockApi, page, problem, renderApp } from '../../test/app';
import { member, sites, statuses } from '../../test/fixtures';
import { routerMock } from '../../test/routerMock';
import { MemberDetailPage, type MemberTab } from './MemberDetailPage';

vi.mock('@tanstack/react-router', async () =>
  (await import('../../test/routerMock')).mockRouterModule(),
);

afterEach(() => {
  vi.unstubAllGlobals();
  routerMock.navigate.mockClear();
});

const base = {
  'GET /v1/members/statuses': page(statuses),
  'GET /v1/authz/settings/sites': page(sites),
};

const priv = member({
  private: { personal_email: 'g@x.org', phone: '0102030405', birth_date: '2000-01-02' },
});

function setup(
  routes: Record<string, unknown>,
  permissions: string[],
  tab: MemberTab = 'profile',
  m: Member = member(),
  meId = 'kc-1',
) {
  const onTab = vi.fn();
  const api = mockApi({
    ...base,
    'GET /v1/members/m1': (c: { query: URLSearchParams }) => (c.query.get('private') ? priv : m),
    ...routes,
  });
  const r = renderApp(<MemberDetailPage memberId="m1" tab={tab} onTab={onTab} />, {
    permissions,
    me: { id: meId },
  });
  return { api, onTab, ...r };
}

describe('MemberDetailPage', () => {
  it('shows the header and switches tabs with the mouse and keyboard', async () => {
    const { onTab } = setup({}, [Permissions.membersRead]);
    expect(await screen.findByRole('heading', { name: 'Grace Hopper' })).toBeInTheDocument();
    const tabs = screen.getByRole('tablist', { name: 'Sections de la fiche' });
    await userEvent.click(within(tabs).getByRole('tab', { name: 'Mandats' }));
    expect(onTab).toHaveBeenCalledWith('mandates');
    fireEvent.keyDown(within(tabs).getByRole('tab', { name: 'Profil' }), { key: 'ArrowLeft' });
    expect(onTab).toHaveBeenLastCalledWith('memberships');
    expect(screen.getByRole('tabpanel')).toBeInTheDocument();
    expect(screen.queryByRole('heading', { name: 'Départ' })).not.toBeInTheDocument();
    expect(screen.queryByRole('heading', { name: 'Informations privées' })).not.toBeInTheDocument();
    expect(screen.queryByRole('heading', { name: 'Modifier le profil' })).not.toBeInTheDocument();
  });

  it('shows the scheduled purge of a leaving member', async () => {
    setup(
      {},
      [Permissions.membersRead],
      'profile',
      member({ deleted_at: '2026-01-01T10:00:00Z', purge_at: '2026-01-16T10:00:00Z' }),
    );
    expect(await screen.findByText(/effacement prévu le/)).toBeInTheDocument();
  });
});

describe('ProfileTab', () => {
  it('reveals private fields with ?private=true', async () => {
    const { api } = setup({}, [Permissions.membersRead, Permissions.membersReadPrivate]);
    await screen.findByRole('heading', { name: 'Informations privées' });
    expect(api.find('GET /v1/members/m1').some((c) => c.query.has('private'))).toBe(false);
    await userEvent.click(screen.getByRole('button', { name: /Afficher/ }));
    expect(await screen.findByText('g@x.org')).toBeInTheDocument();
    expect(screen.getByText('0102030405')).toBeInTheDocument();
    expect(api.find('GET /v1/members/m1').at(-1)?.query.get('private')).toBe('true');
  });

  it('offers a passkey step-up when private fields require it', async () => {
    setup(
      {
        'GET /v1/members/m1': (c: { query: URLSearchParams }) =>
          c.query.get('private') ? problem(403, 'step_up_required') : member(),
      },
      [Permissions.membersRead, Permissions.membersReadPrivate],
    );
    await userEvent.click(await screen.findByRole('button', { name: /Afficher/ }));
    const link = await screen.findByRole('link', { name: "Valider avec une clé d'accès" });
    expect(link.getAttribute('href')).toContain('/v1/auth/step-up?redirect=');
    expect(screen.queryByRole('button', { name: 'Réessayer' })).not.toBeInTheDocument();
  });

  it('changes the status', async () => {
    const { api } = setup({ 'PUT /v1/members/m1/status': member({ status: 'bureau' }) }, [
      Permissions.membersRead,
      Permissions.membersUpdate,
    ]);
    const submit = await screen.findByRole('button', { name: 'Changer le statut' });
    expect(submit).toBeDisabled();
    await screen.findAllByRole('option', { name: 'Bureau' });
    fireEvent.change(screen.getAllByLabelText('Statut')[0] as HTMLElement, {
      target: { value: 'bureau' },
    });
    await userEvent.click(submit);
    await waitFor(() => expect(api.find('PUT /v1/members/m1/status')).toHaveLength(1));
    expect(api.find('PUT /v1/members/m1/status')[0]?.body).toEqual({ status: 'bureau' });
  });

  it('reports status change errors', async () => {
    setup({ 'PUT /v1/members/m1/status': () => problem(403, 'forbidden') }, [
      Permissions.membersRead,
      Permissions.membersUpdate,
    ]);
    await screen.findAllByRole('option', { name: 'Bureau' });
    fireEvent.change(screen.getAllByLabelText('Statut')[0] as HTMLElement, {
      target: { value: 'bureau' },
    });
    await userEvent.click(screen.getByRole('button', { name: 'Changer le statut' }));
    expect(await screen.findByText(/pas la permission/)).toBeInTheDocument();
  });

  it('edits as an administrator and sends only changed fields', async () => {
    const { api } = setup({ 'PATCH /v1/members/m1': member({ pronouns: 'elle' }) }, [
      Permissions.membersRead,
      Permissions.membersUpdate,
    ]);
    await userEvent.click(await screen.findByRole('button', { name: 'Modifier' }));
    expect(screen.getByText(/Affichez d'abord les informations privées/)).toBeInTheDocument();
    expect(screen.queryByLabelText('Téléphone')).not.toBeInTheDocument();
    await userEvent.type(screen.getByLabelText('Pronoms'), 'elle');
    await userEvent.click(await screen.findByRole('checkbox', { name: 'Vélo' }));
    await userEvent.click(screen.getByRole('button', { name: 'Enregistrer' }));
    await waitFor(() => expect(api.find('PATCH /v1/members/m1')).toHaveLength(1));
    expect(api.find('PATCH /v1/members/m1')[0]?.body).toEqual({
      pronouns: 'elle',
      poles: ['tech', 'velo'],
    });
    expect(await screen.findByRole('button', { name: 'Modifier' })).toBeInTheDocument();
  });

  it('edits its own profile including loaded private fields and shows server errors', async () => {
    const { api } = setup(
      {
        'PATCH /v1/members/m1': () =>
          problem(422, 'validation_failed', { fields: { phone: 'phone' } }),
      },
      [],
      'profile',
      member(),
      'm1',
    );
    await userEvent.click(await screen.findByRole('button', { name: /Afficher/ }));
    expect(await screen.findByText('g@x.org')).toBeInTheDocument();
    await userEvent.click(screen.getByRole('button', { name: 'Modifier' }));
    expect(screen.queryByRole('textbox', { name: 'Prénom' })).not.toBeInTheDocument();
    const phone = screen.getByLabelText('Téléphone');
    await userEvent.clear(phone);
    await userEvent.type(phone, '+33 6 00 00 00 00');
    await userEvent.click(screen.getByRole('button', { name: 'Enregistrer' }));
    expect(await screen.findByText(/Numéro de téléphone invalide/)).toBeInTheDocument();
    expect(api.find('PATCH /v1/members/m1')[0]?.body).toEqual({ phone: '+33 6 00 00 00 00' });
  });

  it('cancels the edition', async () => {
    setup({}, [Permissions.membersRead, Permissions.membersUpdate]);
    await userEvent.click(await screen.findByRole('button', { name: 'Modifier' }));
    await userEvent.clear(screen.getByRole('textbox', { name: 'Prénom' }));
    await userEvent.click(screen.getByRole('button', { name: 'Enregistrer' }));
    expect(screen.getByText('Ce champ est obligatoire.')).toBeInTheDocument();
    await userEvent.click(screen.getByRole('button', { name: 'Annuler' }));
    expect(screen.getByRole('button', { name: 'Modifier' })).toBeInTheDocument();
  });
});

describe('DepartureSection', () => {
  it('starts a departure after confirmation', async () => {
    const { api } = setup(
      {
        'DELETE /v1/members/m1': member({
          deleted_at: '2026-01-01T00:00:00Z',
          purge_at: '2026-01-16T00:00:00Z',
        }),
      },
      [Permissions.membersRead, Permissions.membersDelete],
    );
    await userEvent.click(await screen.findByRole('button', { name: 'Lancer le départ' }));
    expect(screen.getByText(/sera suspendu/)).toBeInTheDocument();
    await userEvent.click(screen.getByRole('button', { name: 'Confirmer : Lancer le départ' }));
    expect(await screen.findByRole('button', { name: 'Annuler le départ' })).toBeInTheDocument();
    expect(api.find('DELETE /v1/members/m1')[0]?.query.has('force')).toBe(false);
    expect(screen.queryByRole('button', { name: 'Effacer immédiatement' })).not.toBeInTheDocument();
  });

  it('restores a leaving member and shows errors', async () => {
    let fail = true;
    setup(
      {
        'POST /v1/members/m1/restore': () => (fail ? problem(409, 'member_not_deleted') : member()),
      },
      [Permissions.membersRead, Permissions.membersDelete],
      'profile',
      member({ deleted_at: '2026-01-01T00:00:00Z' }),
    );
    await userEvent.click(await screen.findByRole('button', { name: 'Annuler le départ' }));
    expect(await screen.findByText("Ce membre n'est pas en cours de départ.")).toBeInTheDocument();
    fail = false;
    await userEvent.click(screen.getByRole('button', { name: 'Annuler le départ' }));
    expect(await screen.findByRole('button', { name: 'Lancer le départ' })).toBeInTheDocument();
  });

  it('erases immediately only after typing the member name', async () => {
    const { api } = setup({ 'DELETE /v1/members/m1': member({ erased: true }) }, [
      Permissions.membersRead,
      Permissions.membersForceDelete,
    ]);
    await userEvent.click(await screen.findByRole('button', { name: 'Effacer immédiatement' }));
    const confirm = screen.getByRole('button', { name: 'Confirmer : Effacer immédiatement' });
    expect(confirm).toBeDisabled();
    await userEvent.type(screen.getByLabelText(/saisissez « Grace Hopper »/), 'Grace Hopper');
    expect(confirm).toBeEnabled();
    await userEvent.click(confirm);
    await waitFor(() => expect(routerMock.navigate).toHaveBeenCalledWith({ to: '/app/members' }));
    expect(api.find('DELETE /v1/members/m1')[0]?.query.get('force')).toBe('true');
  });

  it('is hidden for erased members', async () => {
    setup(
      {},
      [Permissions.membersRead, Permissions.membersForceDelete],
      'profile',
      member({ erased: true }),
    );
    await screen.findByRole('heading', { name: 'Grace Hopper' });
    expect(screen.queryByRole('heading', { name: 'Départ' })).not.toBeInTheDocument();
  });
});
