import { useTranslation } from 'react-i18next';
import type { Attribute } from '../../api/salesTypes';
import type { FieldErrors } from '../../components/form/errors';
import { CheckboxField, SelectField, TextInput } from '../../components/form/fields';
import { toggle } from '../../lib/toggle';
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
  return (
    <Section title={t('sales.products.tasks')} hint={t('sales.products.tasksHint')}>
      <TasksEditor tasks={v.tasks} onChange={(tasks) => set({ tasks })} errors={errors} />
    </Section>
  );
}
