import { screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { mockApi, page, renderApp } from '../../test/app';
import { mockBarcodeDetector, mockCamera, removeCamera } from '../../test/camera';
import { item } from '../../test/stockFixtures';
import { ItemPicker } from './ItemPicker';

afterEach(() => {
  removeCamera();
  vi.unstubAllGlobals();
  vi.restoreAllMocks();
});

describe('ItemPicker scans', () => {
  it('shows available recent items immediately, with pagination and site filtering', async () => {
    const api = mockApi({
      'GET /v1/inventory/items': ({ query }: { query: URLSearchParams }) =>
        query.get('cursor') ? page([item({ id: 'older', name: 'Scie' })]) : page([item()], 'next'),
    });
    const onChange = vi.fn();
    renderApp(<ItemPicker site="paris" items={[]} onChange={onChange} />);
    expect(await screen.findByText('Perceuse')).toBeInTheDocument();
    expect(api.find('GET /v1/inventory/items')[0]?.query.get('sort')).toBe('recent_usage');
    expect(api.find('GET /v1/inventory/items')[0]?.query.get('site')).toBe('paris');
    expect(api.find('GET /v1/inventory/items')[0]?.query.get('status')).toBe('available');
    await userEvent.click(screen.getByRole('button', { name: 'Ajouter' }));
    expect(onChange).toHaveBeenCalledWith([expect.objectContaining({ id: 'i1' })]);
    await userEvent.click(screen.getByRole('button', { name: 'Page suivante' }));
    expect(await screen.findByText('Scie')).toBeInTheDocument();
  });

  it.each([
    ['A-1111', item({ status: 'borrowed' }), "Perceuse n'est pas disponible (Emprunté)."],
    ['A-2222', item(), 'Perceuse est déjà sur la fiche.'],
  ])('reports %s', async (code, resolved, message) => {
    mockCamera();
    mockBarcodeDetector([`https://intra.example/q/${code}`]);
    mockApi({
      'GET /v1/inventory/items': page([]),
      [`GET /v1/inventory/resolve/${code}`]: resolved,
    });
    const onChange = vi.fn();
    renderApp(<ItemPicker items={[{ id: 'i1', name: 'Perceuse' }]} onChange={onChange} />);
    await userEvent.click(screen.getByRole('button', { name: 'Scanner des étiquettes' }));
    expect(await screen.findByText(message, {}, { timeout: 2000 })).toBeInTheDocument();
    expect(onChange).not.toHaveBeenCalled();
  });

  it('shows unknown codes', async () => {
    mockCamera();
    mockBarcodeDetector(['A-3333']);
    mockApi({ 'GET /v1/inventory/items': page([]) });
    renderApp(<ItemPicker items={[]} onChange={vi.fn()} />);
    await userEvent.click(screen.getByRole('button', { name: 'Scanner des étiquettes' }));
    await waitFor(() => expect(screen.getByText(/Élément introuvable/)).toBeInTheDocument(), {
      timeout: 2000,
    });
  });
});
