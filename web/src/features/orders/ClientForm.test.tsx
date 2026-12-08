import { screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { mockApi, problem } from '../../test/app';
import { renderWithI18n } from '../../test/render';
import { ClientForm } from './ClientForm';

const ORDER = {
  name: 'Sweats BDE',
  expires_at: '2027-01-01T00:00:00Z',
  articles: [
    {
      id: 'a',
      label: 'Pull',
      sizes: ['S', 'M'],
      operations: [{ id: 'q', label: 'Quote', zone: 'back', personalised: true }],
    },
  ],
  items: [{ article_id: 'a', recipient: 'Zed', size: 'M', texts: {}, locked: true }],
};

const VIEW = 'POST /v1/public/orders/view';
const SUBMIT = 'POST /v1/public/orders/submit';

// Rendered without the app shell, as on the public page: no query client, no member session.
const render = (hash = '#token') => {
  window.location.hash = hash;
  return renderWithI18n(<ClientForm />);
};

const cell = (label: string, line: number) => screen.getByLabelText(`${label}, ligne ${line}`);

describe('ClientForm', () => {
  afterEach(() => {
    vi.unstubAllGlobals();
    window.location.hash = '';
  });

  it('asks for the link again when the token is missing', async () => {
    render('');
    expect(await screen.findByRole('alert')).toBeInTheDocument();
  });

  it('says when the link is no longer valid', async () => {
    mockApi({ [VIEW]: () => problem(404, 'link_not_found') });
    render();
    expect(await screen.findByText(/n’est plus valide|n'est plus valide/)).toBeInTheDocument();
  });

  it('types a list with the keyboard, sorts it and sends it', async () => {
    const user = userEvent.setup();
    const api = mockApi({ [VIEW]: ORDER, [SUBMIT]: ORDER });
    render();
    await user.type(await screen.findByLabelText('Pour qui, ligne 1'), 'Marc{Enter}Ada');
    expect(cell('Pour qui', 2)).toHaveValue('Ada');
    await user.selectOptions(cell('Taille', 1), 'M');
    await user.selectOptions(cell('Taille', 2), 'S');
    await user.selectOptions(cell('Article', 2), 'a');
    await user.type(cell('Quote', 2), 'Salut');
    await user.click(screen.getByRole('button', { name: 'Pour qui' }));
    expect(cell('Pour qui', 1)).toHaveValue('Ada');
    await user.click(screen.getByRole('button', { name: 'Pour qui' }));
    expect(cell('Pour qui', 1)).toHaveValue('Marc');

    await user.click(screen.getByRole('button', { name: 'Dupliquer la ligne 1' }));
    expect(cell('Pour qui', 2)).toHaveFocus();
    await user.click(screen.getByRole('button', { name: 'Retirer la ligne 2' }));
    await user.click(screen.getByRole('button', { name: 'Ajouter un vêtement' }));
    // Enter on the line above an empty one moves to it instead of adding another.
    await user.type(cell('Pour qui', 2), '{Enter}');
    expect(cell('Pour qui', 3)).toHaveFocus();

    expect(screen.getByText('3 vêtements')).toBeInTheDocument();
    await user.click(screen.getByRole('button', { name: 'Envoyer la liste (2 vêtements)' }));
    await waitFor(() =>
      expect(api.find(SUBMIT).at(-1)?.body).toMatchObject({
        token: 'token',
        items: [{ recipient: 'Marc' }, { recipient: 'Ada', texts: { q: 'Salut' } }],
      }),
    );
    expect(await screen.findByRole('status')).toBeInTheDocument();
  });

  it('marks the refused line instead of crashing', async () => {
    const user = userEvent.setup();
    mockApi({
      [VIEW]: ORDER,
      [SUBMIT]: () => problem(422, 'validation_failed', { fields: { 'items[0].size': 'oneof' } }),
    });
    render();
    await user.type(await screen.findByLabelText('Pour qui, ligne 1'), 'Ada');
    await user.click(screen.getByRole('button', { name: 'Envoyer la liste (1 vêtement)' }));
    expect(await screen.findByText('Taille : à remplir')).toBeInTheDocument();
    expect(cell('Taille', 1)).toHaveAttribute('aria-invalid', 'true');
  });
});
