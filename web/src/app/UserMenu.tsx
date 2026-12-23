import { Link, useNavigate } from '@tanstack/react-router';
import { FileCheck02, LogOut01, User01 } from '@untitledui/icons';
import { useTranslation } from 'react-i18next';
import { setAdminMode } from '../api/adminMode';
import { logout } from '../api/auth';
import type { Me } from '../api/types';
import { LanguageSwitcher, ThemeToggle } from '../components/PrefsControls';
import { Avatar } from '../components/ui/base/avatar/avatar';
import { Toggle } from '../components/ui/base/toggle/toggle';
import { HeaderPopover } from './HeaderPopover';
import { queryClient } from './queryClient';
import { useAdminMode } from './useAdminMode';

const row = 'flex min-h-11 items-center justify-between gap-3 px-4 py-1.5 text-secondary text-sm';
const action =
  'flex min-h-11 w-full cursor-pointer items-center gap-2 px-4 py-2 font-semibold text-secondary text-sm hover:bg-primary_hover';

/** Initials of a display name (avatar fallback). */
export function initials(name: string): string {
  const parts = name.trim().split(/\s+/).filter(Boolean);
  return parts
    .slice(0, 2)
    .map((p) => p.charAt(0).toUpperCase())
    .join('');
}

/** User menu: profile link, language, theme, admin mode (when allowed) and logout. */
export function UserMenu({ me }: { me: Me }) {
  const { t } = useTranslation();
  const navigate = useNavigate();
  const [adminMode, setAdmin] = useAdminMode();

  async function onLogout() {
    try {
      await logout();
    } catch {
      // The session cookie is cleared server side; ignore network failures here.
    }
    setAdminMode(false);
    queryClient.clear();
    await navigate({ to: '/' });
  }

  return (
    <HeaderPopover
      label={t('user.menu')}
      triggerClassName="touch-target relative flex cursor-pointer items-center gap-2 rounded-lg p-1 outline-focus-ring hover:bg-primary_hover focus-visible:outline-2"
      trigger={
        <>
          <Avatar
            size="sm"
            src={me.avatar_url}
            alt=""
            initials={initials(me.display_name)}
            className="bg-brand-100 text-black"
          />
          <span className="hidden max-w-40 truncate font-semibold text-secondary text-sm md:block">
            {me.display_name}
          </span>
          <span className="sr-only">{t('user.menu')}</span>
        </>
      }
    >
      {(close) => (
        <div className="py-2">
          <div className="border-secondary border-b px-4 pt-1 pb-3">
            <p className="truncate font-semibold text-primary text-sm">{me.display_name}</p>
            <p className="truncate text-sm text-tertiary">{me.email}</p>
          </div>
          <Link to="/app/profile" onClick={close} className={`${action} mt-1`}>
            <User01 className="size-4 text-fg-quaternary" aria-hidden="true" />
            {t('user.profile')}
          </Link>
          <Link to="/app/documents" onClick={close} className={action}>
            <FileCheck02 className="size-4 text-fg-quaternary" aria-hidden="true" />
            {t('user.documents')}
          </Link>
          <div className={row}>
            <span>{t('prefs.language')}</span>
            <LanguageSwitcher />
          </div>
          <div className={row}>
            <span>{t('prefs.darkTheme')}</span>
            <ThemeToggle />
          </div>
          {me.can_admin_mode && (
            <div className={row}>
              <Toggle
                size="sm"
                label={t('user.adminMode')}
                isSelected={adminMode}
                onChange={setAdmin}
                className="w-full flex-row-reverse justify-between"
              />
            </div>
          )}
          <div className="mt-1 border-secondary border-t pt-1">
            <button type="button" className={action} onClick={onLogout}>
              <LogOut01 className="size-4 text-fg-quaternary" aria-hidden="true" />
              {t('user.logout')}
            </button>
          </div>
        </div>
      )}
    </HeaderPopover>
  );
}
