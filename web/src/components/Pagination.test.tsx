import { screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it, vi } from 'vitest';
import { renderWithI18n } from '../test/render';
import { Pagination } from './Pagination';

describe('Pagination', () => {
  it('renders nothing for a single page', () => {
    const { container } = renderWithI18n(
      <Pagination hasPrevious={false} hasNext={false} onPrevious={vi.fn()} onNext={vi.fn()} />,
    );
    expect(container).toBeEmptyDOMElement();
  });

  it('disables unavailable directions and calls handlers', async () => {
    const onNext = vi.fn();
    const onPrevious = vi.fn();
    renderWithI18n(
      <Pagination hasPrevious={false} hasNext onPrevious={onPrevious} onNext={onNext} page={1} />,
    );
    expect(screen.getByRole('navigation', { name: 'Pagination' })).toBeInTheDocument();
    const prev = screen.getByRole('button', { name: /Page précédente/ });
    const next = screen.getByRole('button', { name: /Page suivante/ });
    expect(prev).toBeDisabled();
    await userEvent.click(next);
    await userEvent.click(prev);
    expect(onNext).toHaveBeenCalledTimes(1);
    expect(onPrevious).not.toHaveBeenCalled();
    expect(screen.getByText('1')).toHaveAttribute('aria-current', 'page');
  });

  it('is translated', () => {
    renderWithI18n(<Pagination hasPrevious hasNext onPrevious={vi.fn()} onNext={vi.fn()} />, 'en');
    expect(screen.getByRole('button', { name: /Previous page/ })).toBeEnabled();
  });
});
