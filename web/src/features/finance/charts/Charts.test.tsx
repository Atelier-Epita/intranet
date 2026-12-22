import { screen } from '@testing-library/react';
import { describe, expect, it } from 'vitest';
import { renderWithI18n as render } from '../../../test/render';
import { CashflowChart } from './CashflowChart';
import { NetChart } from './NetChart';
import { niceTicks } from './scale';

const points = [
  { month: '2026-09', in_cents: 100000, out_cents: 40000 },
  { month: '2026-10', in_cents: 0, out_cents: 25000 },
];

describe('chart helpers', () => {
  it('niceTicks covers the max with round steps', () => {
    const t = niceTicks(1234_00);
    expect(t[0]).toBe(0);
    expect(t[t.length - 1]).toBeGreaterThanOrEqual(1234_00);
    expect(niceTicks(0)).toEqual([0]);
  });
});

describe('charts', () => {
  it('CashflowChart exposes the data in a table', () => {
    render(<CashflowChart points={points} />);
    // Visible to everyone, not only to screen readers: the hover tooltip needs a mouse.
    expect(screen.getByText('Afficher les données').closest('details')).toContainElement(
      screen.getByRole('table', { hidden: true }),
    );
    expect(screen.getAllByRole('row', { hidden: true })).toHaveLength(3);
  });
  it('NetChart sums the months', () => {
    render(<NetChart points={points} />);
    expect(screen.getByText(/Solde net.*350/)).toBeInTheDocument();
  });
});
