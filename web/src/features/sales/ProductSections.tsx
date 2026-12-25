import { useTranslation } from 'react-i18next';
import type { Attribute } from '../../api/salesTypes';
import type { FieldErrors } from '../../components/form/errors';
import { SelectField, TextInput } from '../../components/form/fields';
import type { ProductValues } from './productForm';
import { Section } from './rows';
import { TasksEditor } from './TasksEditor';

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

/** Values of the attributes that do not change from a variant to another. */
export function AttributesSection({
  v,
  set,
  errors,
  schema,
}: ProductSectionProps & { schema: readonly Attribute[] }) {
  const { t } = useTranslation();
  const shown = schema.filter((a) => !v.variant_axes.includes(a.key));
  if (shown.length === 0) return null;
  return (
    <Section title={t('sales.products.attributes')} hint={t('sales.products.attributesHint')}>
      <div className="grid gap-4 @md:grid-cols-2">
        {shown.map((a) => (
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
    </Section>
  );
}

/** Production task templates copied into the project created from an order. */
export function TasksSection({ v, set, errors }: ProductSectionProps) {
  const { t } = useTranslation();
  return (
    <Section title={t('sales.products.tasks')} hint={t('sales.products.tasksHint')}>
      <TasksEditor tasks={v.tasks} onChange={(tasks) => set({ tasks })} errors={errors} />
    </Section>
  );
}
