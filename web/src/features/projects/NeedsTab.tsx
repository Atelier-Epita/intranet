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
import { ProblemAlert } from '../../app/ProblemAlert';
import { type Column, DataTable } from '../../components/data-table/DataTable';
import { EmptyState } from '../../components/EmptyState';
import { SelectField, TextInput } from '../../components/form/fields';
import { StatusBadge, type StatusTone } from '../../components/StatusBadge';
import { useSubForm } from './overlays';
import { capable } from './queries';
import { SectionHeader, SubFormModal, useEditRemoveActions } from './SubFormModal';
import { useSubList } from './useSubList';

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

const ALL = 'all';

/** Needs of a project (materials, tools, consumables, products) with their procurement status. */
export function NeedsTab({ project }: { project: Project }) {
  const { t } = useTranslation();
  const actions = useEditRemoveActions();
  const form = useSubForm('project-need');
  const [status, setStatus] = useState<NeedStatus | ''>('');
  const list = useSubList(project.id, 'needs', needsApi, { status: status || undefined });
  const editable = capable(project, 'edit_needs');
  const items = list.query.data?.items;
  const editing = form.id && form.id !== 'new' ? items?.find((n) => n.id === form.id) : undefined;

  const columns: Column<Need>[] = [
    {
      id: 'description',
      header: t('projects.needs.description'),
      isRowHeader: true,
      cell: (n) => <span className="whitespace-normal break-words">{n.description}</span>,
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
      <SectionHeader
        title={t('projects.tabs.needs')}
        titleId="needs-title"
        addLabel={editable ? t('projects.needs.add') : undefined}
        onAdd={() => form.open({ sub: 'new' })}
      />
      <SelectField
        label={t('projects.fields.status')}
        className="mb-4 sm:w-56"
        value={status || ALL}
        onChange={(s) => setStatus(s === ALL ? '' : (s as NeedStatus))}
        options={[
          { id: ALL, label: t('projects.filters.all') },
          ...NEED_STATUSES.map((s) => ({ id: s, label: t(`projects.needStatuses.${s}`) })),
        ]}
      />
      {list.remove.isError && <ProblemAlert error={list.remove.error} />}
      <DataTable
        label={t('projects.tabs.needs')}
        columns={columns}
        rows={items}
        getRowId={(n) => n.id}
        isLoading={list.query.isPending}
        error={list.query.error}
        onRetry={() => list.query.refetch()}
        empty={<EmptyState compact title={t('projects.needs.empty')} />}
        onRowAction={editable ? (n) => form.open({ sub: n.id }) : undefined}
        rowActions={
          editable
            ? (n) =>
                actions(
                  n.description,
                  () => form.open({ sub: n.id }),
                  () => list.remove.mutate(n.id),
                )
            : undefined
        }
        pagination={list.pager.props(list.query.data?.next_cursor)}
      />
      {editable && form.isOpen && (form.id === 'new' || editing) && (
        <SubFormModal
          key={form.id}
          projectId={project.id}
          kind="needs"
          api={needsApi}
          itemId={editing?.id}
          title={editing ? t('projects.needs.edit') : t('projects.needs.add')}
          initial={valuesOf(editing)}
          validate={needInput}
          onClose={form.close}
        >
          {(v, set, errors) => (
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
              <div className="grid gap-4 sm:grid-cols-2">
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
                options={NEED_STATUSES.map((s) => ({
                  id: s,
                  label: t(`projects.needStatuses.${s}`),
                }))}
                error={errors.status}
              />
            </>
          )}
        </SubFormModal>
      )}
    </section>
  );
}
