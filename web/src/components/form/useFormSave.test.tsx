import { useQuery, useQueryClient } from '@tanstack/react-query';
import { screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { useState } from 'react';
import { expect, it, vi } from 'vitest';
import { http } from '../../api/client';
import { mockApi, problem, renderApp } from '../../test/app';
import { FormModal } from './FormModal';
import { TextInput } from './fields';
import { useFormSave } from './useFormSave';

function NameForm({ onSaved }: { onSaved: (saved: { id: string }) => void }) {
  const [name, setName] = useState('');
  const { errors, modal } = useFormSave({
    validate: () => ({ input: { name }, errors: { name: name ? undefined : 'required' } }),
    save: (input) => http.post<{ id: string }>('/v1/things', input),
    onSaved,
  });
  return (
    <FormModal {...modal} title="Objet" onClose={() => {}}>
      <TextInput label="Nom" value={name} onChange={setName} error={errors.name} />
    </FormModal>
  );
}

it('sends nothing while invalid, shows the server codes, then reports the result', async () => {
  const user = userEvent.setup();
  const onSaved = vi.fn();
  const answers = [problem(422, 'validation_failed', { fields: { name: 'max' } }), { id: 't1' }];
  const api = mockApi({ 'POST /v1/things': () => answers.shift() });
  renderApp(<NameForm onSaved={onSaved} />);
  await user.click(screen.getByRole('button', { name: 'Enregistrer' }));
  expect(screen.getByText('Ce champ est obligatoire.')).toBeInTheDocument();
  expect(api.calls).toHaveLength(0);

  await user.type(screen.getByRole('textbox', { name: 'Nom' }), 'Vis{Enter}');
  expect(await screen.findByRole('alert')).toHaveTextContent('Corrigez les champs signalés');
  expect(onSaved).not.toHaveBeenCalled();
  await user.keyboard('{Enter}');
  await vi.waitFor(() => expect(onSaved).toHaveBeenCalledWith({ id: 't1' }));
  expect(api.calls.map((c) => c.body)).toEqual([{ name: 'Vis' }, { name: 'Vis' }]);
});

function Price({ onSaved }: { onSaved: (shown?: number) => void }) {
  const queryKey = ['price'];
  const { data } = useQuery({ queryKey, queryFn: () => http.get<{ price: number }>('/v1/price') });
  const client = useQueryClient();
  const { modal } = useFormSave({
    validate: () => ({ input: { price: 12 } }),
    save: (input) => http.put('/v1/price', input),
    invalidate: [queryKey],
    onSaved: () => onSaved(client.getQueryData<{ price: number }>(queryKey)?.price),
  });
  return data ? (
    <FormModal {...modal} title="Prix" onClose={() => {}}>
      {''}
    </FormModal>
  ) : null;
}

it('closes once the saved values are loaded, so that a reopened form cannot undo them', async () => {
  const user = userEvent.setup();
  const onSaved = vi.fn();
  let price = 10;
  mockApi({
    'GET /v1/price': () => ({ price }),
    'PUT /v1/price': () => {
      price = 12;
      return { price };
    },
  });
  renderApp(<Price onSaved={onSaved} />);
  await user.click(await screen.findByRole('button', { name: 'Enregistrer' }));
  await vi.waitFor(() => expect(onSaved).toHaveBeenCalled());
  expect(onSaved).toHaveBeenCalledWith(12);
});
