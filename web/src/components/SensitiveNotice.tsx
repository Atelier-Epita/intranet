import { ShieldTick } from '@untitledui/icons';
import { useTranslation } from 'react-i18next';

/** Notice next to the actions that ask for a second factor (`Sensitive` in `pkg/catalog`). */
export function SensitiveNotice() {
  const { t } = useTranslation();
  return (
    <p
      className="flex items-start gap-2 rounded-lg bg-secondary px-3 py-2 text-sm text-tertiary ring-1 ring-secondary"
      role="note"
      data-ui
    >
      <ShieldTick className="mt-0.5 size-4 shrink-0 text-fg-brand-primary" aria-hidden="true" />
      <span>{t('common.sensitiveHint')}</span>
    </p>
  );
}
