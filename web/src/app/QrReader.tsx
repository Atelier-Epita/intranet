import { useNavigate } from '@tanstack/react-router';
import { Button } from '@ui/base/buttons/button';
import { cx } from '@ui/utils/cx';
import { Camera01 } from '@untitledui/icons';
import { type FormEvent, useEffect, useRef, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { ApiError } from '../api/client';
import { FilePickButton } from '../components/FilePickButton';
import { type LabelTarget, labelTarget } from '../features/inventory/labelTarget';
import { codeFromQr, hasLiveCamera, scannedPath } from '../lib/camera';
import { type QrCode, type QrSource, readQrPhoto } from '../lib/qrDetector';
import { useQrScan } from '../lib/useQrScan';
import { useProblemMessage } from './ProblemAlert';
import { ScanView, type Still, stillOf } from './ScanView';

type Status = { tone: 'info' | 'error'; text: string };

/** What was found: a label, or a page of this site when it has no `target`. */
interface Found {
  href: string;
  code?: string;
  target?: LabelTarget;
}

/**
 * QR reader of the phone layout: the camera starts at once. On a code of this site (item, location,
 * production item, page or short link) the picture freezes, the code is outlined and what it stands
 * for can be opened; pressing the picture scans again. Without a camera, a photo is read on the
 * phone instead; the code can always be typed. Those two open the page directly.
 */
export function QrReader({ onDone }: { onDone: () => void }) {
  const { t } = useTranslation();
  const navigate = useNavigate();
  const problem = useProblemMessage();
  const videoRef = useRef<HTMLVideoElement>(null);
  const request = useRef<AbortController>(null);
  const [live] = useState(hasLiveCamera);
  const [typed, setTyped] = useState('');
  const [status, setStatus] = useState<Status>();
  const [attempt, setAttempt] = useState(0);
  const [still, setStill] = useState<Still>();
  const [found, setFound] = useState<Found>();
  // Set at once, before the next render: one frame can hold several codes.
  const frozen = useRef(false);
  const camera = useQrScan(videoRef, live, onScan, { attempt, paused: still !== undefined });
  const failed = camera === 'denied' || camera === 'unavailable';

  useEffect(() => () => request.current?.abort(), []);

  function onScan({ text, corners }: QrCode, frame: QrSource) {
    if (frozen.current) return;
    if (!scannedPath(text)) {
      setStatus({ tone: 'error', text: t('ui.scan.foreign') });
      return;
    }
    frozen.current = true;
    setStill(stillOf(frame, corners));
    void look(text).then((result) => result && setFound(result));
  }

  function resume() {
    request.current?.abort();
    frozen.current = false;
    setStill(undefined);
    setFound(undefined);
    setStatus(undefined);
  }

  /** Looks up a text; undefined, with the reason shown, when it leads nowhere. */
  async function look(text: string): Promise<Found | undefined> {
    const code = codeFromQr(text);
    const href = scannedPath(text);
    if (!href) {
      setStatus({ tone: 'error', text: t('ui.scan.foreign') });
      return undefined;
    }
    request.current?.abort();
    if (!code) {
      setStatus(undefined);
      return { href };
    }
    const current = new AbortController();
    request.current = current;
    setStatus({ tone: 'info', text: t('ui.scan.searching', { code }) });
    try {
      const target = await labelTarget(code, current.signal);
      if (current.signal.aborted) return undefined;
      setStatus(undefined);
      return { href: target.href, code, target };
    } catch (err) {
      if (current.signal.aborted) return undefined;
      const unknown = err instanceof ApiError && err.status === 404;
      setStatus({ tone: 'error', text: unknown ? t('ui.scan.unknown', { code }) : problem(err) });
      return undefined;
    }
  }

  function open({ href }: Found) {
    onDone();
    void navigate({ href });
  }

  async function openText(text: string) {
    const result = await look(text);
    if (result) open(result);
  }

  async function onPhoto(file: File | undefined) {
    if (!file) return;
    setStatus({ tone: 'info', text: t('ui.scan.reading') });
    const [text] = await readQrPhoto(file).catch(() => []);
    if (text) await openText(text);
    else setStatus({ tone: 'error', text: t('ui.scan.photoNone') });
  }

  function onSubmit(event: FormEvent) {
    event.preventDefault();
    const code = codeFromQr(typed);
    if (code) {
      resume();
      void openText(code);
    } else setStatus({ tone: 'error', text: t('ui.scan.invalid') });
  }

  let hint = t('ui.scan.aim');
  if (!live) hint = t('ui.scan.noCamera');
  else if (failed) hint = t(`ui.scan.${camera}`);
  else if (camera !== 'live') hint = t('camera.starting');
  const error = status?.tone === 'error';

  return (
    <section aria-label={t('ui.scan.title')} className="flex flex-col gap-3" data-ui>
      {live && !failed && (
        <ScanView videoRef={videoRef} still={still} failed={error} onResume={resume} />
      )}
      {found ? (
        <div role="status" className="flex flex-col gap-3">
          <div className="min-w-0">
            <p className="text-primary text-lg font-semibold break-words">
              {found.target?.name ?? t('ui.scan.page')}
            </p>
            {found.target && (
              <p className="text-tertiary text-sm">
                {t(`ui.scan.kinds.${found.target.kind}`)} · <code>{found.code}</code>
              </p>
            )}
          </div>
          <Button size="lg" className="w-full" onPress={() => open(found)}>
            {t(found.target?.kind === 'loan' ? 'ui.scan.addToLoan' : 'ui.scan.open')}
          </Button>
        </div>
      ) : (
        <p
          role={error ? 'alert' : 'status'}
          className={cx('text-sm', error ? 'text-error-primary' : 'text-tertiary')}
        >
          {status?.text ?? hint}
        </p>
      )}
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
          className="bg-primary text-md text-primary outline-focus-ring ring-primary min-h-11 min-w-0 flex-1 rounded-lg px-3 ring-1 ring-inset focus-visible:outline-2"
        />
        <Button type="submit" size="md" color="secondary" className="min-h-11">
          {t('ui.scan.openCode')}
        </Button>
      </form>
    </section>
  );
}
