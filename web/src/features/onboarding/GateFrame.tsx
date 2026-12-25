import type { ReactNode } from 'react';
import { useTranslation } from 'react-i18next';
import { useSession } from '../../app/SessionContext';
import { UserMenu } from '../../app/UserMenu';
import { Logo } from '../../components/Logo';

/** Whole-page frame of the steps shown before the private app: logo and user menu only. */
export function GateFrame({ children }: { children: ReactNode }) {
  const { t } = useTranslation();
  const { me } = useSession();
  return (
    <div className="paper flex min-h-dvh flex-col">
      <header
        className="h-topbar border-secondary bg-primary flex items-center justify-between border-b px-4 sm:px-6"
        data-ui
      >
        <Logo className="block h-auto w-28" title={t('common.logoAlt')} />
        <UserMenu me={me} />
      </header>
      <main id="main" tabIndex={-1} className="w-full flex-1 px-4 py-8 outline-hidden sm:px-6">
        {children}
      </main>
    </div>
  );
}
