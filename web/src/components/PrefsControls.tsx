import { useId } from 'react';
import { useTranslation } from 'react-i18next';
import { LANGS, type Lang } from '../lib/cookies';
import styles from './PrefsControls.module.css';
import { usePrefs } from './PrefsProvider';

/** Language selector (native select: accessible and keyboard friendly). */
export function LanguageSwitcher({ className }: { className?: string }) {
  const { t } = useTranslation();
  const { lang, setLang } = usePrefs();
  const id = useId();
  return (
    <div className={`${styles.lang} ${className ?? ''}`}>
      <label htmlFor={id} className="visually-hidden">
        {t('prefs.language')}
      </label>
      <select
        id={id}
        className={styles.select}
        value={lang}
        onChange={(e) => setLang(e.target.value as Lang)}
      >
        {LANGS.map((l) => (
          <option key={l} value={l} lang={l}>
            {t(`prefs.${l}`)}
          </option>
        ))}
      </select>
    </div>
  );
}

/** Light / dark theme toggle button. */
export function ThemeToggle({ className }: { className?: string }) {
  const { t } = useTranslation();
  const { theme, setTheme } = usePrefs();
  const dark = theme === 'dark';
  return (
    <button
      type="button"
      className={`${styles.toggle} ${className ?? ''}`}
      aria-pressed={dark}
      onClick={() => setTheme(dark ? 'light' : 'dark')}
    >
      <span aria-hidden="true">{dark ? '☾' : '☀'}</span>
      <span className="visually-hidden">{t('prefs.darkTheme')}</span>
    </button>
  );
}
