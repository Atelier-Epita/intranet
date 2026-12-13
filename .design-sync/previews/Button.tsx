import { Button } from '@atelier/web';
import { Plus, Trash01, ArrowRight } from '@untitledui/icons';

export const Variants = () => (
  <div style={{ display: 'flex', gap: 12, flexWrap: 'wrap', alignItems: 'center' }}>
    <Button color="primary">Enregistrer</Button>
    <Button color="secondary">Annuler</Button>
    <Button color="tertiary">Voir le détail</Button>
    <Button color="link-color">En savoir plus</Button>
    <Button color="primary-destructive">Supprimer</Button>
  </div>
);

export const Sizes = () => (
  <div style={{ display: 'flex', gap: 12, flexWrap: 'wrap', alignItems: 'center' }}>
    <Button size="xs">Extra small</Button>
    <Button size="sm">Small</Button>
    <Button size="md">Medium</Button>
    <Button size="lg">Large</Button>
    <Button size="xl">Extra large</Button>
  </div>
);

export const WithIcons = () => (
  <div style={{ display: 'flex', gap: 12, flexWrap: 'wrap', alignItems: 'center' }}>
    <Button iconLeading={Plus}>Nouvel événement</Button>
    <Button color="secondary" iconTrailing={ArrowRight}>Continuer</Button>
    <Button color="secondary-destructive" iconLeading={Trash01}>Supprimer</Button>
    <Button color="secondary" iconLeading={Plus} aria-label="Ajouter" />
  </div>
);

export const States = () => (
  <div style={{ display: 'flex', gap: 12, flexWrap: 'wrap', alignItems: 'center' }}>
    <Button isDisabled>Désactivé</Button>
    <Button isLoading showTextWhileLoading>Envoi en cours</Button>
  </div>
);
