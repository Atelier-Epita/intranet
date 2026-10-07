import { useTranslation } from 'react-i18next';
import styles from './ComingSoon.module.css';

/** Placeholder page for modules not implemented yet. */
export function ComingSoon({ title }: { title: string }) {
  const { t } = useTranslation();
  return (
    <section className={styles.wrap} aria-labelledby="page-title">
      <h1 id="page-title">{title}</h1>
      <div className={styles.box}>
        <p className={styles.title}>{t('app.comingSoonTitle')}</p>
        <p className="muted">{t('app.comingSoonBody')}</p>
      </div>
    </section>
  );
}
