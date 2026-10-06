import { configure, screen, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { afterEach, describe, expect, it, vi } from 'vitest';
import type { Organization } from '../../api/authzTypes';
import { Permissions } from '../../lib/permissions';
import { mockApi, noContent, page, problem, renderApp } from '../../test/app';
import { sites } from '../../test/fixtures';
import { OrganizationPage } from './OrganizationPage';

vi.mock('@tanstack/react-router', async () =>
  (await import('../../test/routerMock')).mockRouterModule(),
);

configure({ asyncUtilTimeout: 3000 });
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

describe('OrganizationPage', () => {
  it('validates and saves the organisation settings', async () => {
    const user = userEvent.setup();
    const api = mockApi({
      'GET /v1/authz/settings/organization': org,
      'GET /v1/authz/settings/sites': page(sites),
      'PUT /v1/authz/settings/organization': ({ body }: { body: unknown }) => body,
    });
    renderApp(<OrganizationPage />, { permissions: [Permissions.organizationUpdate] });
    const name = await screen.findByLabelText("Nom de l'association");
    const email = screen.getByLabelText('E-mail de contact');
    await user.clear(name);
    await user.clear(email);
    await user.type(email, 'nope');
    await user.click(screen.getByRole('button', { name: 'Enregistrer' }));
    expect(screen.getByText('Ce champ est obligatoire.')).toBeInTheDocument();
    expect(screen.getByText('Adresse e-mail invalide.')).toBeInTheDocument();
    await user.type(name, 'Atelier');
    await user.clear(email);
    await user.type(screen.getByLabelText('Adresse', { selector: 'textarea' }), ' 2');
    await user.click(screen.getByRole('button', { name: 'Enregistrer' }));
    expect(await screen.findByText('Modifications enregistrées.')).toBeInTheDocument();
    expect(api.find('PUT /v1/authz/settings/organization')[0]?.body).toMatchObject({
      association_name: 'Atelier',
      address: 'Paris 2',
      contact_email: '',
    });
    expect(screen.queryByRole('button', { name: 'Ajouter un site' })).not.toBeInTheDocument();
  });

  it('shows server field errors', async () => {
    const user = userEvent.setup();
    mockApi({
      'GET /v1/authz/settings/organization': org,
      'GET /v1/authz/settings/sites': page([]),
      'PUT /v1/authz/settings/organization': problem(422, 'validation_failed', {
        fields: { siret: 'max' },
      }),
    });
    renderApp(<OrganizationPage />, { permissions: [Permissions.organizationUpdate] });
    await user.click(await screen.findByRole('button', { name: 'Enregistrer' }));
    expect(await screen.findByText('Valeur trop longue.')).toBeInTheDocument();
  });

  it('is read-only without the update permission and manages sites', async () => {
    const user = userEvent.setup();
    const api = mockApi({
      'GET /v1/authz/settings/organization': org,
      'GET /v1/authz/settings/sites': page(sites),
      'PUT /v1/authz/settings/sites/evry': ({ body }: { body: unknown }) => body,
      'PUT /v1/authz/settings/sites/lyon': ({ body }: { body: unknown }) => body,
      'DELETE /v1/authz/settings/sites/paris': noContent(),
    });
    renderApp(<OrganizationPage />, { permissions: [Permissions.sitesManage] });
    expect(await screen.findByLabelText("Nom de l'association")).toBeDisabled();
    expect(screen.queryByRole('button', { name: 'Enregistrer' })).not.toBeInTheDocument();

    await user.click(await screen.findByRole('button', { name: 'Ajouter un site' }));
    const form = screen.getByRole('form', { name: 'Site' });
    await user.type(
      within(screen.getByRole('form', { name: 'Site' })).getByLabelText(/^Identifiant/),
      'Bad Id',
    );
    await user.click(screen.getByRole('button', { name: 'Enregistrer' }));
    expect(form).toHaveTextContent('Identifiant de site invalide');
    expect(form).toHaveTextContent('Ce champ est obligatoire.');
    await user.clear(
      within(screen.getByRole('form', { name: 'Site' })).getByLabelText(/^Identifiant/),
    );
    await user.type(
      within(screen.getByRole('form', { name: 'Site' })).getByLabelText(/^Identifiant/),
      'evry',
    );
    await user.type(within(form).getByLabelText(/^Nom/), ' Évry ');
    await user.click(screen.getByRole('button', { name: 'Enregistrer' }));
    await vi.waitFor(() =>
      expect(api.find('PUT /v1/authz/settings/sites/evry')[0]?.body).toEqual({
        name: 'Évry',
        address: '',
      }),
    );

    await user.click(
      (await screen.findAllByRole('button', { name: 'Modifier' }))[1] as HTMLElement,
    );
    expect(
      within(screen.getByRole('form', { name: 'Site' })).getByLabelText(/^Identifiant/),
    ).toBeDisabled();
    await user.click(screen.getByRole('button', { name: 'Enregistrer' }));
    await vi.waitFor(() => expect(api.find('PUT /v1/authz/settings/sites/lyon')).toHaveLength(1));

    await user.click(screen.getAllByRole('button', { name: 'Modifier' })[0] as HTMLElement);
    await user.click(screen.getByRole('button', { name: 'Annuler' }));
    await user.click(screen.getAllByRole('button', { name: 'Supprimer' })[0] as HTMLElement);
    await user.click(screen.getByRole('button', { name: 'Confirmer : Supprimer' }));
    await vi.waitFor(() =>
      expect(api.find('DELETE /v1/authz/settings/sites/paris')).toHaveLength(1),
    );
  });
});
