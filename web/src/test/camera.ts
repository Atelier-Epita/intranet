import { vi } from 'vitest';

export type CameraMode = 'ok' | 'denied' | 'missing';

/** Fakes `navigator.mediaDevices.getUserMedia` (granted, refused or without device). */
export function mockCamera(mode: CameraMode = 'ok') {
  const stop = vi.fn();
  const stream = { getTracks: () => [{ stop }] } as unknown as MediaStream;
  const getUserMedia = vi.fn(async () => {
    if (mode === 'denied') throw new DOMException('denied', 'NotAllowedError');
    if (mode === 'missing') throw new DOMException('none', 'NotFoundError');
    return stream;
  });
  Object.defineProperty(navigator, 'mediaDevices', {
    value: { getUserMedia },
    configurable: true,
  });
  vi.spyOn(HTMLMediaElement.prototype, 'play').mockResolvedValue(undefined);
  return { getUserMedia, stop };
}

/** Removes the fake camera (the browser then has no live camera API). */
export function removeCamera() {
  Object.defineProperty(navigator, 'mediaDevices', { value: undefined, configurable: true });
}

/** Fakes the Barcode Detection API returning `values` on every frame. */
export function mockBarcodeDetector(values: string[]) {
  const detect = vi.fn(async () => values.map((rawValue) => ({ rawValue, format: 'qr_code' })));
  vi.stubGlobal(
    'BarcodeDetector',
    class {
      detect = detect;
    },
  );
  return detect;
}

/** Makes canvas captures produce a JPEG blob (jsdom has no canvas backend). */
export function mockCanvas() {
  vi.spyOn(HTMLCanvasElement.prototype, 'getContext').mockReturnValue(null);
  vi.spyOn(HTMLCanvasElement.prototype, 'toBlob').mockImplementation((cb) =>
    cb(new Blob(['jpeg'], { type: 'image/jpeg' })),
  );
}

/** A picked image file. */
export function imageFile(name = 'photo.jpg') {
  return new File(['img'], name, { type: 'image/jpeg' });
}
