import { fireEvent, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { useState } from 'react';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { renderWithI18n } from '../test/render';
import { ConfirmAction } from './ConfirmAction';
import { CopyButton } from './CopyButton';
import { Field } from './Field';
import { InfoBubble } from './InfoBubble';
import { SecretReveal } from './SecretReveal';
import { Skeleton } from './Skeleton';
import { Tabs, tabPanelProps } from './Tabs';

afterEach(() => {
  vi.unstubAllGlobals();
});

describe('ConfirmAction', () => {
  it('asks before running and can be cancelled', async () => {
    const onConfirm = vi.fn();
    renderWithI18n(<ConfirmAction label="Supprimer" message="Sûr ?" onConfirm={onConfirm} />);
    await userEvent.click(screen.getByRole('button', { name: 'Supprimer' }));
    expect(screen.getByText('Sûr ?')).toBeInTheDocument();
    await userEvent.click(screen.getByRole('button', { name: 'Annuler' }));
    expect(screen.queryByText('Sûr ?')).toBeNull();
    await userEvent.click(screen.getByRole('button', { name: 'Supprimer' }));
    await userEvent.click(screen.getByRole('button', { name: 'Confirmer : Supprimer' }));
    expect(onConfirm).toHaveBeenCalledOnce();
    expect(screen.getByRole('button', { name: 'Supprimer' })).toBeInTheDocument();
  });

  it('stays open when the action fails', async () => {
    const onConfirm = vi.fn().mockRejectedValue(new Error('boom'));
    renderWithI18n(<ConfirmAction label="Supprimer" message="Sûr ?" onConfirm={onConfirm} />);
    await userEvent.click(screen.getByRole('button', { name: 'Supprimer' }));
    await userEvent.click(screen.getByRole('button', { name: 'Confirmer : Supprimer' }));
    expect(onConfirm).toHaveBeenCalledOnce();
    expect(screen.getByText('Sûr ?')).toBeInTheDocument();
    expect(screen.getByRole('button', { name: 'Confirmer : Supprimer' })).toBeEnabled();
  });

  it('requires the exact text for strong confirmations', async () => {
    const onConfirm = vi.fn(async () => {});
    renderWithI18n(
      <ConfirmAction
        danger
        label="Effacer"
        message="Définitif"
        confirmText="Grace"
        onConfirm={onConfirm}
      />,
    );
    await userEvent.click(screen.getByRole('button', { name: 'Effacer' }));
    const confirm = screen.getByRole('button', { name: 'Confirmer : Effacer' });
    expect(confirm).toBeDisabled();
    await userEvent.type(screen.getByLabelText('Pour confirmer, saisissez « Grace »'), 'Grace');
    expect(confirm).toBeEnabled();
    await userEvent.click(confirm);
    expect(onConfirm).toHaveBeenCalledOnce();
  });
});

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

describe('Field', () => {
  it('links hint and translated error to the input', () => {
    renderWithI18n(
      <Field name="email" label="E-mail" hint="Indice" error="email" required>
        {(a11y) => <input {...a11y} />}
      </Field>,
    );
    const input = screen.getByLabelText(/E-mail/);
    expect(input).toHaveAttribute('aria-invalid', 'true');
    expect(input).toHaveAccessibleDescription('Indice Adresse e-mail invalide.');
  });

  it('falls back to a generic error and omits descriptions when valid', () => {
    const { rerender } = renderWithI18n(
      <Field name="x" label="X" error="weird_code">
        {(a11y) => <input {...a11y} />}
      </Field>,
    );
    expect(screen.getByText('Valeur invalide.')).toBeInTheDocument();
    rerender(
      <Field name="x" label="X">
        {(a11y) => <input {...a11y} />}
      </Field>,
    );
    expect(screen.getByLabelText('X')).not.toHaveAttribute('aria-describedby');
  });
});

describe('InfoBubble and Skeleton', () => {
  it('renders a disclosure', () => {
    renderWithI18n(<InfoBubble label="Format">Colonnes</InfoBubble>);
    expect(screen.getByText('Format').closest('details')).toBeInTheDocument();
    expect(screen.getByText('Colonnes')).toBeInTheDocument();
  });

  it('announces loading', () => {
    renderWithI18n(<Skeleton lines={2} />);
    expect(screen.getByRole('status')).toHaveTextContent('Chargement…');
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
