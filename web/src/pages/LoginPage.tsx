import { useNavigate } from '@tanstack/react-router';
import { type FormEvent, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { devLogin, loginUrl } from '../api/auth';
import type { AuthConfig } from '../api/types';
import styles from '../layouts/Public.module.css';
import pageStyles from './LoginPage.module.css';

export function LoginPage({ config, redirect }: { config: AuthConfig; redirect: string }) {
  const { t } = useTranslation();
  return (
    <div className={`container ${styles.page} ${pageStyles.login}`}>
      <h1>{t('login.title')}</h1>
      <p>{t('login.lead')}</p>
      {config.oidc && (
        <p>
          <a className="button button-primary" href={loginUrl(redirect)}>
            {t('login.sso')}
          </a>
        </p>
      )}
      {config.dev_login && <DevLoginForm redirect={redirect} />}
    </div>
  );
}

function DevLoginForm({ redirect }: { redirect: string }) {
  const { t } = useTranslation();
  const navigate = useNavigate();
  const [pending, setPending] = useState(false);
  const [error, setError] = useState(false);

  async function onSubmit(e: FormEvent<HTMLFormElement>) {
    e.preventDefault();
    const form = new FormData(e.currentTarget);
    setPending(true);
    setError(false);
    try {
      await devLogin(String(form.get('username')), String(form.get('password')));
      await navigate({ href: redirect });
    } catch {
      setError(true);
    } finally {
      setPending(false);
    }
  }

  return (
    <section className={pageStyles.dev} aria-labelledby="dev-login-title">
      <h2 id="dev-login-title">{t('login.devTitle')}</h2>
      <p className="muted">{t('login.devHint')}</p>
      <form onSubmit={onSubmit}>
        <div className="field">
          <label htmlFor="dev-username">{t('login.username')}</label>
          <input
            id="dev-username"
            name="username"
            className="input"
            autoComplete="username"
            required
          />
        </div>
        <div className="field">
          <label htmlFor="dev-password">{t('login.password')}</label>
          <input
            id="dev-password"
            name="password"
            type="password"
            className="input"
            autoComplete="current-password"
            required
          />
        </div>
        {error && (
          <p className="alert" role="alert">
            {t('login.error')}
          </p>
        )}
        <button type="submit" className="button" disabled={pending}>
          {pending ? t('login.submitting') : t('login.submit')}
        </button>
      </form>
    </section>
  );
}
