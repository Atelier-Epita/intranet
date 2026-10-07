import { keepPreviousData, useQuery } from '@tanstack/react-query';
import { Link } from '@tanstack/react-router';
import { useTranslation } from 'react-i18next';
import { listItems } from '../../api/inventory';
import type { Project } from '../../api/projectTypes';
import { QueryState } from '../../app/QueryState';
import { useSession } from '../../app/SessionContext';
import { Pagination } from '../../components/Pagination';
import { Permissions } from '../../lib/permissions';
import { useCursorPagination } from '../../lib/useCursorPagination';

/** Inventory items owned by a project (`project_id`). */
export function InventoryTab({ project }: { project: Project }) {
  const { t } = useTranslation();
  const { can } = useSession();
  const pager = useCursorPagination(project.id);
  const allowed = can(Permissions.inventoryRead);
  const query = useQuery({
    queryKey: ['inventory', 'list', 'project', project.id, pager.cursor],
    queryFn: ({ signal }) =>
      listItems({ project: project.id, cursor: pager.cursor, limit: 25 }, signal),
    placeholderData: keepPreviousData,
    enabled: allowed,
  });
  if (!allowed) return <p className="muted">{t('problem.forbidden')}</p>;
  return (
    <section aria-labelledby="project-items-title">
      <div className="page-header">
        <h2 id="project-items-title">{t('projects.tabs.inventory')}</h2>
        {can(Permissions.inventoryCreate) && (
          <Link to="/app/inventaire/nouveau" className="button">
            {t('projects.inventory.add')}
          </Link>
        )}
      </div>
      <QueryState query={query}>
        {(page) =>
          page.items.length === 0 ? (
            <p className="muted">{t('projects.inventory.empty')}</p>
          ) : (
            <>
              <ul className="list-plain">
                {page.items.map((item) => (
                  <li key={item.id}>
                    <span>
                      <Link to="/app/inventaire/$itemId" params={{ itemId: item.id }}>
                        {item.name}
                      </Link>{' '}
                      {item.short_code && <code className="muted">{item.short_code}</code>}
                    </span>
                    <span className="badge">{t(`inventory.statuses.${item.status}`)}</span>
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
