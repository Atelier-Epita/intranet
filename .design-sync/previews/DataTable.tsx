import { Badge, DataTable } from '@atelier/web';

type Member = { id: string; name: string; role: string; status: string; since: string };
const rows: Member[] = [
  { id: '1', name: 'Camille Dupont', role: 'Trésorière', status: 'Actif', since: '12 sept. 2023' },
  { id: '2', name: 'Louis Martin', role: 'Président', status: 'Actif', since: '3 mars 2021' },
  { id: '3', name: 'Inès Bernard', role: 'Secrétaire', status: 'En attente', since: '8 nov. 2026' },
  { id: '4', name: 'Hugo Petit', role: 'Membre', status: 'Suspendu', since: '21 janv. 2024' },
];
const color = (s: string) => (s === 'Actif' ? 'success' : s === 'En attente' ? 'warning' : 'error');
const columns = [
  { id: 'name', header: 'Nom', isRowHeader: true, sortable: true, cell: (m: Member) => m.name },
  { id: 'role', header: 'Rôle', cell: (m: Member) => m.role },
  { id: 'status', header: 'Statut', cell: (m: Member) => <Badge color={color(m.status)} size="sm">{m.status}</Badge> },
  { id: 'since', header: 'Membre depuis', hideBelow: 'md' as const, cell: (m: Member) => m.since },
];
const noop = () => {};

export const Default = () => (
  <DataTable
    label="Membres"
    columns={columns}
    rows={rows}
    getRowId={(m) => m.id}
    sort={{ column: 'name', direction: 'ascending' }}
    onSortChange={noop}
    pagination={{ hasPrevious: false, hasNext: true, page: 1, onPrevious: noop, onNext: noop }}
  />
);

export const Selectable = () => (
  <DataTable
    label="Membres"
    columns={columns}
    rows={rows}
    getRowId={(m) => m.id}
    selectedIds={new Set(['1', '3'])}
    onSelectionChange={noop}
    bulkActions={() => null}
  />
);

export const Loading = () => (
  <DataTable label="Membres" columns={columns} rows={[]} isLoading getRowId={(m: Member) => m.id} />
);

export const Empty = () => (
  <DataTable label="Membres" columns={columns} rows={[]} getRowId={(m: Member) => m.id} />
);
