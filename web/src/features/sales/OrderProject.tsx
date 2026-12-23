import { useQuery } from '@tanstack/react-query';
import { Link } from '@tanstack/react-router';
import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import { listProjectPresets } from '../../api/projects';
import type { ProjectPreset } from '../../api/projectTypes';
import { createOrderProject } from '../../api/sales';
import type { Order } from '../../api/salesTypes';
import { useSession } from '../../app/SessionContext';
import { FormModal } from '../../components/form/FormModal';
import { SelectField } from '../../components/form/fields';
import { useFormSave } from '../../components/form/useFormSave';
import { PanelSection } from '../../components/PanelSection';
import { ProgressBar } from '../../components/ProgressBar';
import { formatDateTime } from '../../lib/dates';
import { Permissions as P } from '../../lib/permissions';

/** Production of an order, followed from its project (which stays the reference). */
export function OrderProduction({ order }: { order: Order }) {
  const { t, i18n } = useTranslation();
  const { can } = useSession();
  if (!order.project_id) return null;
  const p = order.production;
  const counts = p
    ? ([
        ['waiting', p.waiting],
        ['in_progress', p.in_progress],
        ['blocked', p.blocked ?? 0],
        ['open_tasks', p.open_tasks ?? 0],
        ['failed', p.failed],
      ] as const)
    : [];
  return (
    <PanelSection title={t('sales.project.title')}>
      <div className="flex flex-col gap-2 text-sm">
        {p && (p.items > 0 || (p.open_tasks ?? 0) > 0) ? (
          <>
            <div className="flex items-center gap-3 tabular-nums">
              <ProgressBar
                className="flex-1"
                percent={p.percent}
                label={t('sales.project.progress')}
              />
              <span className="font-medium text-primary">{p.percent} %</span>
            </div>
            <p className="flex flex-wrap gap-x-4 gap-y-1 text-secondary">
              <span>{t('sales.project.done', { done: p.done, items: p.items })}</span>
              {counts
                .filter(([, count]) => count > 0)
                .map(([key, count]) => (
                  <span
                    key={key}
                    className={
                      key === 'failed' || key === 'blocked' ? 'text-error-primary' : undefined
                    }
                  >
                    {t(`sales.project.counts.${key}`, { count })}
                  </span>
                ))}
            </p>
            <p className="text-tertiary text-xs">
              {t('sales.project.updated', { date: formatDateTime(p.updated_at, i18n.language) })}
            </p>
          </>
        ) : (
          <p className="text-tertiary">{t('sales.project.nothing')}</p>
        )}
        {(can(P.projectsRead) || can(P.projectItemRead)) && (
          <Link
            to="/app/projects"
            search={{ panel: 'project', id: order.project_id, tab: 'production' }}
            className="inline-flex min-h-9 items-center self-start rounded font-semibold text-brand-secondary outline-focus-ring hover:underline focus-visible:outline-2"
          >
            {t('sales.project.open')}
          </Link>
        )}
      </div>
    </PanelSection>
  );
}

/** Presets made for sales first, in their display order. */
export const sortPresets = (presets: readonly ProjectPreset[]) =>
  presets.toSorted(
    (a, b) =>
      Number(b.purpose === 'sales') - Number(a.purpose === 'sales') || a.position - b.position,
  );

/** Creation of the project of an order from a preset. */
export function ProjectDialog({
  order,
  onClose,
  onDone,
}: {
  order: Order;
  onClose: () => void;
  onDone: (order: Order) => void;
}) {
  const { t } = useTranslation();
  const [picked, setPicked] = useState<string>();
  const query = useQuery({
    queryKey: ['projects', 'presets', 'sales-order'],
    queryFn: ({ signal }) => listProjectPresets({ limit: 100 }, signal),
    retry: false,
  });
  const presets = sortPresets(query.data?.items ?? []);
  const sales = presets.filter((p) => p.purpose === 'sales');
  const preset = picked ?? (sales.find((p) => p.is_default) ?? sales[0])?.id ?? '';
  const form = useFormSave({
    validate: () => ({ input: preset }),
    save: (id) => createOrderProject(order.id, id || undefined),
    success: t('sales.project.created'),
    onSaved: (saved) => {
      onDone(saved);
      onClose();
    },
  });
  return (
    <FormModal
      onClose={onClose}
      title={t('sales.project.create')}
      description={t('sales.project.createHint')}
      submitLabel={t('sales.project.create')}
      size="sm"
      {...form.modal}
    >
      {presets.length > 0 ? (
        <SelectField
          label={t('sales.project.preset')}
          hint={presets.find((p) => p.id === preset)?.description}
          value={preset}
          error={form.errors.preset_id}
          onChange={setPicked}
          options={presets.map((p) => ({ id: p.id, label: p.name }))}
        />
      ) : (
        <p className="text-sm text-tertiary" aria-busy={query.isPending}>
          {t(query.isPending ? 'common.loading' : 'sales.project.defaultPreset')}
        </p>
      )}
    </FormModal>
  );
}
