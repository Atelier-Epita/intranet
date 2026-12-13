import { StatCard } from '@atelier/web';
import { CurrencyEuro, File05, Users01, AlertTriangle } from '@untitledui/icons';

const grid = { display: 'grid', gridTemplateColumns: 'repeat(2, 260px)', gap: 16 } as const;

export const Tones = () => (
  <div style={grid}>
    <StatCard label="Chiffre d'affaires" value="124 560 €" detail="+8,2 % vs mois dernier" icon={CurrencyEuro} tone="brand" />
    <StatCard label="Factures payées" value="86" detail="Ce trimestre" icon={File05} tone="success" />
    <StatCard label="En attente" value="12" detail="À valider" icon={AlertTriangle} tone="warning" />
    <StatCard label="Impayés" value="3" detail="Retard de plus de 30 jours" icon={AlertTriangle} tone="error" />
  </div>
);

export const Minimal = () => (
  <div style={grid}>
    <StatCard label="Collaborateurs" value="248" />
    <StatCard label="Effectif actif" value="231" icon={Users01} detail="Au 1er décembre" />
  </div>
);
