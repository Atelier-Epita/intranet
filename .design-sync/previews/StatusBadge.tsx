import { StatusBadge } from '@atelier/web';

const row = { display: 'flex', gap: 10, flexWrap: 'wrap', alignItems: 'center' } as const;

export const Tones = () => (
  <div style={row}>
    <StatusBadge tone="gray">Brouillon</StatusBadge>
    <StatusBadge tone="brand">Envoyé</StatusBadge>
    <StatusBadge tone="success">Validé</StatusBadge>
    <StatusBadge tone="warning">En attente</StatusBadge>
    <StatusBadge tone="error">En retard</StatusBadge>
    <StatusBadge tone="blue">En cours</StatusBadge>
  </div>
);

export const WithoutDot = () => (
  <div style={row}>
    <StatusBadge dot={false} tone="gray">Finance</StatusBadge>
    <StatusBadge dot={false} tone="brand">Interne</StatusBadge>
    <StatusBadge dot={false} tone="success">Remboursable</StatusBadge>
  </div>
);

export const Sizes = () => (
  <div style={row}>
    <StatusBadge size="sm" tone="success">Payée</StatusBadge>
    <StatusBadge size="md" tone="success">Payée</StatusBadge>
  </div>
);
