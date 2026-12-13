import { TextAreaField } from '@atelier/web';

const col = { display: 'flex', flexDirection: 'column', gap: 20, width: 360 } as const;
const noop = () => {};

export const Canonical = () => (
  <div style={col}>
    <TextAreaField label="Description" value="" onChange={noop} placeholder="Décrivez votre demande…" hint="Soyez aussi précis que possible." rows={4} />
  </div>
);

export const Required = () => (
  <div style={col}>
    <TextAreaField label="Motif de l'absence" value="Rendez-vous médical" onChange={noop} isRequired rows={3} />
  </div>
);

export const States = () => (
  <div style={col}>
    <TextAreaField label="Commentaire" value="" onChange={noop} placeholder="Ajoutez un commentaire…" isRequired hint="Ce champ est obligatoire." rows={3} />
    <TextAreaField label="Commentaire" value="Dossier clôturé." onChange={noop} isDisabled rows={2} />
  </div>
);

export const Error = () => (
  <div style={col}>
    <TextAreaField label="Commentaire" value="" onChange={noop} isRequired error="required" rows={3} />
  </div>
);
