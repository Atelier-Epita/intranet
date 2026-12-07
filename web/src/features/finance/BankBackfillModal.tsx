import { useMutation, useQueryClient } from '@tanstack/react-query';
import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import { backfillConnection, type Connection } from '../../api/bank';
import { DateField } from '../../components/form/DateField';
import { mergeFieldErrors } from '../../components/form/errors';
import { FormModal } from '../../components/form/FormModal';
import { toast } from '../../components/toast';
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
  const client = useQueryClient();
  const [from, setFrom] = useState(isoDay(new Date(Date.now() - YEAR_MS)));
  const [errors, setErrors] = useState<Record<string, string>>({});
  const backfill = useMutation({
    mutationFn: () => backfillConnection(connection.id, from),
    onSuccess: async (res) => {
      toast.success(t('finance.bank.synced', { accounts: res.accounts, count: res.imported }));
      await client.invalidateQueries({ queryKey: bankKeys.all });
      onClose();
    },
  });
  const all = mergeFieldErrors(errors, backfill.error);
  return (
    <FormModal
      isOpen
      onOpenChange={(o) => !o && onClose()}
      title={t('finance.bank.backfillTitle', { name: connection.name })}
      onSubmit={() => {
        setErrors(from ? {} : { from: 'required' });
        if (from) backfill.mutate();
      }}
      isSubmitting={backfill.isPending}
      error={backfill.error}
      submitLabel={t('finance.bank.backfill')}
    >
      <p className="text-sm text-tertiary">{t('finance.bank.backfillHelp')}</p>
      <DateField
        label={t('finance.bank.backfillFrom')}
        isRequired
        value={from}
        max={today()}
        onChange={setFrom}
        error={all.from}
      />
    </FormModal>
  );
}
