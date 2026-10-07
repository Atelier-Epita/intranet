import { keepPreviousData, useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { useId, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { deleteBudget, listBudgets } from '../../api/financeOps';
import type { Budget } from '../../api/financeOpsTypes';
import { ProblemAlert } from '../../app/ProblemAlert';
import { QueryState } from '../../app/QueryState';
import { useSession } from '../../app/SessionContext';
import { ConfirmAction } from '../../components/ConfirmAction';
import { Pagination } from '../../components/Pagination';
import { Permissions } from '../../lib/permissions';
import { useCursorPagination } from '../../lib/useCursorPagination';
import { useSites } from '../members/queries';
import { ProjectPicker } from '../projects/ProjectPicker';
import { capable } from './access';
import { BudgetBar } from './BudgetBar';
import { BudgetForm } from './BudgetForm';
import { SiteSelect } from './common';
import styles from './Finance.module.css';
import { currentYear, financeKeys, PAGE_SIZE } from './queries';

/** Site and project budgets of a fiscal year with their consumption. */
export function BudgetsPage({ project }: { project?: string } = {}) {
  const { t } = useTranslation();
  const { can } = useSession();
  const id = useId();
  const [site, setSite] = useState('');
  const [projectId, setProjectId] = useState(project ?? '');
  const [year, setYear] = useState(String(currentYear()));
  const [editing, setEditing] = useState<string | null>(null);
  const filters = {
    site: site || undefined,
    project: projectId || undefined,
    year: /^\d{4}$/.test(year) ? Number(year) : undefined,
  };
  const pager = useCursorPagination(JSON.stringify(filters));
  const query = useQuery({
    queryKey: [...financeKeys.list('budgets'), filters, pager.cursor],
    queryFn: ({ signal }) =>
      listBudgets({ ...filters, cursor: pager.cursor, limit: PAGE_SIZE }, signal),
    placeholderData: keepPreviousData,
  });
  const manage = can(Permissions.budgetManage);
  return (
    <section aria-labelledby={`${id}-title`}>
      <div className="page-header">
        <h2 id={`${id}-title`}>{t('finance.sections.budgets')}</h2>
        {manage && editing === null && (
          <button type="button" className="button button-primary" onClick={() => setEditing('new')}>
            {t('finance.budgets.new')}
          </button>
        )}
      </div>
      {editing === 'new' && <BudgetForm onDone={() => setEditing(null)} />}
      <div className="toolbar">
        <SiteSelect value={site} onChange={setSite} emptyLabel={t('finance.all')} />
        {!project && (
          <div className="field">
            <label htmlFor={`${id}-project`}>{t('finance.fields.project')}</label>
            <ProjectPicker id={`${id}-project`} value={projectId} onChange={setProjectId} />
          </div>
        )}
        <div className="field">
          <label htmlFor={`${id}-year`}>{t('finance.fields.year')}</label>
          <input
            id={`${id}-year`}
            className="input"
            inputMode="numeric"
            maxLength={4}
            value={year}
            onChange={(e) => setYear(e.target.value)}
          />
        </div>
      </div>
      <QueryState query={query} lines={4}>
        {(page) =>
          page.items.length === 0 ? (
            <p className="muted">{t('finance.budgets.empty')}</p>
          ) : (
            <>
              <ul className="list-plain">
                {page.items.map((b) => (
                  <li key={b.id} className={styles.stack}>
                    {editing === b.id ? (
                      <BudgetForm budget={b} onDone={() => setEditing(null)} />
                    ) : (
                      <BudgetItem budget={b} manage={manage} onEdit={() => setEditing(b.id)} />
                    )}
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

function BudgetItem({
  budget,
  manage,
  onEdit,
}: {
  budget: Budget;
  manage: boolean;
  onEdit: () => void;
}) {
  const { t } = useTranslation();
  const client = useQueryClient();
  const sites = useSites();
  const remove = useMutation({
    mutationFn: () => deleteBudget(budget.id),
    onSuccess: () => client.invalidateQueries({ queryKey: financeKeys.list('budgets') }),
  });
  const siteName = sites.data?.find((s) => s.id === budget.site_id)?.name ?? budget.site_id;
  return (
    <>
      <div className="page-header">
        <h3>
          {budget.name}{' '}
          <span className="muted hint">
            {siteName} · {budget.fiscal_year}
            {budget.project_id ? ` · ${t('finance.budgets.projectBudget')}` : ''}
          </span>
        </h3>
        {(capable(budget, 'edit', manage) || capable(budget, 'delete', manage)) && (
          <span className="actions">
            {capable(budget, 'edit', manage) && (
              <button type="button" className="button button-small" onClick={onEdit}>
                {t('common.edit')}
              </button>
            )}
            {capable(budget, 'delete', manage) && (
              <ConfirmAction
                danger
                label={t('common.delete')}
                message={t('finance.budgets.deleteConfirm', { name: budget.name })}
                onConfirm={() => remove.mutateAsync()}
              />
            )}
          </span>
        )}
      </div>
      <BudgetBar budget={budget} />
      {remove.isError && <ProblemAlert error={remove.error} />}
    </>
  );
}
