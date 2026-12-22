import { afterEach, describe, expect, it, vi } from 'vitest';
import { imageFile, mockBarcodeDetector } from '../test/camera';
import { createQrDetector, readQrPhoto } from './qrDetector';

const jsQR = vi.hoisted(() => vi.fn());
vi.mock('jsqr', () => ({ default: jsQR }));

/** What jsQR returns, its corners a 10 px square. */
const decoded = (data: string) => ({
  data,
  location: {
    topLeftCorner: { x: 10, y: 10 },
    topRightCorner: { x: 20, y: 10 },
    bottomRightCorner: { x: 20, y: 20 },
    bottomLeftCorner: { x: 10, y: 20 },
  },
});

const LABEL = 'https://intra.example/q/A-7K3QZ0MD';

/** A frame of the given size, drawn on a fake canvas (jsdom has none). */
function frame(width = 1600, height = 1200) {
  const context = {
    drawImage: vi.fn(),
    getImageData: vi.fn((_x: number, _y: number, w: number, h: number) => ({
      data: new Uint8ClampedArray(4),
      width: w,
      height: h,
    })),
  };
  vi.spyOn(HTMLCanvasElement.prototype, 'getContext').mockReturnValue(context as never);
  return { width, height, close: vi.fn() } as unknown as ImageBitmap;
}

afterEach(() => {
  jsQR.mockReset();
});

describe('QR detector', () => {
  it('uses the detector of the browser', async () => {
    mockBarcodeDetector([LABEL]);
    await expect(createQrDetector()(frame())).resolves.toEqual([{ text: LABEL, corners: [] }]);
    expect(jsQR).not.toHaveBeenCalled();
  });

  it('decodes reduced frames in JavaScript without one', async () => {
    jsQR.mockReturnValueOnce(decoded(LABEL)).mockReturnValueOnce(null);
    const detect = createQrDetector();
    const source = frame();
    // Corners are given in the pixels of the source, twice as large as the frame decoded.
    const corners = [
      { x: 20, y: 20 },
      { x: 40, y: 20 },
      { x: 40, y: 40 },
      { x: 20, y: 40 },
    ];
    await expect(detect(source)).resolves.toEqual([{ text: LABEL, corners }]);
    expect(jsQR).toHaveBeenCalledWith(expect.anything(), 800, 600, expect.anything());
    await expect(detect(source)).resolves.toEqual([]);
    await expect(detect(document.createElement('video'))).resolves.toEqual([]);
  });

  it('falls back when the detector of the browser fails, not while a frame is missing', async () => {
    const detect = mockBarcodeDetector([]);
    detect.mockRejectedValueOnce(new DOMException('no frame', 'InvalidStateError'));
    detect.mockRejectedValueOnce(new DOMException('no service', 'NotSupportedError'));
    jsQR.mockReturnValue(decoded(LABEL));
    const read = createQrDetector();
    await expect(read(frame())).resolves.toEqual([]);
    await expect(read(frame())).resolves.toMatchObject([{ text: LABEL }]);
    await expect(read(frame())).resolves.toMatchObject([{ text: LABEL }]);
    expect(detect).toHaveBeenCalledTimes(2);
  });

  it('reads a photo, looking closer when nothing is found', async () => {
    const image = frame(4000, 3000);
    vi.stubGlobal(
      'createImageBitmap',
      vi.fn(async () => image),
    );
    jsQR.mockReturnValueOnce(null).mockReturnValueOnce(decoded(LABEL));
    await expect(readQrPhoto(imageFile())).resolves.toEqual([LABEL]);
    expect(jsQR.mock.calls.map((call) => call[1])).toEqual([800, 1600]);
    expect(image.close).toHaveBeenCalled();
    jsQR.mockReturnValue(null);
    await expect(readQrPhoto(imageFile())).resolves.toEqual([]);
    mockBarcodeDetector([LABEL]);
    await expect(readQrPhoto(imageFile())).resolves.toEqual([LABEL]);
  });
});
