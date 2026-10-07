import { keepPreviousData, useQuery } from '@tanstack/react-query';
import { Link } from '@tanstack/react-router';
import { useId, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { listProjects } from '../../api/projects';
import { PROJECT_STATUSES, type ProjectFilters, type ProjectStatus } from '../../api/projectTypes';
import { QueryState } from '../../app/QueryState';
import { useSession } from '../../app/SessionContext';
import { useAdminMode } from '../../app/useAdminMode';
import { NarrowSearch } from '../../components/NarrowSearch';
import { Pagination } from '../../components/Pagination';
import { formatDateTime } from '../../lib/dates';
import { Permissions } from '../../lib/permissions';
import { useCursorPagination } from '../../lib/useCursorPagination';
import { useDebouncedValue } from '../../lib/useDebouncedValue';
import { useSites } from '../members/queries';
import { projectKeys, projectStatusClass } from './queries';

const PAGE_SIZE = 25;

/** Projects visible to the caller: mine / all, status, site, tag and search filters. */
export function ProjectsPage() {
  const { t, i18n } = useTranslation();
  const { can } = useSession();
  const [adminMode] = useAdminMode();
  const sites = useSites();
  const id = useId();
  const [mine, setMine] = useState(true);
  const [status, setStatus] = useState<ProjectStatus | ''>('');
  const [site, setSite] = useState('');
  const [tag, setTag] = useState('');
  const [search, setSearch] = useState('');
  const debounced = useDebouncedValue(search.trim(), 300);
  const debouncedTag = useDebouncedValue(tag.trim(), 300);

  const filters: ProjectFilters = {
    mine: mine || undefined,
    status: status || undefined,
    site: site || undefined,
    tag: debouncedTag || undefined,
    q: debounced.length >= 2 ? debounced : undefined,
  };
  const pager = useCursorPagination(JSON.stringify(filters));
  const query = useQuery({
    queryKey: [...projectKeys.lists(), filters, pager.cursor, adminMode],
    queryFn: ({ signal }) =>
      listProjects({ ...filters, cursor: pager.cursor, limit: PAGE_SIZE }, signal),
    placeholderData: keepPreviousData,
  });
  const siteName = (sid: string) => sites.data?.find((s) => s.id === sid)?.name ?? sid;

  return (
    <section aria-labelledby="projects-title">
      <div className="page-header">
        <h1 id="projects-title">{t('projects.title')}</h1>
        {can(Permissions.projectsCreate) && (
          <Link to="/app/projets/nouveau" className="button button-primary">
            {t('projects.create')}
          </Link>
        )}
      </div>
      <fieldset className="tabs scope-toggle">
        <legend className="visually-hidden">{t('projects.scope.label')}</legend>
        {(['mine', 'all'] as const).map((s) => (
          <button
            key={s}
            type="button"
            className="tab-link button-reset"
            aria-pressed={mine === (s === 'mine')}
            onClick={() => setMine(s === 'mine')}
          >
            {t(`projects.scope.${s}`)}
          </button>
        ))}
      </fieldset>
      <div className="toolbar">
        <NarrowSearch
          value={search}
          onChange={setSearch}
          label={t('projects.searchLabel')}
          placeholder={t('projects.searchPlaceholder')}
          count={query.data?.items.length}
        />
        <div className="field">
          <label htmlFor={`${id}-status`}>{t('projects.fields.status')}</label>
          <select
            id={`${id}-status`}
            className="input"
            value={status}
            onChange={(e) => setStatus(e.target.value as ProjectStatus)}
          >
            <option value="">{t('projects.filters.all')}</option>
            {PROJECT_STATUSES.map((s) => (
              <option key={s} value={s}>
                {t(`projects.statuses.${s}`)}
              </option>
            ))}
          </select>
        </div>
        <div className="field">
          <label htmlFor={`${id}-site`}>{t('projects.fields.site')}</label>
          <select
            id={`${id}-site`}
            className="input"
            value={site}
            onChange={(e) => setSite(e.target.value)}
          >
            <option value="">{t('projects.filters.all')}</option>
            {sites.data?.map((s) => (
              <option key={s.id} value={s.id}>
                {s.name}
              </option>
            ))}
          </select>
        </div>
        <div className="field">
          <label htmlFor={`${id}-tag`}>{t('projects.fields.tag')}</label>
          <input
            id={`${id}-tag`}
            className="input"
            value={tag}
            onChange={(e) => setTag(e.target.value)}
          />
        </div>
      </div>
      <QueryState query={query} lines={6}>
        {(page) =>
          page.items.length === 0 ? (
            <p className="muted">{t('projects.empty')}</p>
          ) : (
            <>
              <ul className="list-plain">
                {page.items.map((p) => (
                  <li key={p.id}>
                    <span>
                      <Link to="/app/projets/$projectId" params={{ projectId: p.id }}>
                        {p.name}
                      </Link>{' '}
                      <span className="muted">
                        {siteName(p.site_id)} ·{' '}
                        {t('projects.list.updated', {
                          date: formatDateTime(p.updated_at, i18n.language),
                        })}
                      </span>{' '}
                      {p.tags.map((tg) => (
                        <span key={tg} className="badge">
                          {tg}
                        </span>
                      ))}
                    </span>
                    <span className={projectStatusClass(p.status)}>
                      {t(`projects.statuses.${p.status}`)}
                    </span>
                  </li>
                ))}
              </ul>
              <Pagination {...pager.props(page.next_cursor)} />
            </>
          )
        }
      </QueryState>
    </section>
  );
}
