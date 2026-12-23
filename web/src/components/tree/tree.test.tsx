import { screen, waitFor, within } from '@testing-library/react';
import userEvent, { type UserEvent } from '@testing-library/user-event';
import { useState } from 'react';
import { describe, expect, it, vi } from 'vitest';
import { ApiError } from '../../api/client';
import { problem, renderApp } from '../../test/app';
import { renderWithRouter } from '../../test/router';
import { chooseOption } from '../../test/ui';
import type { TreeNode } from './model';
import { TreeSaveBar } from './TreeSaveBar';
import { TreeView } from './TreeView';
import { type TreeSave, useTreeMoves } from './useTreeMoves';

const NODES: TreeNode<null>[] = [
  { id: 'wood', parentId: null, label: 'Wood', data: null, isBranch: true },
  { id: 'metal', parentId: null, label: 'Metal', data: null, isBranch: true },
  { id: 'oak', parentId: 'wood', label: 'Oak', data: null, isBranch: true },
  { id: 'plank', parentId: 'oak', label: 'Plank', data: null, group: 1 },
  { id: 'screw', parentId: 'metal', label: 'Screw', data: null, group: 1 },
];
const row = (name: string | RegExp) => screen.getByRole('row', { name });
const names = () => screen.getAllByRole('row').map((r) => r.getAttribute('aria-label'));

function Movable({ save }: { save: (pending: TreeSave<null>) => Promise<unknown> }) {
  const [nodes, setNodes] = useState(NODES);
  const moves = useTreeMoves<null>({
    nodes,
    canDrop: (node, parent) =>
      parent === null ? node.isBranch === true : parent.isBranch === true,
    save: async (pending) => {
      await save(pending);
      setNodes([...pending.nodes]);
    },
    leaveKeys: ['view'],
  });
  return (
    <>
      <TreeView label="Stock" nodes={moves.nodes} moves={moves} renderRow={(n) => n.label} />
      <TreeSaveBar moves={moves} />
    </>
  );
}

/** Drags with the keyboard: `keys` go from the first valid target to the wanted one. */
async function dragTo(user: UserEvent, name: string, target: RegExp) {
  within(row(name))
    .getByRole('button', { name: `Déplacer ${name}` })
    .focus();
  await user.keyboard('{Enter}');
  await waitFor(() => expect(document.querySelectorAll('[role=button]').length).toBeGreaterThan(0));
  const seen: string[] = [];
  for (let i = 0; i < 20; i++) {
    const active = document.activeElement;
    const label =
      active?.getAttribute('aria-label') ??
      (active?.getAttribute('aria-labelledby') ?? '')
        .split(' ')
        .map(
          (id) =>
            document.getElementById(id)?.getAttribute('aria-label') ??
            document.getElementById(id)?.textContent,
        )
        .join(' ');
    seen.push(label);
    if (target.test(label)) {
      await user.keyboard('{Enter}');
      return;
    }
    await user.keyboard('{ArrowDown}');
  }
  throw new Error(`no target ${target} among ${seen.join(' | ')}`);
}

async function moveTo(user: UserEvent, name: string, destination: string) {
  await user.click(screen.getByRole('button', { name: `Actions de ${name}` }));
  await user.click(await screen.findByRole('menuitem', { name: 'Déplacer vers…' }));
  const dialog = await screen.findByRole('dialog', { name: `Déplacer « ${name} »` });
  await chooseOption(user, 'Destination', destination, dialog);
  return dialog;
}

describe('TreeView', () => {
  it('collapses and expands, without any move control when read-only', async () => {
    const user = userEvent.setup();
    const open = vi.fn();
    renderApp(
      <TreeView label="Stock" nodes={NODES} onAction={open} renderRow={(n) => <b>{n.label}</b>} />,
    );
    expect(screen.getByRole('treegrid', { name: 'Stock' })).toBeInTheDocument();
    expect(names()).toEqual(['Wood', 'Oak', 'Plank', 'Metal', 'Screw']);
    expect(row('Plank')).toHaveAttribute('aria-level', '3');
    expect(screen.queryByRole('button', { name: /Déplacer/ })).not.toBeInTheDocument();
    await user.click(screen.getByRole('button', { name: 'Replier Oak' }));
    expect(names()).toEqual(['Wood', 'Oak', 'Metal', 'Screw']);
    await user.click(screen.getByRole('button', { name: 'Tout replier' }));
    expect(names()).toEqual(['Wood', 'Metal']);
    await user.click(screen.getByRole('button', { name: 'Tout déplier' }));
    expect(names()).toHaveLength(5);
    await user.click(screen.getByText('Plank'));
    expect(open).toHaveBeenCalledWith(NODES[3]);
  });

  it('shows the loading, error, empty and paging lines of a lazy branch', async () => {
    const user = userEvent.setup();
    const onRetry = vi.fn();
    const onLoadMore = vi.fn();
    const view = (
      branch: Parameters<NonNullable<Parameters<typeof TreeView>[0]['branch']>>[0] | object,
    ) => (
      <TreeView
        label="Stock"
        nodes={NODES.slice(0, 1)}
        renderRow={(n) => n.label}
        branch={() => branch as never}
      />
    );
    const { unmount } = renderApp(view({ status: 'pending' }));
    expect(screen.getByText('Chargement…')).toBeInTheDocument();
    unmount();
    const failed = renderApp(view({ status: 'error', error: new Error('x'), onRetry }));
    await user.click(screen.getByRole('button', { name: 'Réessayer' }));
    expect(onRetry).toHaveBeenCalled();
    failed.unmount();
    const more = renderApp(view({ status: 'success', hasMore: true, onLoadMore }));
    await user.click(screen.getByRole('button', { name: 'Afficher la suite' }));
    expect(onLoadMore).toHaveBeenCalled();
    more.unmount();
    renderApp(view({ status: 'success', empty: 'Rien ici' }));
    expect(screen.getByRole('row', { name: 'Rien ici' })).toHaveTextContent('Rien ici');
  });
});

describe('useTreeMoves', () => {
  it('drags with the keyboard, then cancels', async () => {
    const user = userEvent.setup();
    const save = vi.fn();
    renderWithRouter(<Movable save={save} />);
    await screen.findByRole('treegrid');
    await dragTo(user, 'Plank', /Metal$/);
    expect(await screen.findByRole('region', { name: 'Déplacements à enregistrer' })).toBeVisible();
    expect(names()).toEqual(['Wood', 'Oak', 'Metal', 'Screw', 'Plank']);
    expect(within(row('Plank')).getByText('Déplacé')).toBeInTheDocument();
    await user.click(screen.getByRole('button', { name: 'Annuler' }));
    expect(names()).toEqual(['Wood', 'Oak', 'Plank', 'Metal', 'Screw']);
    expect(save).not.toHaveBeenCalled();
  });

  it('moves with the dialog, never into itself, and saves', async () => {
    const user = userEvent.setup();
    const save = vi.fn().mockResolvedValue(undefined);
    renderWithRouter(<Movable save={save} />);
    await screen.findByRole('treegrid');
    await user.click(screen.getByRole('button', { name: 'Actions de Wood' }));
    await user.click(await screen.findByRole('menuitem', { name: 'Déplacer vers…' }));
    const dialog = await screen.findByRole('dialog', { name: 'Déplacer « Wood »' });
    await user.click(within(dialog).getByRole('button', { name: /Destination$/ }));
    const options = await screen.findAllByRole('option');
    expect(options.map((o) => o.textContent)).toEqual(['Premier niveau', 'Metal']);
    await user.click(screen.getByRole('option', { name: 'Metal' }));
    await user.click(await within(dialog).findByRole('button', { name: 'Déplacer' }));
    await waitFor(() => expect(names()).toEqual(['Metal', 'Wood', 'Oak', 'Plank', 'Screw']));
    await waitFor(() => expect(row('Wood')).toHaveFocus());
    await user.click(screen.getByRole('button', { name: 'Enregistrer' }));
    await waitFor(() => expect(save).toHaveBeenCalledTimes(1));
    expect(save.mock.calls[0]?.[0].changes).toMatchObject([
      { node: { id: 'wood' }, from: null, to: 'metal' },
    ]);
    await waitFor(() => expect(screen.queryByText('Déplacé')).not.toBeInTheDocument());
  });

  it('says when a move changes nothing', async () => {
    const user = userEvent.setup();
    renderWithRouter(<Movable save={vi.fn()} />);
    await screen.findByRole('treegrid');
    const dialog = await moveTo(user, 'Plank', 'Wood › Oak');
    await user.click(within(dialog).getByRole('button', { name: 'Déplacer' }));
    expect(await within(dialog).findByText(/déjà à cette place/)).toBeInTheDocument();
    expect(screen.queryByText('Déplacé')).not.toBeInTheDocument();
  });

  it('keeps the moves when the save fails', async () => {
    const user = userEvent.setup();
    const refusal = new ApiError(await problem(409, 'concurrent_modification').json());
    renderWithRouter(<Movable save={() => Promise.reject(refusal)} />);
    await screen.findByRole('treegrid');
    const dialog = await moveTo(user, 'Plank', 'Metal');
    await chooseOption(user, 'Position', 'En premier', dialog);
    await user.click(within(dialog).getByRole('button', { name: 'Déplacer' }));
    await waitFor(() => expect(names()).toEqual(['Wood', 'Oak', 'Metal', 'Plank', 'Screw']));
    await user.click(screen.getByRole('button', { name: 'Enregistrer' }));
    expect(await screen.findByRole('alert')).toHaveTextContent(/modifiées entre-temps/);
    expect(screen.getByText('Déplacé')).toBeInTheDocument();
  });

  it('asks before leaving with unsaved moves, not before opening a modal', async () => {
    const user = userEvent.setup();
    const { router } = renderWithRouter(<Movable save={vi.fn()} />, { url: '/stock' });
    await screen.findByRole('treegrid');
    const dialog = await moveTo(user, 'Plank', 'Metal');
    await user.click(within(dialog).getByRole('button', { name: 'Déplacer' }));
    await screen.findByText('Déplacé');
    await router.navigate({ href: '/stock?modal=x' });
    expect(router.state.location.searchStr).toBe('?modal=x');
    void router.navigate({ href: '/stock?view=table' });
    const ask = await screen.findByRole('dialog', { name: 'Quitter sans enregistrer ?' });
    await user.click(within(ask).getByRole('button', { name: 'Annuler' }));
    expect(router.state.location.searchStr).toBe('?modal=x');
    void router.navigate({ href: '/elsewhere' });
    await user.click(await screen.findByRole('button', { name: 'Quitter' }));
    await waitFor(() => expect(router.state.location.pathname).toBe('/elsewhere'));
  });
});
