/** Minimal typing of the Barcode Detection API (Chromium; absent from Firefox). */
interface DetectedBarcode {
  rawValue: string;
  format?: string;
}

interface BarcodeDetectorLike {
  detect(source: CanvasImageSource | ImageBitmapSource): Promise<DetectedBarcode[]>;
}

type BarcodeDetectorCtor = new (options?: { formats?: string[] }) => BarcodeDetectorLike;

/** True when the browser can open a live camera stream. */
export function hasLiveCamera(): boolean {
  return typeof navigator !== 'undefined' && !!navigator.mediaDevices?.getUserMedia;
}

/** Returns a QR code detector when the Barcode Detection API exists, else undefined. */
export function createQrDetector(): BarcodeDetectorLike | undefined {
  const ctor = (globalThis as { BarcodeDetector?: BarcodeDetectorCtor }).BarcodeDetector;
  if (!ctor) return undefined;
  try {
    return new ctor({ formats: ['qr_code'] });
  } catch {
    return undefined;
  }
}

const CODE = /^[A-Za-z0-9]{1,4}-?[A-Za-z0-9]{4,16}$/;

/**
 * Extracts an item short code from a scanned QR text: either a label URL
 * (`https://<host>/q/<code>`) or a bare code. Returns undefined for anything else.
 */
export function codeFromQr(text: string): string | undefined {
  const raw = text.trim();
  const match = /\/q\/([^/?#\s]+)\/?(?:[?#].*)?$/.exec(raw);
  const candidate = match?.[1] ? decodeURIComponent(match[1]) : raw;
  return CODE.test(candidate) ? candidate.toUpperCase() : undefined;
}

/** Opens the rear camera (front camera when unavailable). */
export async function openCamera(facing: 'environment' | 'user' = 'environment') {
  return navigator.mediaDevices.getUserMedia({
    video: { facingMode: { ideal: facing } },
    audio: false,
  });
}

/** Stops every track of a stream (releases the camera indicator). */
export function stopStream(stream: MediaStream | null | undefined): void {
  for (const track of stream?.getTracks() ?? []) track.stop();
}

/** Grabs the current video frame as a JPEG file. */
export function captureFrame(video: HTMLVideoElement, name = 'photo.jpg'): Promise<File> {
  const canvas = document.createElement('canvas');
  canvas.width = video.videoWidth || 1280;
  canvas.height = video.videoHeight || 720;
  canvas.getContext('2d')?.drawImage(video, 0, 0, canvas.width, canvas.height);
  return new Promise((resolve, reject) => {
    canvas.toBlob(
      (blob) =>
        blob
          ? resolve(new File([blob], name, { type: 'image/jpeg' }))
          : reject(new Error('capture')),
      'image/jpeg',
      0.9,
    );
  });
}
