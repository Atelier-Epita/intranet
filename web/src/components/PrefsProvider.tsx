import { useRouter } from '@tanstack/react-router';
import { createContext, type ReactNode, useCallback, useContext, useMemo, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { ensureI18n, loadedParts } from '../i18n/lazy';
import { type Lang, type Theme, writePrefCookie } from '../lib/cookies';

interface PrefsValue {
  lang: Lang;
  theme: Theme;
  setLang: (lang: Lang) => void;
  setTheme: (theme: Theme) => void;
}

const PrefsContext = createContext<PrefsValue | null>(null);

/** Holds language and theme, persisted in cookies so SSR renders the same output. */
export function PrefsProvider({
  initialTheme,
  children,
}: {
  initialTheme: Theme;
  children: ReactNode;
}) {
  const { i18n } = useTranslation();
  const router = useRouter();
  const [theme, setThemeState] = useState<Theme>(initialTheme);
  const [lang, setLangState] = useState<Lang>((i18n.resolvedLanguage ?? i18n.language) as Lang);

  const setLang = useCallback(
    (next: Lang) => {
      writePrefCookie('lang', next);
      document.documentElement.lang = next;
      const parts = loadedParts(i18n);
      // Lazy instances fetch the new language's strings first so the page never shows raw keys.
      const ready = parts.length ? ensureI18n(i18n, next, ...parts) : Promise.resolve();
      // Re-run route `head` functions so the document title follows the language.
      void ready
        .then(() => i18n.changeLanguage(next))
        .then(() => {
          setLangState(next);
          return router.invalidate();
        });
    },
    [i18n, router],
  );

  const setTheme = useCallback((next: Theme) => {
    writePrefCookie('theme', next);
    setThemeState(next);
    document.documentElement.dataset.theme = next;
  }, []);

  const value = useMemo(
    () => ({ lang, theme, setLang, setTheme }),
    [lang, theme, setLang, setTheme],
  );
  return <PrefsContext.Provider value={value}>{children}</PrefsContext.Provider>;
}

/** Current theme, `light` outside a provider (isolated component tests). */
export function usePrefsTheme(): Theme {
  return useContext(PrefsContext)?.theme ?? 'light';
}

/** Changes the language; undefined outside a provider (isolated component tests). */
export function useSetLang(): PrefsValue['setLang'] | undefined {
  return useContext(PrefsContext)?.setLang;
}

export function usePrefs(): PrefsValue {
  const value = useContext(PrefsContext);
  if (!value) throw new Error('usePrefs must be used inside PrefsProvider');
  return value;
}
