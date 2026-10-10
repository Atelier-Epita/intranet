import { Input } from '@ui/base/input/input';
import { CalendarPlus01, ChevronDown } from '@untitledui/icons';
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
  return (
    <div className="flex min-w-0 flex-col gap-3" data-ui>
      {!hideUrl && <Input label={t('calendar.feedUrl')} value={url} isReadOnly />}
      <div className="flex flex-wrap items-center">
        <CopyButton value={url} label={t('calendar.copy')} />
      </div>
      <details className="group rounded-xl ring-1 ring-secondary">
        <summary className="flex cursor-pointer select-none items-center gap-2 rounded-xl px-4 py-3 font-semibold text-secondary text-sm outline-focus-ring hover:bg-primary_hover focus-visible:outline-2">
          <CalendarPlus01 className="size-4 shrink-0" aria-hidden="true" />
          {t('calendar.howTo')}
          <ChevronDown
            className="ml-auto size-4 shrink-0 transition-transform group-open:rotate-180"
            aria-hidden="true"
          />
        </summary>
        <div className="px-4 pb-4">
          <dl className="flex flex-col gap-3">
            {APPS.map((app) => (
              <div key={app}>
                <dt className="font-medium text-primary text-sm">
                  {t(`calendar.apps.${app}.name`)}
                </dt>
                <dd className="text-sm text-tertiary">{t(`calendar.apps.${app}.steps`)}</dd>
              </div>
            ))}
          </dl>
          <p className="mt-3 text-sm text-tertiary">{t('calendar.refresh')}</p>
        </div>
      </details>
    </div>
  );
}
