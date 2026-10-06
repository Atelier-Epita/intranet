import { fireEvent, screen, waitFor } from '@testing-library/react';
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
import { QrScanner } from './QrScanner';
import { SignaturePad, signatureSvg, typedSignatureSvg } from './SignaturePad';

afterEach(() => {
  removeCamera();
  vi.unstubAllGlobals();
  vi.restoreAllMocks();
});

describe('CameraCapture', () => {
  it('falls back to the file input without a camera API', async () => {
    removeCamera();
    const onCapture = vi.fn();
    renderWithI18n(<CameraCapture label="Photo de la pièce" onCapture={onCapture} />);
    expect(screen.queryByRole('button', { name: 'Ouvrir la caméra' })).not.toBeInTheDocument();
    const input = screen.getByLabelText('Photo de la pièce');
    expect(input).toHaveAttribute('capture', 'environment');
    await userEvent.upload(input, imageFile());
    expect(onCapture).toHaveBeenCalledWith(expect.any(File));
  });

  it('captures a frame from the live camera and releases it', async () => {
    const { stop } = mockCamera();
    mockCanvas();
    const onCapture = vi.fn();
    renderWithI18n(<CameraCapture label="Photo" onCapture={onCapture} />);
    await userEvent.click(screen.getByRole('button', { name: 'Ouvrir la caméra' }));
    const shoot = screen.getByRole('button', { name: 'Prendre la photo' });
    await waitFor(() => expect(shoot).toBeEnabled());
    await userEvent.click(shoot);
    await waitFor(() => expect(onCapture).toHaveBeenCalledWith(expect.any(File)));
    await waitFor(() => expect(stop).toHaveBeenCalled());
  });

  it('keeps the flow usable when the permission is refused', async () => {
    mockCamera('denied');
    renderWithI18n(<CameraCapture label="Photo" onCapture={vi.fn()} />);
    await userEvent.click(screen.getByRole('button', { name: 'Ouvrir la caméra' }));
    expect(await screen.findByText(/Accès à la caméra refusé/)).toBeInTheDocument();
    expect(screen.getByRole('button', { name: 'Prendre la photo' })).toBeDisabled();
    await userEvent.click(screen.getByRole('button', { name: 'Fermer la caméra' }));
    expect(screen.getByLabelText('Photo')).toBeInTheDocument();
  });

  it('reports a missing device', async () => {
    mockCamera('missing');
    renderWithI18n(<CameraCapture label="Photo" onCapture={vi.fn()} />);
    await userEvent.click(screen.getByRole('button', { name: 'Ouvrir la caméra' }));
    expect(await screen.findByText(/Caméra indisponible/)).toBeInTheDocument();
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

  it('falls back to a photo without the detection API', async () => {
    mockCamera();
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

describe('SignaturePad', () => {
  it('serialises strokes and typed names as SVG', () => {
    const svg = signatureSvg([
      [
        [1, 2],
        [3, 4],
      ],
      [],
    ]);
    expect(svg).toContain('d="M1.0 2.0 L3.0 4.0"');
    expect(svg).toContain('stroke="currentColor"');
    expect(typedSignatureSvg('<Ada & co>')).toContain('&#60;Ada &#38; co&#62;');
  });

  it('draws with the pointer, clears and offers a typed alternative', async () => {
    vi.spyOn(HTMLCanvasElement.prototype, 'getContext').mockReturnValue(null);
    const onChange = vi.fn();
    renderWithI18n(<SignaturePad signerName="Ada" onChange={onChange} />);
    const pad = screen.getByRole('img', { name: 'Signature' });
    fireEvent.pointerDown(pad, { clientX: 10, clientY: 10, pointerId: 1 });
    fireEvent.pointerMove(pad, { clientX: 20, clientY: 15, pointerId: 1 });
    fireEvent.pointerUp(pad, { pointerId: 1 });
    const file = onChange.mock.calls.at(-1)?.[0] as File;
    expect(file.type).toBe('image/svg+xml');
    expect(await file.text()).toContain('<path d="M');
    await userEvent.click(screen.getByRole('button', { name: 'Effacer la signature' }));
    expect(onChange).toHaveBeenLastCalledWith(null);
    await userEvent.click(screen.getByRole('checkbox', { name: /nom tapé/ }));
    expect(screen.queryByRole('img', { name: 'Signature' })).not.toBeInTheDocument();
    const typed = onChange.mock.calls.at(-1)?.[0] as File;
    expect(await typed.text()).toContain('>Ada</text>');
    await userEvent.click(screen.getByRole('checkbox', { name: /nom tapé/ }));
    expect(onChange).toHaveBeenLastCalledWith(null);
  });
});
