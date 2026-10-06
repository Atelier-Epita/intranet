import { keepPreviousData, useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { type FormEvent, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { listMemberTrainings, revokeTraining, validateTraining } from '../../api/members';
import { ProblemAlert } from '../../app/ProblemAlert';
import { QueryState } from '../../app/QueryState';
import { useSession } from '../../app/SessionContext';
import { ConfirmAction } from '../../components/ConfirmAction';
import { Field } from '../../components/Field';
import { Pagination } from '../../components/Pagination';
import { formatDate } from '../../lib/dates';
import { pastDate, serverFieldErrors } from '../../lib/forms';
import { Permissions } from '../../lib/permissions';
import { useCursorPagination } from '../../lib/useCursorPagination';
import { memberKeys, useTrainingTypes } from './queries';

/** Training validations (indicative only) with validation and revocation. */
export function TrainingsTab({ memberId }: { memberId: string }) {
  const { t, i18n } = useTranslation();
  const { can } = useSession();
  const client = useQueryClient();
  const pager = useCursorPagination(memberId);
  const key = memberKeys.sub(memberId, 'trainings');
  const query = useQuery({
    queryKey: [...key, pager.cursor],
    queryFn: ({ signal }) => listMemberTrainings(memberId, { cursor: pager.cursor }, signal),
    placeholderData: keepPreviousData,
  });
  const revoke = useMutation({
    mutationFn: (id: string) => revokeTraining(memberId, id),
    onSuccess: () => client.invalidateQueries({ queryKey: key }),
  });
  const canValidate = can(Permissions.trainingsValidate);

  return (
    <>
      <p className="muted">{t('members.trainings.indicative')}</p>
      <QueryState query={query}>
        {(page) =>
          page.items.length === 0 ? (
            <p className="muted">{t('members.trainings.empty')}</p>
          ) : (
            <>
              <ul>
                {page.items.map((v) => (
                  <li key={v.id}>
                    <strong>{v.training_name}</strong>{' '}
                    <span className={v.active ? 'badge' : 'badge badge-danger'}>
                      {v.active ? t('members.trainings.active') : t('members.trainings.inactive')}
                    </span>{' '}
                    {t('members.trainings.validatedOn', {
                      date: formatDate(v.validated_at, i18n.language),
                    })}
                    {v.expires_at &&
                      ` · ${t('members.trainings.expiresOn', { date: formatDate(v.expires_at, i18n.language) })}`}{' '}
                    {canValidate && v.active && (
                      <ConfirmAction
                        label={t('members.trainings.revoke')}
                        message={t('members.trainings.revokeConfirm', { name: v.training_name })}
                        onConfirm={() => revoke.mutateAsync(v.id).catch(() => undefined)}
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
      {revoke.isError && <ProblemAlert error={revoke.error} />}
      {canValidate && <ValidateForm memberId={memberId} />}
    </>
  );
}

function ValidateForm({ memberId }: { memberId: string }) {
  const { t } = useTranslation();
  const client = useQueryClient();
  const types = useTrainingTypes();
  const [training, setTraining] = useState('');
  const [date, setDate] = useState('');
  const [errors, setErrors] = useState<Record<string, string>>({});
  const mutation = useMutation({
    mutationFn: () =>
      validateTraining(
        memberId,
        training,
        date ? new Date(`${date}T12:00:00Z`).toISOString() : undefined,
      ),
    onSuccess: () => {
      setTraining('');
      setDate('');
      void client.invalidateQueries({ queryKey: memberKeys.sub(memberId, 'trainings') });
    },
    onError: (err) => setErrors(serverFieldErrors(err)),
  });

  function onSubmit(e: FormEvent) {
    e.preventDefault();
    const found: Record<string, string> = {};
    if (!training) found.training_id = 'required';
    const dateError = date && new Date(`${date}T00:00:00Z`) > new Date() ? 'past' : pastDate(date);
    if (dateError) found.validated_at = dateError;
    setErrors(found);
    if (Object.keys(found).length === 0) mutation.mutate();
  }

  return (
    <form className="section" noValidate onSubmit={onSubmit}>
      <h2>{t('members.trainings.validate')}</h2>
      <div className="form-grid">
        <Field
          name="training_id"
          label={t('members.trainings.type')}
          error={errors.training_id}
          required
        >
          {(a11y) => (
            <select
              {...a11y}
              className="input"
              value={training}
              onChange={(e) => setTraining(e.target.value)}
            >
              <option value="">{t('members.bulk.choose')}</option>
              {types.data?.map((tt) => (
                <option key={tt.id} value={tt.id}>
                  {tt.name}
                </option>
              ))}
            </select>
          )}
        </Field>
        <Field
          name="validated_at"
          label={t('members.trainings.date')}
          hint={t('members.trainings.dateHint')}
          error={errors.validated_at}
        >
          {(a11y) => (
            <input
              {...a11y}
              className="input"
              type="date"
              value={date}
              onChange={(e) => setDate(e.target.value)}
            />
          )}
        </Field>
      </div>
      {mutation.isError && <ProblemAlert error={mutation.error} />}
      <button type="submit" className="button" disabled={mutation.isPending}>
        {t('members.trainings.validate')}
      </button>
    </form>
  );
}
