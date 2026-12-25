import { useQueryClient } from '@tanstack/react-query';
import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import { reportItemFailure } from '../../../api/projectProduction';
import type { ProductionItem } from '../../../api/projectProductionTypes';
import { linkPurchase } from '../../../api/salesFollow';
import { useSession } from '../../../app/SessionContext';
import { FormModal } from '../../../components/form/FormModal';
import { CheckboxField, TextAreaField } from '../../../components/form/fields';
import { useFormSave } from '../../../components/form/useFormSave';
import { toast } from '../../../components/toast';
import { Permissions as P } from '../../../lib/permissions';
import { FilterSelect } from '../../common/FilterSelect';
import { projectKeys } from '../queries';
import { itemTitle, optionProgress } from './items';
import { useItemModal } from './ProductionContext';
import { refreshProduction } from './queries';

/** Failure report of a unit or an option: reason, failed task, remake and material to buy again. */
export function FailureModal({
  item,
  canBuy,
  onClose,
}: {
  item: ProductionItem;
  /** May ask to buy the material again. */
  canBuy: boolean;
  onClose: () => void;
}) {
  const { t } = useTranslation();
  const { can } = useSession();
  const client = useQueryClient();
  const itemModal = useItemModal();
  const [reason, setReason] = useState('');
  const [task, setTask] = useState('');
  // What the order no longer asks for is never made again.
  const canReplace = !item.surplus;
  const [replace, setReplace] = useState(canReplace);
  const [rebuy, setRebuy] = useState(false);
  const form = useFormSave({
    validate: () => ({
      input: {
        reason: reason.trim(),
        task_id: task || undefined,
        replace,
        rebuy: rebuy && replace && canBuy,
      },
      errors: { reason: reason.trim() ? undefined : 'required' },
    }),
    save: async (input) => {
      const failure = await reportItemFailure(item.id, input);
      // Follow the need created for the material in the purchasing trace (best effort).
      if (failure.need_id && item.order_id && can(P.salesOrderUpdate)) {
        await linkPurchase(item.order_id, {
          kind: 'need',
          ref_id: failure.need_id,
          item_id: failure.replacement?.id,
        }).catch(() => undefined);
      }
      return failure;
    },
    invalidate: [projectKeys.sub(item.project_id, 'needs')],
    success: ({ replacement }) =>
      replacement
        ? t('projects.production.failure.replaced', { code: replacement.code })
        : t('projects.production.failure.reported'),
    onSaved: ({ replacement, need_failed }) => {
      if (need_failed) toast.error(t('projects.production.failure.needFailed'));
      // The window of the failed item goes on with the one to make instead.
      if (replacement && itemModal.isOpen && itemModal.id === item.id) {
        itemModal.open(
          { item: replacement.id, dialog: undefined, on: undefined },
          { replace: true },
        );
      } else onClose();
      void refreshProduction(client, item.project_id);
    },
  });
  const options = optionProgress(item).total;
  return (
    <FormModal
      onClose={onClose}
      title={t('projects.production.failure.title', { name: itemTitle(item) })}
      submitLabel={t('projects.production.failure.report')}
      {...form.modal}
    >
      <TextAreaField
        label={t('projects.production.failure.reason')}
        value={reason}
        onChange={setReason}
        error={form.errors.reason}
        isRequired
        maxLength={500}
      />
      {item.tasks.length > 0 && (
        <FilterSelect
          label={t('projects.production.failure.task')}
          value={task}
          onChange={setTask}
          allLabel={t('projects.production.failure.noTask')}
          options={item.tasks.map((x) => ({ id: x.id, label: x.name }))}
        />
      )}
      {canReplace ? (
        <CheckboxField
          label={t('projects.production.failure.replace')}
          hint={
            options > 0
              ? t('projects.production.failure.replaceOptions', { count: options })
              : undefined
          }
          checked={replace}
          onChange={setReplace}
        />
      ) : (
        <p className="text-tertiary text-sm">{t('projects.production.surplus.notReplaced')}</p>
      )}
      {replace && canBuy && (
        <CheckboxField
          label={t('projects.production.failure.rebuy')}
          hint={t('projects.production.failure.rebuyHint')}
          checked={rebuy}
          onChange={setRebuy}
        />
      )}
    </FormModal>
  );
}
