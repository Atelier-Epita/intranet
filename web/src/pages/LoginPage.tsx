import { useNavigate } from '@tanstack/react-router';
import { Button } from '@ui/base/buttons/button';
import { Input } from '@ui/base/input/input';
import { ArrowUpRight } from '@untitledui/icons';
import { type FormEvent, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { devLogin, loginUrl } from '../api/auth';
import type { AuthConfig } from '../api/types';
import { StoolPlan } from '../features/site/StoolPlan';
import { CTA_PRIMARY, EYEBROW, PUBLIC_WRAP } from '../layouts/publicStyles';

/** Login page (SSR): single sign-on button, plus a development login when enabled. */
export function LoginPage({ config, redirect }: { config: AuthConfig; redirect: string }) {
  const { t } = useTranslation();
  return (
    <div
      className={`${PUBLIC_WRAP} grid items-center gap-10 py-10 sm:py-16 lg:grid-cols-[1fr_0.9fr] lg:gap-16`}
      data-ui
    >
      <div className="flex w-full max-w-md flex-col gap-6 justify-self-center border border-paper-line bg-paper p-6 sm:p-8 lg:justify-self-start">
        <div className="flex flex-col gap-4">
          <p className={`${EYEBROW} paper-mark text-ink-muted`}>{t('site.loginEyebrow')}</p>
          <h1 className="font-bold text-[2rem] text-ink leading-[1.1] tracking-[-0.035em]">
            {t('login.title')}
          </h1>
          <p className="text-ink-muted text-md">{t('login.lead')}</p>
        </div>
        {config.oidc && (
          <a className={`${CTA_PRIMARY} w-full`} href={loginUrl(redirect)}>
            {t('login.sso')} <ArrowUpRight aria-hidden="true" />
          </a>
        )}
        {config.dev_login && <DevLoginForm redirect={redirect} />}
      </div>
      <div className="max-lg:hidden">
        <StoolPlan />
      </div>
    </div>
  );
}

function DevLoginForm({ redirect }: { redirect: string }) {
  const { t } = useTranslation();
  const navigate = useNavigate();
  const [pending, setPending] = useState(false);
  const [error, setError] = useState(false);
  const [username, setUsername] = useState('');
  const [password, setPassword] = useState('');

  async function onSubmit(e: FormEvent<HTMLFormElement>) {
    e.preventDefault();
    setPending(true);
    setError(false);
    try {
      await devLogin(username, password);
      await navigate({ href: redirect });
    } catch {
      setError(true);
    } finally {
      setPending(false);
    }
  }

  return (
    <section
      className="flex flex-col gap-4 border border-paper-line border-dashed p-4"
      aria-labelledby="dev-login-title"
    >
      <div>
        <h2 id="dev-login-title" className="font-bold text-ink text-md">
          {t('login.devTitle')}
        </h2>
        <p className="text-ink-muted text-sm">{t('login.devHint')}</p>
      </div>
      <form onSubmit={onSubmit} className="flex flex-col gap-4">
        <Input
          label={t('login.username')}
          name="username"
          autoComplete="username"
          isRequired
          value={username}
          onChange={setUsername}
        />
        <Input
          label={t('login.password')}
          name="password"
          type="password"
          autoComplete="current-password"
          isRequired
          value={password}
          onChange={setPassword}
        />
        {error && (
          <p role="alert" className="text-error-primary text-sm">
            {t('login.error')}
          </p>
        )}
        <Button type="submit" color="secondary" isLoading={pending} showTextWhileLoading>
          {pending ? t('login.submitting') : t('login.submit')}
        </Button>
      </form>
    </section>
  );
}
