import { act, fireEvent, screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { useState } from 'react';
import { describe, expect, it, vi } from 'vitest';
import { ApiError } from '../../api/client';
import { renderApp } from '../../test/app';
import { AsyncPicker } from './AsyncPicker';
import { DateField, type DateRange, DateRangeField, toCalendarDate } from './DateField';
import { mergeFieldErrors } from './errors';
import { FileUpload } from './FileUpload';
import { FormModal } from './FormModal';
import { CheckboxField, SelectField, TextAreaField, TextInput, ToggleField } from './fields';

const fieldsProblem = new ApiError({
  type: 'about:blank',
  title: 'Invalid',
  status: 422,
  code: 'validation_failed',
  fields: { email: 'email' },
});

describe('form fields', () => {
  it('wire labels, hints and translated errors', async () => {
    const user = userEvent.setup();
    const onName = vi.fn();
    const onNote = vi.fn();
    renderApp(
      <>
        <TextInput label="Nom" value="" onChange={onName} hint="Nom complet" isRequired />
        <TextInput label="E-mail" value="x" onChange={vi.fn()} error="email" />
        <TextAreaField label="Note" value="" onChange={onNote} error="unknown_code" />
      </>,
    );
    const name = screen.getByRole('textbox', { name: 'Nom' });
    expect(name).toHaveAccessibleDescription('Nom complet');
    await user.type(name, 'A');
    expect(onName).toHaveBeenCalledWith('A');
    const email = screen.getByRole('textbox', { name: 'E-mail' });
    expect(email).toHaveAttribute('aria-invalid', 'true');
    expect(email).toHaveAccessibleDescription('Adresse e-mail invalide.');
    expect(screen.getByRole('textbox', { name: 'Note' })).toHaveAccessibleDescription(
      'Valeur invalide.',
    );
  });

  it('selects an option, toggles checkboxes and switches', async () => {
    const user = userEvent.setup();
    const onSite = vi.fn();
    const onCheck = vi.fn();
    const onToggle = vi.fn();
    renderApp(
      <>
        <SelectField
          label="Site"
          value=""
          onChange={onSite}
          options={[
            { id: 'paris', label: 'Paris' },
            { id: 'lyon', label: 'Lyon', supportingText: 'Campus' },
          ]}
        />
        <CheckboxField label="Externe" checked={false} onChange={onCheck} error="required" />
        <ToggleField label="Actif" checked onChange={onToggle} />
      </>,
    );
    await user.click(screen.getByRole('button', { name: /Site/ }));
    await user.click(await screen.findByRole('option', { name: /Lyon/ }));
    expect(onSite).toHaveBeenCalledWith('lyon');
    await user.click(screen.getByRole('checkbox', { name: /Externe/ }));
    expect(onCheck).toHaveBeenCalledWith(true);
    expect(screen.getByText('Ce champ est obligatoire.')).toBeInTheDocument();
    await user.click(screen.getByRole('switch', { name: 'Actif' }));
    expect(onToggle).toHaveBeenCalledWith(false);
  });

  it('merges client and server field errors', () => {
    expect(mergeFieldErrors({ name: 'required', email: 'max' }, fieldsProblem)).toEqual({
      name: 'required',
      email: 'email',
    });
    expect(mergeFieldErrors({ name: 'required' }, new Error('x'))).toEqual({ name: 'required' });
  });
});

describe('DateField', () => {
  it('parses ISO days and edits the date', async () => {
    expect(toCalendarDate('2026-10-08T10:00:00Z')?.toString()).toBe('2026-10-08');
    expect(toCalendarDate('nope')).toBeNull();
    expect(toCalendarDate('')).toBeNull();
    const user = userEvent.setup();
    const onChange = vi.fn();
    renderApp(<DateField label="Début" value="2026-10-08" onChange={onChange} error="date" />);
    expect(screen.getByText('Date invalide (elle doit être passée).')).toBeInTheDocument();
    const day = screen.getAllByRole('spinbutton', { name: /jour/i })[0] as HTMLElement;
    await user.click(day);
    await user.keyboard('{ArrowUp}');
    expect(onChange).toHaveBeenCalledWith('2026-10-09');
    await user.click(screen.getByRole('button', { name: /calendrier/i }));
    expect(await screen.findByRole('dialog')).toBeInTheDocument();
  });

  it('edits a date range', async () => {
    const user = userEvent.setup();
    function Range() {
      const [value, setValue] = useState<DateRange | null>({
        start: '2026-10-01',
        end: '2026-10-05',
      });
      return (
        <>
          <DateRangeField
            label="Période"
            value={value}
            onChange={setValue}
            hint="Bornes incluses"
          />
          <output>{value ? `${value.start}/${value.end}` : 'none'}</output>
        </>
      );
    }
    renderApp(<Range />);
    expect(screen.getByText('Bornes incluses')).toBeInTheDocument();
    const days = screen.getAllByRole('spinbutton', { name: /jour/i });
    await user.click(days[1] as HTMLElement);
    await user.keyboard('{ArrowUp}');
    expect(screen.getByRole('status')).toHaveTextContent('2026-10-01/2026-10-06');
  });
});

describe('FileUpload', () => {
  it('selects, shows and removes a file', async () => {
    const user = userEvent.setup();
    function Upload() {
      const [file, setFile] = useState<File | null>(null);
      return (
        <FileUpload
          label="Photo"
          value={file}
          onChange={setFile}
          accept={['image/*']}
          hint="WebP"
        />
      );
    }
    const { container } = renderApp(<Upload />);
    const input = container.querySelector('input[type="file"]') as HTMLInputElement;
    await user.upload(input, new File(['x'], 'photo.png', { type: 'image/png' }));
    expect(screen.getByText('Fichier sélectionné : photo.png')).toBeInTheDocument();
    await user.click(screen.getByRole('button', { name: 'Retirer le fichier' }));
    expect(screen.queryByText(/photo.png/)).not.toBeInTheDocument();
    expect(screen.getByText('WebP')).toBeInTheDocument();
  });
});

describe('AsyncPicker', () => {
  it('offers a first page on focus before anything is typed', async () => {
    const user = userEvent.setup();
    const search = vi.fn(async () => [{ id: 'p1', name: 'Projet récent' }]);
    const onChange = vi.fn();
    renderApp(
      <AsyncPicker
        label="Projet"
        value=""
        onChange={onChange}
        search={search}
        queryKey={['default-picker']}
        getId={(p) => p.id}
        getLabel={(p) => p.name}
      />,
    );
    await user.click(screen.getByRole('combobox', { name: 'Projet' }));
    await user.click(await screen.findByRole('option', { name: 'Projet récent' }));
    expect(search).toHaveBeenCalledWith('', expect.any(AbortSignal));
    expect(onChange).toHaveBeenCalledWith('p1', { id: 'p1', name: 'Projet récent' });
  });

  it('searches after the minimum length and picks a result', async () => {
    const user = userEvent.setup();
    const search = vi.fn(async (q: string) => [{ id: 'p1', name: `Robot ${q}`, site: 'Paris' }]);
    const onChange = vi.fn();
    renderApp(
      <AsyncPicker
        label="Projet"
        value=""
        onChange={onChange}
        search={search}
        queryKey={['test-picker']}
        getId={(p) => p.id}
        getLabel={(p) => p.name}
        getDescription={(p) => p.site}
      />,
    );
    const input = screen.getByRole('combobox', { name: 'Projet' });
    await user.type(input, 'r');
    expect(screen.getByText('Saisissez au moins 2 caractères')).toBeInTheDocument();
    await user.type(input, 'o');
    await user.click(await screen.findByRole('option', { name: /Robot ro/ }));
    expect(search).toHaveBeenCalledWith('ro', expect.any(AbortSignal));
    expect(onChange).toHaveBeenCalledWith('p1', { id: 'p1', name: 'Robot ro', site: 'Paris' });
  });

  it('shows the resolved label of the current value and the empty state', async () => {
    const user = userEvent.setup();
    renderApp(
      <AsyncPicker
        label="Projet"
        value="p9"
        selectedLabel="Drone"
        onChange={vi.fn()}
        search={async () => []}
        queryKey={['test-picker-empty']}
        getId={(p: { id: string }) => p.id}
        getLabel={(p: { id: string }) => p.id}
      />,
    );
    const input = screen.getByRole('combobox', { name: 'Projet' });
    expect(input).toHaveValue('Drone');
    await user.clear(input);
    await user.type(input, 'zz');
    expect(await screen.findByText('Aucun résultat')).toBeInTheDocument();
  });
});

describe('FormModal', () => {
  function Form({ error, onSubmit }: { error?: unknown; onSubmit: () => void }) {
    const [open, setOpen] = useState(true);
    return (
      <FormModal
        isOpen={open}
        onOpenChange={setOpen}
        title="Nouveau membre"
        onSubmit={onSubmit}
        error={error}
        submitLabel="Créer"
      >
        <TextInput label="Nom" value="" onChange={vi.fn()} />
      </FormModal>
    );
  }

  it('submits with the button and Enter, and cancels', async () => {
    const user = userEvent.setup();
    const onSubmit = vi.fn();
    renderApp(<Form onSubmit={onSubmit} />);
    expect(screen.getByRole('dialog', { name: 'Nouveau membre' })).toBeInTheDocument();
    await user.click(screen.getByRole('button', { name: 'Créer' }));
    expect(onSubmit).toHaveBeenCalledTimes(1);
    fireEvent.submit(
      screen.getByRole('textbox', { name: 'Nom' }).closest('form') as HTMLFormElement,
    );
    expect(onSubmit).toHaveBeenCalledTimes(2);
    await user.click(screen.getByRole('button', { name: 'Annuler' }));
    await waitFor(() => expect(screen.queryByRole('dialog')).not.toBeInTheDocument());
  });

  it('shows field and non-field problems', () => {
    const { unmount } = renderApp(<Form onSubmit={vi.fn()} error={fieldsProblem} />);
    expect(screen.getByRole('alert')).toHaveTextContent('Corrigez les champs signalés');
    unmount();
    renderApp(
      <Form
        onSubmit={vi.fn()}
        error={new ApiError({ type: 'about:blank', title: 'x', status: 409, code: 'conflict' })}
      />,
    );
    expect(screen.getByRole('alert')).not.toHaveTextContent('Corrigez');
  });

  it('renders as a slide-out with a pending submit', () => {
    renderApp(
      <FormModal
        isOpen
        onOpenChange={vi.fn()}
        title="Modifier"
        onSubmit={vi.fn()}
        isSubmitting
        variant="slideout"
        size="xl"
      >
        <p>Champs</p>
      </FormModal>,
    );
    act(() => undefined);
    expect(screen.getByRole('dialog', { name: 'Modifier' })).toHaveTextContent('Champs');
    expect(screen.getByRole('button', { name: /Enregistrement/ })).toBeInTheDocument();
  });
});
