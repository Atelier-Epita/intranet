import { screen, within } from '@testing-library/react';
import type { UserEvent } from '@testing-library/user-event';
import { popoverClosed } from './ui';

/** Picks `option` in the Untitled select (React Aria) named `label`. */
export async function chooseOption(
  user: UserEvent,
  label: string | RegExp,
  option: string | RegExp,
) {
  const name = typeof label === 'string' ? new RegExp(escapeRegExp(label)) : label;
  await user.click(await screen.findByRole('button', { name }));
  await user.click(await screen.findByRole('option', { name: option }));
  await popoverClosed();
}

/**
 * Types `day` (`YYYY-MM-DD`) into the segments of the date field named `label` (React Aria
 * date picker), whatever the locale order of the segments.
 */
export async function typeDate(user: UserEvent, label: string | RegExp, day: string) {
  const [year, month, date] = day.split('-');
  const parts: Record<string, string | undefined> = { year, month, day: date };
  const group = screen.getAllByRole('group', { name: label })[0] as HTMLElement;
  for (const segment of within(group).getAllByRole('spinbutton')) {
    const value = parts[segment.getAttribute('data-type') ?? ''];
    if (value === undefined) continue;
    await user.click(segment);
    await user.keyboard(value);
  }
}

function escapeRegExp(text: string): string {
  return text.replace(/[.*+?^${}()|[\]\\]/g, '\\$&');
}
