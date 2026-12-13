import { Button, FilterBar } from '@atelier/web';
import { useState } from 'react';

const noop = () => {};
const sel = { height: 40, padding: '0 12px', border: '1px solid var(--color-border-primary, #d5d7da)', borderRadius: 8, background: '#fff', fontSize: 14 } as const;

export const WithSearch = () => {
  const [q, setQ] = useState('');
  return (
    <FilterBar search={{ value: q, onChange: setQ, count: 24, label: 'Rechercher un membre', placeholder: 'Rechercher un membre' }} />
  );
};

export const WithFilters = () => {
  const [q, setQ] = useState('dupont');
  return (
    <FilterBar
      search={{ value: q, onChange: setQ, count: 3, label: 'Rechercher un membre', placeholder: 'Rechercher un membre' }}
      onReset={noop}
      end={<Button color="secondary" size="md">Exporter</Button>}
    >
      <select style={sel} aria-label="Rôle"><option>Tous les rôles</option></select>
      <select style={sel} aria-label="Statut"><option>Actifs</option></select>
    </FilterBar>
  );
};
