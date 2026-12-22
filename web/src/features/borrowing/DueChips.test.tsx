import { screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it, vi } from 'vitest';
import { renderWithI18n } from '../../test/render';
import { DueChips, dueChoices } from './DueChips';
import { defaultDue } from './queries';

describe('DueChips', () => {
  it('defaults to tomorrow at the same local time rather than a fixed week-long loan', () => {
    const now = new Date(2026, 9, 31, 23, 30);
    expect(defaultDue(now)).toBe('2026-11-01T23:30');
    expect(now.getDate()).toBe(31);
    expect(defaultDue(new Date(2026, 11, 31, 10, 15))).toBe('2027-01-01T10:15');
  });

  it('offers tonight only before closing time', () => {
    const morning = dueChoices(new Date(2026, 9, 6, 10, 0));
    expect(morning.map((c) => c.key)).toEqual(['tonight', 'tomorrow', 'days3', 'week']);
    expect(morning[0]?.value).toBe('2026-10-06T18:00');
    expect(morning[3]?.value).toBe('2026-10-13T18:00');
    expect(dueChoices(new Date(2026, 9, 6, 17, 30)).map((c) => c.key)).toEqual([
      'tomorrow',
      'days3',
      'week',
    ]);
  });

  it('sets the due date in one tap and marks the current choice', async () => {
    const onChange = vi.fn();
    const tomorrow = dueChoices().find((c) => c.key === 'tomorrow')?.value ?? '';
    renderWithI18n(<DueChips value={tomorrow} onChange={onChange} />);
    expect(screen.getByRole('button', { name: 'Demain' })).toHaveAttribute('aria-pressed', 'true');
    await userEvent.click(screen.getByRole('button', { name: 'Dans une semaine' }));
    expect(onChange).toHaveBeenCalledWith(dueChoices().find((c) => c.key === 'week')?.value);
  });
});
