/** True when the browser can open a live camera stream. */
export function hasLiveCamera(): boolean {
  return typeof navigator !== 'undefined' && !!navigator.mediaDevices?.getUserMedia;
}

const CODE = /^[A-Za-z0-9]{1,4}-?[A-Za-z0-9]{4,16}$/;

/**
 * Extracts a label short code (item, location, production) from a scanned QR text: either a label URL
 * (`https://<host>/q/<code>`) or a bare code. Returns undefined for anything else.
 */
export function codeFromQr(text: string): string | undefined {
  const raw = text.trim();
  const match = /\/q\/([^/?#\s]+)\/?(?:[?#].*)?$/.exec(raw);
  const candidate = match?.[1] ? decodeURIComponent(match[1]) : raw;
  return CODE.test(candidate) ? candidate.toUpperCase() : undefined;
}

/**
 * Intranet address of a scanned QR text: a label (`/q/<code>` or a bare code), or a short link or
 * page of this site. Undefined for the codes of anything else, never followed.
 */
export function scannedPath(text: string, host = window.location.host): string | undefined {
  const code = codeFromQr(text);
  if (code) return `/app/q/${encodeURIComponent(code)}`;
  if (!URL.canParse(text.trim())) return undefined;
  const url = new URL(text.trim());
  if (url.host !== host || !/^https?:$/.test(url.protocol)) return undefined;
  const path = `${url.pathname}${url.search}${url.hash}`;
  if (/^\/s\/[\w-]+\/?$/.test(url.pathname)) return `/app${url.pathname}`;
  return /^\/app(\/|\?|#|$)/.test(path) ? path : undefined;
}

/** Opens the rear camera (front camera when unavailable), sharp enough to read small labels. */
export async function openCamera(facing: 'environment' | 'user' = 'environment') {
  return navigator.mediaDevices.getUserMedia({
    video: { facingMode: { ideal: facing }, width: { ideal: 1280 }, height: { ideal: 720 } },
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
