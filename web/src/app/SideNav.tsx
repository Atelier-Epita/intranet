import { Link } from '@tanstack/react-router';
import { useTranslation } from 'react-i18next';
import { Logo } from '../components/Logo';
import { NAV_ICONS, type ModuleKey, visibleNavItems } from './nav';

interface SideNavProps {
  can: (permission?: string) => boolean;
  id: string;
  onNavigate?: () => void;
}

const GROUPS: readonly { key: 'workspace' | 'resources' | 'management'; items: readonly ModuleKey[] }[] = [
  { key: 'workspace', items: ['dashboard', 'events', 'projects'] },
  { key: 'resources', items: ['inventory', 'borrowing', 'devices'] },
  { key: 'management', items: ['members', 'finance', 'admin'] },
];

/** Permission-aware navigation grouped by workflow. Active links stay rectangular. */
export function SideNav({ can, id, onNavigate }: SideNavProps) {
  const { t } = useTranslation();
  const visible = visibleNavItems(can);

  return (
    <div className="atelier-sidebar flex h-full flex-col bg-neutral-950 text-neutral-200" data-ui>
      <Link
        to="/app"
        activeOptions={{ exact: true }}
        className="atelier-sidebar-brand flex h-topbar shrink-0 items-center justify-center px-12 py-1.5 outline-offset-[-2px]"
        aria-label={t('app.modules.dashboard')}
        onClick={onNavigate}
      >
        <Logo className="block h-auto max-h-full w-32 max-w-full" title={t('common.logoAlt')} />
      </Link>
      <nav id={id} aria-label={t('app.navLabel')} className="flex-1 overflow-y-auto px-2 py-4">
        {GROUPS.map((group) => {
          const items = visible.filter((item) => group.items.includes(item.key));
          if (items.length === 0) return null;
          return (
            <div key={group.key} className="mb-5 last:mb-0">
              <p className="px-3 pb-2 pt-1 font-semibold text-[0.6875rem] uppercase tracking-[0.12em] text-neutral-400">
                {t(`dashboard.navigation.${group.key}`)}
              </p>
              <ul className="flex flex-col gap-0.5">
                {items.map((item) => {
                  const Icon = NAV_ICONS[item.key];
                  return (
                    <li key={item.key}>
                      <Link
                        to={item.to}
                        activeOptions={{ exact: item.to === '/app' }}
                        activeProps={{ 'aria-current': 'page' }}
                        onClick={onNavigate}
                        className="flex min-h-11 items-center gap-3 border-transparent border-l-[3px] px-3 py-2.5 font-medium text-sm outline-offset-[-2px] transition-colors hover:bg-white/5 hover:text-white aria-[current=page]:border-brand-500 aria-[current=page]:bg-white/10 aria-[current=page]:font-semibold aria-[current=page]:text-white"
                      >
                        <Icon className="size-5 shrink-0 text-neutral-400" aria-hidden="true" />
                        <span className="truncate">{t(`app.modules.${item.key}`)}</span>
                      </Link>
                    </li>
                  );
                })}
              </ul>
            </div>
          );
        })}
      </nav>
    </div>
  );
}
