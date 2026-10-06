import { keepPreviousData, useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { type FormEvent, useState } from 'react';
import { useTranslation } from 'react-i18next';
import {
  createTrainingType,
  deleteTrainingType,
  listTrainingTypes,
  updateTrainingType,
} from '../../api/members';
import type { TrainingType, TrainingTypeInput } from '../../api/memberTypes';
import { ProblemAlert } from '../../app/ProblemAlert';
import { QueryState } from '../../app/QueryState';
import { ConfirmAction } from '../../components/ConfirmAction';
import { Field } from '../../components/Field';
import { Pagination } from '../../components/Pagination';
import { serverFieldErrors } from '../../lib/forms';
import { useCursorPagination } from '../../lib/useCursorPagination';
import { memberKeys, useSites } from '../members/queries';

const EMPTY: TrainingTypeInput = { name: '', description: '', validity_days: 0, site: '' };

/** Training types editor (validity in days, 0 = no expiry). */
export function TrainingTypesPage() {
  const { t } = useTranslation();
  const client = useQueryClient();
  const pager = useCursorPagination();
  const [editing, setEditing] = useState<TrainingType | 'new' | null>(null);
  const query = useQuery({
    queryKey: [...memberKeys.trainingTypes(), 'page', pager.cursor],
    queryFn: ({ signal }) => listTrainingTypes({ cursor: pager.cursor }, signal),
    placeholderData: keepPreviousData,
  });
  const remove = useMutation({
    mutationFn: deleteTrainingType,
    onSuccess: () => client.invalidateQueries({ queryKey: memberKeys.trainingTypes() }),
  });

  return (
    <section aria-labelledby="tt-title">
      <div className="page-header">
        <h2 id="tt-title">{t('admin.sections.trainingTypes')}</h2>
        {!editing && (
          <button type="button" className="button" onClick={() => setEditing('new')}>
            {t('trainingTypes.add')}
          </button>
        )}
      </div>
      {editing && (
        <TrainingTypeForm
          key={editing === 'new' ? 'new' : editing.id}
          type={editing === 'new' ? undefined : editing}
          onDone={() => setEditing(null)}
        />
      )}
      {remove.isError && <ProblemAlert error={remove.error} />}
      <QueryState query={query}>
        {(page) =>
          page.items.length === 0 ? (
            <p className="muted">{t('trainingTypes.empty')}</p>
          ) : (
            <>
              <ul>
                {page.items.map((tt) => (
                  <li key={tt.id}>
                    <strong>{tt.name}</strong>{' '}
                    <span className="muted">
                      {tt.validity_days > 0
                        ? t('trainingTypes.validity', { count: tt.validity_days })
                        : t('trainingTypes.noExpiry')}
                      {tt.site ? ` · ${tt.site}` : ''}
                    </span>{' '}
                    <span className="actions">
                      <button
                        type="button"
                        className="button button-small"
                        onClick={() => setEditing(tt)}
                      >
                        {t('common.edit')}
                      </button>
                      <ConfirmAction
                        danger
                        label={t('common.delete')}
                        message={t('trainingTypes.deleteConfirm', { name: tt.name })}
                        onConfirm={() => remove.mutateAsync(tt.id).catch(() => undefined)}
                      />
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

function TrainingTypeForm({ type, onDone }: { type?: TrainingType; onDone: () => void }) {
  const { t } = useTranslation();
  const client = useQueryClient();
  const sites = useSites();
  const [values, setValues] = useState<TrainingTypeInput>(type ?? EMPTY);
  const [errors, setErrors] = useState<Record<string, string>>({});
  const mutation = useMutation({
    mutationFn: () => {
      const body = { ...values, name: values.name.trim(), site: values.site || undefined };
      return type ? updateTrainingType(type.id, body) : createTrainingType(body);
    },
    onSuccess: () => {
      void client.invalidateQueries({ queryKey: memberKeys.trainingTypes() });
      onDone();
    },
    onError: (err) => setErrors(serverFieldErrors(err)),
  });

  function onSubmit(e: FormEvent) {
    e.preventDefault();
    const found: Record<string, string> = {};
    if (!values.name.trim()) found.name = 'required';
    else if (values.name.trim().length > 96) found.name = 'max';
    if ((values.description ?? '').length > 2000) found.description = 'max';
    if (
      !Number.isInteger(values.validity_days) ||
      values.validity_days < 0 ||
      values.validity_days > 3650
    )
      found.validity_days = 'range';
    setErrors(found);
    if (Object.keys(found).length === 0) mutation.mutate();
  }

  return (
    <form className="section" noValidate onSubmit={onSubmit} aria-label={t('trainingTypes.form')}>
      <div className="form-grid">
        <Field name="name" label={t('trainingTypes.name')} error={errors.name} required>
          {(a11y) => (
            <input
              {...a11y}
              className="input"
              maxLength={96}
              value={values.name}
              onChange={(e) => setValues({ ...values, name: e.target.value })}
            />
          )}
        </Field>
        <Field
          name="validity_days"
          label={t('trainingTypes.validityDays')}
          hint={t('trainingTypes.validityHint')}
          error={errors.validity_days}
        >
          {(a11y) => (
            <input
              {...a11y}
              className="input"
              type="number"
              min={0}
              max={3650}
              step={1}
              value={values.validity_days}
              onChange={(e) => setValues({ ...values, validity_days: Number(e.target.value) })}
            />
          )}
        </Field>
        <Field name="site" label={t('members.fields.site')} error={errors.site}>
          {(a11y) => (
            <select
              {...a11y}
              className="input"
              value={values.site ?? ''}
              onChange={(e) => setValues({ ...values, site: e.target.value })}
            >
              <option value="">{t('trainingTypes.allSites')}</option>
              {sites.data?.map((s) => (
                <option key={s.id} value={s.id}>
                  {s.name}
                </option>
              ))}
            </select>
          )}
        </Field>
      </div>
      <Field name="description" label={t('trainingTypes.description')} error={errors.description}>
        {(a11y) => (
          <textarea
            {...a11y}
            className="input"
            rows={3}
            maxLength={2000}
            value={values.description ?? ''}
            onChange={(e) => setValues({ ...values, description: e.target.value })}
          />
        )}
      </Field>
      {mutation.isError && <ProblemAlert error={mutation.error} />}
      <div className="actions">
        <button type="submit" className="button button-primary" disabled={mutation.isPending}>
          {t('common.save')}
        </button>
        <button type="button" className="button" onClick={onDone}>
          {t('confirm.cancel')}
        </button>
      </div>
    </form>
  );
}
