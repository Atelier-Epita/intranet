import { screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it, vi } from 'vitest';
import { renderApp } from '../test/app';
import { FilterBar } from './FilterBar';

describe('FilterBar', () => {
  it('searches, counts the results and resets', async () => {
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
});
