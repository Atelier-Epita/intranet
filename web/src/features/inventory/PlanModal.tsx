import { useMutation, useQueryClient } from '@tanstack/react-query';
import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import { createPlan } from '../../api/inventoryOps';
import { FormModal } from '../../components/form/FormModal';
import { TextAreaField, TextInput } from '../../components/form/fields';
import { toast } from '../../components/toast';
import { inventoryKeys } from './queries';

const EMPTY = { title: '', description: '', every_days: '', every_uses: '' };

/** Creates a periodic maintenance plan (every N days and / or every N uses). */
export function PlanModal({ itemId, onClose }: { itemId: string; onClose: () => void }) {
  const { t } = useTranslation();
  const client = useQueryClient();
  const [form, setForm] = useState(EMPTY);
  const [errors, setErrors] = useState<Record<string, string>>({});
  const mutation = useMutation({
    mutationFn: () =>
      createPlan({
        item_id: itemId,
        title: form.title.trim(),
        description: form.description.trim() || undefined,
        every_days: Number(form.every_days) || undefined,
        every_uses: Number(form.every_uses) || undefined,
      }),
    onSuccess: () => {
      toast.success(t('inventory.maintenance.created'));
      onClose();
      return client.invalidateQueries({ queryKey: inventoryKeys.sub(itemId, 'plans') });
    },
  });
  const set = (key: keyof typeof EMPTY) => (value: string) =>
    setForm((f) => ({ ...f, [key]: value }));

  function submit() {
    const found: Record<string, string> = {};
    if (!form.title.trim()) found.title = 'required';
    for (const key of ['every_days', 'every_uses'] as const) {
      const n = Number(form[key]);
      if (form[key] && (!Number.isInteger(n) || n < 0)) found[key] = 'invalid';
    }
    if (!Number(form.every_days) && !Number(form.every_uses)) found.every_days = 'period';
    setErrors(found);
    if (Object.keys(found).length === 0) mutation.mutate();
  }

  return (
    <FormModal
      isOpen
      onOpenChange={(open) => !open && onClose()}
      title={t('inventory.maintenance.add')}
      onSubmit={submit}
      isSubmitting={mutation.isPending}
      error={mutation.error}
      submitLabel={t('inventory.maintenance.create')}
    >
      <TextInput
        label={t('inventory.maintenance.planTitle')}
        isRequired
        maxLength={200}
        value={form.title}
        error={errors.title}
        onChange={set('title')}
      />
      <div className="grid gap-4 sm:grid-cols-2">
        {(['every_days', 'every_uses'] as const).map((key) => (
          <TextInput
            key={key}
            label={t(`inventory.maintenance.${key}`)}
            type="number"
            inputMode="numeric"
            value={form[key]}
            error={errors[key] === 'period' ? undefined : errors[key]}
            onChange={set(key)}
          />
        ))}
      </div>
      <p
        className={
          errors.every_days === 'period' ? 'text-error-primary text-sm' : 'text-sm text-tertiary'
        }
      >
        {t('inventory.maintenance.periodHint')}
      </p>
      <TextAreaField
        label={t('inventory.fields.description')}
        rows={3}
        value={form.description}
        onChange={set('description')}
      />
    </FormModal>
  );
}
