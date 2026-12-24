import { useTranslation } from 'react-i18next';
import { createParty, getParty, updateParty } from '../../api/finance';
import { PARTY_KINDS, type Party, type PartyRole } from '../../api/financeTypes';
import { useSession } from '../../app/SessionContext';
import { AddressField } from '../../components/form/AddressField';
import { FormModal } from '../../components/form/FormModal';
import { SelectField, TextAreaField, TextInput } from '../../components/form/fields';
import { bindFields, useFormValues } from '../../components/form/formValues';
import { LoadedForm } from '../../components/form/LoadedForm';
import { useFormSave } from '../../components/form/useFormSave';
import { AppModal } from '../../components/overlay/AppModal';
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
  return (
    <LoadedForm
      id={id}
      queryKey={(partyId) => financeKeys.detail(role, partyId)}
      load={(partyId, signal) => getParty(role, partyId, signal)}
      onClose={onClose}
      title={t('finance.open')}
      size="lg"
      lines={6}
    >
      {(party) => <PartyForm role={role} party={party} onClose={onClose} />}
    </LoadedForm>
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
  const [v, set] = useFormValues(() => partyValues(party));
  const { errors, modal } = useFormSave({
    validate: () => partyInput(v),
    save: (input) => (party ? updateParty(role, party.id, input) : createParty(role, input)),
    invalidate: [['finance', role]],
    onSaved: onClose,
  });
  const title = party
    ? `${party.name}${party.account_code ? ` · ${party.account_code}` : ''}`
    : t(`finance.parties.${role}.new`);

  if (party && !can(PARTY_PERMS[role].update)) {
    return (
      <AppModal onClose={onClose} title={title} size="lg" shareable>
        <PartyDetails party={party} />
      </AppModal>
    );
  }

  const field = bindFields(v, set, errors);
  const text = (
    key: Exclude<keyof PartyValues, 'kind'>,
    extra: Partial<Parameters<typeof TextInput>[0]> = {},
  ) => <TextInput label={t(`finance.parties.fields.${key}`)} {...field(key)} {...extra} />;

  return (
    <FormModal {...modal} onClose={onClose} title={title} size="lg" shareable={Boolean(party)}>
      <div className="grid @md:grid-cols-2 gap-4">
        <SelectField
          label={t('finance.parties.fields.kind')}
          isRequired
          {...field('kind')}
          options={PARTY_KINDS.map((k) => ({ id: k, label: t(`finance.parties.kinds.${k}`) }))}
        />
        {text('name', { isRequired: true, maxLength: 200 })}
        {v.kind !== 'individual' && text('siren', { inputMode: 'numeric' })}
        {v.kind !== 'individual' && text('siret', { inputMode: 'numeric' })}
        {v.kind !== 'individual' && text('vat_number')}
        {v.kind !== 'individual' &&
          text('electronic_address', { autoComplete: 'off', placeholder: v.siren })}
        {text('emails', { autoComplete: 'off' })}
        {text('phone', { type: 'tel' })}
        {text('payment_terms_days', { inputMode: 'numeric' })}
      </div>
      <fieldset className="m-0 grid min-w-0 @md:grid-cols-2 gap-4 border-0 p-0">
        <legend className="mb-3 font-semibold text-md text-primary">
          {t('finance.parties.address')}
        </legend>
        <AddressField
          label={t('finance.parties.fields.line1')}
          {...field('line1')}
          addressHints={{ postalCode: v.postal_code, city: v.city }}
          suggestionsEnabled={!v.country.trim() || v.country.trim().toUpperCase() === 'FR'}
          onSelect={(address) =>
            set({
              line1: address.line1,
              postal_code: address.postalCode,
              city: address.city,
              country: 'FR',
            })
          }
        />
        {text('line2')}
        {text('postal_code', { autoComplete: 'postal-code' })}
        {text('city')}
        {text('country', { maxLength: 2 })}
      </fieldset>
      <TextAreaField label={t('finance.parties.fields.notes')} rows={3} {...field('notes')} />
      {role === 'customers' && <UserLinkPicker {...field('user_id')} />}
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
        p.electronic_address && {
          label: t('finance.parties.fields.electronic_address'),
          value: p.electronic_address,
        },
        { label: t('finance.parties.emailsShort'), value: p.emails?.join(', ') || '—' },
        { label: t('finance.parties.fields.phone'), value: p.phone ?? '—' },
        { label: t('finance.parties.address'), value: address || '—' },
        { label: t('finance.parties.fields.notes'), value: p.notes ?? '—' },
      ]}
    />
  );
}
