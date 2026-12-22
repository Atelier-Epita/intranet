import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { beforeEach, describe, expect, it, vi } from 'vitest';
import { LanguageSwitcher, ThemeToggle } from '../components/PrefsControls';
import { PrefsProvider } from '../components/PrefsProvider';
import { renderWithI18n } from '../test/render';
import { reconcile, useAccountPrefs } from './useAccountPrefs';

vi.mock('@tanstack/react-router', async () =>
  (await import('../test/routerMock')).mockRouterModule(),
);

const SYNCED = 'atelier.prefs.synced';

function Prefs() {
  useAccountPrefs('kc-1');
  return (
    <>
      <LanguageSwitcher />
      <ThemeToggle />
    </>
  );
}

/** Serves the account and returns the patches received; `status` fails them. */
function setup(account: object, status = 200) {
  const patches: unknown[] = [];
  let member = { id: 'kc-1', ...account };
  vi.stubGlobal(
    'fetch',
    vi.fn(async (_: string, init?: RequestInit) => {
      if (init?.method !== 'PATCH') return Response.json(member);
      const patch = JSON.parse(String(init.body));
      patches.push(patch);
      if (status !== 200) return Response.json({ status, code: 'conflict' }, { status });
      member = { ...member, ...patch };
      return Response.json(member);
    }),
  );
  const client = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  const view = renderWithI18n(
    <PrefsProvider initialTheme="light">
      <QueryClientProvider client={client}>
        <Prefs />
      </QueryClientProvider>
    </PrefsProvider>,
  );
  return { patches, ...view };
}

const synced = () => JSON.parse(localStorage.getItem(SYNCED) ?? '{}');
const toggle = () => screen.getByRole('button');

describe('useAccountPrefs', () => {
  beforeEach(() => localStorage.clear());

  it('applies the account to a new browser without writing it back', async () => {
    const { patches } = setup({ locale: 'en', theme: 'dark' });
    await waitFor(() => expect(toggle()).toHaveAttribute('aria-pressed', 'true'));
    await waitFor(() => expect(screen.getByRole('combobox')).toHaveValue('en'));
    await waitFor(() => expect(synced()).toEqual({ id: 'kc-1', lang: 'en', theme: 'dark' }));
    expect(patches).toEqual([]);
  });

  it('gives the preferences of the browser to an account that has none', async () => {
    const { patches } = setup({ locale: 'fr' });
    await waitFor(() => expect(patches).toEqual([{ theme: 'light' }]));
  });

  it('saves each change in order', async () => {
    const user = userEvent.setup();
    const { patches } = setup({ locale: 'fr', theme: 'light' });
    await waitFor(() => expect(synced().theme).toBe('light'));
    await user.click(toggle());
    await user.click(toggle());
    await user.selectOptions(screen.getByRole('combobox'), 'en');
    await waitFor(() =>
      expect(patches).toEqual([{ theme: 'dark' }, { theme: 'light' }, { locale: 'en' }]),
    );
    await waitFor(() => expect(synced()).toEqual({ id: 'kc-1', lang: 'en', theme: 'light' }));
  });

  it('keeps a choice that could not be saved for the next visit', async () => {
    const user = userEvent.setup();
    const { patches } = setup({ locale: 'fr', theme: 'light' }, 409);
    await waitFor(() => expect(synced().theme).toBe('light'));
    await user.click(toggle());
    await waitFor(() => expect(patches).toHaveLength(1));
    expect(toggle()).toHaveAttribute('aria-pressed', 'true');
    expect(synced().theme).toBe('light');
  });
});

describe('reconcile', () => {
  const local = { lang: 'fr', theme: 'dark' } as const;
  it.each([
    [
      'a choice made here since the last sync',
      { locale: 'fr', theme: 'light' },
      { lang: 'fr', theme: 'light' },
      local,
    ],
    [
      'a choice made elsewhere',
      { locale: 'en', theme: 'light' },
      local,
      { lang: 'en', theme: 'light' },
    ],
    [
      'English set on an account never synced',
      { locale: 'en' },
      undefined,
      { lang: 'en', theme: 'dark' },
    ],
    ['the browser when the account is unknown', {}, undefined, local],
  ] as const)('keeps %s', (_, account, base, want) => {
    expect(reconcile(account, local, base)).toEqual(want);
  });
});
