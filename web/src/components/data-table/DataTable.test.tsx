import { screen, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { useState } from 'react';
import { describe, expect, it, vi } from 'vitest';
import { ApiError } from '../../api/client';
import { renderApp } from '../../test/app';
import { type Column, DataTable, type Sort } from './DataTable';

interface Row {
  id: string;
  name: string;
  site: string;
}

const ROWS: Row[] = [
  { id: 'r1', name: 'Imprimante', site: 'Paris' },
  { id: 'r2', name: 'Perceuse', site: 'Lyon' },
];

const COLUMNS: Column<Row>[] = [
  { id: 'name', header: 'Nom', cell: (r) => r.name, isRowHeader: true, sortable: true },
  { id: 'site', header: 'Site', cell: (r) => r.site, hideBelow: 'md' },
];

describe('DataTable', () => {
  it('renders rows, sorts, opens rows and runs row actions', async () => {
    const user = userEvent.setup();
    const onSortChange = vi.fn();
    const onRowAction = vi.fn();
    const remove = vi.fn();
    renderApp(
      <DataTable
        label="Objets"
        columns={COLUMNS}
        rows={ROWS}
        getRowId={(r) => r.id}
        sort={{ column: 'name', direction: 'ascending' }}
        onSortChange={onSortChange}
        onRowAction={onRowAction}
        rowActions={(r) => [
          { id: 'edit', label: 'Modifier', onAction: vi.fn() },
          {
            id: 'delete',
            label: `Supprimer ${r.name}`,
            onAction: () => remove(r.id),
            destructive: true,
          },
        ]}
      />,
    );
    const table = screen.getByRole('grid', { name: 'Objets' });
    expect(within(table).getAllByRole('row')).toHaveLength(3);
    expect(within(table).getByRole('rowheader', { name: 'Perceuse' })).toBeInTheDocument();

    await user.click(within(table).getByRole('columnheader', { name: /Nom/ }));
    expect(onSortChange).toHaveBeenCalledWith({ column: 'name', direction: 'descending' });

    await user.click(within(table).getByText('Imprimante'));
    expect(onRowAction).toHaveBeenCalledWith(ROWS[0]);

    const menus = within(table).getAllByRole('button', { name: 'Actions' });
    await user.click(menus[1] as HTMLElement);
    await user.click(await screen.findByRole('menuitem', { name: 'Supprimer Perceuse' }));
    expect(remove).toHaveBeenCalledWith('r2');
  });

  it('selects rows and shows bulk actions', async () => {
    const user = userEvent.setup();
    function Selectable() {
      const [ids, setIds] = useState<Set<string>>(new Set());
      return (
        <DataTable
          label="Objets"
          columns={COLUMNS}
          rows={ROWS}
          getRowId={(r) => r.id}
          selectedIds={ids}
          onSelectionChange={setIds}
          bulkActions={(selected) => <button type="button">Archiver {selected.size}</button>}
        />
      );
    }
    renderApp(<Selectable />);
    await user.click(screen.getByRole('checkbox', { name: 'Sélectionner tout' }));
    expect(screen.getByRole('button', { name: 'Archiver 2' })).toBeInTheDocument();
    expect(screen.getByRole('region', { name: '2 éléments sélectionnés' })).toBeInTheDocument();
    await user.click(screen.getByRole('button', { name: 'Désélectionner' }));
    expect(screen.queryByRole('button', { name: /Archiver/ })).not.toBeInTheDocument();
  });

  it('shows loading, empty and error states and the pagination', async () => {
    const user = userEvent.setup();
    const refetch = vi.fn();
    const onNext = vi.fn();
    const first = renderApp(
      <DataTable
        label="Objets"
        columns={COLUMNS}
        query={{ isPending: true, error: null, refetch }}
        getRowId={(r: Row) => r.id}
      />,
    );
    expect(screen.getByRole('status')).toHaveTextContent('Chargement…');

    first.unmount();
    const second = renderApp(
      <DataTable
        label="Objets"
        columns={COLUMNS}
        query={{ data: { items: [] }, isPending: false, error: null, refetch }}
        getRowId={(r: Row) => r.id}
        pagination={{ hasPrevious: false, hasNext: true, onPrevious: vi.fn(), onNext }}
      />,
    );
    expect(screen.getByText('Aucun élément à afficher.')).toBeInTheDocument();
    await user.click(screen.getByRole('button', { name: /Page suivante/ }));
    expect(onNext).toHaveBeenCalled();

    const err = new ApiError({
      type: 'about:blank',
      title: 'x',
      status: 503,
      code: 'service_unavailable',
    });
    second.unmount();
    renderApp(
      <DataTable
        label="Objets"
        columns={COLUMNS}
        query={{ isPending: false, error: err, refetch }}
        getRowId={(r: Row) => r.id}
      />,
    );
    await user.click(screen.getByRole('button', { name: 'Réessayer' }));
    expect(refetch).toHaveBeenCalled();
  });

  it('accepts a custom empty state', () => {
    renderApp(
      <DataTable
        label="Objets"
        columns={COLUMNS}
        rows={[]}
        getRowId={(r) => r.id}
        empty={<p>Rien ici</p>}
        sort={undefined as Sort | undefined}
      />,
    );
    expect(screen.getByText('Rien ici')).toBeInTheDocument();
  });
});
