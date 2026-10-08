import { screen, within } from '@testing-library/react';
import type { UserEvent } from '@testing-library/user-event';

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
}

/** Types in an AsyncPicker (combobox) and picks the matching result. */
export async function pickAsync(
  user: UserEvent,
  field: string,
  text: string,
  option: string | RegExp,
) {
  const input = screen.getByRole('combobox', { name: field });
  await user.type(input, text);
  await user.click(await screen.findByRole('option', { name: option }));
}

function escapeRegExp(text: string) {
  return text.replace(/[.*+?^${}()|[\]\\]/g, '\\$&');
}
