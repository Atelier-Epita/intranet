import { useMutation, useQueryClient } from '@tanstack/react-query';
import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import { linkPurchase, reportItemFailure } from '../../api/salesFollow';
import type { ProductionItem } from '../../api/salesProductionTypes';
import { useSession } from '../../app/SessionContext';
import { FormModal } from '../../components/form/FormModal';
import { CheckboxField, SelectField, TextAreaField } from '../../components/form/fields';
import { toast } from '../../components/toast';
import { Permissions as P } from '../../lib/permissions';
import { salesKeys } from './access';
import { itemTitle } from './productionUi';

const NONE = 'none';

/** Failure report of a unit: reason, failed task, replacement and re-purchase of the blank. */
export function FailureModal({ item, onClose }: { item: ProductionItem; onClose: () => void }) {
  const { t } = useTranslation();
  const { can } = useSession();
  const client = useQueryClient();
  const [reason, setReason] = useState('');
  const [task, setTask] = useState(NONE);
  const [replace, setReplace] = useState(true);
  const [rebuy, setRebuy] = useState(false);
  const [error, setError] = useState('');
  const report = useMutation({
    mutationFn: async () => {
      const f = await reportItemFailure(item.id, {
        reason: reason.trim(),
        task_id: task === NONE ? undefined : task,
        replace,
        rebuy: rebuy && replace,
      });
      // Follow the need created for the blank in the purchasing trace (best effort).
      if (f.need_id && can(P.salesOrderUpdate)) {
        await linkPurchase(item.order_id, {
          kind: 'need',
          ref_id: f.need_id,
          item_id: f.replacement?.id,
        }).catch(() => undefined);
      }
      return f;
    },
    onSuccess: (f) => {
      void client.invalidateQueries({ queryKey: salesKeys.items() });
      toast.success(t('sales.failure.reported'));
      if (f.need_failed) toast.error(t('sales.failure.needFailed'));
      onClose();
    },
  });
  return (
    <FormModal
      isOpen
      onOpenChange={(o) => !o && onClose()}
      title={t('sales.failure.title', { name: itemTitle(item) })}
      submitLabel={t('sales.failure.report')}
      isSubmitting={report.isPending}
      error={report.error}
      onSubmit={() => {
        if (!reason.trim()) return setError('required');
        setError('');
        report.mutate();
      }}
    >
      <TextAreaField
        label={t('sales.failure.reason')}
        value={reason}
        onChange={setReason}
        error={error || undefined}
        isRequired
        maxLength={500}
      />
      {item.tasks.length > 0 && (
        <SelectField
          label={t('sales.failure.task')}
          value={task}
          onChange={setTask}
          options={[
            { id: NONE, label: t('sales.failure.noTask') },
            ...item.tasks.map((x) => ({ id: x.id, label: x.name })),
          ]}
        />
      )}
      <CheckboxField label={t('sales.failure.replace')} checked={replace} onChange={setReplace} />
      {replace && (
        <CheckboxField
          label={t('sales.failure.rebuy')}
          hint={t('sales.failure.rebuyHint')}
          checked={rebuy}
          onChange={setRebuy}
        />
      )}
    </FormModal>
  );
}
