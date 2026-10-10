import { screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { Permissions } from '../../lib/permissions';
import { mockApi, noContent, page, problem, renderApp } from '../../test/app';
import { typeDate } from '../../test/fields';
import { statuses } from '../../test/fixtures';
import { renderWithRouter } from '../../test/router';
import { HistoryTab, historyDetails } from './HistoryTab';
import { MandatesTab, validateMandate } from './MandatesTab';
import { TermsTab } from './TermsTab';
import { TrainingsTab, validationDateError } from './TrainingsTab';

afterEach(() => vi.unstubAllGlobals());

describe('HistoryTab', () => {
  it('shows entries with details and paginates', async () => {
    const user = userEvent.setup();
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
    await user.click(screen.getByRole('button', { name: /Page suivante/ }));
    expect(await screen.findByText('unknown_kind')).toBeInTheDocument();
    expect(api.find('GET /v1/members/m1/history').at(-1)?.query.get('cursor')).toBe('n');
  });

  it('shows the empty state and formats lists', async () => {
    expect(
      historyDetails({ id: 'h', kind: 'mandate', at: '', data: { poles: ['tech', 'bike'] } }),
    ).toBe('poles : tech, bike');
    mockApi({ 'GET /v1/members/m1/history': page([]) });
    renderApp(<HistoryTab memberId="m1" />);
    expect(await screen.findByText('Aucun événement.')).toBeInTheDocument();
  });
});

describe('TermsTab', () => {
  it('lists the yearly terms and the empty state', async () => {
    mockApi({
      'GET /v1/members/statuses': page(statuses),
      'GET /v1/members/m1/terms': page([
        {
          id: 't1',
          member_id: 'm1',
          year: 2025,
          starts_at: '2025-09-01T00:00:00Z',
          ends_at: '2026-08-31T00:00:00Z',
          status: 'board',
          source: 'renewal',
        },
      ]),
    });
    const { unmount } = renderApp(<TermsTab memberId="m1" />);
    expect(await screen.findByText('2025–2026')).toBeInTheDocument();
    expect(screen.getByText('Renouvellement')).toBeInTheDocument();
    expect(await screen.findByText('Bureau')).toBeInTheDocument();
    unmount();
    mockApi({ 'GET /v1/members/m1/terms': page([]) });
    renderApp(<TermsTab memberId="m1" />);
    expect(await screen.findByText('Aucune adhésion.')).toBeInTheDocument();
  });
});

describe('MandatesTab', () => {
  const mandates = [
    { id: 'a1', member_id: 'm1', position: 'Président', starts_on: '2025-09-01' },
    {
      id: 'a2',
      member_id: 'm1',
      position: 'Trésorier',
      starts_on: '2024-09-01',
      ends_on: '2025-08-31',
    },
  ];

  it('validates mandate values', () => {
    expect(validateMandate({ position: ' ', starts_on: '', ends_on: '' })).toEqual({
      position: 'required',
      starts_on: 'required',
    });
    expect(
      validateMandate({ position: 'x'.repeat(65), starts_on: '2025-02-01', ends_on: '2025-01-01' }),
    ).toEqual({ position: 'max', ends_on: 'gtefield' });
  });

  it('is read-only without the update permission', async () => {
    mockApi({ 'GET /v1/members/m1/mandates': page(mandates) });
    renderWithRouter(<MandatesTab memberId="m1" />);
    expect(await screen.findByText('Président')).toBeInTheDocument();
    expect(screen.queryByRole('button', { name: 'Ajouter un mandat' })).not.toBeInTheDocument();
    expect(screen.queryByRole('button', { name: 'Actions' })).not.toBeInTheDocument();
  });

  it('creates mandates in a modal and deletes them after confirmation', async () => {
    const user = userEvent.setup();
    let fail = true;
    const api = mockApi({
      'GET /v1/members/m1/mandates': page(mandates),
      'POST /v1/members/m1/mandates': () =>
        fail ? problem(422, 'validation_failed', { fields: { position: 'max' } }) : mandates[0],
      'DELETE /v1/members/m1/mandates/a1': () => noContent(),
    });
    renderWithRouter(<MandatesTab memberId="m1" />, {
      permissions: [Permissions.membersUpdate],
    });
    await user.click(await screen.findByRole('button', { name: 'Ajouter un mandat' }));
    const dialog = await screen.findByRole('dialog', { name: 'Ajouter un mandat' });
    await user.click(within(dialog).getByRole('button', { name: 'Ajouter un mandat' }));
    expect(within(dialog).getAllByText('Ce champ est obligatoire.')).toHaveLength(2);
    await user.type(within(dialog).getByRole('textbox', { name: /Poste/ }), 'Secrétaire');
    await typeDate(user, /Début/, '2025-09-01');
    await user.click(within(dialog).getByRole('button', { name: 'Ajouter un mandat' }));
    expect(await within(dialog).findByText('Valeur trop longue.')).toBeInTheDocument();
    fail = false;
    await user.click(within(dialog).getByRole('button', { name: 'Ajouter un mandat' }));
    await waitFor(() => expect(api.find('POST /v1/members/m1/mandates')).toHaveLength(2));
    expect(api.find('POST /v1/members/m1/mandates')[1]?.body).toEqual({
      position: 'Secrétaire',
      starts_on: '2025-09-01',
    });
    await waitFor(() => expect(screen.queryByRole('dialog')).not.toBeInTheDocument());

    await user.click(screen.getAllByRole('button', { name: 'Actions' })[0] as HTMLElement);
    await user.click(await screen.findByRole('menuitem', { name: 'Supprimer' }));
    const confirm = await screen.findByRole('dialog', { name: 'Supprimer le mandat' });
    await user.click(within(confirm).getByRole('button', { name: 'Supprimer' }));
    await waitFor(() => expect(api.find('DELETE /v1/members/m1/mandates/a1')).toHaveLength(1));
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

  it('checks validation dates', () => {
    expect(validationDateError('')).toBeUndefined();
    expect(validationDateError('2999-01-01')).toBe('past');
    expect(validationDateError('2020-01-01')).toBeUndefined();
  });

  it('is read-only without the validate permission', async () => {
    mockApi({ 'GET /v1/members/m1/trainings': page(validations) });
    renderWithRouter(<TrainingsTab memberId="m1" />);
    expect(await screen.findByText('Laser')).toBeInTheDocument();
    expect(screen.getByText(/indicatives/)).toBeInTheDocument();
    expect(screen.getByText('Expirée ou révoquée')).toBeInTheDocument();
    expect(screen.queryByRole('button', { name: 'Valider une formation' })).toBeNull();
  });

  it('validates in a modal and revokes after confirmation', async () => {
    const user = userEvent.setup();
    const api = mockApi({
      'GET /v1/members/m1/trainings': page(validations),
      'GET /v1/members/training-types': types,
      'POST /v1/members/m1/trainings': validations[0],
      'DELETE /v1/members/m1/trainings/v1': () => noContent(),
    });
    renderWithRouter(<TrainingsTab memberId="m1" />, {
      permissions: [Permissions.trainingsValidate],
    });
    await user.click(await screen.findByRole('button', { name: 'Valider une formation' }));
    const dialog = await screen.findByRole('dialog', { name: 'Valider une formation' });
    await user.click(within(dialog).getByRole('button', { name: 'Valider une formation' }));
    expect(within(dialog).getByText('Ce champ est obligatoire.')).toBeInTheDocument();
    await user.click(within(dialog).getByRole('button', { name: /Formation/ }));
    await user.click(await screen.findByRole('option', { name: 'Laser' }));
    await typeDate(user, /Date de validation/, '2026-01-05');
    await user.click(within(dialog).getByRole('button', { name: 'Valider une formation' }));
    await waitFor(() => expect(api.find('POST /v1/members/m1/trainings')).toHaveLength(1));
    expect(api.find('POST /v1/members/m1/trainings')[0]?.body).toEqual({
      training_id: 't1',
      validated_at: '2026-01-05T12:00:00.000Z',
    });
    await waitFor(() => expect(screen.queryByRole('dialog')).not.toBeInTheDocument());

    const menus = screen.getAllByRole('button', { name: 'Actions' });
    expect(menus).toHaveLength(1);
    await user.click(menus[0] as HTMLElement);
    await user.click(await screen.findByRole('menuitem', { name: 'Révoquer' }));
    const confirm = await screen.findByRole('dialog', { name: 'Révoquer' });
    await user.click(within(confirm).getByRole('button', { name: 'Révoquer' }));
    await waitFor(() => expect(api.find('DELETE /v1/members/m1/trainings/v1')).toHaveLength(1));
  });
});
