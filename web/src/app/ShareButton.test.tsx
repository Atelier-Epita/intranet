import { fireEvent, screen, waitFor } from '@testing-library/react';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { mockApi, problem, renderApp } from '../test/app';
import { ShareButton } from './ShareButton';

const toast = vi.hoisted(() => ({ success: vi.fn(), error: vi.fn(), info: vi.fn() }));
vi.mock('../components/toast', () => ({ toast }));

const link = {
  id: 'aZ3_k9',
  path: '/app/search?q=dupont#r',
  url: 'https://intra.test/s/aZ3_k9',
  created_at: '2026-12-21T10:00:00Z',
  expires_at: '2027-06-19T10:00:00Z',
};

function stubClipboard(clipboard: Partial<Clipboard>) {
  vi.stubGlobal('navigator', { ...navigator, clipboard });
}

beforeEach(() => {
  window.history.replaceState(null, '', '/app/search?q=dupont#r');
});

afterEach(() => {
  vi.unstubAllGlobals();
  vi.clearAllMocks();
});

function share() {
  renderApp(<ShareButton />);
  fireEvent.click(screen.getByRole('button', { name: 'Partager cette page' }));
}

describe('ShareButton', () => {
  it('shortens the current page and copies the link', async () => {
    const api = mockApi({ 'POST /v1/shortlinks': link });
    const writeText = vi.fn().mockResolvedValue(undefined);
    stubClipboard({ writeText });
    share();
    await waitFor(() =>
      expect(toast.success).toHaveBeenCalledWith('Lien copié dans le presse-papiers', {
        description: link.url,
      }),
    );
    expect(api.find('POST /v1/shortlinks')[0]?.body).toEqual({ path: '/app/search?q=dupont#r' });
    expect(writeText).toHaveBeenCalledWith(link.url);
    expect(screen.getByRole('button', { name: 'Partager cette page' })).toBeEnabled();
  });

  it('hands the clipboard a pending item when ClipboardItem is available', async () => {
    mockApi({ 'POST /v1/shortlinks': link });
    const items: Record<string, Promise<Blob>>[] = [];
    vi.stubGlobal(
      'ClipboardItem',
      class {
        constructor(data: Record<string, Promise<Blob>>) {
          items.push(data);
        }
      },
    );
    const write = vi.fn().mockResolvedValue(undefined);
    const writeText = vi.fn();
    stubClipboard({ write, writeText });
    share();
    await waitFor(() => expect(toast.success).toHaveBeenCalled());
    expect(write).toHaveBeenCalledOnce();
    expect(writeText).not.toHaveBeenCalled();
    expect(await (await items[0]?.['text/plain'])?.text()).toBe(link.url);
  });

  it('falls back to writeText when promise items are refused', async () => {
    mockApi({ 'POST /v1/shortlinks': link });
    vi.stubGlobal('ClipboardItem', class {});
    const writeText = vi.fn().mockResolvedValue(undefined);
    stubClipboard({ write: vi.fn().mockRejectedValue(new Error('unsupported')), writeText });
    share();
    await waitFor(() => expect(toast.success).toHaveBeenCalled());
    expect(writeText).toHaveBeenCalledWith(link.url);
  });

  it('shows the link when the clipboard is unavailable', async () => {
    mockApi({ 'POST /v1/shortlinks': link });
    stubClipboard({ writeText: vi.fn().mockRejectedValue(new Error('denied')) });
    share();
    await waitFor(() =>
      expect(toast.info).toHaveBeenCalledWith('Lien créé, copiez-le manuellement', {
        description: link.url,
        duration: 15_000,
      }),
    );
  });

  it('reports a failed link creation', async () => {
    mockApi({ 'POST /v1/shortlinks': () => problem(422, 'validation') });
    const writeText = vi.fn();
    stubClipboard({ writeText });
    share();
    await waitFor(() =>
      expect(toast.error).toHaveBeenCalledWith('Impossible de créer le lien de partage'),
    );
    expect(writeText).not.toHaveBeenCalled();
    expect(toast.success).not.toHaveBeenCalled();
  });
});
