import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import { createParty, getParty, updateParty } from '../../api/finance';
import { PARTY_KINDS, type Party, type PartyRole } from '../../api/financeTypes';
import { QueryState } from '../../app/QueryState';
import { useSession } from '../../app/SessionContext';
import { AddressField } from '../../components/form/AddressField';
import { mergeFieldErrors } from '../../components/form/errors';
import { FormModal } from '../../components/form/FormModal';
import { SelectField, TextAreaField, TextInput } from '../../components/form/fields';
import { AppModal } from '../../components/overlay/AppModal';
import { toast } from '../../components/toast';
import { PARTY_PERMS } from './access';
import { type PartyValues, partyInput, partyValues } from './partyForm';
import { UserLinkPicker } from './pickers';
import { financeKeys } from './queries';
import { DetailList } from './ui';

interface PartyFormModalProps {
  role: PartyRole;
  /** Party to edit; undefined to create one. */
  id?: string;
  onClose: () => void;
}

/** Creation or edition of a customer / supplier (read-only details without the update right). */
export function PartyFormModal({ role, id, onClose }: PartyFormModalProps) {
  const { t } = useTranslation();
  const query = useQuery({
    queryKey: financeKeys.detail(role, id ?? ''),
    queryFn: ({ signal }) => getParty(role, id ?? '', signal),
    enabled: Boolean(id),
  });
  if (!id) return <PartyForm role={role} onClose={onClose} />;
  if (query.data) return <PartyForm role={role} party={query.data} onClose={onClose} />;
  return (
    <AppModal isOpen onOpenChange={(o) => !o && onClose()} title={t('finance.open')} size="lg">
      <QueryState query={query} lines={6}>
        {() => null}
      </QueryState>
    </AppModal>
  );
}

function PartyForm({
  role,
  party,
  onClose,
}: {
  role: PartyRole;
  party?: Party;
  onClose: () => void;
}) {
  const { t } = useTranslation();
  const { can } = useSession();
  const client = useQueryClient();
  const [v, setV] = useState<PartyValues>(() => partyValues(party));
  const [errors, setErrors] = useState<Record<string, string>>({});
  const set = (key: keyof PartyValues, value: string) => setV((cur) => ({ ...cur, [key]: value }));
  const save = useMutation({
    mutationFn: (input: NonNullable<ReturnType<typeof partyInput>['input']>) =>
      party ? updateParty(role, party.id, input) : createParty(role, input),
    onSuccess: async () => {
      await client.invalidateQueries({ queryKey: ['finance', role] });
      toast.success(t('common.saved'));
      onClose();
    },
  });
  const title = party
    ? `${party.name}${party.account_code ? ` · ${party.account_code}` : ''}`
    : t(`finance.parties.${role}.new`);

  if (party && !can(PARTY_PERMS[role].update)) {
    return (
      <AppModal isOpen onOpenChange={(o) => !o && onClose()} title={title} size="lg">
        <PartyDetails party={party} />
      </AppModal>
    );
  }

  const all = mergeFieldErrors(errors, save.error);
  const text = (key: keyof PartyValues, extra: Partial<Parameters<typeof TextInput>[0]> = {}) => (
    <TextInput
      label={t(`finance.parties.fields.${key}` as 'finance.parties.fields.name')}
      value={v[key]}
      onChange={(value) => set(key, value)}
      error={all[key]}
      {...extra}
    />
  );

  return (
    <FormModal
      isOpen
      onOpenChange={(o) => !o && onClose()}
      title={title}
      size="lg"
      onSubmit={() => {
        const { input, errors: found } = partyInput(v);
        setErrors(found);
        if (input) save.mutate(input);
      }}
      isSubmitting={save.isPending}
      error={save.error}
    >
      <div className="grid gap-4 sm:grid-cols-2">
        <SelectField
          label={t('finance.parties.fields.kind')}
          isRequired
          value={v.kind}
          onChange={(k) => set('kind', k)}
          options={PARTY_KINDS.map((k) => ({ id: k, label: t(`finance.parties.kinds.${k}`) }))}
        />
        {text('name', { isRequired: true, maxLength: 200 })}
        {v.kind !== 'individual' && text('siren', { inputMode: 'numeric' })}
        {v.kind !== 'individual' && text('siret', { inputMode: 'numeric' })}
        {v.kind !== 'individual' && text('vat_number')}
        {text('emails', { autoComplete: 'off' })}
        {text('phone', { type: 'tel' })}
        {text('payment_terms_days', { inputMode: 'numeric' })}
      </div>
      <fieldset className="m-0 grid min-w-0 gap-4 border-0 p-0 sm:grid-cols-2">
        <legend className="mb-3 font-semibold text-md text-primary">
          {t('finance.parties.address')}
        </legend>
        <AddressField
          label={t('finance.parties.fields.line1')}
          value={v.line1}
          onChange={(value) => set('line1', value)}
          error={all.line1}
          addressHints={{ postalCode: v.postal_code, city: v.city }}
          suggestionsEnabled={!v.country.trim() || v.country.trim().toUpperCase() === 'FR'}
          onSelect={(address) =>
            setV((current) => ({
              ...current,
              line1: address.line1,
              postal_code: address.postalCode,
              city: address.city,
              country: 'FR',
            }))
          }
        />
        {text('line2')}
        {text('postal_code', { autoComplete: 'postal-code' })}
        {text('city')}
        {text('country', { maxLength: 2 })}
      </fieldset>
      <TextAreaField
        label={t('finance.parties.fields.notes')}
        rows={3}
        value={v.notes}
        onChange={(value) => set('notes', value)}
      />
      {role === 'customers' && (
        <UserLinkPicker value={v.user_id} onChange={(uid) => set('user_id', uid)} />
      )}
    </FormModal>
  );
}

function PartyDetails({ party: p }: { party: Party }) {
  const { t } = useTranslation();
  const address = [
    p.address?.line1,
    p.address?.line2,
    p.address?.postal_code,
    p.address?.city,
    p.address?.country,
  ]
    .filter(Boolean)
    .join(', ');
  return (
    <DetailList
      items={[
        { label: t('finance.parties.fields.kind'), value: t(`finance.parties.kinds.${p.kind}`) },
        { label: t('finance.parties.fields.siren'), value: p.siren ?? '—' },
        { label: t('finance.parties.fields.siret'), value: p.siret ?? '—' },
        { label: t('finance.parties.fields.vat_number'), value: p.vat_number ?? '—' },
        { label: t('finance.parties.emailsShort'), value: p.emails?.join(', ') || '—' },
        { label: t('finance.parties.fields.phone'), value: p.phone ?? '—' },
        { label: t('finance.parties.address'), value: address || '—' },
        { label: t('finance.parties.fields.notes'), value: p.notes ?? '—' },
      ]}
    />
  );
}
