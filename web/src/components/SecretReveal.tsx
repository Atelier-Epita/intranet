import { useTranslation } from 'react-i18next';
import { CopyButton } from './CopyButton';
import { Spoiler } from './Spoiler';

/** One-time secret (password, API key) behind a spoiler with a copy button and a warning. */
export function SecretReveal({ label, value }: { label: string; value: string }) {
  const { t } = useTranslation();
  return (
    <div className="secret">
      <p className="warning" role="note">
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
