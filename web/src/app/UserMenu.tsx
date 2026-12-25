import { useQuery } from '@tanstack/react-query';
import { Link, useNavigate } from '@tanstack/react-router';
import { FileCheck02, LogOut01, User01 } from '@untitledui/icons';
import { useTranslation } from 'react-i18next';
import type { Me } from '../api/types';
import { LanguageSwitcher, ThemeToggle } from '../components/PrefsControls';
import { toast } from '../components/toast';
import { Avatar } from '../components/ui/base/avatar/avatar';
import { Toggle } from '../components/ui/base/toggle/toggle';
import { ownMemberQuery } from '../features/onboarding/queries';
import { useThumbnail } from '../lib/useThumbnail';
import { HeaderPopover } from './HeaderPopover';
import { signOut } from './signOut';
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
  // The photo kept by the intranet, never the one of the login provider.
  const { data: member } = useQuery(ownMemberQuery);
  const photo = useThumbnail(member?.avatar_key ?? '');

  async function onLogout() {
    try {
      await signOut(() => navigate({ to: '/' }));
    } catch {
      toast.error(t('user.logoutFailed'), { description: t('user.logoutFailedHint') });
    }
  }

  return (
    <HeaderPopover
      label={t('user.menu')}
      triggerClassName="touch-target relative flex cursor-pointer items-center gap-2 rounded-lg p-1 outline-focus-ring hover:bg-primary_hover focus-visible:outline-2"
      trigger={
        <>
          <Avatar
            size="sm"
            src={photo.data?.url}
            alt=""
            initials={initials(me.display_name)}
            className="bg-brand-100 text-black"
          />
          <span className="text-secondary hidden max-w-40 truncate text-sm font-semibold md:block">
            {me.display_name}
          </span>
          <span className="sr-only">{t('user.menu')}</span>
        </>
      }
    >
      {(close) => (
        <div className="py-2">
          <div className="border-secondary border-b px-4 pt-1 pb-3">
            <p className="text-primary truncate text-sm font-semibold">{me.display_name}</p>
            <p className="text-tertiary truncate text-sm">{me.email}</p>
          </div>
          <Link to="/app/profile" onClick={close} className={`${action} mt-1`}>
            <User01 className="text-fg-quaternary size-4" aria-hidden="true" />
            {t('user.profile')}
          </Link>
          <Link to="/app/documents" onClick={close} className={action}>
            <FileCheck02 className="text-fg-quaternary size-4" aria-hidden="true" />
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
          <div className="border-secondary mt-1 border-t pt-1">
            <button type="button" className={action} onClick={onLogout}>
              <LogOut01 className="text-fg-quaternary size-4" aria-hidden="true" />
              {t('user.logout')}
            </button>
          </div>
        </div>
      )}
    </HeaderPopover>
  );
}
