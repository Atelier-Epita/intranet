import { Select } from '@atelier/web';

const col = { display: 'flex', flexDirection: 'column', gap: 20, width: 340 } as const;

const services = [
  { id: 'compta', label: 'Comptabilité', supportingText: '12 personnes' },
  { id: 'rh', label: 'Ressources humaines', supportingText: '5 personnes' },
  { id: 'it', label: 'Informatique', supportingText: '8 personnes' },
];


export const Canonical = () => (
  <div style={col}>
    <Select label="Service" placeholder="Choisir un service" items={services} hint="Votre service de rattachement.">
      {(item) => <Select.Item id={item.id} supportingText={item.supportingText}>{item.label}</Select.Item>}
    </Select>
  </div>
);

export const Selected = () => (
  <div style={col}>
    <Select label="Service" items={services} defaultSelectedKey="rh">
      {(item) => <Select.Item id={item.id}>{item.label}</Select.Item>}
    </Select>
  </div>
);

export const Sizes = () => (
  <div style={col}>
    <Select size="sm" label="Petit" placeholder="Choisir" items={services}>
      {(item) => <Select.Item id={item.id}>{item.label}</Select.Item>}
    </Select>
    <Select size="md" label="Moyen" placeholder="Choisir" items={services}>
      {(item) => <Select.Item id={item.id}>{item.label}</Select.Item>}
    </Select>
  </div>
);

export const States = () => (
  <div style={col}>
    <Select label="Service" placeholder="Choisir un service" items={services} isInvalid hint="Sélection obligatoire.">
      {(item) => <Select.Item id={item.id}>{item.label}</Select.Item>}
    </Select>
    <Select label="Service" items={services} defaultSelectedKey="it" isDisabled>
      {(item) => <Select.Item id={item.id}>{item.label}</Select.Item>}
    </Select>
  </div>
);
