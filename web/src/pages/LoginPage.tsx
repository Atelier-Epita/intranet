import { useNavigate } from '@tanstack/react-router';
import { Button } from '@ui/base/buttons/button';
import { Input } from '@ui/base/input/input';
import { FeaturedIcon } from '@ui/foundations/featured-icon/featured-icon';
import { LogIn01 } from '@untitledui/icons';
import { type FormEvent, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { devLogin, loginUrl } from '../api/auth';
import type { AuthConfig } from '../api/types';
import { BrandDecoration } from '../components/brand/BrandDecoration';
import { CTA_PRIMARY, PUBLIC_WRAP } from '../layouts/publicStyles';

/** Login page (SSR): single sign-on button, plus a development login when enabled. */
export function LoginPage({ config, redirect }: { config: AuthConfig; redirect: string }) {
  const { t } = useTranslation();
  return (
    <div className={`${PUBLIC_WRAP} relative isolate flex justify-center py-12 sm:py-20`} data-ui>
      <BrandDecoration placement="bottom-left" part="lower" tone="ink" size="md" />
      <BrandDecoration placement="top-right" part="upper" size="md" intensity="soft" />
      <div className="relative z-10 flex w-full max-w-md flex-col gap-6 rounded-2xl bg-primary p-6 shadow-lg ring-1 ring-secondary sm:p-8">
        <div className="flex flex-col items-center gap-4 text-center">
          <FeaturedIcon icon={LogIn01} color="brand" theme="light" size="lg" />
          <h1 className="font-semibold text-display-xs text-primary">{t('login.title')}</h1>
          <p className="text-md text-tertiary">{t('login.lead')}</p>
        </div>
        {config.oidc && (
          <a className={`${CTA_PRIMARY} w-full`} href={loginUrl(redirect)}>
            {t('login.sso')}
          </a>
        )}
        {config.dev_login && <DevLoginForm redirect={redirect} />}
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
      className="flex flex-col gap-4 rounded-xl border border-secondary border-dashed p-4"
      aria-labelledby="dev-login-title"
    >
      <div>
        <h2 id="dev-login-title" className="font-semibold text-md text-primary">
          {t('login.devTitle')}
        </h2>
        <p className="text-sm text-tertiary">{t('login.devHint')}</p>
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
