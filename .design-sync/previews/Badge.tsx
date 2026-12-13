import { Badge } from '@atelier/web';

const row = { display: 'flex', gap: 10, flexWrap: 'wrap', alignItems: 'center' } as const;

export const Colors = () => (
  <div style={row}>
    <Badge color="gray">Brouillon</Badge>
    <Badge color="brand">Nouveau</Badge>
    <Badge color="success">Validé</Badge>
    <Badge color="warning">En attente</Badge>
    <Badge color="error">Refusé</Badge>
    <Badge color="blue">Information</Badge>
  </div>
);

export const Types = () => (
  <div style={row}>
    <Badge type="pill-color" color="brand">Pilule</Badge>
    <Badge type="color" color="brand">Étiquette</Badge>
    <Badge type="modern" color="gray">Moderne</Badge>
  </div>
);

export const Sizes = () => (
  <div style={row}>
    <Badge size="sm" color="success">Petit</Badge>
    <Badge size="md" color="success">Moyen</Badge>
    <Badge size="lg" color="success">Grand</Badge>
  </div>
);
