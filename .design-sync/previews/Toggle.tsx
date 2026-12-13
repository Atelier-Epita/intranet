import { Toggle } from '@atelier/web';

const col = { display: 'flex', flexDirection: 'column', gap: 16, width: 360 } as const;

export const Canonical = () => (
  <div style={col}>
    <Toggle label="Mode hors ligne" hint="Synchroniser les documents sur cet appareil." defaultSelected />
    <Toggle label="Alertes de congés" />
  </div>
);

export const Sizes = () => (
  <div style={col}>
    <Toggle size="sm" label="Petit" defaultSelected />
    <Toggle size="md" label="Moyen" defaultSelected />
  </div>
);

export const Slim = () => (
  <div style={col}>
    <Toggle slim label="Version fine" defaultSelected />
    <Toggle slim label="Version fine inactive" />
  </div>
);

export const Disabled = () => (
  <div style={col}>
    <Toggle label="Option indisponible" isDisabled />
    <Toggle label="Option imposée" isDisabled defaultSelected />
  </div>
);
