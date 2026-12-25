import { useQuery } from '@tanstack/react-query';
import { useTranslation } from 'react-i18next';
import { costEntriesApi, projectCosts } from '../../api/projects';
import type { CostEntry, CostEntryInput, Project, ProjectCosts } from '../../api/projectTypes';
import { QueryState } from '../../app/QueryState';
import { type Column, DataTable } from '../../components/data-table/DataTable';
import { DateField } from '../../components/form/DateField';
import { TextInput } from '../../components/form/fields';
import { StatCard } from '../../components/StatCard';
import { formatDate } from '../../lib/dates';
import { formatMoney } from '../../lib/money';
import { capable, parseEuros, projectKeys } from './queries';
import { SubTable } from './SubTable';

export interface CostValues {
  label: string;
  amount: string;
  date: string;
}

/** Validates a manual cost entry and builds the input. */
export function costInput(v: CostValues): {
  input?: CostEntryInput;
  errors: Record<string, string>;
} {
  const errors: Record<string, string> = {};
  const cents = parseEuros(v.amount);
  if (!v.label.trim()) errors.label = 'required';
  if (cents === undefined || cents === 0) errors.amount_cents = 'invalid';
  if (!/^\d{4}-\d{2}-\d{2}$/.test(v.date)) errors.date = 'datetime';
  if (Object.keys(errors).length > 0 || cents === undefined) return { errors };
  return {
    errors,
    input: { label: v.label.trim(), amount_cents: cents, currency: 'EUR', date: v.date },
  };
}

const today = () => new Date().toISOString().slice(0, 10);
const valuesOf = (c?: CostEntry): CostValues => ({
  label: c?.label ?? '',
  amount: c ? (c.amount_cents / 100).toFixed(2) : '',
  date: c?.date ?? today(),
});

/** Aggregated costs (manual entries, inventory consumption, purchases) and manual entries. */
export function CostsTab({ project }: { project: Project }) {
  const { t, i18n } = useTranslation();
  const lang = i18n.language;
  const summary = useQuery({
    queryKey: projectKeys.sub(project.id, 'costs'),
    queryFn: ({ signal }) => projectCosts(project.id, signal),
  });

  const columns: Column<CostEntry>[] = [
    { id: 'label', header: t('projects.costs.label'), isRowHeader: true, cell: (c) => c.label },
    { id: 'date', header: t('projects.costs.date'), cell: (c) => formatDate(c.date, lang) },
    {
      id: 'amount',
      header: t('projects.costs.amount'),
      className: 'text-right tabular-nums',
      cell: (c) => formatMoney(c.amount_cents, lang),
    },
  ];

  return (
    <section aria-labelledby="costs-title" className="flex flex-col gap-6">
      <div>
        <h3 id="costs-title" className="text-md text-primary mb-3 font-semibold">
          {t('projects.tabs.costs')}
        </h3>
        <QueryState query={summary}>{(costs) => <CostSummary costs={costs} />}</QueryState>
      </div>
      <div>
        <SubTable
          project={project}
          kind="cost-entries"
          texts="costs"
          api={costEntriesApi}
          modal="project-cost"
          title={t('projects.costs.entries')}
          titleId="cost-entries-title"
          editable={capable(project, 'update')}
          columns={columns}
          nameOf={(c) => c.label}
          valuesOf={valuesOf}
          validate={costInput}
          form={(v, set, errors) => (
            <>
              <TextInput
                label={t('projects.costs.label')}
                value={v.label}
                onChange={(label) => set({ label })}
                maxLength={200}
                error={errors.label}
                isRequired
              />
              <TextInput
                label={t('projects.costs.amount')}
                hint={t('projects.costs.amountHint')}
                inputMode="decimal"
                value={v.amount}
                onChange={(amount) => set({ amount })}
                error={errors.amount_cents}
                isRequired
              />
              <DateField
                label={t('projects.costs.date')}
                value={v.date}
                onChange={(date) => set({ date })}
                error={errors.date}
                isRequired
              />
            </>
          )}
        />
      </div>
    </section>
  );
}

function CostSummary({ costs }: { costs: ProjectCosts }) {
  const { t, i18n } = useTranslation();
  const money = (c: number) => formatMoney(c, i18n.language);
  const na = t('projects.costs.unavailable');
  return (
    <div className="flex flex-col gap-4">
      <div className="grid grid-cols-1 gap-3 @md:grid-cols-2">
        <StatCard label={t('projects.costs.manual')} value={money(costs.manual.total_cents)} />
        <StatCard
          label={t('projects.costs.inventory')}
          value={costs.inventory.available ? money(costs.inventory.total_cents) : na}
        />
        <StatCard
          label={t('projects.costs.purchases')}
          value={costs.purchases.available ? money(costs.purchases.total_cents) : na}
        />
        <StatCard label={t('projects.costs.total')} value={money(costs.total_cents)} />
      </div>
      {costs.inventory.lines.length > 0 && (
        <DataTable
          label={t('projects.costs.consumption')}
          header={
            <p className="text-primary px-4 pt-4 text-sm font-semibold sm:px-5">
              {t('projects.costs.consumption')}
            </p>
          }
          columns={[
            {
              id: 'item',
              header: t('projects.costs.item'),
              isRowHeader: true,
              cell: (l) => l.name || l.item_id,
            },
            {
              id: 'quantity',
              header: t('projects.needs.quantity'),
              cell: (l) => `${l.quantity} ${l.unit}`,
            },
            {
              id: 'cost',
              header: t('projects.costs.cost'),
              className: 'text-right tabular-nums',
              cell: (l) => (l.cost_cents === undefined ? '—' : money(l.cost_cents)),
            },
          ]}
          rows={costs.inventory.lines}
          getRowId={(l) => l.item_id}
        />
      )}
    </div>
  );
}
