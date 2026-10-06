import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { type FormEvent, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { createStatus, deleteStatus, listStatuses, updateStatus } from '../../api/members';
import type { Status, StatusInput } from '../../api/memberTypes';
import { ProblemAlert } from '../../app/ProblemAlert';
import { QueryState } from '../../app/QueryState';
import { ConfirmAction } from '../../components/ConfirmAction';
import { Field } from '../../components/Field';
import { Pagination } from '../../components/Pagination';
import { PATTERNS, serverFieldErrors } from '../../lib/forms';
import { useCursorPagination } from '../../lib/useCursorPagination';
import { memberKeys } from '../members/queries';

const EMPTY: StatusInput = { key: '', label: '', label_en: '', auto_renew: true, position: 0 };

/** Membership statuses editor (key immutable, delete only when unused). */
export function StatusesPage() {
  const { t, i18n } = useTranslation();
  const client = useQueryClient();
  const pager = useCursorPagination();
  const [editing, setEditing] = useState<Status | 'new' | null>(null);
  const query = useQuery({
    queryKey: [...memberKeys.statuses(), 'page', pager.cursor],
    queryFn: ({ signal }) => listStatuses({ cursor: pager.cursor, limit: 50 }, signal),
  });
  const remove = useMutation({
    mutationFn: deleteStatus,
    onSuccess: () => client.invalidateQueries({ queryKey: memberKeys.statuses() }),
  });

  return (
    <section aria-labelledby="statuses-title">
      <div className="page-header">
        <h2 id="statuses-title">{t('admin.sections.statuses')}</h2>
        {!editing && (
          <button type="button" className="button" onClick={() => setEditing('new')}>
            {t('statuses.add')}
          </button>
        )}
      </div>
      {editing && (
        <StatusForm
          key={editing === 'new' ? 'new' : editing.id}
          status={editing === 'new' ? undefined : editing}
          onDone={() => setEditing(null)}
        />
      )}
      {remove.isError && <ProblemAlert error={remove.error} />}
      <QueryState query={query}>
        {(page) => (
          <>
            <div className="table-wrap">
              <table className="table">
                <thead>
                  <tr>
                    <th scope="col">{t('statuses.key')}</th>
                    <th scope="col">{t('statuses.label')}</th>
                    <th scope="col">{t('statuses.autoRenew')}</th>
                    <th scope="col">{t('statuses.position')}</th>
                    <th scope="col">{t('common.actions')}</th>
                  </tr>
                </thead>
                <tbody>
                  {[...page.items]
                    .sort((a, b) => a.position - b.position)
                    .map((s) => (
                      <tr key={s.id}>
                        <td>
                          <code>{s.key}</code>
                        </td>
                        <td>{i18n.language === 'en' && s.label_en ? s.label_en : s.label}</td>
                        <td>{s.auto_renew ? t('members.import.yes') : t('members.import.no')}</td>
                        <td>{s.position}</td>
                        <td className="actions">
                          <button
                            type="button"
                            className="button button-small"
                            onClick={() => setEditing(s)}
                          >
                            {t('common.edit')}
                          </button>
                          <ConfirmAction
                            danger
                            label={t('common.delete')}
                            message={t('statuses.deleteConfirm', { key: s.key })}
                            onConfirm={() => remove.mutateAsync(s.id).catch(() => undefined)}
                          />
                        </td>
                      </tr>
                    ))}
                </tbody>
              </table>
            </div>
            <Pagination {...pager.props(page.next_cursor)} />
          </>
        )}
      </QueryState>
    </section>
  );
}

function StatusForm({ status, onDone }: { status?: Status; onDone: () => void }) {
  const { t } = useTranslation();
  const client = useQueryClient();
  const [values, setValues] = useState<StatusInput>(status ?? EMPTY);
  const [errors, setErrors] = useState<Record<string, string>>({});
  const mutation = useMutation({
    mutationFn: () => {
      const body = { ...values, label: values.label.trim(), label_en: values.label_en?.trim() };
      if (!status) return createStatus(body);
      const { key: _key, ...patch } = body;
      return updateStatus(status.id, patch);
    },
    onSuccess: () => {
      void client.invalidateQueries({ queryKey: memberKeys.statuses() });
      onDone();
    },
    onError: (err) => setErrors(serverFieldErrors(err)),
  });

  function onSubmit(e: FormEvent) {
    e.preventDefault();
    const found: Record<string, string> = {};
    if (!status && !PATTERNS.statusKey.test(values.key)) found.key = 'format';
    if (!values.label.trim()) found.label = 'required';
    setErrors(found);
    if (Object.keys(found).length === 0) mutation.mutate();
  }

  return (
    <form className="section" noValidate onSubmit={onSubmit} aria-label={t('statuses.form')}>
      <div className="form-grid">
        <Field
          name="key"
          label={t('statuses.key')}
          hint={t('statuses.keyHint')}
          error={errors.key}
          required
        >
          {(a11y) => (
            <input
              {...a11y}
              className="input"
              maxLength={32}
              disabled={Boolean(status)}
              value={values.key}
              onChange={(e) => setValues({ ...values, key: e.target.value })}
            />
          )}
        </Field>
        <Field name="label" label={t('statuses.labelFr')} error={errors.label} required>
          {(a11y) => (
            <input
              {...a11y}
              className="input"
              value={values.label}
              onChange={(e) => setValues({ ...values, label: e.target.value })}
            />
          )}
        </Field>
        <Field name="label_en" label={t('statuses.labelEn')} error={errors.label_en}>
          {(a11y) => (
            <input
              {...a11y}
              className="input"
              value={values.label_en ?? ''}
              onChange={(e) => setValues({ ...values, label_en: e.target.value })}
            />
          )}
        </Field>
        <Field name="position" label={t('statuses.position')} error={errors.position}>
          {(a11y) => (
            <input
              {...a11y}
              className="input"
              type="number"
              step={1}
              value={values.position}
              onChange={(e) => setValues({ ...values, position: Number(e.target.value) || 0 })}
            />
          )}
        </Field>
      </div>
      <div className="checks field">
        <label>
          <input
            type="checkbox"
            checked={values.auto_renew}
            onChange={(e) => setValues({ ...values, auto_renew: e.target.checked })}
          />
          {t('statuses.autoRenewHint')}
        </label>
      </div>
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
