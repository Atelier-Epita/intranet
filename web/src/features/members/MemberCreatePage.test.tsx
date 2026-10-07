import { fireEvent, screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { mockApi, page, problem, renderApp } from '../../test/app';
import { member, sites, statuses } from '../../test/fixtures';
import { ImportPanel } from './ImportPanel';
import { MemberCreatePage } from './MemberCreatePage';

vi.mock('@tanstack/react-router', async () =>
  (await import('../../test/routerMock')).mockRouterModule(),
);

afterEach(() => vi.unstubAllGlobals());

const base = {
  'GET /v1/members/statuses': page(statuses),
  'GET /v1/authz/settings/sites': page(sites),
};

async function fillNames() {
  await userEvent.type(screen.getByRole('textbox', { name: 'Prénom' }), 'Grace');
  await userEvent.type(screen.getByRole('textbox', { name: 'Nom' }), 'Hopper');
}

describe('MemberCreatePage', () => {
  it('validates on the client before sending', async () => {
    const api = mockApi(base);
    renderApp(<MemberCreatePage />);
    await userEvent.type(screen.getByLabelText('E-mail personnel'), 'nope');
    await userEvent.type(screen.getByLabelText('Téléphone'), 'x');
    await userEvent.click(screen.getByRole('button', { name: 'Nouveau membre' }));
    expect(screen.getAllByText('Ce champ est obligatoire.')).toHaveLength(2);
    expect(screen.getByText('Adresse e-mail invalide.')).toBeInTheDocument();
    expect(screen.getByRole('textbox', { name: 'Prénom' })).toHaveAttribute('aria-invalid', 'true');
    expect(api.find('POST /v1/members')).toHaveLength(0);
  });

  it('creates a member and shows the initial password once', async () => {
    const api = mockApi({
      ...base,
      'POST /v1/members': () =>
        new Response(
          JSON.stringify({ member: member(), workspace_initial_password: 'S3cret!pw' }),
          { status: 201, headers: { 'Content-Type': 'application/json' } },
        ),
    });
    const writeText = vi.fn(async () => {});
    Object.defineProperty(navigator, 'clipboard', { value: { writeText }, configurable: true });
    renderApp(<MemberCreatePage />);
    await fillNames();
    await userEvent.click(await screen.findByRole('checkbox', { name: 'Vélo' }));
    await userEvent.click(await screen.findByRole('checkbox', { name: 'Paris' }));
    await screen.findByRole('option', { name: 'Bureau' });
    fireEvent.change(screen.getByLabelText('Statut'), { target: { value: 'bureau' } });
    fireEvent.change(screen.getByLabelText('Langue'), { target: { value: 'en' } });
    await userEvent.click(screen.getByRole('button', { name: 'Nouveau membre' }));
    expect(await screen.findByText(/grace.hopper@atelier.example/)).toBeInTheDocument();
    expect(api.find('POST /v1/members')[0]?.body).toEqual({
      first_name: 'Grace',
      last_name: 'Hopper',
      locale: 'en',
      poles: ['velo'],
      site_ids: ['paris'],
      status: 'bureau',
    });
    expect(screen.queryByText('S3cret!pw')).not.toBeInTheDocument();
    expect(screen.getByText(/ne sera plus jamais affichée/)).toBeInTheDocument();
    await userEvent.click(screen.getByRole('button', { name: /Afficher/ }));
    expect(screen.getByText('S3cret!pw')).toBeInTheDocument();
    await userEvent.click(screen.getByRole('button', { name: 'Copier' }));
    expect(writeText).toHaveBeenCalledWith('S3cret!pw');
    await userEvent.click(screen.getByRole('button', { name: 'Créer un autre membre' }));
    expect(screen.getByRole('textbox', { name: 'Prénom' })).toHaveValue('');
  });

  it('shows server field errors next to the inputs', async () => {
    mockApi({
      ...base,
      'POST /v1/members': () =>
        problem(422, 'validation_failed', { fields: { phone: 'phone', site_ids: 'site' } }),
    });
    renderApp(<MemberCreatePage />);
    await fillNames();
    await userEvent.click(screen.getByRole('button', { name: 'Nouveau membre' }));
    expect(await screen.findByText(/Numéro de téléphone invalide/)).toBeInTheDocument();
    expect(screen.getByText(/Identifiant de site invalide/)).toBeInTheDocument();
    expect(screen.getByText('Certains champs sont invalides.')).toBeInTheDocument();
  });

  it('handles a pending then failed provisioning and retries it', async () => {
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
    renderApp(<MemberCreatePage />);
    await fillNames();
    await userEvent.click(screen.getByRole('button', { name: 'Nouveau membre' }));
    expect(await screen.findByText(/création des comptes est en cours/)).toBeInTheDocument();
    await userEvent.click(screen.getByRole('button', { name: 'Relancer la création' }));
    expect(await screen.findByText(/a échoué \(compte de connexion\)/)).toBeInTheDocument();
    await userEvent.click(screen.getByRole('button', { name: 'Relancer la création' }));
    expect(await screen.findByText(/en conflit/)).toBeInTheDocument();
    expect(api.find('POST /v1/members/provisionings/p1/retry')).toHaveLength(2);
  });
});

function csv(size = 20) {
  return new File(['x'.repeat(size)], 'm.csv', { type: 'text/csv' });
}

describe('ImportPanel', () => {
  it('documents the format in an info bubble', () => {
    mockApi({});
    renderApp(<ImportPanel onClose={() => {}} />);
    expect(screen.getByText('Format attendu du fichier')).toBeInTheDocument();
    expect(screen.getByRole('cell', { name: 'first_name' })).toBeInTheDocument();
    expect(screen.getAllByRole('cell', { name: 'Oui' })).toHaveLength(2);
  });

  it('rejects files over 1 MiB', async () => {
    mockApi({});
    renderApp(<ImportPanel onClose={() => {}} />);
    await userEvent.upload(screen.getByLabelText('Fichier CSV'), csv(1024 * 1024 + 1));
    expect(screen.getByText('Le fichier dépasse 1 Mio.')).toBeInTheDocument();
  });

  it('shows per-line errors of the dry run', async () => {
    const api = mockApi({
      'POST /v1/members/import': () =>
        problem(422, 'validation_failed', {
          dry_run: true,
          valid: 0,
          errors: [
            { line: 2, column: 'phone', message: 'invalid phone' },
            { line: 3, message: 'missing' },
          ],
        }),
    });
    renderApp(<ImportPanel onClose={() => {}} />);
    await userEvent.upload(screen.getByLabelText('Fichier CSV'), csv());
    fireEvent.submit(screen.getByRole('button', { name: 'Vérifier le fichier' }));
    expect(await screen.findByText(/2 erreurs/)).toBeInTheDocument();
    expect(screen.getByText(/Ligne 2, colonne phone : invalid phone/)).toBeInTheDocument();
    expect(screen.getByText(/Ligne 3, colonne — :/)).toBeInTheDocument();
    expect(api.find('POST /v1/members/import')[0]?.query.get('dry_run')).toBe('true');
    expect(api.find('POST /v1/members/import')[0]?.body).toBeInstanceOf(FormData);
  });

  it('runs the import after a valid dry run and reports failed lines', async () => {
    const onClose = vi.fn();
    const api = mockApi({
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
    renderApp(<ImportPanel onClose={onClose} />);
    await userEvent.upload(screen.getByLabelText('Fichier CSV'), csv());
    fireEvent.submit(screen.getByRole('button', { name: 'Vérifier le fichier' }));
    expect(await screen.findByText(/2 membres prêts/)).toBeInTheDocument();
    await userEvent.click(screen.getByRole('button', { name: 'Importer 2 membres' }));
    expect(await screen.findByText('1 membre importé.')).toBeInTheDocument();
    expect(screen.getByText('Ligne 3 : échec (workspace_failed).')).toBeInTheDocument();
    expect(api.find('POST /v1/members/import')).toHaveLength(2);
    await userEvent.click(screen.getByRole('button', { name: 'Fermer' }));
    expect(onClose).toHaveBeenCalled();
  });

  it('shows request errors', async () => {
    mockApi({ 'POST /v1/members/import': () => problem(413, 'payload_too_large') });
    renderApp(<ImportPanel onClose={() => {}} />);
    await userEvent.upload(screen.getByLabelText('Fichier CSV'), csv());
    fireEvent.submit(screen.getByRole('button', { name: 'Vérifier le fichier' }));
    await waitFor(() =>
      expect(screen.getByText('Le fichier est trop volumineux.')).toBeInTheDocument(),
    );
  });
});
