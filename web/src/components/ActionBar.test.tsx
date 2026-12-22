import { screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { Button } from '@ui/base/buttons/button';
import { describe, expect, it, vi } from 'vitest';
import { renderApp } from '../test/app';
import { ActionBar, KeepOpen } from './ActionBar';
import { AppModal } from './overlay/AppModal';

function phone(matches: boolean) {
  vi.stubGlobal('matchMedia', (media: string) => ({
    media,
    matches: matches && media.includes('max-width: 639.98px'),
    addEventListener: () => {},
    removeEventListener: () => {},
  }));
}

function show(onEdit = vi.fn(), onPdf = vi.fn()) {
  renderApp(
    <AppModal title="Item" onClose={() => {}}>
      <ActionBar more={<Button color="secondary-destructive">Remove</Button>}>
        <Button color="secondary" onPress={onEdit}>
          Rename
        </Button>
        <Button>Borrow</Button>
        <KeepOpen>
          <Button color="secondary" onPress={onPdf}>
            PDF
          </Button>
        </KeepOpen>
        {false}
      </ActionBar>
    </AppModal>,
  );
}

const names = (root: HTMLElement) =>
  within(root)
    .getAllByRole('button')
    .map((b) => b.textContent);

describe('ActionBar', () => {
  it('shows every action in place on larger screens', () => {
    phone(false);
    show();
    expect(names(screen.getByRole('dialog'))).toEqual(['', 'Rename', 'Borrow', 'PDF']);
  });

  it('keeps the primary action and lists the others on phones', async () => {
    phone(true);
    const onEdit = vi.fn();
    show(onEdit);
    const user = userEvent.setup();
    expect(names(screen.getByRole('dialog', { name: 'Item' }))).toEqual(['', 'Borrow', 'Plus']);
    await user.click(screen.getByRole('button', { name: 'Plus' }));
    const list = await screen.findByRole('dialog', { name: 'Actions' });
    expect(names(list).filter((n) => n !== 'Fermer')).toEqual(['Rename', 'PDF', 'Remove']);
    await user.click(within(list).getByRole('button', { name: 'Rename' }));
    expect(onEdit).toHaveBeenCalledOnce();
    await waitFor(() => expect(screen.queryByRole('dialog', { name: 'Actions' })).toBeNull());
  });

  it('leaves the list open for an action showing its own progress', async () => {
    phone(true);
    const onPdf = vi.fn();
    show(undefined, onPdf);
    const user = userEvent.setup();
    await user.click(screen.getByRole('button', { name: 'Plus' }));
    await user.click(await screen.findByRole('button', { name: 'PDF' }));
    expect(onPdf).toHaveBeenCalledOnce();
    await new Promise((done) => setTimeout(done, 50));
    expect(screen.getByRole('dialog', { name: 'Actions' })).toBeInTheDocument();
  });
});
