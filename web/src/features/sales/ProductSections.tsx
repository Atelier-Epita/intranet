import { useTranslation } from 'react-i18next';
import { type Attribute, TASK_MODES, type TaskMode } from '../../api/salesTypes';
import type { FieldErrors } from '../../components/form/errors';
import { CheckboxField, SelectField, TextAreaField, TextInput } from '../../components/form/fields';
import { toggle } from '../../lib/toggle';
import type { ProductValues } from './productForm';
import { AddButton, RemoveButton, rowEditor, Section } from './rows';

export interface ProductSectionProps {
  v: ProductValues;
  set: (patch: Partial<ProductValues>) => void;
  errors: FieldErrors;
}

/** Choices of an enum or yes/no attribute; undefined for the attributes typed as text. */
export function useAttributeOptions(a: Attribute) {
  const { t } = useTranslation();
  if (a.type === 'bool') {
    return [
      { id: 'true', label: t('sales.yes') },
      { id: 'false', label: t('sales.no') },
    ];
  }
  return a.type === 'enum' ? (a.options ?? []).map((o) => ({ id: o, label: o })) : undefined;
}

/** Input of one attribute value, by type (enum and bool as selects). */
export function AttributeInput({
  a,
  value,
  onChange,
  error,
  label,
}: {
  a: Attribute;
  value: string;
  onChange: (value: string) => void;
  error?: string;
  label?: string;
}) {
  const name = label ?? a.label;
  const options = useAttributeOptions(a);
  if (options) {
    return (
      <SelectField
        label={name}
        value={value}
        error={error}
        onChange={onChange}
        options={[{ id: '', label: '—' }, ...options]}
      />
    );
  }
  return (
    <TextInput
      label={name}
      value={value}
      error={error}
      onChange={onChange}
      type={a.type === 'date' ? 'date' : 'text'}
      inputMode={a.type === 'number' ? 'decimal' : undefined}
    />
  );
}

/** Default attribute values and variant axes of a product with a category. */
export function AttributesSection({
  v,
  set,
  errors,
  schema,
}: ProductSectionProps & { schema: readonly Attribute[] }) {
  const { t } = useTranslation();
  if (schema.length === 0) return null;
  const axisCandidates = schema.filter(
    (a) => a.type === 'enum' || a.type === 'text' || a.type === 'number',
  );
  return (
    <Section title={t('sales.products.attributes')} hint={t('sales.products.attributesHint')}>
      <div className="grid @md:grid-cols-2 gap-4">
        {schema
          .filter((a) => !v.variant_axes.includes(a.key))
          .map((a) => (
            <AttributeInput
              key={a.key}
              a={a}
              label={a.required ? `${a.label} *` : a.label}
              value={v.attributes[a.key] ?? ''}
              error={errors[`attributes.${a.key}`]}
              onChange={(value) => set({ attributes: { ...v.attributes, [a.key]: value } })}
            />
          ))}
      </div>
      {v.components.length === 0 && axisCandidates.length > 0 && (
        <div className="flex flex-col gap-2">
          <p className="font-medium text-secondary text-sm">{t('sales.products.axes')}</p>
          <div className="flex flex-wrap gap-4">
            {axisCandidates.map((a) => (
              <CheckboxField
                key={a.key}
                label={a.label}
                checked={v.variant_axes.includes(a.key)}
                isDisabled={!v.variant_axes.includes(a.key) && v.variant_axes.length >= 3}
                error={errors[`variant_axes[${v.variant_axes.indexOf(a.key)}]`]}
                onChange={(on) => set({ variant_axes: toggle(v.variant_axes, a.key, on) })}
              />
            ))}
          </div>
        </div>
      )}
    </Section>
  );
}

/** Production task templates copied into the project created from an order. */
export function TasksSection({ v, set, errors }: ProductSectionProps) {
  const { t } = useTranslation();
  const rows = rowEditor(v.tasks, (tasks) => set({ tasks }));
  return (
    <Section title={t('sales.products.tasks')} hint={t('sales.products.tasksHint')}>
      {v.tasks.map((task, i) => {
        const at = `tasks[${i}].`;
        const n = i + 1;
        return (
          // biome-ignore lint/suspicious/noArrayIndexKey: rows have no identity before saving
          <div key={i} className="flex flex-col gap-3 rounded-lg bg-secondary p-3">
            <div className="flex flex-wrap items-end gap-3">
              <TextInput
                className="min-w-48 flex-[2]"
                label={t('sales.products.taskName', { n })}
                value={task.name}
                maxLength={200}
                error={errors[`${at}name`]}
                onChange={(name) => rows.update(i, { name })}
              />
              <SelectField
                className="min-w-40 flex-1"
                label={t('sales.products.taskMode')}
                value={task.mode}
                onChange={(mode) => rows.update(i, { mode: mode as TaskMode })}
                options={TASK_MODES.map((m) => ({ id: m, label: t(`sales.taskModes.${m}`) }))}
              />
              <RemoveButton
                label={t('sales.products.removeTask', { n })}
                onPress={() => rows.remove(i)}
              />
            </div>
            <TextAreaField
              label={t('sales.products.taskDescription')}
              rows={2}
              value={task.description}
              onChange={(description) => rows.update(i, { description })}
            />
          </div>
        );
      })}
      <AddButton
        label={t('sales.products.addTask')}
        isDisabled={v.tasks.length >= 20}
        onPress={() => rows.add({ name: '', mode: 'per_order', description: '' })}
      />
    </Section>
  );
}
