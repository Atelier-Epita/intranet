import { Button, EmptyState } from '@atelier/web';
import { File05, SearchLg } from '@untitledui/icons';

export const Default = () => (
  <div style={{ width: 480 }}>
    <EmptyState
      icon={File05}
      title="Aucune facture"
      description="Vous n'avez pas encore créé de facture. Commencez par en ajouter une."
      action={<Button color="primary">Nouvelle facture</Button>}
    />
  </div>
);

export const Compact = () => (
  <div style={{ width: 400 }}>
    <EmptyState compact icon={SearchLg} title="Aucun résultat" description="Modifiez vos filtres pour élargir la recherche." />
  </div>
);

export const DefaultIcon = () => (
  <div style={{ width: 400 }}>
    <EmptyState title="Boîte vide" description="Aucune notification pour le moment." />
  </div>
);
