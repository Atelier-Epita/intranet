import { Link } from '@tanstack/react-router';
import { useTranslation } from 'react-i18next';

/** 404 view. */
export function NotFound() {
  const { t } = useTranslation();
  return (
    <main id="main" tabIndex={-1} className="container" style={{ paddingBlock: 'var(--space-7)' }}>
      <h1>{t('common.notFoundTitle')}</h1>
      <p>{t('common.notFoundBody')}</p>
      <Link to="/">{t('common.backHome')}</Link>
    </main>
  );
}

/** Generic error view; never leaks technical details. */
export function ErrorView({ reset }: { reset?: () => void }) {
  const { t } = useTranslation();
  return (
    <div role="alert" className="container" style={{ paddingBlock: 'var(--space-7)' }}>
      <h1>{t('common.errorTitle')}</h1>
      <p>{t('common.errorBody')}</p>
      {reset && (
        <button type="button" className="button" onClick={reset}>
          {t('common.retry')}
        </button>
      )}
    </div>
  );
}
