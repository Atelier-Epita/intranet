import { screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { Package } from '@untitledui/icons';
import { describe, expect, it, vi } from 'vitest';
import { renderApp } from '../test/app';
import { Card } from './Card';
import { ComingSoon } from './ComingSoon';
import { EmptyState } from './EmptyState';
import { FilterBar } from './FilterBar';
import { PageHeader } from './PageHeader';
import { StatCard } from './StatCard';
import { StatusBadge } from './StatusBadge';

describe('layout blocks', () => {
  it('renders a page header with actions and an empty state', () => {
    renderApp(
      <>
        <PageHeader
          title="Inventaire"
          titleId="t"
          description="Tous les objets"
          eyebrow="Modules"
          actions={<button type="button">Ajouter</button>}
        />
        <EmptyState
          title="Aucun objet"
          description="Commencez par en ajouter un."
          icon={Package}
          action={<button type="button">Créer</button>}
        />
      </>,
    );
    expect(screen.getByRole('heading', { level: 1, name: 'Inventaire' })).toHaveAttribute(
      'id',
      't',
    );
    expect(screen.getByText('Tous les objets')).toBeInTheDocument();
    expect(screen.getByText('Aucun objet')).toBeInTheDocument();
    expect(screen.getByRole('button', { name: 'Créer' })).toBeInTheDocument();
  });

  it('renders cards, stats and badges', () => {
    renderApp(
      <>
        <Card
          title="Mes projets"
          description="3 actifs"
          action={<a href="/x">Voir tout</a>}
          footer="Pied"
        >
          <p>Contenu</p>
        </Card>
        <Card aria-label="Sans titre">
          <p>Seul</p>
        </Card>
        <StatCard label="Solde" value="1 200 €" detail="Ce mois" icon={Package} tone="success" />
        <StatusBadge tone="error">En retard</StatusBadge>
        <StatusBadge dot={false}>Tag</StatusBadge>
      </>,
    );
    expect(screen.getByRole('region', { name: 'Sans titre' })).toHaveTextContent('Seul');
    expect(screen.getByRole('heading', { level: 2, name: 'Mes projets' })).toBeInTheDocument();
    expect(screen.getByText('Solde').closest('dl')).toHaveTextContent('1 200 €');
    expect(screen.getByText('En retard')).toBeInTheDocument();
    expect(screen.getByText('Tag')).toBeInTheDocument();
  });

  it('filters with the filter bar and resets', async () => {
    const user = userEvent.setup();
    const onSearch = vi.fn();
    const onReset = vi.fn();
    renderApp(
      <FilterBar
        search={{ value: '', onChange: onSearch, count: 2 }}
        onReset={onReset}
        end={<button type="button">Exporter</button>}
      >
        <select aria-label="Site" />
      </FilterBar>,
    );
    expect(screen.getByRole('region', { name: 'Filtres' })).toBeInTheDocument();
    await user.type(screen.getByRole('searchbox', { name: 'Filtrer la liste' }), 'a');
    expect(onSearch).toHaveBeenCalledWith('a');
    expect(screen.getByText('2 résultats')).toBeInTheDocument();
    await user.click(screen.getByRole('button', { name: 'Réinitialiser les filtres' }));
    expect(onReset).toHaveBeenCalled();
  });

  it('shows the coming soon placeholder', () => {
    renderApp(<ComingSoon title="Machines" />);
    expect(screen.getByRole('heading', { name: 'Machines' })).toBeInTheDocument();
    expect(screen.getByText('Bientôt disponible')).toBeInTheDocument();
  });
});
