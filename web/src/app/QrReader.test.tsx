import { screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { clearBorrowingContext, setBorrowingContext } from '../lib/borrowingContext';
import { mockApi, problem } from '../test/app';
import { imageFile, mockBarcodeDetector, mockCamera, removeCamera } from '../test/camera';
import { renderWithRouter } from '../test/router';
import { item, location } from '../test/stockFixtures';
import { QrReader } from './QrReader';

afterEach(removeCamera);

function open() {
  const onDone = vi.fn();
  const { router } = renderWithRouter(<QrReader onDone={onDone} />, { url: '/app' });
  return { onDone, router };
}

describe('QrReader', () => {
  it('starts the camera at once, freezes on a location and opens it', async () => {
    const { getUserMedia } = mockCamera();
    mockBarcodeDetector(['https://atelier.test/q/L-7K3QZ0MD']);
    mockApi({ 'GET /v1/inventory/locations/by-code/L-7K3QZ0MD': location() });
    const { onDone, router } = open();
    expect(await screen.findByText('Salle A')).toBeInTheDocument();
    expect(screen.getByRole('button', { name: 'Toucher pour scanner à nouveau' })).toBeVisible();
    expect(router.state.location.pathname).toBe('/app');
    await userEvent.click(screen.getByRole('button', { name: 'Ouvrir' }));
    await waitFor(() => expect(router.state.location.pathname).toBe('/app/inventory'));
    expect(router.state.location.search).toMatchObject({ panel: 'location', id: 'l1' });
    expect(getUserMedia).toHaveBeenCalledTimes(1);
    expect(onDone).toHaveBeenCalledTimes(1);
  });

  it('opens the pages of this site and refuses other QR codes', async () => {
    mockCamera();
    const detect = mockBarcodeDetector(['https://evil.example/app/events']);
    const { onDone, router } = open();
    expect(await screen.findByRole('alert')).toHaveTextContent(
      'Ce QR code ne vient pas de l’intranet.',
    );
    expect(onDone).not.toHaveBeenCalled();
    detect.mockResolvedValue([
      { rawValue: `${window.location.origin}/s/aB3_-x`, format: 'qr_code' },
    ]);
    expect(await screen.findByText('Page de l’intranet')).toBeInTheDocument();
    await userEvent.click(screen.getByRole('button', { name: 'Ouvrir' }));
    await waitFor(() => expect(router.state.location.pathname).toBe('/app/s/aB3_-x'));
  });

  it('scans again when the frozen picture is pressed', async () => {
    mockCamera();
    const detect = mockBarcodeDetector(['A-00000000']);
    mockApi({
      'GET /v1/inventory/resolve/A-00000000': problem(404, 'item_not_found'),
      'GET /v1/inventory/resolve/A-7K3QZ0MD': item(),
    });
    const { router } = open();
    expect(await screen.findByRole('alert')).toHaveTextContent(
      'L’étiquette A-00000000 ne correspond à rien dans l’intranet.',
    );
    detect.mockResolvedValue([{ rawValue: 'A-7K3QZ0MD', format: 'qr_code' }]);
    const reads = detect.mock.calls.length;
    await new Promise((resolve) => setTimeout(resolve, 600));
    expect(detect).toHaveBeenCalledTimes(reads);
    await userEvent.click(screen.getByRole('button', { name: 'Toucher pour scanner à nouveau' }));
    expect(screen.queryByRole('alert')).not.toBeInTheDocument();
    expect(await screen.findByText('Perceuse')).toBeInTheDocument();
    await userEvent.click(screen.getByRole('button', { name: 'Ouvrir' }));
    await waitFor(() => expect(router.state.location.search).toMatchObject({ id: 'i1' }));
  });

  it('hands a scanned item to the ongoing loan', async () => {
    setBorrowingContext('/app/borrowing?panel=sheet&id=s1');
    mockCamera();
    mockBarcodeDetector(['A-7K3QZ0MD']);
    mockApi({ 'GET /v1/inventory/resolve/A-7K3QZ0MD': item() });
    const { router } = open();
    await userEvent.click(await screen.findByRole('button', { name: 'Ajouter à l’emprunt' }));
    await waitFor(() => expect(router.state.location.search).toMatchObject({ add: 'i1' }));
    clearBorrowingContext();
  });

  it('opens a typed code and rejects anything else', async () => {
    removeCamera();
    mockApi({ 'GET /v1/inventory/resolve/A-7K3QZ0MD': item() });
    const { router } = open();
    const user = userEvent.setup();
    const field = await screen.findByRole('textbox', { name: 'Code de l’étiquette' });
    await user.type(field, '??{Enter}');
    expect(screen.getByRole('alert')).toHaveTextContent('Ce code n’est pas reconnu.');
    await user.clear(field);
    await user.type(field, 'a-7k3qz0md{Enter}');
    await waitFor(() => expect(router.state.location.search).toMatchObject({ panel: 'item' }));
  });

  it('asks for the camera again after a refusal', async () => {
    mockCamera('denied');
    mockBarcodeDetector(['A-7K3QZ0MD']);
    mockApi({ 'GET /v1/inventory/resolve/A-7K3QZ0MD': item() });
    const { router } = open();
    const retry = await screen.findByRole('button', { name: 'Réessayer la caméra' });
    mockCamera();
    await userEvent.click(retry);
    await userEvent.click(await screen.findByRole('button', { name: 'Ouvrir' }));
    await waitFor(() => expect(router.state.location.search).toMatchObject({ id: 'i1' }));
  });

  it('reads a photo when the camera is refused', async () => {
    mockCamera('denied');
    const detect = mockBarcodeDetector([]);
    vi.stubGlobal(
      'createImageBitmap',
      vi.fn(async () => ({ width: 0, height: 0, close: vi.fn() })),
    );
    mockApi({ 'GET /v1/inventory/resolve/A-7K3QZ0MD': item() });
    const { router } = open();
    const photo = await screen.findByLabelText('Photographier l’étiquette');
    expect(screen.getByText(/Accès à la caméra refusé/)).toBeInTheDocument();
    await userEvent.upload(photo, imageFile());
    expect(await screen.findByText(/Aucun QR code lisible/)).toBeInTheDocument();
    detect.mockResolvedValue([{ rawValue: 'A-7K3QZ0MD', format: 'qr_code' }]);
    await userEvent.upload(photo, imageFile());
    await waitFor(() => expect(router.state.location.search).toMatchObject({ id: 'i1' }));
  });
});
