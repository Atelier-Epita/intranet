import { SelectField } from '@atelier/web';

const col = { display: 'flex', flexDirection: 'column', gap: 20, width: 340 } as const;
const noop = () => {};

const options = [
  { id: 'cp', label: 'Congés payés', supportingText: '25 jours par an' },
  { id: 'rtt', label: 'RTT', supportingText: '10 jours par an' },
  { id: 'sans-solde', label: 'Congé sans solde' },
  { id: 'maladie', label: 'Arrêt maladie', isDisabled: true },
];

export const Canonical = () => (
  <div style={col}>
    <SelectField label="Type d'absence" options={options} value="" onChange={noop} placeholder="Choisir un type" hint="Le solde est calculé automatiquement." />
  </div>
);

export const Selected = () => (
  <div style={col}>
    <SelectField label="Type d'absence" options={options} value="rtt" onChange={noop} isRequired />
  </div>
);

export const States = () => (
  <div style={col}>
    <SelectField label="Type d'absence" options={options} value="" onChange={noop} placeholder="Choisir un type" isRequired hint="Ce champ est obligatoire." />
    <SelectField label="Type d'absence" options={options} value="cp" onChange={noop} isDisabled />
  </div>
);

export const Error = () => (
  <div style={col}>
    <SelectField label="Type d'absence" options={options} value="" onChange={noop} placeholder="Choisir un type" isRequired error="required" />
  </div>
);
