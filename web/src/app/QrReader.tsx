import { useNavigate } from '@tanstack/react-router';
import { Button } from '@ui/base/buttons/button';
import { cx } from '@ui/utils/cx';
import { Camera01 } from '@untitledui/icons';
import { type FormEvent, useEffect, useRef, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { ApiError } from '../api/client';
import { FilePickButton } from '../components/FilePickButton';
import { labelHref } from '../features/inventory/labelHref';
import { codeFromQr, hasLiveCamera, scannedPath } from '../lib/camera';
import { readQrPhoto } from '../lib/qrDetector';
import { useQrScan } from '../lib/useQrScan';
import { useProblemMessage } from './ProblemAlert';

type Status = { tone: 'info' | 'error'; text: string };

/**
 * QR reader of the phone layout: the camera starts at once and opens what the code stands for
 * (item, location, production item, page or short link of this site). Without a camera, a photo is
 * read on the phone instead; the code can always be typed.
 */
export function QrReader({ onDone }: { onDone: () => void }) {
  const { t } = useTranslation();
  const navigate = useNavigate();
  const problem = useProblemMessage();
  const videoRef = useRef<HTMLVideoElement>(null);
  const opening = useRef<AbortController>(null);
  const [live] = useState(hasLiveCamera);
  const [typed, setTyped] = useState('');
  const [status, setStatus] = useState<Status>();
  const [attempt, setAttempt] = useState(0);
  const camera = useQrScan(videoRef, live, (text) => void open(text), attempt);
  const failed = camera === 'denied' || camera === 'unavailable';

  useEffect(() => () => opening.current?.abort(), []);

  async function open(text: string) {
    if (opening.current) return;
    const code = codeFromQr(text);
    const path = scannedPath(text);
    if (!path) {
      setStatus({ tone: 'error', text: t('ui.scan.foreign') });
      return;
    }
    const request = new AbortController();
    opening.current = request;
    try {
      if (code) setStatus({ tone: 'info', text: t('ui.scan.opening', { code }) });
      // Labels are looked up here, so that the reader stays open on an unknown one.
      const href = code ? await labelHref(code, request.signal) : path;
      if (request.signal.aborted) return;
      onDone();
      void navigate({ href });
    } catch (err) {
      if (request.signal.aborted) return;
      const unknown = err instanceof ApiError && err.status === 404;
      setStatus({
        tone: 'error',
        text: unknown ? t('ui.scan.unknown', { code }) : problem(err),
      });
    } finally {
      opening.current = null;
    }
  }

  async function onPhoto(file: File | undefined) {
    if (!file) return;
    setStatus({ tone: 'info', text: t('ui.scan.reading') });
    const [text] = await readQrPhoto(file).catch(() => []);
    if (text) await open(text);
    else setStatus({ tone: 'error', text: t('ui.scan.photoNone') });
  }

  function onSubmit(event: FormEvent) {
    event.preventDefault();
    const code = codeFromQr(typed);
    if (code) void open(code);
    else setStatus({ tone: 'error', text: t('ui.scan.invalid') });
  }

  let hint = t('ui.scan.aim');
  if (!live) hint = t('ui.scan.noCamera');
  else if (failed) hint = t(`ui.scan.${camera}`);
  else if (camera !== 'live') hint = t('camera.starting');
  const error = status?.tone === 'error';

  return (
    <section aria-label={t('ui.scan.title')} className="flex flex-col gap-3" data-ui>
      {live && (
        <div className={cx('relative overflow-hidden rounded-xl bg-black', failed && 'hidden')}>
          <video
            ref={videoRef}
            className="aspect-[4/3] w-full object-cover"
            playsInline
            muted
            aria-label={t('camera.preview')}
          />
          <div
            aria-hidden="true"
            className="pointer-events-none absolute inset-0 m-auto aspect-square h-3/5 rounded-2xl border-3 border-white shadow-[0_0_0_100vmax_rgb(0_0_0/0.35)]"
          />
        </div>
      )}
      <p
        role={error ? 'alert' : 'status'}
        className={cx('text-sm', error ? 'text-error-primary' : 'text-tertiary')}
      >
        {status?.text ?? hint}
      </p>
      {failed && (
        <Button
          size="md"
          className="w-full"
          onPress={() => {
            setStatus(undefined);
            setAttempt(attempt + 1);
          }}
        >
          {t('camera.retry')}
        </Button>
      )}
      {(!live || failed) && (
        <FilePickButton
          label={t('ui.scan.photo')}
          icon={Camera01}
          capture="environment"
          color={live ? 'secondary' : 'primary'}
          className="w-full *:w-full"
          onFiles={(files) => void onPhoto(files[0])}
        />
      )}
      <form onSubmit={onSubmit} className="flex gap-2">
        <input
          value={typed}
          onChange={(e) => setTyped(e.target.value)}
          aria-label={t('ui.scan.code')}
          placeholder={t('ui.scan.code')}
          autoCapitalize="characters"
          autoComplete="off"
          className="min-h-11 min-w-0 flex-1 rounded-lg bg-primary px-3 text-md text-primary outline-focus-ring ring-1 ring-primary ring-inset focus-visible:outline-2"
        />
        <Button type="submit" size="md" color="secondary" className="min-h-11">
          {t('ui.scan.open')}
        </Button>
      </form>
    </section>
  );
}
