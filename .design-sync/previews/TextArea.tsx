import { TextArea } from '@atelier/web';

const col = { display: 'flex', flexDirection: 'column', gap: 20, width: 360 } as const;

export const Canonical = () => (
  <div style={col}>
    <TextArea label="Commentaire" placeholder="Précisez le motif de la demande…" hint="400 caractères maximum." rows={4} />
  </div>
);

export const Sizes = () => (
  <div style={col}>
    <TextArea size="sm" label="Note courte" placeholder="Une remarque rapide" rows={2} />
    <TextArea size="md" label="Note détaillée" placeholder="Un compte rendu complet" rows={3} />
  </div>
);

export const States = () => (
  <div style={col}>
    <TextArea label="Motif du refus" value="" isInvalid isRequired hint="Ce champ est obligatoire." rows={3} />
    <TextArea label="Compte rendu" value="Réunion reportée au jeudi suivant." isDisabled rows={2} />
  </div>
);
