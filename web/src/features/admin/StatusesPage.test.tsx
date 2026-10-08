import { configure, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { mockApi, page, problem, renderApp } from '../../test/app';
import { statuses } from '../../test/fixtures';
import { StatusesPage } from './StatusesPage';

vi.mock('@tanstack/react-router', async () =>
  (await import('../../test/routerMock')).mockRouterModule(),
);

configure({ asyncUtilTimeout: 3000 });
afterEach(() => vi.unstubAllGlobals());

describe('StatusesPage', () => {
  it('lists statuses by position in the current language', async () => {
    mockApi({ 'GET /v1/members/statuses': page(statuses) });
    renderApp(<StatusesPage />, { lang: 'en' });
    expect(await screen.findByText('Active')).toBeInTheDocument();
    const keys = screen.getAllByText(/^(active|board)$/).map((e) => e.textContent);
    expect(keys).toEqual(['active', 'board']);
  });

  it('creates a status with client validation', async () => {
    const user = userEvent.setup();
    const api = mockApi({
      'GET /v1/members/statuses': page(statuses),
      'POST /v1/members/statuses': ({ body }: { body: object }) => ({ id: 's3', ...body }),
    });
    renderApp(<StatusesPage />);
    await user.click(await screen.findByRole('button', { name: 'Nouveau statut' }));
    await user.type(screen.getByLabelText(/^Clé/), 'X');
    await user.click(screen.getByRole('button', { name: 'Enregistrer' }));
    expect(screen.getByText(/Format invalide/)).toBeInTheDocument();
    expect(screen.getByText('Ce champ est obligatoire.')).toBeInTheDocument();
    await user.clear(screen.getByLabelText(/^Clé/));
    await user.type(screen.getByLabelText(/^Clé/), 'membre');
    await user.type(screen.getByLabelText(/Libellé \(français\)/), ' Membre ');
    await user.clear(screen.getByLabelText('Ordre'));
    await user.type(screen.getByLabelText('Ordre'), '3');
    await user.click(screen.getByRole('checkbox'));
    await user.click(screen.getByRole('button', { name: 'Enregistrer' }));
    await vi.waitFor(() =>
      expect(api.find('POST /v1/members/statuses')[0]?.body).toEqual({
        key: 'membre',
        label: 'Membre',
        label_en: '',
        auto_renew: false,
        position: 3,
      }),
    );
    await vi.waitFor(() => expect(screen.queryByRole('form')).not.toBeInTheDocument());
  });

  it('edits without the key and reports a status in use', async () => {
    const user = userEvent.setup();
    const api = mockApi({
      'GET /v1/members/statuses': page(statuses),
      'PATCH /v1/members/statuses/s1': statuses[1],
      'DELETE /v1/members/statuses/s1': problem(409, 'status_in_use'),
    });
    renderApp(<StatusesPage />);
    await user.click(
      (await screen.findAllByRole('button', { name: 'Modifier' }))[0] as HTMLElement,
    );
    expect(screen.getByLabelText(/^Clé/)).toBeDisabled();
    await user.type(screen.getByLabelText(/anglais/), '!');
    await user.click(screen.getByRole('button', { name: 'Enregistrer' }));
    await vi.waitFor(() =>
      expect(api.find('PATCH /v1/members/statuses/s1')[0]?.body).toMatchObject({
        label: 'Actif',
        label_en: 'Active!',
        auto_renew: true,
        position: 1,
      }),
    );
    await user.click(screen.getAllByRole('button', { name: 'Supprimer' })[0] as HTMLElement);
    await user.click(screen.getByRole('button', { name: 'Confirmer : Supprimer' }));
    expect(
      await screen.findByText('Ce statut est encore utilisé par des membres.'),
    ).toBeInTheDocument();
  });

  it('cancels the form', async () => {
    const user = userEvent.setup();
    mockApi({ 'GET /v1/members/statuses': page([]) });
    renderApp(<StatusesPage />);
    await user.click(screen.getByRole('button', { name: 'Nouveau statut' }));
    await user.click(screen.getByRole('button', { name: 'Annuler' }));
    expect(screen.getByRole('button', { name: 'Nouveau statut' })).toBeInTheDocument();
  });
});
