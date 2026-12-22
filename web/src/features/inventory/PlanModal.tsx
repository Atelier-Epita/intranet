import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import { createPlan } from '../../api/inventoryOps';
import { FormModal } from '../../components/form/FormModal';
import { TextAreaField, TextInput } from '../../components/form/fields';
import { useFormSave } from '../../components/form/useFormSave';
import { inventoryKeys } from './queries';

const EMPTY = { title: '', description: '', every_days: '', every_uses: '' };

/** Creates a periodic maintenance plan (every N days and / or every N uses). */
export function PlanModal({ itemId, onClose }: { itemId: string; onClose: () => void }) {
  const { t } = useTranslation();
  const [form, setForm] = useState(EMPTY);
  const set = (key: keyof typeof EMPTY) => (value: string) =>
    setForm((f) => ({ ...f, [key]: value }));

  const { errors, modal } = useFormSave({
    validate: () => {
      const { title, description, every_days, every_uses } = form;
      const badCount = (v: string) =>
        v && (!Number.isInteger(Number(v)) || Number(v) < 0) ? 'invalid' : undefined;
      return {
        input: {
          item_id: itemId,
          title: title.trim(),
          description: description.trim() || undefined,
          every_days: Number(every_days) || undefined,
          every_uses: Number(every_uses) || undefined,
        },
        errors: {
          title: title.trim() ? undefined : 'required',
          every_days: Number(every_days) || Number(every_uses) ? badCount(every_days) : 'period',
          every_uses: badCount(every_uses),
        },
      };
    },
    save: createPlan,
    invalidate: [inventoryKeys.sub(itemId, 'plans')],
    success: t('inventory.maintenance.created'),
    onSaved: onClose,
  });

  return (
    <FormModal
      {...modal}
      onClose={onClose}
      title={t('inventory.maintenance.add')}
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
      <div className="grid @md:grid-cols-2 gap-4">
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
