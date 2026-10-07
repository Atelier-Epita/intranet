import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { Link, useNavigate } from '@tanstack/react-router';
import { type FormEvent, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { createParty, deleteParty, getParty, updateParty } from '../../api/finance';
import { PARTY_KINDS, type Party, type PartyRole } from '../../api/financeTypes';
import { ProblemAlert } from '../../app/ProblemAlert';
import { QueryState } from '../../app/QueryState';
import { useSession } from '../../app/SessionContext';
import { ConfirmAction } from '../../components/ConfirmAction';
import { Field } from '../../components/Field';
import { serverFieldErrors } from '../../lib/forms';
import { Permissions } from '../../lib/permissions';
import { type PartyValues, partyInput, partyValues } from './partyForm';
import { financeKeys } from './queries';
import { UserLinkPicker } from './UserLinkPicker';

const PATHS = { customers: '/app/finances/clients', suppliers: '/app/finances/fournisseurs' };
const PERMS = {
  customers: { update: Permissions.customerUpdate, delete: Permissions.customerDelete },
  suppliers: { update: Permissions.supplierUpdate, delete: Permissions.supplierDelete },
};

/** Creation (no `id`) or edition of a customer or supplier. */
export function PartyFormPage({ party: role, id }: { party: PartyRole; id?: string }) {
  const { t } = useTranslation();
  const query = useQuery({
    queryKey: financeKeys.detail(role, id ?? ''),
    queryFn: ({ signal }) => getParty(role, id ?? '', signal),
    enabled: Boolean(id),
  });
  return (
    <section aria-labelledby="party-title">
      <p>
        <Link to={PATHS[role]}>{t('finance.backToList')}</Link>
      </p>
      {id ? (
        <QueryState query={query}>{(p) => <PartyForm partyRole={role} party={p} />}</QueryState>
      ) : (
        <PartyForm partyRole={role} />
      )}
    </section>
  );
}

function PartyForm({ partyRole: role, party }: { partyRole: PartyRole; party?: Party }) {
  const { t } = useTranslation();
  const { can } = useSession();
  const client = useQueryClient();
  const navigate = useNavigate();
  const [v, setV] = useState<PartyValues>(() => partyValues(party));
  const [errors, setErrors] = useState<Record<string, string>>({});
  const set = (key: keyof PartyValues, value: string) => setV((cur) => ({ ...cur, [key]: value }));
  const editable = !party || can(PERMS[role].update);
  const done = () => client.invalidateQueries({ queryKey: ['finance', role] });
  const save = useMutation({
    mutationFn: (input: NonNullable<ReturnType<typeof partyInput>['input']>) =>
      party ? updateParty(role, party.id, input) : createParty(role, input),
    onSuccess: async () => {
      await done();
      await navigate({ to: PATHS[role] });
    },
    onError: (err) => setErrors(serverFieldErrors(err)),
  });
  const remove = useMutation({
    mutationFn: () => deleteParty(role, party?.id ?? ''),
    onSuccess: async () => {
      await done();
      await navigate({ to: PATHS[role] });
    },
  });

  function submit(e: FormEvent) {
    e.preventDefault();
    const { input, errors: found } = partyInput(v);
    setErrors(found);
    if (input) save.mutate(input);
  }

  const text = (key: keyof PartyValues, extra: Record<string, unknown> = {}) => (
    <Field
      name={key}
      label={t(`finance.parties.fields.${key}` as 'finance.parties.fields.name')}
      error={errors[key]}
    >
      {(a11y) => (
        <input
          {...a11y}
          {...extra}
          className="input"
          disabled={!editable}
          value={v[key]}
          onChange={(e) => set(key, e.target.value)}
        />
      )}
    </Field>
  );

  return (
    <form noValidate onSubmit={submit}>
      <h2 id="party-title">
        {party ? party.name : t(`finance.parties.${role}.new`)}{' '}
        {party?.account_code && <code className="muted">{party.account_code}</code>}
      </h2>
      <div className="form-grid">
        <Field name="kind" label={t('finance.parties.fields.kind')} required>
          {(a11y) => (
            <select
              {...a11y}
              className="input"
              disabled={!editable}
              value={v.kind}
              onChange={(e) => set('kind', e.target.value)}
            >
              {PARTY_KINDS.map((k) => (
                <option key={k} value={k}>
                  {t(`finance.parties.kinds.${k}`)}
                </option>
              ))}
            </select>
          )}
        </Field>
        <Field name="name" label={t('finance.parties.fields.name')} error={errors.name} required>
          {(a11y) => (
            <input
              {...a11y}
              className="input"
              maxLength={200}
              disabled={!editable}
              value={v.name}
              onChange={(e) => set('name', e.target.value)}
            />
          )}
        </Field>
        {v.kind !== 'particulier' && text('siren', { inputMode: 'numeric' })}
        {v.kind !== 'particulier' && text('siret', { inputMode: 'numeric' })}
        {v.kind !== 'particulier' && text('vat_number')}
        {text('emails', { type: 'text', autoComplete: 'off' })}
        {text('phone', { type: 'tel' })}
        {text('payment_terms_days', { inputMode: 'numeric' })}
      </div>
      <fieldset className="form-grid">
        <legend>{t('finance.parties.address')}</legend>
        {text('line1')}
        {text('line2')}
        {text('postal_code', { autoComplete: 'postal-code' })}
        {text('city')}
        {text('country', { maxLength: 2 })}
      </fieldset>
      <Field name="notes" label={t('finance.parties.fields.notes')}>
        {(a11y) => (
          <textarea
            {...a11y}
            className="input"
            rows={3}
            disabled={!editable}
            value={v.notes}
            onChange={(e) => set('notes', e.target.value)}
          />
        )}
      </Field>
      {role === 'customers' && editable && (
        <UserLinkPicker value={v.user_id} onChange={(uid) => set('user_id', uid)} />
      )}
      {save.isError && <ProblemAlert error={save.error} />}
      {remove.isError && <ProblemAlert error={remove.error} />}
      <div className="actions">
        {editable && (
          <button type="submit" className="button button-primary" disabled={save.isPending}>
            {t('common.save')}
          </button>
        )}
        {party && can(PERMS[role].delete) && (
          <ConfirmAction
            danger
            label={t('common.delete')}
            message={t('finance.parties.deleteConfirm', { name: party.name })}
            onConfirm={() => remove.mutateAsync()}
          />
        )}
      </div>
    </form>
  );
}
