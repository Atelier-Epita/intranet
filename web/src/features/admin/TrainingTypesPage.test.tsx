import { configure, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { afterEach, describe, expect, it, vi } from 'vitest';
import type { TrainingType } from '../../api/memberTypes';
import { mockApi, noContent, page, problem, renderApp } from '../../test/app';
import { sites } from '../../test/fixtures';
import { TrainingTypesPage } from './TrainingTypesPage';

vi.mock('@tanstack/react-router', async () =>
  (await import('../../test/routerMock')).mockRouterModule(),
);

configure({ asyncUtilTimeout: 3000 });
afterEach(() => vi.unstubAllGlobals());

const types: TrainingType[] = [
  { id: 't1', name: 'Laser', validity_days: 30, site: 'paris', description: '' },
  { id: 't2', name: 'Perceuse', validity_days: 0 },
];

describe('TrainingTypesPage', () => {
  it('shows an empty state', async () => {
    mockApi({ 'GET /v1/members/training-types': page([]) });
    renderApp(<TrainingTypesPage />);
    expect(await screen.findByText('Aucun type de formation.')).toBeInTheDocument();
  });

  it('creates a training type with client validation', async () => {
    const user = userEvent.setup();
    const api = mockApi({
      'GET /v1/members/training-types': page(types),
      'GET /v1/authz/settings/sites': page(sites),
      'POST /v1/members/training-types': ({ body }: { body: object }) => ({ id: 't3', ...body }),
    });
    renderApp(<TrainingTypesPage />);
    expect(await screen.findByText(/valable 30 jours · paris/)).toBeInTheDocument();
    expect(screen.getByText('sans expiration')).toBeInTheDocument();
    await user.click(screen.getByRole('button', { name: 'Nouvelle formation' }));
    await user.clear(screen.getByLabelText(/Validité/));
    await user.type(screen.getByLabelText(/Validité/), '5000');
    await user.click(screen.getByRole('button', { name: 'Enregistrer' }));
    expect(screen.getByText('Ce champ est obligatoire.')).toBeInTheDocument();
    expect(screen.getByText(/Valeur hors limites/)).toBeInTheDocument();
    await user.type(screen.getByLabelText(/^Nom/), ' Fraiseuse ');
    await user.clear(screen.getByLabelText(/Validité/));
    await user.type(screen.getByLabelText(/Validité/), '365');
    await user.selectOptions(await screen.findByLabelText('Site'), 'lyon');
    await user.type(screen.getByLabelText('Description'), 'CNC');
    await user.click(screen.getByRole('button', { name: 'Enregistrer' }));
    await vi.waitFor(() =>
      expect(api.find('POST /v1/members/training-types')[0]?.body).toEqual({
        name: 'Fraiseuse',
        description: 'CNC',
        validity_days: 365,
        site: 'lyon',
      }),
    );
  });

  it('updates, reports server errors and deletes', async () => {
    const user = userEvent.setup();
    let fail = true;
    const api = mockApi({
      'GET /v1/members/training-types': page(types),
      'GET /v1/authz/settings/sites': page(sites),
      'PUT /v1/members/training-types/t2': () => {
        if (!fail) return types[1];
        fail = false;
        return problem(422, 'validation_failed', { fields: { site: 'site' } });
      },
      'DELETE /v1/members/training-types/t1': noContent(),
    });
    renderApp(<TrainingTypesPage />);
    await user.click(
      (await screen.findAllByRole('button', { name: 'Modifier' }))[1] as HTMLElement,
    );
    expect(screen.getByLabelText(/^Nom/)).toHaveValue('Perceuse');
    await user.click(screen.getByRole('button', { name: 'Enregistrer' }));
    expect(await screen.findByText(/Identifiant de site invalide/)).toBeInTheDocument();
    await user.click(screen.getByRole('button', { name: 'Enregistrer' }));
    await vi.waitFor(() => expect(api.find('PUT /v1/members/training-types/t2')).toHaveLength(2));
    expect(api.find('PUT /v1/members/training-types/t2')[1]?.body).toMatchObject({
      name: 'Perceuse',
      validity_days: 0,
    });
    await user.click(
      (await screen.findAllByRole('button', { name: 'Supprimer' }))[0] as HTMLElement,
    );
    await user.click(screen.getByRole('button', { name: 'Confirmer : Supprimer' }));
    await vi.waitFor(() =>
      expect(api.find('DELETE /v1/members/training-types/t1')).toHaveLength(1),
    );
  });

  it('cancels the form', async () => {
    const user = userEvent.setup();
    mockApi({ 'GET /v1/members/training-types': page([]) });
    renderApp(<TrainingTypesPage />);
    await user.click(screen.getByRole('button', { name: 'Nouvelle formation' }));
    await user.click(screen.getByRole('button', { name: 'Annuler' }));
    expect(screen.getByRole('button', { name: 'Nouvelle formation' })).toBeInTheDocument();
  });
});
