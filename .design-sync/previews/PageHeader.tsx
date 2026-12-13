import { Button, PageHeader } from '@atelier/web';

export const Default = () => (
  <div style={{ width: 720 }}>
    <PageHeader
      title="Factures"
      description="Suivez l'émission et le paiement de vos factures clients."
      actions={<><Button color="secondary">Exporter</Button><Button color="primary">Nouvelle facture</Button></>}
    />
  </div>
);

export const WithEyebrow = () => (
  <div style={{ width: 720 }}>
    <PageHeader eyebrow="Finance / Factures" title="Facture FA-2026-0042" description="Émise le 3 décembre 2026" />
  </div>
);

export const Decorated = () => (
  <div style={{ width: 720 }}>
    <PageHeader decorated title="Tableau de bord" description="Vue d'ensemble de l'activité." />
  </div>
);
