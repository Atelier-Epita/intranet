import { keepPreviousData, useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { type FormEvent, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { createMandate, deleteMandate, listMandates } from '../../api/members';
import { ProblemAlert } from '../../app/ProblemAlert';
import { QueryState } from '../../app/QueryState';
import { useSession } from '../../app/SessionContext';
import { ConfirmAction } from '../../components/ConfirmAction';
import { Field } from '../../components/Field';
import { Pagination } from '../../components/Pagination';
import { formatDate } from '../../lib/dates';
import { serverFieldErrors } from '../../lib/forms';
import { Permissions } from '../../lib/permissions';
import { useCursorPagination } from '../../lib/useCursorPagination';
import { memberKeys } from './queries';

/** Bureau mandates of a member. */
export function MandatesTab({ memberId }: { memberId: string }) {
  const { t, i18n } = useTranslation();
  const { can } = useSession();
  const client = useQueryClient();
  const pager = useCursorPagination(memberId);
  const key = memberKeys.sub(memberId, 'mandates');
  const query = useQuery({
    queryKey: [...key, pager.cursor],
    queryFn: ({ signal }) => listMandates(memberId, { cursor: pager.cursor }, signal),
    placeholderData: keepPreviousData,
  });
  const remove = useMutation({
    mutationFn: (id: string) => deleteMandate(memberId, id),
    onSuccess: () => client.invalidateQueries({ queryKey: key }),
  });
  const canEdit = can(Permissions.membersUpdate);

  return (
    <>
      <QueryState query={query}>
        {(page) =>
          page.items.length === 0 ? (
            <p className="muted">{t('members.mandates.empty')}</p>
          ) : (
            <>
              <ul>
                {page.items.map((m) => (
                  <li key={m.id}>
                    <strong>{m.position}</strong>{' '}
                    {m.ends_on
                      ? t('members.terms.range', {
                          from: formatDate(m.starts_on, i18n.language),
                          to: formatDate(m.ends_on, i18n.language),
                        })
                      : t('members.mandates.since', {
                          from: formatDate(m.starts_on, i18n.language),
                        })}{' '}
                    {canEdit && (
                      <ConfirmAction
                        label={t('common.delete')}
                        message={t('members.mandates.deleteConfirm', { position: m.position })}
                        onConfirm={() => remove.mutateAsync(m.id).catch(() => undefined)}
                      />
                    )}
                  </li>
                ))}
              </ul>
              <Pagination {...pager.props(page.next_cursor)} />
            </>
          )
        }
      </QueryState>
      {remove.isError && <ProblemAlert error={remove.error} />}
      {canEdit && <MandateForm memberId={memberId} />}
    </>
  );
}

function MandateForm({ memberId }: { memberId: string }) {
  const { t } = useTranslation();
  const client = useQueryClient();
  const [values, setValues] = useState({ position: '', starts_on: '', ends_on: '' });
  const [errors, setErrors] = useState<Record<string, string>>({});
  const mutation = useMutation({
    mutationFn: () =>
      createMandate(memberId, {
        position: values.position.trim(),
        starts_on: values.starts_on,
        ends_on: values.ends_on || undefined,
      }),
    onSuccess: () => {
      setValues({ position: '', starts_on: '', ends_on: '' });
      void client.invalidateQueries({ queryKey: memberKeys.sub(memberId, 'mandates') });
    },
    onError: (err) => setErrors(serverFieldErrors(err)),
  });

  function onSubmit(e: FormEvent) {
    e.preventDefault();
    const found: Record<string, string> = {};
    if (!values.position.trim()) found.position = 'required';
    else if (values.position.trim().length > 64) found.position = 'max';
    if (!values.starts_on) found.starts_on = 'required';
    if (values.ends_on && values.ends_on < values.starts_on) found.ends_on = 'gtefield';
    setErrors(found);
    if (Object.keys(found).length === 0) mutation.mutate();
  }

  const input = (name: keyof typeof values, type: string) => (
    <Field
      name={name}
      label={t(`members.mandates.${name}`)}
      error={errors[name]}
      required={name !== 'ends_on'}
    >
      {(a11y) => (
        <input
          {...a11y}
          className="input"
          type={type}
          maxLength={type === 'text' ? 64 : undefined}
          value={values[name]}
          onChange={(e) => setValues({ ...values, [name]: e.target.value })}
        />
      )}
    </Field>
  );

  return (
    <form className="section" noValidate onSubmit={onSubmit}>
      <h2>{t('members.mandates.add')}</h2>
      <div className="form-grid">
        {input('position', 'text')}
        {input('starts_on', 'date')}
        {input('ends_on', 'date')}
      </div>
      {mutation.isError && <ProblemAlert error={mutation.error} />}
      <button type="submit" className="button" disabled={mutation.isPending}>
        {t('members.mandates.add')}
      </button>
    </form>
  );
}
