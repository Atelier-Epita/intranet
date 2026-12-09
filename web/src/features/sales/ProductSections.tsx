import { Button } from '@ui/base/buttons/button';
import { ButtonUtility } from '@ui/base/buttons/button-utility';
import { Plus, Trash01 } from '@untitledui/icons';
import type { ReactNode } from 'react';
import { useTranslation } from 'react-i18next';
import { type Attribute, TASK_MODES, type TaskMode } from '../../api/salesTypes';
import type { FieldErrors } from '../../components/form/errors';
import { CheckboxField, SelectField, TextAreaField, TextInput } from '../../components/form/fields';
import type { ProductValues, TaskValues } from './productForm';

type Set = (patch: Partial<ProductValues>) => void;

interface SectionProps {
  v: ProductValues;
  set: Set;
  errors: FieldErrors;
}

/** Titled fieldset of the product form. */
export function Section({
  title,
  hint,
  children,
}: {
  title: string;
  hint?: string;
  children: ReactNode;
}) {
  return (
    <fieldset className="m-0 flex min-w-0 flex-col gap-4 border-0 border-secondary border-t p-0 pt-4">
      <legend className="float-left mb-1 w-full font-semibold text-md text-primary">{title}</legend>
      {hint && <p className="-mt-2 text-sm text-tertiary">{hint}</p>}
      {children}
    </fieldset>
  );
}

export function RemoveButton({ label, onPress }: { label: string; onPress: () => void }) {
  return (
    <ButtonUtility
      className="mb-1.5 self-end"
      color="tertiary"
      size="xs"
      icon={Trash01}
      tooltip={label}
      aria-label={label}
      onPress={onPress}
    />
  );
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
  const { t } = useTranslation();
  const name = label ?? a.label;
  if (a.type === 'enum' || a.type === 'bool') {
    const options =
      a.type === 'bool'
        ? [
            { id: 'true', label: t('sales.yes') },
            { id: 'false', label: t('sales.no') },
          ]
        : (a.options ?? []).map((o) => ({ id: o, label: o }));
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
}: SectionProps & { schema: readonly Attribute[] }) {
  const { t } = useTranslation();
  if (schema.length === 0) return null;
  const axisCandidates = schema.filter(
    (a) => a.type === 'enum' || a.type === 'text' || a.type === 'number',
  );
  return (
    <Section title={t('sales.products.attributes')} hint={t('sales.products.attributesHint')}>
      <div className="grid gap-4 sm:grid-cols-2">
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
                onChange={(on) =>
                  set({
                    variant_axes: on
                      ? [...v.variant_axes, a.key]
                      : v.variant_axes.filter((k) => k !== a.key),
                  })
                }
              />
            ))}
          </div>
        </div>
      )}
    </Section>
  );
}

/** Production task templates copied into the project created from an order. */
export function TasksSection({ v, set, errors }: SectionProps) {
  const { t } = useTranslation();
  const update = (i: number, patch: Partial<TaskValues>) =>
    set({ tasks: v.tasks.map((x, j) => (j === i ? { ...x, ...patch } : x)) });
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
                onChange={(name) => update(i, { name })}
              />
              <SelectField
                className="min-w-40 flex-1"
                label={t('sales.products.taskMode')}
                value={task.mode}
                onChange={(mode) => update(i, { mode: mode as TaskMode })}
                options={TASK_MODES.map((m) => ({ id: m, label: t(`sales.taskModes.${m}`) }))}
              />
              <RemoveButton
                label={t('sales.products.removeTask', { n })}
                onPress={() => set({ tasks: v.tasks.filter((_, j) => j !== i) })}
              />
            </div>
            <TextAreaField
              label={t('sales.products.taskDescription')}
              rows={2}
              value={task.description}
              onChange={(description) => update(i, { description })}
            />
          </div>
        );
      })}
      <Button
        className="self-start"
        color="secondary"
        size="sm"
        iconLeading={Plus}
        isDisabled={v.tasks.length >= 20}
        onPress={() =>
          set({ tasks: [...v.tasks, { name: '', mode: 'per_order', description: '' }] })
        }
      >
        {t('sales.products.addTask')}
      </Button>
    </Section>
  );
}
