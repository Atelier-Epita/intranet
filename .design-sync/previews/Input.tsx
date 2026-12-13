import { Input } from '@atelier/web';
import { Mail01, SearchLg } from '@untitledui/icons';

const col = { display: 'flex', flexDirection: 'column', gap: 20, width: 340 } as const;

export const Canonical = () => (
  <div style={col}>
    <Input label="Nom complet" placeholder="Camille Dubois" hint="Tel qu'il apparaît dans l'annuaire." />
  </div>
);

export const Sizes = () => (
  <div style={col}>
    <Input size="sm" label="Petit" placeholder="Rechercher un collègue" />
    <Input size="md" label="Moyen" placeholder="Rechercher un collègue" />
  </div>
);

export const WithIcon = () => (
  <div style={col}>
    <Input label="Adresse e-mail" icon={Mail01} type="email" placeholder="camille.dubois@atelier.fr" isRequired />
    <Input icon={SearchLg} placeholder="Rechercher…" shortcut />
  </div>
);

export const States = () => (
  <div style={col}>
    <Input label="Téléphone" value="06 12 34" isInvalid hint="Numéro de téléphone incomplet." />
    <Input label="Service" value="Comptabilité" isDisabled />
  </div>
);
