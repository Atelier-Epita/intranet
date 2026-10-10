import { screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { useState } from 'react';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { mockApi, page, problem, renderApp } from '../../test/app';
import { project } from '../../test/projectFixtures';
import { ProjectPicker } from './ProjectPicker';

afterEach(() => {
  vi.unstubAllGlobals();
});

function Harness({ initial = '', onPick }: { initial?: string; onPick: (id: string) => void }) {
  const [value, setValue] = useState(initial);
  return (
    <>
      <label htmlFor="pp">Projet</label>
      <ProjectPicker
        id="pp"
        value={value}
        site="paris"
        onChange={(id) => {
          setValue(id);
          onPick(id);
        }}
      />
    </>
  );
}

describe('ProjectPicker', () => {
  it('renders a visible label, a hint and an error', () => {
    mockApi({});
    renderApp(
      <ProjectPicker
        label="Projet lié"
        hint="Facultatif"
        error="invalid"
        value=""
        onChange={vi.fn()}
      />,
    );
    expect(screen.getByRole('combobox', { name: 'Projet lié' })).toBeInTheDocument();
    expect(screen.getByText('Valeur invalide.')).toBeInTheDocument();
  });

  it('searches, navigates with the keyboard, picks and clears', async () => {
    const api = mockApi({
      'GET /v1/projects': page([
        project({ id: 'A', name: 'Robot' }),
        project({ id: 'B', name: 'Robe' }),
      ]),
    });
    const onPick = vi.fn();
    renderApp(<Harness onPick={onPick} />);
    const input = screen.getByRole('combobox', { name: 'Projet' });
    await userEvent.type(input, 'rob');
    expect(await screen.findByRole('option', { name: /Robe/ })).toBeInTheDocument();
    expect(api.find('GET /v1/projects')[0]?.query.get('site')).toBe('paris');
    await waitFor(() =>
      expect(api.find('GET /v1/projects').some((call) => call.query.get('q') === 'rob')).toBe(true),
    );
    expect(input).toHaveAttribute('aria-expanded', 'true');
    await userEvent.keyboard('{ArrowDown}{ArrowDown}{Enter}');
    expect(onPick).toHaveBeenLastCalledWith('B');
    await waitFor(() => expect(input).toHaveValue('Robe'));

    await userEvent.click(screen.getByRole('button', { name: 'Retirer le projet' }));
    expect(onPick).toHaveBeenLastCalledWith('');
    expect(input).toHaveValue('');

    await userEvent.type(input, 'ro');
    await userEvent.click(await screen.findByRole('option', { name: /Robot/ }));
    expect(onPick).toHaveBeenLastCalledWith('A');
    await waitFor(() => expect(input).toHaveValue('Robot'));
  });

  it('resolves an initial project, falls back to its ID and reports no result', async () => {
    mockApi({
      'GET /v1/projects/P9': project({ id: 'P9', name: 'Fresque' }),
      'GET /v1/projects/P8': problem(404, 'project_not_found'),
      'GET /v1/projects': page([]),
    });
    const { unmount } = renderApp(<Harness initial="P9" onPick={vi.fn()} />);
    await waitFor(() => expect(screen.getByRole('combobox')).toHaveValue('Fresque'));
    unmount();
    renderApp(<Harness initial="P8" onPick={vi.fn()} />);
    expect(screen.getByRole('combobox')).toHaveValue('P8');
    await userEvent.clear(screen.getByRole('combobox'));
    await userEvent.type(screen.getByRole('combobox'), 'zz');
    expect(await screen.findByText('Aucun résultat')).toBeInTheDocument();
  });
});
