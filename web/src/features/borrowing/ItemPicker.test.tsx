import { screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { mockApi, renderApp } from '../../test/app';
import { mockBarcodeDetector, mockCamera, removeCamera } from '../../test/camera';
import { item } from '../../test/stockFixtures';
import { ItemPicker } from './ItemPicker';

afterEach(() => {
  removeCamera();
  vi.unstubAllGlobals();
  vi.restoreAllMocks();
});

describe('ItemPicker scans', () => {
  it.each([
    ['A-1111', item({ status: 'borrowed' }), "Perceuse n'est pas disponible (Emprunté)."],
    ['A-2222', item(), 'Perceuse est déjà sur la fiche.'],
  ])('reports %s', async (code, resolved, message) => {
    mockCamera();
    mockBarcodeDetector([`https://intra.example/q/${code}`]);
    mockApi({ [`GET /v1/inventory/resolve/${code}`]: resolved });
    const onChange = vi.fn();
    renderApp(<ItemPicker items={[{ id: 'i1', name: 'Perceuse' }]} onChange={onChange} />);
    await userEvent.click(screen.getByRole('button', { name: 'Scanner des étiquettes' }));
    expect(await screen.findByText(message, {}, { timeout: 2000 })).toBeInTheDocument();
    expect(onChange).not.toHaveBeenCalled();
  });

  it('shows unknown codes', async () => {
    mockCamera();
    mockBarcodeDetector(['A-3333']);
    mockApi({});
    renderApp(<ItemPicker items={[]} onChange={vi.fn()} />);
    await userEvent.click(screen.getByRole('button', { name: 'Scanner des étiquettes' }));
    await waitFor(() => expect(screen.getByText(/Élément introuvable/)).toBeInTheDocument(), {
      timeout: 2000,
    });
  });
});
