import { Button } from '@ui/base/buttons/button';
import { Eye, EyeOff } from '@untitledui/icons';
import { type ReactNode, useId, useState } from 'react';
import { useTranslation } from 'react-i18next';

export interface SpoilerProps {
  /** Accessible name of the hidden value (e.g. "API key"). */
  label: string;
  children: ReactNode;
  /** Regular text instead of a monospace secret (e.g. a block of personal data). */
  plain?: boolean;
}

/** Hides a sensitive value until explicitly revealed. Content is not rendered while hidden. */
export function Spoiler({ label, children, plain }: SpoilerProps) {
  const { t } = useTranslation();
  const [shown, setShown] = useState(false);
  const id = useId();
  return (
    <div
      className="bg-secondary ring-secondary flex flex-wrap items-center gap-3 rounded-lg px-3 py-2 ring-1"
      data-ui
    >
      <div
        id={id}
        className={
          plain ? 'min-w-0 flex-1 basis-full text-sm' : 'min-w-0 flex-1 font-mono text-sm break-all'
        }
        aria-live="polite"
      >
        {shown ? (
          children
        ) : (
          <span className="text-tertiary tracking-widest" title={t('spoiler.hidden')}>
            <span aria-hidden="true">••••••••</span>
            <span className="sr-only">{t('spoiler.hidden')}</span>
          </span>
        )}
      </div>
      <Button
        color="secondary"
        size="sm"
        iconLeading={shown ? EyeOff : Eye}
        aria-controls={id}
        aria-expanded={shown}
        onPress={() => setShown((s) => !s)}
      >
        {shown ? t('spoiler.hide') : t('spoiler.show')} <span className="sr-only">{label}</span>
      </Button>
    </div>
  );
}
