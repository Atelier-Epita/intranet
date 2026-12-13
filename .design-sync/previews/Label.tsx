import { Label } from '@atelier/web';

const col = { display: 'flex', flexDirection: 'column', gap: 14 } as const;

export const Canonical = () => (
  <div style={col}>
    <Label>Adresse e-mail</Label>
  </div>
);

export const States = () => (
  <div style={col}>
    <Label isRequired>Date de début</Label>
    <Label isRequired isInvalid>Date de fin</Label>
    <Label tooltip="Visible uniquement par les RH">Salaire brut annuel</Label>
  </div>
);
