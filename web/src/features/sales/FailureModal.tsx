import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import { linkPurchase, reportItemFailure } from '../../api/salesFollow';
import type { ProductionItem } from '../../api/salesProductionTypes';
import { useSession } from '../../app/SessionContext';
import { FormModal } from '../../components/form/FormModal';
import { CheckboxField, TextAreaField } from '../../components/form/fields';
import { useFormSave } from '../../components/form/useFormSave';
import { toast } from '../../components/toast';
import { Permissions as P } from '../../lib/permissions';
import { FilterSelect } from '../common/FilterSelect';
import { salesKeys } from './access';
import { itemTitle } from './productionUi';

/** Failure report of a unit: reason, failed task, replacement and re-purchase of the blank. */
export function FailureModal({ item, onClose }: { item: ProductionItem; onClose: () => void }) {
  const { t } = useTranslation();
  const { can } = useSession();
  const [reason, setReason] = useState('');
  const [task, setTask] = useState('');
  const [replace, setReplace] = useState(true);
  const [rebuy, setRebuy] = useState(false);
  const form = useFormSave({
    validate: () => ({
      input: {
        reason: reason.trim(),
        task_id: task || undefined,
        replace,
        rebuy: rebuy && replace,
      },
      errors: { reason: reason.trim() ? undefined : 'required' },
    }),
    save: async (input) => {
      const failure = await reportItemFailure(item.id, input);
      // Follow the need created for the blank in the purchasing trace (best effort).
      if (failure.need_id && can(P.salesOrderUpdate)) {
        await linkPurchase(item.order_id, {
          kind: 'need',
          ref_id: failure.need_id,
          item_id: failure.replacement?.id,
        }).catch(() => undefined);
      }
      return failure;
    },
    invalidate: [salesKeys.items()],
    success: t('sales.failure.reported'),
    onSaved: (failure) => {
      if (failure.need_failed) toast.error(t('sales.failure.needFailed'));
      onClose();
    },
  });
  return (
    <FormModal
      onClose={onClose}
      title={t('sales.failure.title', { name: itemTitle(item) })}
      submitLabel={t('sales.failure.report')}
      {...form.modal}
    >
      <TextAreaField
        label={t('sales.failure.reason')}
        value={reason}
        onChange={setReason}
        error={form.errors.reason}
        isRequired
        maxLength={500}
      />
      {item.tasks.length > 0 && (
        <FilterSelect
          label={t('sales.failure.task')}
          value={task}
          onChange={setTask}
          allLabel={t('sales.failure.noTask')}
          options={item.tasks.map((x) => ({ id: x.id, label: x.name }))}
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
