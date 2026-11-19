import { fireEvent, screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { useState } from 'react';
import { afterEach, expect, it, vi } from 'vitest';
import { completeAddress } from '../../api/addressCompletion';
import { renderApp } from '../../test/app';
import { AddressField } from './AddressField';

vi.mock('../../api/addressCompletion', async (importOriginal) => ({
  ...(await importOriginal<typeof import('../../api/addressCompletion')>()),
  completeAddress: vi.fn(),
}));
const suggestion = {
  label: '14 bis Rue Voltaire, 75011 Paris',
  line1: '14 bis Rue Voltaire',
  postalCode: '75011',
  city: 'Paris',
};
afterEach(() => {
  vi.resetAllMocks();
});

function Field({ multiline = false, enabled = true, initial = '' }) {
  const [value, setValue] = useState(initial);
  return (
    <>
      <AddressField
        label="Adresse"
        value={value}
        onChange={setValue}
        multiline={multiline}
        suggestionsEnabled={enabled}
      />
      <button type="button">Suite</button>
    </>
  );
}

it('debounces edits, accepts a keyboard suggestion and keeps free text on blur', async () => {
  vi.mocked(completeAddress).mockResolvedValue([suggestion]);
  const user = userEvent.setup();
  renderApp(<Field />);
  const input = screen.getByRole('combobox', { name: 'Adresse' });
  await user.click(input);
  expect(completeAddress).not.toHaveBeenCalled();
  await user.type(input, '14 bis rue');
  expect(completeAddress).not.toHaveBeenCalled();
  expect(await screen.findByRole('option', { name: suggestion.label })).toBeVisible();
  expect(completeAddress).toHaveBeenCalledTimes(1);
  await user.keyboard('{ArrowDown}{Enter}');
  expect(input).toHaveValue(suggestion.label);
  await user.clear(input);
  await user.type(input, 'Lieu-dit libre');
  await user.click(screen.getByRole('button', { name: 'Suite' }));
  expect(input).toHaveValue('Lieu-dit libre');
});

it('discards outdated results and aborts on blur', async () => {
  let resolve: (items: (typeof suggestion)[]) => void = () => {};
  vi.mocked(completeAddress)
    .mockImplementationOnce(
      () =>
        new Promise((done) => {
          resolve = done;
        }),
    )
    .mockResolvedValue([]);
  renderApp(<Field />);
  const input = screen.getByRole('combobox', { name: 'Adresse' });
  await userEvent.setup().click(input);
  fireEvent.change(input, { target: { value: 'ancienne rue' } });
  await waitFor(() => expect(completeAddress).toHaveBeenCalledTimes(1));
  const signal = vi.mocked(completeAddress).mock.calls[0]?.[1];
  fireEvent.change(input, { target: { value: 'nouvelle rue' } });
  expect(signal?.aborted).toBe(true);
  resolve([suggestion]);
  fireEvent.blur(input);
  expect(screen.queryByRole('option')).not.toBeInTheDocument();
  expect(screen.queryByRole('alert')).not.toBeInTheDocument();
});

it('keeps multiline entry and offers keyboard-accessible completions', async () => {
  vi.mocked(completeAddress).mockResolvedValue([suggestion]);
  const user = userEvent.setup();
  renderApp(<Field multiline initial={'Bâtiment A\nAncienne adresse'} />);
  const input = screen.getByRole('textbox', { name: 'Adresse' });
  expect(input).toHaveValue('Bâtiment A\nAncienne adresse');
  await user.clear(input);
  await user.type(input, '14 bis rue');
  await screen.findByRole('button', { name: suggestion.label });
  await user.tab();
  await user.keyboard('{Enter}');
  expect(input).toHaveValue(suggestion.label);
});

it('does not look up prefilled values or foreign addresses', async () => {
  const user = userEvent.setup();
  renderApp(<Field enabled={false} initial="London" />);
  const input = screen.getByRole('combobox', { name: 'Adresse' });
  await user.type(input, ' road');
  await new Promise((resolve) => setTimeout(resolve, 450));
  expect(completeAddress).not.toHaveBeenCalled();
});
