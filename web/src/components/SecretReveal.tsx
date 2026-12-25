import { AlertTriangle } from '@untitledui/icons';
import { useTranslation } from 'react-i18next';
import { CopyButton } from './CopyButton';
import { Spoiler } from './Spoiler';

/** One-time secret (password, API key) behind a spoiler with a copy button and a warning. */
export function SecretReveal({ label, value }: { label: string; value: string }) {
  const { t } = useTranslation();
  return (
    <div className="flex flex-col gap-3" data-ui>
      <p
        className="bg-warning-primary text-warning-primary ring-warning-secondary flex items-start gap-2 rounded-lg px-3 py-2 text-sm font-semibold ring-1"
        role="note"
      >
        <AlertTriangle className="mt-0.5 size-4 shrink-0" aria-hidden="true" />
        {t('secret.once')}
      </p>
      <Spoiler label={label}>
        <code>{value}</code>
      </Spoiler>
      <p>
        <CopyButton value={value} />
      </p>
    </div>
  );
}
