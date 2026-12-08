import { Link } from '@tanstack/react-router';
import { Menu02, QrCode01 } from '@untitledui/icons';
import { useState } from 'react';
import { Button } from 'react-aria-components';
import { useTranslation } from 'react-i18next';
import { type ModuleKey, NAV_ICONS, type NavItem, visibleNavItems } from './nav';
import { QuickSheet } from './QuickSheet';

/** Modules worth a permanent slot on a phone, most used first. */
const PREFERRED: readonly ModuleKey[] = ['borrowing', 'orders', 'inventory', 'events', 'projects'];

const slot =
  'flex min-h-16 w-full cursor-pointer flex-col items-center justify-center gap-1 border-transparent border-t-3 px-0.5 font-bold text-secondary text-xs outline-offset-[-3px] aria-[current=page]:border-brand-500 aria-[current=page]:bg-primary_hover aria-[current=page]:text-primary';

/** Bottom bar of the phone layout: home, two modules, the quick hub and the full menu. */
export function MobileBar({
  can,
  menuOpen,
  onMenu,
}: {
  can: (permission?: string) => boolean;
  menuOpen: boolean;
  onMenu: () => void;
}) {
  const { t } = useTranslation();
  const [acting, setActing] = useState(false);
  const items = visibleNavItems(can);
  const [first, second] = PREFERRED.flatMap((key) => items.filter((item) => item.key === key));
  const home = items[0];

  const link = (item: NavItem | undefined) => {
    if (!item) return <li className="flex-1" aria-hidden="true" />;
    const Icon = NAV_ICONS[item.key];
    return (
      <li className="min-w-0 flex-1">
        <Link
          to={item.to}
          activeOptions={{ exact: item.to === '/app' }}
          activeProps={{ 'aria-current': 'page' }}
          className={slot}
        >
          <Icon className="size-6" aria-hidden="true" />
          <span className="max-w-full truncate">
            {item.key === 'dashboard' ? t('site.nav.home') : t(`app.modules.${item.key}`)}
          </span>
        </Link>
      </li>
    );
  };

  return (
    <>
      <nav
        aria-label={t('ui.mobile.bar')}
        className="fixed inset-x-0 bottom-0 z-30 border-secondary border-t bg-primary pb-[env(safe-area-inset-bottom)] lg:hidden"
        data-ui
      >
        <ul className="flex items-stretch">
          {link(home)}
          {link(first)}
          <li className="flex min-w-0 flex-1 justify-center">
            <Button
              onPress={() => setActing(true)}
              className="-mt-5 flex size-16 cursor-pointer items-center justify-center rounded-full bg-brand-500 text-black shadow-lg outline-focus-ring ring-4 ring-bg-primary focus-visible:outline-3"
              aria-label={t('ui.mobile.act')}
            >
              <QrCode01 className="size-8" aria-hidden="true" />
            </Button>
          </li>
          {link(second)}
          <li className="min-w-0 flex-1">
            <Button className={slot} onPress={onMenu} aria-expanded={menuOpen}>
              <Menu02 className="size-6" aria-hidden="true" />
              <span aria-hidden="true">{t('ui.mobile.menu')}</span>
              <span className="sr-only">{t('common.openMenu')}</span>
            </Button>
          </li>
        </ul>
      </nav>
      <QuickSheet can={can} isOpen={acting} onOpenChange={setActing} />
    </>
  );
}
