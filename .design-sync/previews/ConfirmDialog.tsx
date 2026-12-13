import { ConfirmDialog } from '@atelier/web';

const noop = () => {};

export const Default = () => (
  <ConfirmDialog
    isOpen
    onCancel={noop}
    onConfirm={noop}
    title="Publier l'annonce ?"
    description="L'annonce sera visible par tous les membres de l'association."
    confirmLabel="Publier"
  />
);

export const Destructive = () => (
  <ConfirmDialog
    isOpen
    onCancel={noop}
    onConfirm={noop}
    destructive
    title="Supprimer le compte rendu ?"
    description="Cette action est irréversible."
    confirmLabel="Supprimer"
  />
);

export const TypeToConfirm = () => (
  <ConfirmDialog
    isOpen
    onCancel={noop}
    onConfirm={noop}
    destructive
    typeToConfirm="atelier-lyon"
    title="Supprimer la section ?"
    description="Tous les documents de la section seront définitivement perdus."
    confirmLabel="Supprimer la section"
    error="La suppression a échoué, réessayez."
  />
);
