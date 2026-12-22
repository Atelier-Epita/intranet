import { renderHook } from '@testing-library/react';
import { describe, expect, it, vi } from 'vitest';
import { stubObjectUrls } from '../test/stockFixtures';
import {
  clearBorrowingContext,
  getBorrowingContext,
  setBorrowingContext,
} from './borrowingContext';
import { captureFrame, codeFromQr, hasLiveCamera, scannedPath, stopStream } from './camera';
import { useObjectUrl } from './useObjectUrl';

describe('camera helpers', () => {
  it('extracts label codes from QR texts', () => {
    expect(codeFromQr('https://intra.example/q/a-7k3qz0md')).toBe('A-7K3QZ0MD');
    expect(codeFromQr('https://intra.example/q/A7K3QZ0MD/?x=1')).toBe('A7K3QZ0MD');
    expect(codeFromQr(' A-7K3QZ0MD ')).toBe('A-7K3QZ0MD');
    expect(codeFromQr('https://evil.example/login')).toBeUndefined();
    expect(codeFromQr('hello world')).toBeUndefined();
  });

  it('detects the camera API', () => {
    vi.stubGlobal('navigator', { mediaDevices: undefined });
    expect(hasLiveCamera()).toBe(false);
    vi.stubGlobal('navigator', { mediaDevices: { getUserMedia: vi.fn() } });
    expect(hasLiveCamera()).toBe(true);
  });

  it('only follows the QR codes of this site', () => {
    const path = (text: string) => scannedPath(text, 'intra.example');
    expect(path('https://intra.example/q/l-7k3qz0md')).toBe('/app/q/L-7K3QZ0MD');
    expect(path('https://intra.example/s/aB3_-x')).toBe('/app/s/aB3_-x');
    expect(path('https://intra.example/app/events?panel=event&id=e1')).toBe(
      '/app/events?panel=event&id=e1',
    );
    expect(path('https://evil.example/s/aB3_-x')).toBeUndefined();
    expect(path('https://evil.example/app/events')).toBeUndefined();
    expect(path('https://intra.example/apple')).toBeUndefined();
    expect(path('javascript:alert(1)')).toBeUndefined();
    expect(path('WIFI:S:atelier;P:secret;;')).toBeUndefined();
  });

  it('stops every track and captures frames as JPEG files', async () => {
    const stop = vi.fn();
    stopStream({ getTracks: () => [{ stop }, { stop }] } as unknown as MediaStream);
    stopStream(null);
    expect(stop).toHaveBeenCalledTimes(2);

    vi.spyOn(HTMLCanvasElement.prototype, 'getContext').mockReturnValue(null);
    const toBlob = vi
      .spyOn(HTMLCanvasElement.prototype, 'toBlob')
      .mockImplementation((cb) => cb(new Blob(['x'], { type: 'image/jpeg' })));
    const file = await captureFrame(document.createElement('video'));
    expect(file.name).toBe('photo.jpg');
    expect(file.type).toBe('image/jpeg');
    toBlob.mockImplementation((cb) => cb(null));
    await expect(captureFrame(document.createElement('video'))).rejects.toThrow('capture');
  });
});

describe('borrowing context', () => {
  it('stores, expires and validates the ongoing action', () => {
    expect(getBorrowingContext()).toBeUndefined();
    setBorrowingContext('/app/borrowing/new');
    expect(getBorrowingContext()).toBe('/app/borrowing/new');
    expect(getBorrowingContext(Date.now() + 3 * 3600_000)).toBeUndefined();
    setBorrowingContext('https://evil.example');
    expect(getBorrowingContext()).toBeUndefined();
    sessionStorage.setItem('atl-borrowing-context', '{bad json');
    expect(getBorrowingContext()).toBeUndefined();
    sessionStorage.setItem('atl-borrowing-context', '{"path":1}');
    expect(getBorrowingContext()).toBeUndefined();
    setBorrowingContext('/app/borrowing/01J');
    clearBorrowingContext();
    expect(getBorrowingContext()).toBeUndefined();
  });

  it('never throws when storage is unavailable', () => {
    vi.spyOn(Storage.prototype, 'setItem').mockImplementation(() => {
      throw new Error('quota');
    });
    vi.spyOn(Storage.prototype, 'removeItem').mockImplementation(() => {
      throw new Error('denied');
    });
    expect(() => setBorrowingContext('/app/borrowing/new')).not.toThrow();
    expect(() => clearBorrowingContext()).not.toThrow();
  });
});

describe('useObjectUrl', () => {
  it('creates and revokes object URLs', () => {
    const { create, revoke } = stubObjectUrls();
    const blob = new Blob(['x']);
    const { result, rerender, unmount } = renderHook(({ b }) => useObjectUrl(b), {
      initialProps: { b: undefined as Blob | undefined },
    });
    expect(result.current).toBeUndefined();
    rerender({ b: blob });
    expect(result.current).toBe('blob:mock');
    expect(create).toHaveBeenCalledWith(blob);
    unmount();
    expect(revoke).toHaveBeenCalledWith('blob:mock');
  });
});
