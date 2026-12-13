import { Badge, Timeline } from '@atelier/web';

export const Default = () => (
  <div style={{ maxWidth: 420, paddingLeft: 12 }}>
    <Timeline
      label="Historique de la demande"
      entries={[
        { key: '1', at: '2026-12-10T09:15:00Z', date: '10 décembre 2026, 10 h 15', title: 'Demande validée', body: <Badge color="success" size="sm">Validé</Badge> },
        { key: '2', at: '2026-12-08T14:02:00Z', date: '8 décembre 2026, 15 h 02', title: 'Pièce justificative ajoutée', body: <span>Facture_imprimerie_novembre.pdf</span> },
        { key: '3', at: '2026-12-05T08:30:00Z', date: '5 décembre 2026, 9 h 30', title: 'Demande créée par Camille Dupont' },
      ]}
    />
  </div>
);

export const Single = () => (
  <div style={{ maxWidth: 420, paddingLeft: 12 }}>
    <Timeline entries={[{ key: '1', at: '2026-12-01T10:00:00Z', date: '1 décembre 2026', title: 'Adhésion enregistrée', body: 'Cotisation annuelle réglée par virement.' }]} />
  </div>
);
