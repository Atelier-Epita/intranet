import { Link, useRouterState } from '@tanstack/react-router';
import { Calendar, Home01, Settings01, UserPlus01 } from '@untitledui/icons';
import { useTranslation } from 'react-i18next';

/** The same destinations on every public page. Wide screens show the poles on the home page. */
const ITEMS = [
  { key: 'home', to: '/', view: undefined, Icon: Home01 },
  { key: 'poles', to: '/', view: 'poles', Icon: Settings01 },
  { key: 'agenda', to: '/events', view: undefined, Icon: Calendar },
  { key: 'join', to: '/recruitment', view: undefined, Icon: UserPlus01 },
] as const;

/** Main navigation: top menu on wide screens, bottom tab bar below (public-nav.css). */
export function PublicNav() {
  const { t } = useTranslation();
  const location = useRouterState({ select: (state) => state.location });
  const view = (location.search as Record<string, unknown> | undefined)?.view;
  const onPoles = location.pathname === '/' && view === 'poles';

  return (
    <nav aria-label={t('nav.label')} className="public-nav">
      <ul>
        {ITEMS.map(({ key, to, view: target, Icon }) => {
          const here = location.pathname === to && (to !== '/' || onPoles === (target === 'poles'));
          return (
            <li key={key} data-item={key}>
              <Link
                to={to}
                search={(target ? { view: target } : {}) as never}
                // The router also marks links it deems active: only on an exact match.
                activeOptions={{ exact: true, includeSearch: true }}
                aria-current={here ? 'page' : undefined}
              >
                <Icon aria-hidden="true" />
                {t(`site.nav.${key}`)}
              </Link>
            </li>
          );
        })}
      </ul>
    </nav>
  );
}
