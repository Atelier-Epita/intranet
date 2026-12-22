import { Link } from '@tanstack/react-router';
import { FeaturedIcon } from '@ui/foundations/featured-icon/featured-icon';
import { AlertCircle, SearchLg } from '@untitledui/icons';
import { useTranslation } from 'react-i18next';

const WRAP = 'mx-auto flex max-w-lg flex-col items-center gap-4 px-4 py-16 text-center';
const ACTION =
  'touch-target relative inline-flex min-h-10 cursor-pointer items-center rounded-lg bg-primary px-4 py-2 font-semibold text-secondary text-sm shadow-xs outline-focus-ring ring-1 ring-primary ring-inset hover:bg-primary_hover focus-visible:outline-2 focus-visible:outline-offset-2';

/** 404 view. */
export function NotFound() {
  const { t } = useTranslation();
  return (
    <main id="main" tabIndex={-1} className={`${WRAP} outline-hidden`} data-ui>
      <FeaturedIcon icon={SearchLg} color="gray" theme="modern" size="lg" />
      <h1 className="font-semibold text-display-xs text-primary">{t('common.notFoundTitle')}</h1>
      <p className="text-md text-tertiary">{t('common.notFoundBody')}</p>
      <Link to="/" className={ACTION}>
        {t('common.backHome')}
      </Link>
    </main>
  );
}

/** Generic error view; never leaks technical details. */
export function ErrorView({ reset }: { reset?: () => void }) {
  const { t } = useTranslation();
  return (
    <div role="alert" className={WRAP} data-ui>
      <FeaturedIcon icon={AlertCircle} color="error" theme="light" size="lg" />
      <h1 className="font-semibold text-display-xs text-primary">{t('common.errorTitle')}</h1>
      <p className="text-md text-tertiary">{t('common.errorBody')}</p>
      {reset && (
        <button type="button" className={ACTION} onClick={reset}>
          {t('common.retry')}
        </button>
      )}
    </div>
  );
}
