import { Badge, DetailList } from '@atelier/web';

export const Items = () => (
  <div style={{ maxWidth: 560 }}>
    <DetailList
      items={[
        { label: 'Nom', value: 'Camille Dupont' },
        { label: 'Statut', value: <Badge color="success" size="sm">Actif</Badge> },
        { label: 'Courriel', value: 'camille.dupont@atelier.fr' },
        { label: 'Téléphone', value: '' },
        { label: 'Adresse', value: '12 rue des Tisserands, 69001 Lyon', wide: true },
      ]}
    />
  </div>
);

export const Rows = () => (
  <div style={{ maxWidth: 560 }}>
    <DetailList
      rows={[
        ['Réunion', 'Conseil d\'administration'],
        ['Date', '18 décembre 2026, 18 h'],
        ['Lieu', 'Salle Atelier'],
        ['Notes', ''],
        ['Participants', '12 membres'],
      ]}
    />
  </div>
);
