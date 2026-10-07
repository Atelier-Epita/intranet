import { type FormEvent, useId, useState } from 'react';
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
import { QueryState } from '../../app/QueryState';
import { ConfirmAction } from '../../components/ConfirmAction';
import { Field } from '../../components/Field';
import { Pagination } from '../../components/Pagination';
import { capable } from './queries';
import { useSubList } from './useSubList';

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

export interface NeedValues {
  kind: NeedKind;
  description: string;
  quantity: string;
  unit: string;
  status: NeedStatus;
}

const valuesOf = (n?: Need): NeedValues => ({
  kind: n?.kind ?? 'materiau',
  description: n?.description ?? '',
  quantity: n ? String(n.quantity) : '1',
  unit: n?.unit ?? '',
  status: n?.status ?? 'a_prevoir',
});

/** Needs of a project (materials, tools, consumables, products) with their procurement status. */
export function NeedsTab({ project }: { project: Project }) {
  const { t } = useTranslation();
  const id = useId();
  const [status, setStatus] = useState<NeedStatus | ''>('');
  const list = useSubList(project.id, 'needs', needsApi, { status: status || undefined });
  const editable = capable(project, 'edit_needs');
  const editingNeed = list.query.data?.items.find((n) => n.id === list.editing);

  return (
    <section aria-labelledby="needs-title">
      <div className="page-header">
        <h2 id="needs-title">{t('projects.tabs.needs')}</h2>
        {editable && list.editing === null && (
          <button type="button" className="button" onClick={() => list.edit('new')}>
            {t('projects.needs.add')}
          </button>
        )}
      </div>
      <div className="field">
        <label htmlFor={`${id}-status`}>{t('projects.fields.status')}</label>
        <select
          id={`${id}-status`}
          className="input"
          value={status}
          onChange={(e) => setStatus(e.target.value as NeedStatus)}
        >
          <option value="">{t('projects.filters.all')}</option>
          {NEED_STATUSES.map((s) => (
            <option key={s} value={s}>
              {t(`projects.needStatuses.${s}`)}
            </option>
          ))}
        </select>
      </div>
      {list.editing !== null && (
        <NeedForm
          key={list.editing}
          initial={valuesOf(editingNeed)}
          errors={list.errors}
          pending={list.save.isPending}
          error={list.save.error}
          onCancel={() => list.edit(null)}
          onSubmit={(input) => list.save.mutate({ id: editingNeed?.id, input })}
          onInvalid={list.setErrors}
        />
      )}
      {list.remove.isError && <ProblemAlert error={list.remove.error} />}
      <QueryState query={list.query}>
        {(page) =>
          page.items.length === 0 ? (
            <p className="muted">{t('projects.needs.empty')}</p>
          ) : (
            <>
              <ul className="list-plain">
                {page.items.map((n) => (
                  <li key={n.id}>
                    <span>
                      <span className="badge">{t(`projects.needKinds.${n.kind}`)}</span>{' '}
                      {n.description}{' '}
                      <span className="muted">
                        {n.quantity} {n.unit}
                      </span>
                    </span>
                    <span className="actions">
                      <span className="badge">{t(`projects.needStatuses.${n.status}`)}</span>
                      {editable && (
                        <>
                          <button
                            type="button"
                            className="button button-small"
                            aria-label={t('projects.editOne', { name: n.description })}
                            onClick={() => list.edit(n.id)}
                          >
                            {t('common.edit')}
                          </button>
                          <ConfirmAction
                            danger
                            label={t('common.remove')}
                            message={t('projects.removeConfirm', { name: n.description })}
                            onConfirm={() => list.remove.mutateAsync(n.id)}
                          />
                        </>
                      )}
                    </span>
                  </li>
                ))}
              </ul>
              <Pagination {...list.pager.props(page.next_cursor)} />
            </>
          )
        }
      </QueryState>
    </section>
  );
}

interface NeedFormProps {
  initial: NeedValues;
  errors: Record<string, string>;
  pending: boolean;
  error: unknown;
  onSubmit: (input: NeedInput) => void;
  onInvalid: (errors: Record<string, string>) => void;
  onCancel: () => void;
}

function NeedForm({
  initial,
  errors,
  pending,
  error,
  onSubmit,
  onInvalid,
  onCancel,
}: NeedFormProps) {
  const { t } = useTranslation();
  const [v, setV] = useState(initial);
  const set = <K extends keyof NeedValues>(key: K, value: NeedValues[K]) =>
    setV({ ...v, [key]: value });
  function submit(e: FormEvent) {
    e.preventDefault();
    const { input, errors: found } = needInput(v);
    if (input) onSubmit(input);
    else onInvalid(found);
  }
  return (
    <form noValidate onSubmit={submit} className="section form-grid">
      <Field name="kind" label={t('projects.needs.kind')}>
        {(a11y) => (
          <select
            {...a11y}
            className="input"
            value={v.kind}
            onChange={(e) => set('kind', e.target.value as NeedKind)}
          >
            {NEED_KINDS.map((k) => (
              <option key={k} value={k}>
                {t(`projects.needKinds.${k}`)}
              </option>
            ))}
          </select>
        )}
      </Field>
      <Field
        name="description"
        label={t('projects.needs.description')}
        error={errors.description}
        required
      >
        {(a11y) => (
          <input
            {...a11y}
            className="input"
            maxLength={500}
            value={v.description}
            onChange={(e) => set('description', e.target.value)}
          />
        )}
      </Field>
      <Field name="quantity" label={t('projects.needs.quantity')} error={errors.quantity} required>
        {(a11y) => (
          <input
            {...a11y}
            className="input"
            inputMode="decimal"
            value={v.quantity}
            onChange={(e) => set('quantity', e.target.value)}
          />
        )}
      </Field>
      <Field name="unit" label={t('projects.needs.unit')} error={errors.unit}>
        {(a11y) => (
          <input
            {...a11y}
            className="input"
            maxLength={16}
            value={v.unit}
            onChange={(e) => set('unit', e.target.value)}
          />
        )}
      </Field>
      <Field name="status" label={t('projects.fields.status')} error={errors.status}>
        {(a11y) => (
          <select
            {...a11y}
            className="input"
            value={v.status}
            onChange={(e) => set('status', e.target.value as NeedStatus)}
          >
            {NEED_STATUSES.map((s) => (
              <option key={s} value={s}>
                {t(`projects.needStatuses.${s}`)}
              </option>
            ))}
          </select>
        )}
      </Field>
      {error ? <ProblemAlert error={error} /> : null}
      <div className="actions">
        <button type="submit" className="button button-primary" disabled={pending}>
          {t('common.save')}
        </button>
        <button type="button" className="button" onClick={onCancel}>
          {t('confirm.cancel')}
        </button>
      </div>
    </form>
  );
}
