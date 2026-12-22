export interface Point {
  x: number;
  y: number;
}

/** A QR code read in an image, with its corners in the pixels of that image. */
export interface QrCode {
  text: string;
  corners: Point[];
}

/** Images that can be read. */
export type QrSource = HTMLVideoElement | HTMLCanvasElement | ImageBitmap;

/** Minimal typing of the Barcode Detection API (Chrome on Android and macOS only). */
interface BarcodeDetectorLike {
  detect(source: ImageBitmapSource): Promise<{ rawValue: string; cornerPoints?: Point[] }[]>;
}

type BarcodeDetectorCtor = new (options?: { formats?: string[] }) => BarcodeDetectorLike;

/** Reads the QR codes visible in an image or a video frame. */
export type QrDetector = (source: QrSource) => Promise<QrCode[]>;

/** Longest side of the frames decoded in JavaScript: enough for a label held at arm's length. */
const FRAME_SIDE = 800;
/** Sides tried on a photo, where the label can be a small part of the picture. */
const PHOTO_SIDES = [800, 1600];

function nativeDetector(): BarcodeDetectorLike | undefined {
  const ctor = (globalThis as { BarcodeDetector?: BarcodeDetectorCtor }).BarcodeDetector;
  if (!ctor) return undefined;
  try {
    return new ctor({ formats: ['qr_code'] });
  } catch {
    return undefined;
  }
}

/** Decodes in JavaScript; the decoder is only downloaded by the browsers needing it. */
async function decode(source: QrSource, side: number): Promise<QrCode[]> {
  const width = source instanceof HTMLVideoElement ? source.videoWidth : source.width;
  const height = source instanceof HTMLVideoElement ? source.videoHeight : source.height;
  if (!width || !height) return [];
  const { default: jsQR } = await import('jsqr');
  const scale = Math.min(1, side / Math.max(width, height));
  const canvas = document.createElement('canvas');
  canvas.width = Math.round(width * scale);
  canvas.height = Math.round(height * scale);
  const context = canvas.getContext('2d', { willReadFrequently: true });
  if (!context) return [];
  context.drawImage(source, 0, 0, canvas.width, canvas.height);
  const { data } = context.getImageData(0, 0, canvas.width, canvas.height);
  const found = jsQR(data, canvas.width, canvas.height, { inversionAttempts: 'dontInvert' });
  if (!found?.data) return [];
  const { topLeftCorner, topRightCorner, bottomRightCorner, bottomLeftCorner } = found.location;
  const corners = [topLeftCorner, topRightCorner, bottomRightCorner, bottomLeftCorner];
  return [
    { text: found.data, corners: corners.map(({ x, y }) => ({ x: x / scale, y: y / scale })) },
  ];
}

/** Live detector: the one of the browser when it works, else a JavaScript decoder. */
export function createQrDetector(): QrDetector {
  let native = nativeDetector();
  return async (source) => {
    if (native) {
      try {
        return (await native.detect(source)).map((code) => ({
          text: code.rawValue,
          corners: code.cornerPoints ?? [],
        }));
      } catch (err) {
        // The frame is not ready yet; any other error means the platform has no working detector.
        if (err instanceof DOMException && err.name === 'InvalidStateError') return [];
        native = undefined;
      }
    }
    return decode(source, FRAME_SIDE);
  };
}

/** Reads the QR codes of a photo, for browsers without a live camera or a refused one. */
export async function readQrPhoto(file: File): Promise<string[]> {
  const image = await createImageBitmap(file);
  try {
    const native = nativeDetector();
    const found = native ? await native.detect(image).catch(() => []) : [];
    if (found.length > 0) return found.map((code) => code.rawValue);
    for (const side of PHOTO_SIDES) {
      const [code] = await decode(image, side);
      if (code) return [code.text];
    }
    return [];
  } finally {
    image.close();
  }
}
