import { useTranslation } from 'react-i18next';
import { publicApiUrl } from '../api/config';
import type { PublicSettings } from '../api/types';

/** Server-rendered glyph outlines, with a spoken alternative and no plain-text mailto link. */
export function PublicContactEmail({ settings }: { settings: PublicSettings }) {
  const { t, i18n } = useTranslation();
  if (!settings.contact_email_image) return null;
  const label = settings.contact_email_alt?.[i18n.language.startsWith('en') ? 'en' : 'fr'];
  return (
    <img
      src={`${publicApiUrl()}/v1/public/settings/contact-email.svg`}
      alt={label ?? t('legal.email')}
      className="inline-block h-6 max-w-full object-contain object-left align-middle dark:invert"
      loading="lazy"
      decoding="async"
    />
  );
}
