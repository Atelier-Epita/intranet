import { AppModal, Button, DetailList } from '@atelier/web';

const noop = () => {};

export const Default = () => (
  <AppModal
    isOpen
    onOpenChange={noop}
    title="Détail de l'adhésion"
    description="Informations du membre et de sa cotisation"
    footer={
      <>
        <Button color="secondary" size="md">Fermer</Button>
        <Button color="primary" size="md">Modifier</Button>
      </>
    }
  >
    <DetailList
      items={[
        { label: 'Nom', value: 'Camille Dupont' },
        { label: 'Rôle', value: 'Trésorière' },
        { label: 'Cotisation', value: '45,00 € (payée le 12 septembre 2026)' },
        { label: 'Courriel', value: 'camille.dupont@atelier.fr' },
        { label: 'Note', value: 'Responsable de la saisie des factures fournisseurs.', wide: true },
      ]}
    />
  </AppModal>
);
