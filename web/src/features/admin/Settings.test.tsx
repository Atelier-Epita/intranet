import { screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { afterEach, describe, expect, it, vi } from 'vitest';
import type { Organization } from '../../api/authzTypes';
import type { TrainingType } from '../../api/memberTypes';
import { Permissions } from '../../lib/permissions';
import { mockApi, noContent, page, problem } from '../../test/app';
import { sites, statuses } from '../../test/fixtures';
import { currentSearch, renderWithRouter } from '../../test/router';
import { OrganizationPage, validateOrganization } from './OrganizationPage';
import { validateSite } from './SitesEditor';
import { StatusesPage, validateStatus } from './StatusesPage';
import { TrainingTypesPage, validateTrainingType } from './TrainingTypesPage';

afterEach(() => vi.unstubAllGlobals());

const org: Organization = {
  association_name: "L'Atelier",
  legal_name: 'Atelier',
  rna: 'W1',
  siret: '1',
  address: 'Paris',
  publication_director: 'Ada',
  host_name: 'Host',
  host_address: 'Here',
  host_phone: '+33 1',
  contact_email: 'contact@example.org',
};

const types: TrainingType[] = [
  { id: 't1', name: 'Laser', validity_days: 30, site: 'paris', description: '' },
  { id: 't2', name: 'Perceuse', validity_days: 0 },
];

describe('validation helpers', () => {
  it('mirror the server rules', () => {
    expect(validateStatus({ key: 'X', label: ' ', auto_renew: true, position: 1.5 }, true)).toEqual(
      { key: 'format', label: 'required', position: 'invalid' },
    );
    expect(validateStatus({ key: 'X', label: 'a', auto_renew: true, position: 1 }, false)).toEqual(
      {},
    );
    expect(validateTrainingType({ name: '', validity_days: -1 })).toEqual({
      name: 'required',
      validity_days: 'range',
    });
    expect(
      validateTrainingType({
        name: 'n'.repeat(97),
        description: 'd'.repeat(2001),
        validity_days: 1,
      }),
    ).toEqual({ name: 'max', description: 'max' });
    expect(validateSite({ id: 'Bad id', name: '', address: 'a'.repeat(501) })).toEqual({
      id: 'site',
      name: 'required',
      address: 'max',
    });
    expect(validateOrganization({ ...org, association_name: '', contact_email: 'x' })).toEqual({
      association_name: 'required',
      contact_email: 'email',
    });
  });
});

describe('StatusesPage', () => {
  it('lists by position, creates, edits without the key and deletes', async () => {
    const user = userEvent.setup();
    let inUse = true;
    const api = mockApi({
      'GET /v1/members/statuses': page(statuses),
      'POST /v1/members/statuses': statuses[0],
      'PATCH /v1/members/statuses/s1': statuses[1],
      'DELETE /v1/members/statuses/s2': () => (inUse ? problem(409, 'status_in_use') : noContent()),
    });
    const { router } = renderWithRouter(<StatusesPage />, {
      url: '/app/admin/statuses',
      permissions: [Permissions.statusesManage],
    });
    const table = await screen.findByRole('grid', { name: 'Statuts' });
    await within(table).findByText('Bureau');
    const rows = within(table).getAllByRole('row');
    expect(rows[1]).toHaveTextContent('Actif');
    expect(rows[2]).toHaveTextContent('Bureau');

    await user.click(screen.getByRole('button', { name: 'Nouveau statut' }));
    let dialog = await screen.findByRole('dialog', { name: 'Nouveau statut' });
    expect(currentSearch(router)).toBe('?modal=status&item=new');
    await user.type(within(dialog).getByRole('textbox', { name: /^Clé/ }), 'Bad');
    await user.click(within(dialog).getByRole('button', { name: 'Enregistrer' }));
    expect(within(dialog).getByText(/Format invalide/)).toBeInTheDocument();
    await user.clear(within(dialog).getByRole('textbox', { name: /^Clé/ }));
    await user.type(within(dialog).getByRole('textbox', { name: /^Clé/ }), 'honorary');
    await user.type(
      within(dialog).getByRole('textbox', { name: /Libellé \(français\)/ }),
      'Honneur',
    );
    await user.click(within(dialog).getByRole('checkbox'));
    await user.click(within(dialog).getByRole('button', { name: 'Enregistrer' }));
    await waitFor(() => expect(api.find('POST /v1/members/statuses')).toHaveLength(1));
    expect(api.find('POST /v1/members/statuses')[0]?.body).toEqual({
      key: 'honorary',
      label: 'Honneur',
      label_en: '',
      auto_renew: false,
      position: 0,
    });

    await user.click(await within(table).findByText('Actif'));
    dialog = await screen.findByRole('dialog', { name: 'Modifier le statut' });
    expect(within(dialog).getByRole('textbox', { name: /^Clé/ })).toBeDisabled();
    await user.click(within(dialog).getByRole('button', { name: 'Enregistrer' }));
    await waitFor(() => expect(api.find('PATCH /v1/members/statuses/s1')).toHaveLength(1));
    expect(api.find('PATCH /v1/members/statuses/s1')[0]?.body).not.toHaveProperty('key');

    const menus = await within(table).findAllByRole('button', { name: 'Actions' });
    await user.click(menus[1] as HTMLElement);
    await user.click(await screen.findByRole('menuitem', { name: 'Supprimer' }));
    await user.click(
      within(await screen.findByRole('dialog', { name: 'Supprimer le statut' })).getByRole(
        'button',
        { name: 'Supprimer' },
      ),
    );
    expect(await screen.findByRole('alert')).toBeInTheDocument();
    inUse = false;
    await user.click(menus[1] as HTMLElement);
    await user.click(await screen.findByRole('menuitem', { name: 'Supprimer' }));
    await user.click(
      within(await screen.findByRole('dialog', { name: 'Supprimer le statut' })).getByRole(
        'button',
        { name: 'Supprimer' },
      ),
    );
    await waitFor(() => expect(api.find('DELETE /v1/members/statuses/s2')).toHaveLength(2));
  });
});

describe('TrainingTypesPage', () => {
  it('shows an empty state', async () => {
    mockApi({ 'GET /v1/members/training-types': page([]) });
    renderWithRouter(<TrainingTypesPage />, { url: '/app/admin/trainings' });
    expect(await screen.findByText('Aucun type de formation.')).toBeInTheDocument();
  });

  it('creates, updates with server errors and deletes training types', async () => {
    const user = userEvent.setup();
    const api = mockApi({
      'GET /v1/members/training-types': page(types),
      'GET /v1/authz/settings/sites': page(sites),
      'POST /v1/members/training-types': types[0],
      'PUT /v1/members/training-types/t1': () =>
        problem(422, 'validation_failed', { fields: { validity_days: 'range' } }),
      'DELETE /v1/members/training-types/t2': () => noContent(),
    });
    renderWithRouter(<TrainingTypesPage />, { url: '/app/admin/trainings' });
    const table = await screen.findByRole('grid', { name: 'Formations' });
    expect(await within(table).findByText('valable 30 jours')).toBeInTheDocument();
    expect(within(table).getByText('sans expiration')).toBeInTheDocument();
    expect(await within(table).findByText('Paris')).toBeInTheDocument();

    await user.click(screen.getByRole('button', { name: 'Nouvelle formation' }));
    let dialog = await screen.findByRole('dialog', { name: 'Nouvelle formation' });
    const days = within(dialog).getByRole('spinbutton', { name: /Validité/ });
    await user.clear(days);
    await user.type(days, '9999');
    await user.click(within(dialog).getByRole('button', { name: 'Enregistrer' }));
    expect(within(dialog).getByText('Ce champ est obligatoire.')).toBeInTheDocument();
    expect(within(dialog).getByText(/hors limites/)).toBeInTheDocument();
    await user.type(within(dialog).getByRole('textbox', { name: /^Nom/ }), 'Fraiseuse');
    await user.clear(days);
    await user.type(days, '365');
    await user.click(within(dialog).getByRole('button', { name: /Site/ }));
    await user.click(await screen.findByRole('option', { name: 'Lyon' }));
    await user.click(within(dialog).getByRole('button', { name: 'Enregistrer' }));
    await waitFor(() => expect(api.find('POST /v1/members/training-types')).toHaveLength(1));
    expect(api.find('POST /v1/members/training-types')[0]?.body).toEqual({
      name: 'Fraiseuse',
      description: '',
      validity_days: 365,
      site: 'lyon',
    });

    await user.click(within(table).getByText('Laser'));
    dialog = await screen.findByRole('dialog', { name: 'Modifier la formation' });
    await user.click(within(dialog).getByRole('button', { name: 'Enregistrer' }));
    expect(await within(dialog).findByText(/hors limites/)).toBeInTheDocument();
    await user.keyboard('{Escape}');

    const menus = await within(table).findAllByRole('button', { name: 'Actions' });
    await user.click(menus[1] as HTMLElement);
    await user.click(await screen.findByRole('menuitem', { name: 'Supprimer' }));
    await user.click(
      within(await screen.findByRole('dialog', { name: 'Supprimer la formation' })).getByRole(
        'button',
        { name: 'Supprimer' },
      ),
    );
    await waitFor(() => expect(api.find('DELETE /v1/members/training-types/t2')).toHaveLength(1));
  });
});

describe('OrganizationPage', () => {
  it('shows the legal mentions and edits them in a modal', async () => {
    const user = userEvent.setup();
    const api = mockApi({
      'GET /v1/authz/settings/organization': org,
      'GET /v1/authz/settings/sites': page(sites),
      'PUT /v1/authz/settings/organization': (c: { body: unknown }) =>
        (c.body as Organization).siret === '2'
          ? problem(422, 'validation_failed', { fields: { siret: 'siret' } })
          : c.body,
    });
    renderWithRouter(<OrganizationPage />, {
      url: '/app/admin/organization',
      permissions: [Permissions.organizationUpdate],
    });
    expect(await screen.findByText('contact@example.org')).toBeInTheDocument();
    expect(screen.queryByRole('button', { name: 'Ajouter un site' })).toBeNull();
    await user.click(screen.getByRole('button', { name: 'Modifier' }));
    const dialog = await screen.findByRole('dialog', { name: 'Mentions légales' });
    const name = within(dialog).getByRole('textbox', { name: /Nom de l'association/ });
    await user.clear(name);
    await user.click(within(dialog).getByRole('button', { name: 'Enregistrer' }));
    expect(within(dialog).getByText('Ce champ est obligatoire.')).toBeInTheDocument();
    await user.type(name, 'Atelier');
    const siret = within(dialog).getByRole('textbox', { name: 'SIRET' });
    await user.clear(siret);
    await user.type(siret, '2');
    await user.click(within(dialog).getByRole('button', { name: 'Enregistrer' }));
    expect(await within(dialog).findByText(/14 chiffres/)).toBeInTheDocument();
    await user.clear(siret);
    await user.type(siret, '3');
    await user.click(within(dialog).getByRole('button', { name: 'Enregistrer' }));
    await waitFor(() => expect(screen.queryByRole('dialog')).toBeNull());
    expect(api.find('PUT /v1/authz/settings/organization')[1]?.body).toMatchObject({
      association_name: 'Atelier',
      siret: '3',
    });
  });

  it('manages sites without editing the legal mentions', async () => {
    const user = userEvent.setup();
    const api = mockApi({
      'GET /v1/authz/settings/organization': org,
      'GET /v1/authz/settings/sites': page(sites),
      'PUT /v1/authz/settings/sites/nantes': (c: { body: unknown }) => c.body,
      'PUT /v1/authz/settings/sites/lyon': (c: { body: unknown }) => c.body,
      'DELETE /v1/authz/settings/sites/lyon': () => noContent(),
    });
    renderWithRouter(<OrganizationPage />, {
      url: '/app/admin/organization',
      permissions: [Permissions.sitesManage],
    });
    const table = await screen.findByRole('grid', { name: 'Sites' });
    expect(await within(table).findByText('Lyon')).toBeInTheDocument();
    expect(screen.queryByRole('button', { name: 'Modifier' })).toBeNull();
    await user.click(screen.getByRole('button', { name: 'Ajouter un site' }));
    let dialog = await screen.findByRole('dialog', { name: 'Ajouter un site' });
    await user.type(within(dialog).getByRole('textbox', { name: /^Identifiant/ }), 'nantes');
    await user.type(within(dialog).getByRole('textbox', { name: /^Nom/ }), 'Nantes');
    await user.click(within(dialog).getByRole('button', { name: 'Enregistrer' }));
    await waitFor(() => expect(api.find('PUT /v1/authz/settings/sites/nantes')).toHaveLength(1));
    expect(api.find('PUT /v1/authz/settings/sites/nantes')[0]?.body).toEqual({
      name: 'Nantes',
      address: '',
    });

    const menus = within(table).getAllByRole('button', { name: 'Actions' });
    await user.click(menus[1] as HTMLElement);
    await user.click(await screen.findByRole('menuitem', { name: 'Modifier' }));
    dialog = await screen.findByRole('dialog', { name: 'Modifier le site' });
    expect(within(dialog).getByRole('textbox', { name: /^Identifiant/ })).toBeDisabled();
    await user.click(within(dialog).getByRole('button', { name: 'Enregistrer' }));
    await waitFor(() => expect(api.find('PUT /v1/authz/settings/sites/lyon')).toHaveLength(1));

    await user.click(menus[1] as HTMLElement);
    await user.click(await screen.findByRole('menuitem', { name: 'Supprimer' }));
    await user.click(
      within(await screen.findByRole('dialog', { name: 'Supprimer le site' })).getByRole('button', {
        name: 'Supprimer',
      }),
    );
    await waitFor(() => expect(api.find('DELETE /v1/authz/settings/sites/lyon')).toHaveLength(1));
  });
});
