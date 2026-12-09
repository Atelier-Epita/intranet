import { screen, waitFor, within } from '@testing-library/react';
import type { UserEvent } from '@testing-library/user-event';
import { expect, vi } from 'vitest';

/** React Aria hides the rest of the page until the popover is gone. */
export function popoverClosed() {
  return waitFor(() => expect(screen.queryByRole('listbox')).not.toBeInTheDocument(), {
    timeout: 5000,
  });
}

/** A combobox menu closes after a pick, or reopens on the picked option when focus returns. */
function picked(option: string | RegExp) {
  return waitFor(() => {
    const listbox = screen.queryByRole('listbox');
    if (listbox)
      expect(within(listbox).getByRole('option', { name: option })).toHaveAttribute(
        'aria-selected',
        'true',
      );
  });
}

/** Opens a React Aria select (SelectField) by its label and picks an option. */
export async function chooseOption(
  user: Pick<UserEvent, 'click'>,
  field: string | RegExp,
  option: string | RegExp,
  container: HTMLElement = document.body,
) {
  // React Aria names the trigger "<value> <label>".
  const name = typeof field === 'string' ? new RegExp(`${escapeRegExp(field)}$`) : field;
  await user.click(within(container).getByRole('button', { name }));
  await user.click(await screen.findByRole('option', { name: option }));
  await popoverClosed();
}

/** Types in an AsyncPicker (combobox) and picks the matching result once its search ran. */
export async function pickAsync(
  user: UserEvent,
  field: string | RegExp,
  text: string,
  option: string | RegExp,
  container: HTMLElement = document.body,
) {
  const before = vi.mocked(fetch).mock.calls.length;
  await user.type(within(container).getByRole('combobox', { name: field }), text);
  await waitFor(() => {
    const searched = vi
      .mocked(fetch)
      .mock.calls.slice(before)
      .some(([input]) => [...new URL(String(input)).searchParams.values()].includes(text));
    expect(searched).toBe(true);
  });
  await user.click(await screen.findByRole('option', { name: option }));
  await picked(option);
}

function escapeRegExp(text: string) {
  return text.replace(/[.*+?^${}()|[\]\\]/g, '\\$&');
}
