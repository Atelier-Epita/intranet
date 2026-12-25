import { ShieldTick } from '@untitledui/icons';
import { useTranslation } from 'react-i18next';

/** Notice next to the actions that ask for a second factor (`Sensitive` in `pkg/catalog`). */
export function SensitiveNotice() {
  const { t } = useTranslation();
  return (
    <p
      className="bg-secondary text-tertiary ring-secondary flex items-start gap-2 rounded-lg px-3 py-2 text-sm ring-1"
      role="note"
      data-ui
    >
      <ShieldTick className="text-fg-brand-primary mt-0.5 size-4 shrink-0" aria-hidden="true" />
      <span>{t('common.sensitiveHint')}</span>
    </p>
  );
}
