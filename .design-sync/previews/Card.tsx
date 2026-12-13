import { Button, Card } from '@atelier/web';

export const Default = () => (
  <div style={{ maxWidth: 420 }}>
    <Card
      title="Prochaines réunions"
      description="Les trois prochaines semaines"
      action={<Button color="link-color" size="sm">Voir tout</Button>}
      footer={<span style={{ fontSize: 13 }}>Mis à jour il y a 5 minutes</span>}
    >
      <p style={{ fontSize: 14, margin: 0 }}>
        Conseil d'administration le 18 décembre à 18 h, salle Atelier.
        Assemblée générale le 8 janvier à 19 h.
      </p>
    </Card>
  </div>
);

export const Minimal = () => (
  <div style={{ maxWidth: 420 }}>
    <Card aria-label="Note">
      <p style={{ fontSize: 14, margin: 0 }}>Une carte sans titre regroupe un contenu court.</p>
    </Card>
  </div>
);
