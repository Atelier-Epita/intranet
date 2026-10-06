import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { type FormEvent, useId, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { getMember, setMemberStatus, updateMember } from '../../api/members';
import type { Member } from '../../api/memberTypes';
import { ProblemAlert } from '../../app/ProblemAlert';
import { QueryState } from '../../app/QueryState';
import { useSession } from '../../app/SessionContext';
import { Spoiler } from '../../components/Spoiler';
import { formatDate } from '../../lib/dates';
import { serverFieldErrors } from '../../lib/forms';
import { Permissions } from '../../lib/permissions';
import { MemberFormFields } from './MemberFormFields';
import { toPatch, validateMember, valuesOf } from './memberForm';
import { memberKeys, statusLabel, useStatuses } from './queries';

/** Profile tab: public fields, private fields on demand (may require step-up) and edition. */
export function ProfileTab({ member }: { member: Member }) {
  const { t } = useTranslation();
  const { me, can } = useSession();
  const self = me.id === member.id;
  const canUpdate = can(Permissions.membersUpdate);
  const canPrivate = self || can(Permissions.membersReadPrivate);
  const [editing, setEditing] = useState(false);
  // Only observes the cache: the request is sent when the spoiler is opened.
  const privateQuery = useQuery({ ...privateOptions(member.id), enabled: false });

  return (
    <div>
      <dl className="dl">
        <dt>{t('members.fields.first_name')}</dt>
        <dd>{member.first_name}</dd>
        <dt>{t('members.fields.last_name')}</dt>
        <dd>{member.last_name}</dd>
        <dt>{t('members.fields.workspaceEmail')}</dt>
        <dd>{member.workspace_email}</dd>
        <dt>{t('members.fields.pronouns')}</dt>
        <dd>{member.pronouns || '—'}</dd>
        <dt>{t('members.fields.poles')}</dt>
        <dd>{(member.poles ?? []).map((p) => t(`members.poles.${p}`)).join(', ') || '—'}</dd>
        <dt>{t('members.fields.sites')}</dt>
        <dd>{(member.site_ids ?? []).join(', ') || '—'}</dd>
      </dl>
      {canPrivate && (
        <section className="section" aria-labelledby="private-title">
          <h2 id="private-title">{t('members.private.title')}</h2>
          <Spoiler label={t('members.private.title')}>
            <PrivateFields memberId={member.id} />
          </Spoiler>
        </section>
      )}
      {canUpdate && <StatusForm member={member} />}
      {(canUpdate || self) && (
        <section className="section" aria-labelledby="edit-title">
          <h2 id="edit-title">{t('members.edit.title')}</h2>
          {editing ? (
            <EditForm
              member={privateQuery.data ?? member}
              privateLoaded={Boolean(privateQuery.data)}
              mode={canUpdate ? 'admin' : 'self'}
              onDone={() => setEditing(false)}
            />
          ) : (
            <button type="button" className="button" onClick={() => setEditing(true)}>
              {t('members.edit.open')}
            </button>
          )}
        </section>
      )}
    </div>
  );
}

function privateOptions(id: string) {
  return {
    queryKey: memberKeys.sub(id, 'private'),
    queryFn: ({ signal }: { signal: AbortSignal }) => getMember(id, true, signal),
  };
}

/** Private fields; fetched (and audited server side) only once revealed. */
function PrivateFields({ memberId }: { memberId: string }) {
  const { t, i18n } = useTranslation();
  const query = useQuery(privateOptions(memberId));
  return (
    <QueryState query={query}>
      {(m) => (
        <dl className="dl">
          <dt>{t('members.fields.personal_email')}</dt>
          <dd>{m.private?.personal_email || '—'}</dd>
          <dt>{t('members.fields.phone')}</dt>
          <dd>{m.private?.phone || '—'}</dd>
          <dt>{t('members.fields.birth_date')}</dt>
          <dd>{formatDate(m.private?.birth_date, i18n.language) || '—'}</dd>
        </dl>
      )}
    </QueryState>
  );
}

function StatusForm({ member }: { member: Member }) {
  const { t, i18n } = useTranslation();
  const client = useQueryClient();
  const statuses = useStatuses();
  const id = useId();
  const [status, setStatus] = useState(member.status);
  const mutation = useMutation({
    mutationFn: () => setMemberStatus(member.id, status),
    onSuccess: (m) => {
      client.setQueryData(memberKeys.detail(member.id), m);
      void client.invalidateQueries({ queryKey: memberKeys.lists() });
    },
  });
  return (
    <form
      className="toolbar"
      onSubmit={(e) => {
        e.preventDefault();
        mutation.mutate();
      }}
    >
      <div className="field">
        <label htmlFor={`${id}-status`}>{t('members.fields.status')}</label>
        <select
          id={`${id}-status`}
          className="input"
          value={status}
          onChange={(e) => setStatus(e.target.value)}
        >
          {statuses.data?.map((s) => (
            <option key={s.key} value={s.key}>
              {statusLabel(statuses.data, s.key, i18n.language)}
            </option>
          ))}
        </select>
      </div>
      <button
        type="submit"
        className="button"
        disabled={mutation.isPending || status === member.status}
      >
        {t('members.changeStatus')}
      </button>
      {mutation.isError && <ProblemAlert error={mutation.error} />}
    </form>
  );
}

interface EditFormProps {
  member: Member;
  privateLoaded: boolean;
  mode: 'admin' | 'self';
  onDone: () => void;
}

/** Edition form; only changed fields are sent. */
export function EditForm({ member, privateLoaded, mode, onDone }: EditFormProps) {
  const { t } = useTranslation();
  const client = useQueryClient();
  const initial = valuesOf(member);
  const [values, setValues] = useState(initial);
  const [errors, setErrors] = useState<Record<string, string>>({});
  const mutation = useMutation({
    mutationFn: () => updateMember(member.id, toPatch(values, initial, mode, privateLoaded)),
    onSuccess: (m) => {
      client.setQueryData(memberKeys.detail(member.id), { ...m, private: undefined });
      void client.invalidateQueries({ queryKey: memberKeys.all });
      onDone();
    },
    onError: (err) => setErrors(serverFieldErrors(err)),
  });

  function onSubmit(e: FormEvent) {
    e.preventDefault();
    const found = validateMember(values, mode);
    setErrors(found);
    if (Object.keys(found).length === 0) mutation.mutate();
  }

  return (
    <form noValidate onSubmit={onSubmit}>
      {!privateLoaded && <p className="muted">{t('members.edit.privateHint')}</p>}
      <MemberFormFields
        mode={mode}
        values={values}
        onChange={setValues}
        errors={errors}
        showPrivate={privateLoaded}
      />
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
