import { Share07 } from '@untitledui/icons';
import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import { createShortLink } from '../api/shortlinks';
import { toast } from '../components/toast';
import { iconButton } from './styles';

/**
 * Writes `text` to the clipboard. The text is handed over as a promise so that Safari keeps the
 * click's user activation while the link is being created; other browsers fall back to writeText.
 */
async function copyWhenReady(text: Promise<string>): Promise<void> {
  if (typeof ClipboardItem !== 'undefined' && navigator.clipboard?.write) {
    try {
      const blob = text.then((t) => new Blob([t], { type: 'text/plain' }));
      await navigator.clipboard.write([new ClipboardItem({ 'text/plain': blob })]);
      return;
    } catch {
      // Unsupported promise items: retry below with the resolved text.
    }
  }
  await navigator.clipboard.writeText(await text);
}

/** Current page (path, query and fragment): the state a short link brings back. */
function currentPath(): string {
  const { pathname, search, hash } = window.location;
  return pathname + search + hash;
}

export interface ShareButtonProps {
  /** Default "Share this page". */
  label?: string;
  className?: string;
}

/**
 * Shortens the current page, with its filters and its open window, and copies the short link to
 * the clipboard. Shown in the top bar and in the header of the windows named by the URL.
 */
export function ShareButton({ label, className = iconButton }: ShareButtonProps) {
  const { t } = useTranslation();
  const text = label ?? t('share.label');
  const [busy, setBusy] = useState(false);

  async function share() {
    setBusy(true);
    const link = createShortLink(currentPath());
    let copied = true;
    try {
      await copyWhenReady(link.then((l) => l.url));
    } catch {
      copied = false;
    }
    try {
      const { url } = await link;
      if (copied) toast.success(t('share.copied'), { description: url });
      else toast.info(t('share.copyFailed'), { description: url, duration: 15_000 });
    } catch {
      toast.error(t('share.failed'));
    } finally {
      setBusy(false);
    }
  }

  return (
    <button
      type="button"
      className={`${className} disabled:cursor-wait disabled:opacity-60`}
      title={text}
      disabled={busy}
      aria-busy={busy}
      onClick={() => void share()}
    >
      <Share07 className="size-5" aria-hidden="true" />
      <span className="sr-only">{text}</span>
    </button>
  );
}
