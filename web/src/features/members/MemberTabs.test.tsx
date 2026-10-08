import { fireEvent, screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { Permissions } from '../../lib/permissions';
import { mockApi, noContent, page, problem, renderApp } from '../../test/app';
import { statuses } from '../../test/fixtures';
import { HistoryTab } from './HistoryTab';
import { MandatesTab } from './MandatesTab';
import { TermsTab } from './TermsTab';
import { TrainingsTab } from './TrainingsTab';

vi.mock('@tanstack/react-router', async () =>
  (await import('../../test/routerMock')).mockRouterModule(),
);

afterEach(() => vi.unstubAllGlobals());

describe('HistoryTab', () => {
  it('shows entries with details and paginates', async () => {
    const api = mockApi({
      'GET /v1/members/m1/history': (c: { query: URLSearchParams }) =>
        c.query.get('cursor')
          ? page([{ id: 'h2', kind: 'unknown_kind', at: '2026-01-01T10:00:00Z' }])
          : page(
              [
                {
                  id: 'h1',
                  kind: 'status_changed',
                  at: '2026-02-01T10:00:00Z',
                  data: { from: 'active', to: 'board', empty: '', nested: { a: 1 } },
                },
              ],
              'n',
            ),
    });
    renderApp(<HistoryTab memberId="m1" />);
    expect(await screen.findByText('Statut modifié')).toBeInTheDocument();
    expect(screen.getByText(/from : active · to : board/)).toBeInTheDocument();
    await userEvent.click(screen.getByRole('button', { name: /Page suivante/ }));
    expect(await screen.findByText('unknown_kind')).toBeInTheDocument();
    expect(api.find('GET /v1/members/m1/history').at(-1)?.query.get('cursor')).toBe('n');
  });

  it('shows the empty state', async () => {
    mockApi({ 'GET /v1/members/m1/history': page([]) });
    renderApp(<HistoryTab memberId="m1" />);
    expect(await screen.findByText('Aucun événement.')).toBeInTheDocument();
  });
});

describe('TermsTab', () => {
  it('lists the yearly terms', async () => {
    mockApi({
      'GET /v1/members/statuses': page(statuses),
      'GET /v1/members/m1/terms': page([
        {
          id: 't1',
          member_id: 'm1',
          year: 2025,
          starts_at: '2025-09-01T00:00:00Z',
          ends_at: '2026-08-31T00:00:00Z',
          status: 'active',
          source: 'renewal',
        },
      ]),
    });
    renderApp(<TermsTab memberId="m1" />);
    expect(await screen.findByText('2025–2026')).toBeInTheDocument();
    expect(screen.getByText('Renouvellement')).toBeInTheDocument();
    expect(await screen.findByRole('cell', { name: 'Actif' })).toBeInTheDocument();
  });

  it('shows the empty state', async () => {
    mockApi({ 'GET /v1/members/m1/terms': page([]) });
    renderApp(<TermsTab memberId="m1" />);
    expect(await screen.findByText('Aucune adhésion.')).toBeInTheDocument();
  });
});

describe('MandatesTab', () => {
  const mandates = [
    {
      id: 'a1',
      member_id: 'm1',
      position: 'Président',
      starts_on: '2025-01-01',
      ends_on: '2025-12-31',
    },
    { id: 'a2', member_id: 'm1', position: 'Trésorier', starts_on: '2026-01-01' },
  ];

  it('is read-only without the update permission', async () => {
    mockApi({ 'GET /v1/members/m1/mandates': page(mandates) });
    renderApp(<MandatesTab memberId="m1" />);
    expect(await screen.findByText('Président')).toBeInTheDocument();
    expect(screen.getByText(/depuis le/)).toBeInTheDocument();
    expect(screen.queryByRole('button', { name: 'Supprimer' })).not.toBeInTheDocument();
    expect(screen.queryByRole('heading', { name: 'Ajouter un mandat' })).not.toBeInTheDocument();
  });

  it('validates, creates and deletes mandates', async () => {
    let deleteFails = true;
    const api = mockApi({
      'GET /v1/members/m1/mandates': page(mandates),
      'POST /v1/members/m1/mandates': mandates[1],
      'DELETE /v1/members/m1/mandates/a1': () =>
        deleteFails ? problem(403, 'forbidden') : noContent(),
    });
    renderApp(<MandatesTab memberId="m1" />, { permissions: [Permissions.membersUpdate] });
    await screen.findByText('Président');
    const submit = screen.getByRole('button', { name: 'Ajouter un mandat' });
    await userEvent.click(submit);
    expect(screen.getAllByText('Ce champ est obligatoire.')).toHaveLength(2);
    await userEvent.type(screen.getByLabelText(/^Poste/), 'Trésorier');
    fireEvent.change(screen.getByLabelText(/^Début/), { target: { value: '2026-02-01' } });
    fireEvent.change(screen.getByLabelText('Fin'), { target: { value: '2026-01-01' } });
    await userEvent.click(submit);
    expect(screen.getByText('La date de fin doit suivre la date de début.')).toBeInTheDocument();
    fireEvent.change(screen.getByLabelText('Fin'), { target: { value: '' } });
    await userEvent.click(submit);
    await waitFor(() => expect(api.find('POST /v1/members/m1/mandates')).toHaveLength(1));
    expect(api.find('POST /v1/members/m1/mandates')[0]?.body).toEqual({
      position: 'Trésorier',
      starts_on: '2026-02-01',
    });
    await waitFor(() => expect(screen.getByLabelText(/^Poste/)).toHaveValue(''));

    await userEvent.click(screen.getAllByRole('button', { name: 'Supprimer' })[0] as HTMLElement);
    await userEvent.click(screen.getByRole('button', { name: 'Confirmer : Supprimer' }));
    expect(await screen.findByText(/pas la permission/)).toBeInTheDocument();
    deleteFails = false;
    await userEvent.click(screen.getAllByRole('button', { name: 'Supprimer' })[0] as HTMLElement);
    await userEvent.click(screen.getByRole('button', { name: 'Confirmer : Supprimer' }));
    await waitFor(() => expect(api.find('DELETE /v1/members/m1/mandates/a1')).toHaveLength(2));
  });

  it('shows server field errors and the empty state', async () => {
    mockApi({
      'GET /v1/members/m1/mandates': page([]),
      'POST /v1/members/m1/mandates': () =>
        problem(422, 'validation_failed', { fields: { ends_on: 'gtefield' } }),
    });
    renderApp(<MandatesTab memberId="m1" />, { permissions: [Permissions.membersUpdate] });
    expect(await screen.findByText('Aucun mandat.')).toBeInTheDocument();
    await userEvent.type(screen.getByLabelText(/^Poste/), 'x'.repeat(64));
    fireEvent.change(screen.getByLabelText(/^Début/), { target: { value: '2026-02-01' } });
    await userEvent.click(screen.getByRole('button', { name: 'Ajouter un mandat' }));
    expect(
      await screen.findByText('La date de fin doit suivre la date de début.'),
    ).toBeInTheDocument();
  });
});

describe('TrainingsTab', () => {
  const validations = [
    {
      id: 'v1',
      member_id: 'm1',
      training_id: 't1',
      training_name: 'Laser',
      validated_by: 'kc-1',
      validated_at: '2026-01-10T10:00:00Z',
      expires_at: '2027-01-10T10:00:00Z',
      active: true,
    },
    {
      id: 'v2',
      member_id: 'm1',
      training_id: 't2',
      training_name: 'CNC',
      validated_by: 'kc-1',
      validated_at: '2024-01-10T10:00:00Z',
      active: false,
    },
  ];
  const types = page([{ id: 't1', name: 'Laser', validity_days: 365 }]);

  it('is read-only without the validate permission', async () => {
    mockApi({ 'GET /v1/members/m1/trainings': page(validations) });
    renderApp(<TrainingsTab memberId="m1" />);
    expect(await screen.findByText('Laser')).toBeInTheDocument();
    expect(screen.getByText(/indicatives/)).toBeInTheDocument();
    expect(screen.getByText('Expirée ou révoquée')).toBeInTheDocument();
    expect(screen.getByText(/expire le/)).toBeInTheDocument();
    expect(screen.queryByRole('button', { name: 'Révoquer' })).not.toBeInTheDocument();
  });

  it('validates and revokes trainings', async () => {
    const api = mockApi({
      'GET /v1/members/m1/trainings': page(validations),
      'GET /v1/members/training-types': types,
      'POST /v1/members/m1/trainings': validations[0],
      'DELETE /v1/members/m1/trainings/v1': () => noContent(),
    });
    renderApp(<TrainingsTab memberId="m1" />, { permissions: [Permissions.trainingsValidate] });
    await screen.findByText('Laser');
    const submit = screen.getByRole('button', { name: 'Valider une formation' });
    fireEvent.change(screen.getByLabelText('Date de validation'), {
      target: { value: '2999-01-01' },
    });
    await userEvent.click(submit);
    expect(screen.getByText('Ce champ est obligatoire.')).toBeInTheDocument();
    expect(screen.getByText('La date ne peut pas être dans le futur.')).toBeInTheDocument();
    await screen.findByRole('option', { name: 'Laser' });
    fireEvent.change(screen.getByLabelText(/^Formation/), { target: { value: 't1' } });
    fireEvent.change(screen.getByLabelText('Date de validation'), {
      target: { value: '2026-01-05' },
    });
    await userEvent.click(submit);
    await waitFor(() => expect(api.find('POST /v1/members/m1/trainings')).toHaveLength(1));
    expect(api.find('POST /v1/members/m1/trainings')[0]?.body).toEqual({
      training_id: 't1',
      validated_at: '2026-01-05T12:00:00.000Z',
    });

    await userEvent.click(screen.getByRole('button', { name: 'Révoquer' }));
    await userEvent.click(screen.getByRole('button', { name: 'Confirmer : Révoquer' }));
    await waitFor(() => expect(api.find('DELETE /v1/members/m1/trainings/v1')).toHaveLength(1));
  });

  it('shows server errors and the empty state', async () => {
    mockApi({
      'GET /v1/members/m1/trainings': page([]),
      'GET /v1/members/training-types': types,
      'POST /v1/members/m1/trainings': () =>
        problem(422, 'validation_failed', { fields: { validated_at: 'past' } }),
    });
    renderApp(<TrainingsTab memberId="m1" />, { permissions: [Permissions.trainingsValidate] });
    expect(await screen.findByText('Aucune formation validée.')).toBeInTheDocument();
    await screen.findByRole('option', { name: 'Laser' });
    fireEvent.change(screen.getByLabelText(/^Formation/), { target: { value: 't1' } });
    await userEvent.click(screen.getByRole('button', { name: 'Valider une formation' }));
    expect(await screen.findByText('La date ne peut pas être dans le futur.')).toBeInTheDocument();
    expect(screen.getByText('Certains champs sont invalides.')).toBeInTheDocument();
  });
});
