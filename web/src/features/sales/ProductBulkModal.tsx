import { useMutation, useQueryClient } from '@tanstack/react-query';
import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import { bulkProducts } from '../../api/sales';
import type { BulkAction, BulkInput, BulkResult, Category } from '../../api/salesTypes';
import { FormModal } from '../../components/form/FormModal';
import { SelectField } from '../../components/form/fields';
import { Notice } from '../../components/Notice';
import { toast } from '../../components/toast';
import { salesKeys } from './access';

export interface ProductBulkModalProps {
  /** Action to apply; the modal is open while set. */
  action: BulkAction | null;
  ids: string[];
  categories: readonly Category[];
  onClose: () => void;
  /** Every product succeeded (the selection can be cleared). */
  onDone: () => void;
}

const NONE = 'none';

/** Applies one action to the selected products and lists per-product failures. */
export function ProductBulkModal({
  action,
  ids,
  categories,
  onClose,
  onDone,
}: ProductBulkModalProps) {
  const { t } = useTranslation();
  const client = useQueryClient();
  const [category, setCategory] = useState('');
  const [error, setError] = useState<string>();
  const [failures, setFailures] = useState<BulkResult[]>([]);

  const mutation = useMutation({
    mutationFn: (input: BulkInput) => bulkProducts(input),
    onSuccess: (results) => {
      void client.invalidateQueries({ queryKey: salesKeys.products() });
      const failed = results.filter((r) => !r.ok);
      if (failed.length === 0) {
        toast.success(t('sales.bulk.done', { count: results.length }));
        close();
        onDone();
      } else setFailures(failed);
    },
  });

  function close() {
    setCategory('');
    setError(undefined);
    setFailures([]);
    mutation.reset();
    onClose();
  }

  function submit() {
    if (!action) return;
    if (action === 'set_category' && !category) {
      setError('required');
      return;
    }
    setFailures([]);
    const input: BulkInput = { ids, action };
    if (action === 'set_category') input.category_id = category === NONE ? '' : category;
    mutation.mutate(input);
  }

  return (
    <FormModal
      isOpen={action !== null}
      onOpenChange={(open) => !open && close()}
      title={action ? t(`sales.bulk.actions.${action}`) : ''}
      description={t('sales.bulk.selected', { count: ids.length })}
      onSubmit={submit}
      isSubmitting={mutation.isPending}
      error={mutation.error}
      submitLabel={t('sales.bulk.apply')}
      destructive={action === 'delete'}
    >
      {action === 'set_category' && (
        <SelectField
          label={t('sales.products.fields.category_id')}
          isRequired
          value={category}
          error={error}
          onChange={(c) => {
            setCategory(c);
            setError(undefined);
          }}
          options={[
            { id: NONE, label: t('sales.products.noCategory') },
            ...categories.map((c) => ({ id: c.id, label: c.name })),
          ]}
        />
      )}
      {action === 'delete' && <p className="text-sm text-tertiary">{t('sales.trashHint')}</p>}
      {failures.length > 0 && (
        <Notice tone="warning" role="alert">
          <p className="font-semibold">{t('sales.bulk.failed', { count: failures.length })}</p>
          <ul className="mt-1 list-disc pl-5">
            {failures.map((f) => (
              <li key={f.id}>
                <code className="text-xs">{f.id}</code> —{' '}
                {t(`problem.${f.code}` as 'problem.generic', {
                  defaultValue: t('problem.generic'),
                })}
              </li>
            ))}
          </ul>
        </Notice>
      )}
    </FormModal>
  );
}
