import { Badge, Table, TableCard } from '@atelier/web';

const members = [
  { id: '1', name: 'Camille Dupont', role: 'Trésorière', status: 'Actif', color: 'success' },
  { id: '2', name: 'Louis Martin', role: 'Président', status: 'Actif', color: 'success' },
  { id: '3', name: 'Inès Bernard', role: 'Secrétaire', status: 'En attente', color: 'warning' },
  { id: '4', name: 'Hugo Petit', role: 'Membre', status: 'Suspendu', color: 'error' },
] as const;

export const Default = () => (
  <TableCard.Root size="sm">
    <Table aria-label="Membres" size="sm">
      <Table.Header>
        <Table.Head id="name" isRowHeader label="Nom" />
        <Table.Head id="role" label="Rôle" />
        <Table.Head id="status" label="Statut" />
      </Table.Header>
      <Table.Body items={members}>
        {(m) => (
          <Table.Row id={m.id}>
            <Table.Cell className="font-medium text-primary">{m.name}</Table.Cell>
            <Table.Cell>{m.role}</Table.Cell>
            <Table.Cell><Badge color={m.color} size="sm">{m.status}</Badge></Table.Cell>
          </Table.Row>
        )}
      </Table.Body>
    </Table>
  </TableCard.Root>
);

export const Selectable = () => (
  <TableCard.Root size="md">
    <Table aria-label="Membres" size="md" selectionMode="multiple" defaultSelectedKeys={['2']}>
      <Table.Header>
        <Table.Head id="name" isRowHeader allowsSorting label="Nom" />
        <Table.Head id="role" label="Rôle" />
      </Table.Header>
      <Table.Body items={members.slice(0, 3)}>
        {(m) => (
          <Table.Row id={m.id}>
            <Table.Cell className="font-medium text-primary">{m.name}</Table.Cell>
            <Table.Cell>{m.role}</Table.Cell>
          </Table.Row>
        )}
      </Table.Body>
    </Table>
  </TableCard.Root>
);
