import { configure, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { afterEach, describe, expect, it, vi } from 'vitest';
import type { AuditRecord } from '../../api/authzTypes';
import { mockApi, page, problem, renderApp } from '../../test/app';
import { AuditPage } from './AuditPage';

vi.mock('@tanstack/react-router', async () =>
  (await import('../../test/routerMock')).mockRouterModule(),
);

configure({ asyncUtilTimeout: 3000 });
afterEach(() => vi.unstubAllGlobals());

const record: AuditRecord = {
  id: 'a1',
  time: '2026-03-01T10:00:00Z',
  service: 'members',
  action: 'members.member.read_private',
  resource: 'atl:members:*:member/m1',
  outcome: 'denied',
  actor_kind: 'user',
  actor_id: 'kc-1',
  admin_mode: true,
};

describe('AuditPage', () => {
  it('lists records and applies filters to the query', async () => {
    const user = userEvent.setup();
    const api = mockApi({
      'GET /v1/audit/records': page([
        record,
        {
          ...record,
          id: 'a2',
          outcome: 'success',
          resource: undefined,
          actor_kind: 'service',
          actor_id: undefined,
          admin_mode: false,
        },
      ]),
    });
    renderApp(<AuditPage />);
    expect(await screen.findByText('Refusé')).toBeInTheDocument();
    expect(screen.getByText('Succès')).toBeInTheDocument();
    expect(screen.getByText('Mode admin')).toBeInTheDocument();
    await user.type(screen.getByLabelText('Acteur'), ' kc-1 ');
    await user.type(screen.getByLabelText('Action'), 'members.member.read_private');
    await user.type(screen.getByLabelText('Ressource'), 'atl:members:*:member/m1');
    await user.type(screen.getByLabelText('Du'), '2026-01-01T10:00');
    await user.click(screen.getByRole('button', { name: 'Filtrer' }));
    await vi.waitFor(() => expect(api.calls).toHaveLength(2));
    const q = api.calls[1]?.query;
    expect(q?.get('actor_id')).toBe('kc-1');
    expect(q?.get('action')).toBe('members.member.read_private');
    expect(q?.get('resource')).toBe('atl:members:*:member/m1');
    expect(q?.get('from')).toBe(new Date('2026-01-01T10:00').toISOString());
    expect(q?.has('to')).toBe(false);
  });

  it('shows a verified record in detail', async () => {
    const user = userEvent.setup();
    mockApi({
      'GET /v1/audit/records': page([record]),
      'GET /v1/audit/records/a1': { ...record, verified: true, refs: { member: 'm1' } },
    });
    renderApp(<AuditPage />);
    const button = await screen.findByRole('button', { name: 'Détails' });
    await user.click(button);
    expect(button).toHaveAttribute('aria-expanded', 'true');
    expect(await screen.findByText('Vérifié')).toBeInTheDocument();
    expect(screen.getByText('member')).toBeInTheDocument();
    expect(screen.getByText('members')).toBeInTheDocument();
    await user.click(button);
    expect(screen.queryByText('Vérifié')).not.toBeInTheDocument();
  });

  it('flags records failing verification', async () => {
    const user = userEvent.setup();
    mockApi({
      'GET /v1/audit/records': page([record]),
      'GET /v1/audit/records/a1': problem(409, 'audit_verification_failed'),
    });
    renderApp(<AuditPage />);
    await user.click(await screen.findByRole('button', { name: 'Détails' }));
    expect(await screen.findByText('Non vérifié')).toBeInTheDocument();
    expect(screen.getByText(/ne correspond pas/)).toBeInTheDocument();
  });

  it('marks unverified records', async () => {
    const user = userEvent.setup();
    mockApi({
      'GET /v1/audit/records': page([record]),
      'GET /v1/audit/records/a1': { ...record, verified: false },
    });
    renderApp(<AuditPage />);
    await user.click(await screen.findByRole('button', { name: 'Détails' }));
    expect(await screen.findByText('Non vérifié')).toBeInTheDocument();
  });

  it('offers a passkey step-up and handles empty results', async () => {
    let step = true;
    mockApi({
      'GET /v1/audit/records': () => (step ? problem(403, 'step_up_required') : page([])),
    });
    renderApp(<AuditPage />);
    const link = await screen.findByRole('link', { name: "Valider avec une clé d'accès" });
    expect(link.getAttribute('href')).toContain('/v1/auth/step-up?redirect=');
    step = false;
    const user = userEvent.setup();
    await user.click(screen.getByRole('button', { name: 'Filtrer' }));
    await user.type(screen.getByLabelText('Au'), '2026-01-02T10:00');
    await user.click(screen.getByRole('button', { name: 'Filtrer' }));
    expect(await screen.findByText('Aucun enregistrement.')).toBeInTheDocument();
  });
});
