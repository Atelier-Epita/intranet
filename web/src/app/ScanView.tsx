import { cx } from '@ui/utils/cx';
import { RefreshCw01 } from '@untitledui/icons';
import { type RefObject, useLayoutEffect, useRef } from 'react';
import { useTranslation } from 'react-i18next';
import type { Point, QrSource } from '../lib/qrDetector';

/** Picture in which a code was read, kept on screen. */
export interface Still {
  image?: HTMLCanvasElement;
  corners: Point[];
}

/** Copies the frame of a scan; without a canvas the video simply shows through. */
export function stillOf(frame: QrSource, corners: Point[]): Still {
  if (!(frame instanceof HTMLCanvasElement)) return { corners };
  const image = document.createElement('canvas');
  image.width = frame.width;
  image.height = frame.height;
  image.getContext('2d')?.drawImage(frame, 0, 0);
  return { image, corners };
}

/**
 * Camera of the QR reader. Once a code is found, the picture freezes with the code outlined, and
 * pressing it goes back to scanning.
 */
export function ScanView({
  videoRef,
  still,
  failed,
  onResume,
}: {
  videoRef: RefObject<HTMLVideoElement | null>;
  still?: Still;
  /** The code leads nowhere: outlined in red. */
  failed: boolean;
  onResume: () => void;
}) {
  const { t } = useTranslation();
  const holder = useRef<HTMLDivElement>(null);
  const image = still?.image;

  useLayoutEffect(() => {
    if (!image) return;
    image.className = 'size-full object-cover';
    holder.current?.replaceChildren(image);
  }, [image]);

  const outline = still?.corners.map(({ x, y }) => `${x},${y}`).join(' ');
  return (
    <div className="relative overflow-hidden rounded-xl bg-black">
      <video
        ref={videoRef}
        className="aspect-[4/3] w-full object-cover"
        playsInline
        muted
        aria-label={t('camera.preview')}
      />
      {!still && (
        <div
          aria-hidden="true"
          className="pointer-events-none absolute inset-0 m-auto aspect-square h-3/5 rounded-2xl border-3 border-white shadow-[0_0_0_100vmax_rgb(0_0_0/0.35)]"
        />
      )}
      {still && (
        <button
          type="button"
          onClick={onResume}
          className="absolute inset-0 cursor-pointer rounded-xl outline-focus-ring focus-visible:outline-3 focus-visible:outline-offset-[-3px]"
        >
          <span ref={holder} aria-hidden="true" className="absolute inset-0" />
          {image && outline && (
            // Same framing as the picture: `slice` is the `object-cover` of SVG.
            <svg
              aria-hidden="true"
              viewBox={`0 0 ${image.width} ${image.height}`}
              preserveAspectRatio="xMidYMid slice"
              className={cx(
                'absolute inset-0 size-full fill-current/20',
                failed ? 'text-error-500' : 'text-brand-500',
              )}
            >
              <polygon
                data-testid="qr-outline"
                points={outline}
                stroke="currentColor"
                strokeWidth={5}
                strokeLinejoin="round"
                vectorEffect="non-scaling-stroke"
              />
            </svg>
          )}
          <span className="absolute inset-x-0 bottom-3 mx-auto flex w-fit items-center gap-2 rounded-full bg-black/75 px-3 py-1.5 font-semibold text-sm text-white">
            <RefreshCw01 className="size-4" aria-hidden="true" />
            {t('ui.scan.again')}
          </span>
        </button>
      )}
    </div>
  );
}
