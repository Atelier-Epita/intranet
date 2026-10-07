import { useId } from 'react';
import { useTranslation } from 'react-i18next';
import { CopyButton } from './CopyButton';

const APPS = ['google', 'apple', 'thunderbird'] as const;

export interface CalendarSubscribeProps {
  /** ICS feed URL. */
  url: string;
  /** Hides the URL text (personal feeds keep it out of sight). */
  hideUrl?: boolean;
}

/** ICS feed URL with a copy button and subscription steps for common calendar apps. */
export function CalendarSubscribe({ url, hideUrl }: CalendarSubscribeProps) {
  const { t } = useTranslation();
  const id = useId();
  return (
    <div>
      {!hideUrl && (
        <div className="field">
          <label htmlFor={id}>{t('calendar.feedUrl')}</label>
          <input
            id={id}
            className="input"
            readOnly
            value={url}
            onFocus={(e) => e.target.select()}
          />
        </div>
      )}
      <p className="actions">
        <CopyButton value={url} label={t('calendar.copy')} />
      </p>
      <details>
        <summary>{t('calendar.howTo')}</summary>
        <dl className="dl">
          {APPS.map((app) => (
            <div key={app} className="dl-row">
              <dt>{t(`calendar.apps.${app}.name`)}</dt>
              <dd>{t(`calendar.apps.${app}.steps`)}</dd>
            </div>
          ))}
        </dl>
        <p className="muted hint">{t('calendar.refresh')}</p>
      </details>
    </div>
  );
}
