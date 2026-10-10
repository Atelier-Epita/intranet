import { act, render, screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { useState } from 'react';
import { describe, expect, it } from 'vitest';
import { renderApp } from '../../test/app';
import { currentSearch, renderWithRouter } from '../../test/router';
import { Toaster, toast } from '../toast';
import { useConfirm } from './ConfirmDialog';
import { RouteModal, RouteSlideout } from './RouteModal';
import { useRouteOverlay } from './useRouteOverlay';

function MemberScreen() {
  const overlay = useRouteOverlay('member');
  return (
    <>
      <button type="button" onClick={() => overlay.open({ id: 'm42' })}>
        Open
      </button>
      <RouteModal
        name="member"
        title="Fiche membre"
        description="Détails"
        footer={({ close }) => (
          <button type="button" onClick={close}>
            Done
          </button>
        )}
      >
        {({ id, get }) => (
          <p>
            Member {id} tab {get('tab') ?? 'none'}
          </p>
        )}
      </RouteModal>
      <RouteSlideout name="edit" title="Modifier" keys={['step']}>
        <p>Edit panel</p>
      </RouteSlideout>
    </>
  );
}

describe('RouteModal', () => {
  it('opens from the URL state, closes with the close button and with Back', async () => {
    const user = userEvent.setup();
    const { router } = renderWithRouter(<MemberScreen />, { url: '/members' });
    await user.click(await screen.findByRole('button', { name: 'Open' }));

    const dialog = await screen.findByRole('dialog', { name: 'Fiche membre' });
    expect(dialog).toHaveTextContent('Member m42 tab none');
    expect(currentSearch(router)).toBe('?modal=member&id=m42');

    await user.click(screen.getByRole('button', { name: 'Fermer' }));
    await waitFor(() => expect(screen.queryByRole('dialog')).not.toBeInTheDocument());
    expect(router.state.location.pathname).toBe('/members');
    expect(currentSearch(router)).toBe('');

    await user.click(screen.getByRole('button', { name: 'Open' }));
    await screen.findByRole('dialog');
    act(() => router.history.back());
    await waitFor(() => expect(screen.queryByRole('dialog')).not.toBeInTheDocument());
  });

  it('supports deep links and keeps unrelated params when closing', async () => {
    const user = userEvent.setup();
    const { router } = renderWithRouter(<MemberScreen />, {
      url: '/members?page=2&modal=member&id=7&tab=history',
    });
    expect(await screen.findByRole('dialog')).toHaveTextContent('Member 7 tab history');
    await user.click(screen.getByRole('button', { name: 'Done' }));
    await waitFor(() => expect(screen.queryByRole('dialog')).not.toBeInTheDocument());
    expect(currentSearch(router)).toBe('?page=2&tab=history');
  });

  it('closes with Escape', async () => {
    const user = userEvent.setup();
    const { router } = renderWithRouter(<MemberScreen />, { url: '/?modal=member&id=1' });
    await screen.findByRole('dialog');
    await user.keyboard('{Escape}');
    await waitFor(() => expect(currentSearch(router)).toBe(''));
  });
});

describe('RouteSlideout', () => {
  it('renders the panel named by ?panel= and drops its keys on close', async () => {
    const user = userEvent.setup();
    const { router } = renderWithRouter(<MemberScreen />, { url: '/?panel=edit&step=2&q=x' });
    const panel = await screen.findByRole('dialog', { name: 'Modifier' });
    expect(panel).toHaveTextContent('Edit panel');
    await user.click(screen.getByRole('button', { name: 'Fermer' }));
    await waitFor(() => expect(currentSearch(router)).toBe('?q=x'));
  });
});

function Remover({ typeToConfirm }: { typeToConfirm?: string }) {
  const confirm = useConfirm();
  const [result, setResult] = useState('pending');
  return (
    <>
      <button
        type="button"
        onClick={async () =>
          setResult(
            String(
              await confirm({
                title: 'Supprimer le projet ?',
                description: 'Action irréversible.',
                destructive: true,
                confirmLabel: 'Supprimer',
                typeToConfirm,
              }),
            ),
          )
        }
      >
        Remove
      </button>
      <output>{result}</output>
    </>
  );
}

describe('useConfirm', () => {
  it('resolves true on confirm and false on cancel', async () => {
    const user = userEvent.setup();
    renderApp(<Remover />);
    await user.click(screen.getByRole('button', { name: 'Remove' }));
    expect(await screen.findByRole('dialog', { name: 'Supprimer le projet ?' })).toHaveTextContent(
      'Action irréversible.',
    );
    await user.click(screen.getByRole('button', { name: 'Supprimer' }));
    await waitFor(() => expect(screen.getByRole('status')).toHaveTextContent('true'));

    await user.click(screen.getByRole('button', { name: 'Remove' }));
    await user.click(await screen.findByRole('button', { name: 'Annuler' }));
    await waitFor(() => expect(screen.getByRole('status')).toHaveTextContent('false'));
  });

  it('requires the typed confirmation text', async () => {
    const user = userEvent.setup();
    renderApp(<Remover typeToConfirm="robot" />);
    await user.click(screen.getByRole('button', { name: 'Remove' }));
    const confirmButton = await screen.findByRole('button', { name: 'Supprimer' });
    expect(confirmButton).toBeDisabled();
    await user.type(screen.getByRole('textbox', { name: /robot/ }), 'robot');
    expect(confirmButton).toBeEnabled();
    await user.keyboard('{Escape}');
    await waitFor(() => expect(screen.getByRole('status')).toHaveTextContent('false'));
  });

  it('throws outside the provider', () => {
    function Bare() {
      useConfirm();
      return null;
    }
    expect(() => render(<Bare />)).toThrow(/ConfirmProvider/);
  });
});

describe('toast', () => {
  it('shows and dismisses a toast', async () => {
    const user = userEvent.setup();
    renderApp(<Toaster />);
    act(() => {
      toast.success('Enregistré', { description: 'Le projet a été mis à jour.' });
    });
    expect(await screen.findByText('Enregistré')).toBeInTheDocument();
    expect(screen.getByText('Le projet a été mis à jour.')).toBeInTheDocument();
    await user.click(screen.getByRole('button', { name: 'Fermer la notification' }));
    await waitFor(() => expect(screen.queryByText('Enregistré')).not.toBeInTheDocument());
    act(() => {
      toast.error('Échec');
      toast.info('Info');
      toast.dismiss();
    });
  });
});
