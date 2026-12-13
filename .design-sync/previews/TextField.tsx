import { HintText, InputBase, Label, TextField } from '@atelier/web';

const col = { display: 'flex', flexDirection: 'column', gap: 20, width: 340 } as const;

export const Canonical = () => (
  <div style={col}>
    <TextField>
      <Label>Nom de l'équipe</Label>
      <InputBase placeholder="Équipe finance" />
      <HintText>Visible par tous les collaborateurs.</HintText>
    </TextField>
  </div>
);

export const Sizes = () => (
  <div style={col}>
    <TextField size="sm">
      <Label>Petit</Label>
      <InputBase placeholder="Référence du dossier" />
    </TextField>
    <TextField size="md">
      <Label>Moyen</Label>
      <InputBase placeholder="Référence du dossier" />
    </TextField>
  </div>
);

export const States = () => (
  <div style={col}>
    <TextField isInvalid isRequired defaultValue="FA-20">
      <Label>Numéro de facture</Label>
      <InputBase />
      <HintText isInvalid>Format attendu : FA-2026-0001.</HintText>
    </TextField>
    <TextField isDisabled defaultValue="Direction générale">
      <Label>Rattachement</Label>
      <InputBase />
    </TextField>
  </div>
);
