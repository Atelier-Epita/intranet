import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import { needsApi } from '../../api/projects';
import {
  NEED_KINDS,
  NEED_STATUSES,
  type Need,
  type NeedInput,
  type NeedKind,
  type NeedStatus,
  type Project,
} from '../../api/projectTypes';
import type { Column } from '../../components/data-table/DataTable';
import { SelectField, TextInput } from '../../components/form/fields';
import { StatusBadge, type StatusTone } from '../../components/StatusBadge';
import { FilterSelect } from '../common/FilterSelect';
import { capable } from './queries';
import { SubTable } from './SubTable';

export interface NeedValues {
  kind: NeedKind;
  description: string;
  quantity: string;
  unit: string;
  status: NeedStatus;
}

/** Validates need form values and builds the input. */
export function needInput(v: NeedValues): { input?: NeedInput; errors: Record<string, string> } {
  const errors: Record<string, string> = {};
  const quantity = Number(v.quantity.replace(',', '.'));
  if (!v.description.trim()) errors.description = 'required';
  if (!Number.isFinite(quantity) || quantity <= 0) errors.quantity = 'invalid';
  if (v.unit.trim().length > 16) errors.unit = 'max';
  if (Object.keys(errors).length > 0) return { errors };
  return {
    errors,
    input: {
      kind: v.kind,
      description: v.description.trim(),
      quantity,
      unit: v.unit.trim() || undefined,
      status: v.status,
    },
  };
}

const valuesOf = (n?: Need): NeedValues => ({
  kind: n?.kind ?? 'material',
  description: n?.description ?? '',
  quantity: n ? String(n.quantity) : '1',
  unit: n?.unit ?? '',
  status: n?.status ?? 'planned',
});

const STATUS_TONES: Record<NeedStatus, StatusTone> = {
  planned: 'gray',
  requested: 'warning',
  ordered: 'blue',
  available: 'success',
};

/** Needs of a project (materials, tools, consumables, products) with their procurement status. */
export function NeedsTab({ project }: { project: Project }) {
  const { t } = useTranslation();
  const [status, setStatus] = useState('');
  const statuses = NEED_STATUSES.map((s) => ({ id: s, label: t(`projects.needStatuses.${s}`) }));

  const columns: Column<Need>[] = [
    {
      id: 'description',
      header: t('projects.needs.description'),
      isRowHeader: true,
      cell: (n) => <span className="break-words whitespace-normal">{n.description}</span>,
    },
    {
      id: 'kind',
      header: t('projects.needs.kind'),
      hideBelow: 'sm',
      cell: (n) => (
        <StatusBadge dot={false} tone="gray">
          {t(`projects.needKinds.${n.kind}`)}
        </StatusBadge>
      ),
    },
    {
      id: 'quantity',
      header: t('projects.needs.quantity'),
      cell: (n) => `${n.quantity} ${n.unit ?? ''}`.trim(),
    },
    {
      id: 'status',
      header: t('projects.fields.status'),
      cell: (n) => (
        <StatusBadge tone={STATUS_TONES[n.status]}>
          {t(`projects.needStatuses.${n.status}`)}
        </StatusBadge>
      ),
    },
  ];

  return (
    <section aria-labelledby="needs-title">
      <SubTable
        project={project}
        kind="needs"
        texts="needs"
        api={needsApi}
        modal="project-need"
        title={t('projects.tabs.needs')}
        titleId="needs-title"
        editable={capable(project, 'edit_needs')}
        columns={columns}
        nameOf={(n) => n.description}
        filters={{ status }}
        valuesOf={valuesOf}
        validate={needInput}
        form={(v, set, errors) => (
          <>
            <SelectField
              label={t('projects.needs.kind')}
              value={v.kind}
              onChange={(kind) => set({ kind: (kind || v.kind) as NeedKind })}
              options={NEED_KINDS.map((k) => ({ id: k, label: t(`projects.needKinds.${k}`) }))}
            />
            <TextInput
              label={t('projects.needs.description')}
              value={v.description}
              onChange={(description) => set({ description })}
              maxLength={500}
              error={errors.description}
              isRequired
            />
            <div className="grid gap-4 @md:grid-cols-2">
              <TextInput
                label={t('projects.needs.quantity')}
                inputMode="decimal"
                value={v.quantity}
                onChange={(quantity) => set({ quantity })}
                error={errors.quantity}
                isRequired
              />
              <TextInput
                label={t('projects.needs.unit')}
                value={v.unit}
                onChange={(unit) => set({ unit })}
                maxLength={16}
                error={errors.unit}
              />
            </div>
            <SelectField
              label={t('projects.fields.status')}
              value={v.status}
              onChange={(s) => set({ status: (s || v.status) as NeedStatus })}
              options={statuses}
              error={errors.status}
            />
          </>
        )}
      >
        <FilterSelect
          label={t('projects.fields.status')}
          className="mb-4 sm:w-56"
          value={status}
          onChange={setStatus}
          options={statuses}
        />
      </SubTable>
    </section>
  );
}
