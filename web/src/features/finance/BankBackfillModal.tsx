import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import { backfillConnection, type Connection } from '../../api/bank';
import { DateField } from '../../components/form/DateField';
import { FormModal } from '../../components/form/FormModal';
import { useFormSave } from '../../components/form/useFormSave';
import { isoDay } from '../../lib/dates';
import { bankKeys, today } from './queries';

const YEAR_MS = 365 * 86_400_000;

/** Imports the history of a connection since a date; the bank decides how far back it answers. */
export function BankBackfillModal({
  connection,
  onClose,
}: {
  connection: Connection;
  onClose: () => void;
}) {
  const { t } = useTranslation();
  const [from, setFrom] = useState(isoDay(new Date(Date.now() - YEAR_MS)));
  const { errors, modal } = useFormSave({
    validate: () => ({ input: from, errors: { from: from ? undefined : 'required' } }),
    save: (day) => backfillConnection(connection.id, day),
    invalidate: [bankKeys.all],
    success: (res) => t('finance.bank.synced', { accounts: res.accounts, count: res.imported }),
    onSaved: onClose,
  });
  return (
    <FormModal
      {...modal}
      onClose={onClose}
      title={t('finance.bank.backfillTitle', { name: connection.name })}
      submitLabel={t('finance.bank.backfill')}
    >
      <p className="text-sm text-tertiary">{t('finance.bank.backfillHelp')}</p>
      <DateField
        label={t('finance.bank.backfillFrom')}
        isRequired
        value={from}
        max={today()}
        onChange={setFrom}
        error={errors.from}
      />
    </FormModal>
  );
}
