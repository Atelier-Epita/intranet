import { screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { afterEach, describe, expect, it, vi } from 'vitest';
import {
  imageFile,
  mockBarcodeDetector,
  mockCamera,
  mockCanvas,
  removeCamera,
} from '../test/camera';
import { renderWithI18n } from '../test/render';
import { CameraCapture } from './CameraCapture';
import { FilePickButton } from './FilePickButton';
import { QrScanner } from './QrScanner';

afterEach(() => {
  removeCamera();
});

describe('CameraCapture', () => {
  it('falls back to the file input without a camera API', async () => {
    removeCamera();
    const onCapture = vi.fn();
    renderWithI18n(<CameraCapture label="Photo de la pièce" onCapture={onCapture} />);
    expect(screen.queryByRole('button', { name: 'Prendre une photo' })).not.toBeInTheDocument();
    const camera = screen.getByLabelText('Prendre une photo');
    expect(camera).toHaveAttribute('capture', 'environment');
    await userEvent.upload(camera, imageFile());
    const files = screen.getByLabelText('Photo de la pièce');
    expect(files).not.toHaveAttribute('capture');
    await userEvent.upload(files, imageFile());
    expect(onCapture).toHaveBeenCalledTimes(2);
  });

  it('captures a frame from the live camera and releases it', async () => {
    const { stop } = mockCamera();
    mockCanvas();
    const onCapture = vi.fn();
    renderWithI18n(<CameraCapture label="Photo" onCapture={onCapture} />);
    await userEvent.click(screen.getByRole('button', { name: 'Prendre une photo' }));
    const shoot = screen.getByRole('button', { name: 'Prendre la photo' });
    await waitFor(() => expect(shoot).toBeEnabled());
    await userEvent.click(shoot);
    await waitFor(() => expect(onCapture).toHaveBeenCalledWith(expect.any(File)));
    await waitFor(() => expect(stop).toHaveBeenCalled());
  });

  it('keeps the flow usable when the permission is refused', async () => {
    mockCamera('denied');
    renderWithI18n(<CameraCapture label="Photo" onCapture={vi.fn()} />);
    await userEvent.click(screen.getByRole('button', { name: 'Prendre une photo' }));
    expect(await screen.findByText(/Accès à la caméra refusé/)).toBeInTheDocument();
    expect(screen.getByLabelText('Prendre une photo', { selector: 'input' })).toHaveAttribute(
      'capture',
      'environment',
    );
    mockCamera();
    await userEvent.click(screen.getByRole('button', { name: 'Réessayer la caméra' }));
    await waitFor(() =>
      expect(screen.getByRole('button', { name: 'Prendre la photo' })).toBeEnabled(),
    );
    await userEvent.click(screen.getByRole('button', { name: 'Fermer la caméra' }));
    expect(screen.getByLabelText('Photo')).toBeInTheDocument();
  });

  it('reports a missing device', async () => {
    mockCamera('missing');
    renderWithI18n(<CameraCapture label="Photo" onCapture={vi.fn()} />);
    await userEvent.click(screen.getByRole('button', { name: 'Prendre une photo' }));
    expect(await screen.findByText(/Caméra indisponible/)).toBeInTheDocument();
  });
});

describe('FilePickButton', () => {
  it('uses a new input after a picker closed without a file', async () => {
    const onFiles = vi.fn();
    renderWithI18n(<FilePickButton label="Choisir" onFiles={onFiles} />);
    const first = screen.getByLabelText('Choisir');
    await userEvent.click(screen.getByText('Choisir'));
    expect(screen.getByLabelText('Choisir')).toBe(first);
    await userEvent.click(screen.getByText('Choisir'));
    const second = screen.getByLabelText('Choisir');
    expect(second).not.toBe(first);
    await userEvent.upload(second, imageFile());
    expect(onFiles).toHaveBeenCalledTimes(1);
  });
});

describe('QrScanner', () => {
  it('reads label codes live with the Barcode Detection API', async () => {
    mockCamera();
    mockBarcodeDetector(['https://intra.example/q/A-7K3QZ0MD', 'not a label']);
    const onCode = vi.fn();
    renderWithI18n(<QrScanner onCode={onCode} />);
    await userEvent.click(screen.getByRole('button', { name: 'Scanner des étiquettes' }));
    await waitFor(() => expect(onCode).toHaveBeenCalledWith('A-7K3QZ0MD'), { timeout: 2000 });
    expect(await screen.findByText('Étiquette A-7K3QZ0MD lue.')).toBeInTheDocument();
    expect(onCode).toHaveBeenCalledTimes(1);
    await userEvent.click(screen.getByRole('button', { name: 'Terminer le scan' }));
    expect(screen.getByRole('button', { name: 'Scanner des étiquettes' })).toBeInTheDocument();
  });

  it('falls back to a photo without a camera', async () => {
    removeCamera();
    const onPhoto = vi.fn();
    renderWithI18n(<QrScanner onCode={vi.fn()} onPhoto={onPhoto} />);
    expect(
      screen.queryByRole('button', { name: 'Scanner des étiquettes' }),
    ).not.toBeInTheDocument();
    expect(screen.getByText(/ne lit pas les QR codes en direct/)).toBeInTheDocument();
    await userEvent.upload(screen.getByLabelText('Photographier une étiquette'), imageFile());
    expect(onPhoto).toHaveBeenCalledWith(expect.any(File));
  });

  it('offers the photo fallback when the camera is refused', async () => {
    mockCamera('denied');
    mockBarcodeDetector([]);
    renderWithI18n(<QrScanner onCode={vi.fn()} onPhoto={vi.fn()} />);
    expect(screen.queryByLabelText('Photographier une étiquette')).not.toBeInTheDocument();
    await userEvent.click(screen.getByRole('button', { name: 'Scanner des étiquettes' }));
    expect(await screen.findByText(/Accès à la caméra refusé/)).toBeInTheDocument();
    expect(screen.getByLabelText('Photographier une étiquette')).toBeInTheDocument();
  });
});
