import { Checkbox } from '@atelier/web';

const col = { display: 'flex', flexDirection: 'column', gap: 16, width: 360 } as const;

export const Canonical = () => (
  <div style={col}>
    <Checkbox label="Recevoir les notifications par e-mail" hint="Un résumé quotidien de vos tâches." defaultSelected />
    <Checkbox label="J'accepte la charte informatique" />
  </div>
);

export const Sizes = () => (
  <div style={col}>
    <Checkbox size="sm" label="Petit" defaultSelected />
    <Checkbox size="md" label="Moyen" defaultSelected />
  </div>
);

export const States = () => (
  <div style={col}>
    <Checkbox label="Sélection partielle" isIndeterminate />
    <Checkbox label="Option indisponible" isDisabled />
    <Checkbox label="Option verrouillée" isDisabled defaultSelected />
    <Checkbox label="Acceptation requise" isInvalid hint="Vous devez accepter pour continuer." />
  </div>
);
