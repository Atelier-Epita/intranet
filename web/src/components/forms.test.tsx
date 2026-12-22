import { fireEvent, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { useState } from 'react';
import { describe, expect, it, vi } from 'vitest';
import { renderWithI18n } from '../test/render';
import { CopyButton } from './CopyButton';
import { SecretReveal } from './SecretReveal';
import { Tabs, tabPanelProps } from './Tabs';

describe('CopyButton and SecretReveal', () => {
  it('copies and reports success or failure', async () => {
    const writeText = vi.fn().mockResolvedValueOnce(undefined).mockRejectedValueOnce(new Error());
    vi.stubGlobal('navigator', { ...navigator, clipboard: { writeText } });
    renderWithI18n(<CopyButton value="secret" />);
    fireEvent.click(screen.getByRole('button', { name: 'Copier' }));
    expect(await screen.findByText('Copié dans le presse-papiers.')).toBeInTheDocument();
    expect(writeText).toHaveBeenCalledWith('secret');
    fireEvent.click(screen.getByRole('button', { name: 'Copier' }));
    expect(await screen.findByText(/Copie impossible/)).toBeInTheDocument();
  });

  it('hides the secret behind a spoiler with a warning', async () => {
    renderWithI18n(<SecretReveal label="Clé" value="atl_123" />);
    expect(screen.getByRole('note')).toHaveTextContent('ne sera plus jamais affichée');
    expect(screen.queryByText('atl_123')).toBeNull();
    await userEvent.click(screen.getByRole('button', { name: /Afficher/ }));
    expect(screen.getByText('atl_123')).toBeInTheDocument();
  });
});

function TabsDemo() {
  const [value, setValue] = useState<'a' | 'b' | 'c'>('a');
  const tabs = [
    { key: 'a', label: 'A' },
    { key: 'b', label: 'B' },
    { key: 'c', label: 'C' },
  ] as const;
  return (
    <>
      <Tabs label="Sections" idPrefix="t" tabs={tabs} value={value} onChange={setValue} />
      <div {...tabPanelProps('t', value)}>Panel {value}</div>
    </>
  );
}

describe('Tabs', () => {
  it('switches with clicks and arrow keys', async () => {
    renderWithI18n(<TabsDemo />);
    const a = screen.getByRole('tab', { name: 'A' });
    expect(a).toHaveAttribute('aria-selected', 'true');
    expect(screen.getByRole('tabpanel')).toHaveAccessibleName('A');
    await userEvent.click(screen.getByRole('tab', { name: 'B' }));
    expect(screen.getByRole('tabpanel')).toHaveTextContent('Panel b');
    const list = screen.getByRole('tablist', { name: 'Sections' });
    fireEvent.keyDown(list, { key: 'ArrowRight' });
    expect(screen.getByRole('tab', { name: 'C' })).toHaveFocus();
    fireEvent.keyDown(list, { key: 'ArrowRight' });
    expect(a).toHaveAttribute('aria-selected', 'true');
    fireEvent.keyDown(list, { key: 'ArrowLeft' });
    expect(screen.getByRole('tab', { name: 'C' })).toHaveAttribute('aria-selected', 'true');
    fireEvent.keyDown(list, { key: 'Home' });
    expect(a).toHaveAttribute('aria-selected', 'true');
    fireEvent.keyDown(list, { key: 'ArrowLeft' });
    expect(screen.getByRole('tab', { name: 'C' })).toHaveAttribute('aria-selected', 'true');
    fireEvent.keyDown(list, { key: 'End' });
    fireEvent.keyDown(list, { key: 'x' });
    expect(screen.getByRole('tab', { name: 'C' })).toHaveAttribute('aria-selected', 'true');
  });
});
