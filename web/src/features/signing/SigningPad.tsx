import { Button } from '@ui/base/buttons/button';
import { Copy01, LinkExternal01 } from '@untitledui/icons';
import { useEffect, useId, useState } from 'react';
import { useTranslation } from 'react-i18next';
import type { SigningSession } from '../../api/signingTypes';
import { Tabs, tabPanelProps } from '../../components/Tabs';
import { toast } from '../../components/toast';
import { embedOutcome, embedSigningUrl, signingOrigin } from './signing';

type Mode = 'here' | 'phone';

export interface SigningPadProps {
  session: SigningSession;
  /** Names the tabs and the signing page. */
  label: string;
  /** Explains who scans the QR code. */
  scanHint: string;
  /** The embedded page reported a signature or a refusal. */
  onOutcome: () => void;
  /** Tab shown first; by default the phone on a computer, this device on a phone. */
  initialMode?: Mode;
}

/** Signs a document: embedded Documenso page, or QR code and link for another device. */
export function SigningPad({ session, label, scanHint, onOutcome, initialMode }: SigningPadProps) {
  const { t, i18n } = useTranslation();
  const prefix = useId();
  const [chosen, setChosen] = useState<Mode | null>(initialMode ?? null);
  const [preferred, setPreferred] = useState<Mode>('here');
  useEffect(() => {
    if (window.matchMedia?.('(min-width: 768px)').matches) setPreferred('phone');
  }, []);
  const mode = chosen ?? preferred;

  const origin = signingOrigin(session);
  useEffect(() => {
    const onMessage = (e: MessageEvent) => {
      if (embedOutcome(e, origin)) onOutcome();
    };
    window.addEventListener('message', onMessage);
    return () => window.removeEventListener('message', onMessage);
  }, [origin, onOutcome]);

  return (
    <div className="flex flex-col gap-3">
      <Tabs
        label={label}
        idPrefix={prefix}
        value={mode}
        onChange={setChosen}
        tabs={[
          { key: 'here', label: t('signing.here') },
          { key: 'phone', label: t('signing.phone') },
        ]}
      />
      <div {...tabPanelProps(prefix, mode)} className="outline-hidden">
        {mode === 'here' ? (
          <iframe
            title={label}
            src={embedSigningUrl(session, i18n.language)}
            className="h-[75dvh] min-h-[480px] w-full rounded-xl bg-white ring-1 ring-secondary"
            allow="clipboard-write"
          />
        ) : (
          <PhoneSigning session={session} hint={scanHint} />
        )}
      </div>
    </div>
  );
}

function PhoneSigning({ session, hint }: { session: SigningSession; hint: string }) {
  const { t } = useTranslation();
  const url = session.signing_url;
  return (
    <div className="flex flex-col items-center gap-4 text-center">
      <img
        src={session.qr}
        alt={t('signing.qrAlt')}
        width={256}
        height={256}
        className="size-64 max-w-full rounded-xl bg-white p-2 ring-1 ring-secondary [image-rendering:pixelated]"
      />
      <p className="max-w-sm text-sm">{hint}</p>
      <div className="flex flex-wrap justify-center gap-2">
        <Button
          size="sm"
          color="secondary"
          iconLeading={Copy01}
          onPress={() =>
            void navigator.clipboard?.writeText(url).then(() => toast.success(t('signing.copied')))
          }
        >
          {t('signing.copy')}
        </Button>
        <Button
          size="sm"
          color="secondary"
          iconLeading={LinkExternal01}
          href={url}
          target="_blank"
          rel="noopener noreferrer"
        >
          {t('signing.open')}
        </Button>
      </div>
    </div>
  );
}
