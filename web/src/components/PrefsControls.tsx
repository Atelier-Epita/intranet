import { Moon01, Sun } from '@untitledui/icons';
import { useId } from 'react';
import { useTranslation } from 'react-i18next';
import { LANGS, type Lang } from '../lib/cookies';
import { LanguageFlag } from './LanguageFlag';
import { usePrefs } from './PrefsProvider';
import { cx } from './ui/utils/cx';

/** Language selector (native select: accessible, keyboard friendly and SSR safe). */
export function LanguageSwitcher({ className }: { className?: string }) {
  const { t } = useTranslation();
  const { lang, setLang } = usePrefs();
  const id = useId();
  return (
    <div className={cx('relative', className)}>
      <LanguageFlag
        lang={lang}
        className="pointer-events-none absolute top-1/2 left-2.5 z-10 -translate-y-1/2"
      />
      <label htmlFor={id} className="sr-only">
        {t('prefs.language')}
      </label>
      <select
        id={id}
        className="h-9 pointer-coarse:h-11 cursor-pointer rounded bg-paper pr-2.5 pl-10 text-ink text-sm outline-focus-ring ring-1 ring-paper-line ring-inset hover:ring-ink focus-visible:outline-2"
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
  const Icon = dark ? Moon01 : Sun;
  return (
    <button
      type="button"
      className={cx(
        'touch-target relative inline-flex size-9 cursor-pointer items-center justify-center rounded bg-paper text-ink outline-focus-ring ring-1 ring-paper-line ring-inset hover:ring-ink focus-visible:outline-2',
        className,
      )}
      aria-pressed={dark}
      onClick={() => setTheme(dark ? 'light' : 'dark')}
    >
      <Icon className="size-5" aria-hidden="true" />
      <span className="sr-only">{t('prefs.darkTheme')}</span>
    </button>
  );
}
