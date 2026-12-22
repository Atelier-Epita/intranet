import { useTranslation } from 'react-i18next';
import { createCategory, updateCategory } from '../../api/sales';
import { ATTRIBUTE_TYPES, type AttributeType, type Category } from '../../api/salesTypes';
import { FormModal } from '../../components/form/FormModal';
import { CheckboxField, SelectField, TextAreaField, TextInput } from '../../components/form/fields';
import { bindFields, useFormValues } from '../../components/form/formValues';
import { useFormSave } from '../../components/form/useFormSave';
import { salesKeys } from './access';
import {
  categoryFieldErrors,
  categoryInput,
  categoryValues,
  keyFromLabel,
  MAX_ATTRIBUTES,
} from './categoryForm';
import { AddButton, RemoveButton, rowEditor, Section } from './rows';

/** Creation or edition of a category and its attribute schema. */
export function CategoryFormModal({
  category,
  onClose,
}: {
  category?: Category;
  onClose: () => void;
}) {
  const { t } = useTranslation();
  const [v, set] = useFormValues(() => categoryValues(category));
  const form = useFormSave({
    validate: () => categoryInput(v),
    save: (input) => (category ? updateCategory(category.id, input) : createCategory(input)),
    invalidate: [salesKeys.all],
    onSaved: onClose,
  });
  const errors = categoryFieldErrors(form.errors);
  const field = bindFields(v, set, errors);
  const existing = new Set(category?.attributes.map((a) => a.key));
  const rows = rowEditor(v.attributes, (attributes) => set({ attributes }));

  return (
    <FormModal
      variant="slideout"
      size="lg"
      onClose={onClose}
      title={category ? category.name : t('sales.categories.new')}
      {...form.modal}
    >
      <TextInput
        label={t('sales.categories.fields.name')}
        isRequired
        maxLength={200}
        {...field('name')}
      />
      <TextAreaField
        label={t('sales.categories.fields.description')}
        rows={2}
        maxLength={5000}
        {...field('description')}
      />
      <Section
        title={t('sales.categories.attributes')}
        hint={t('sales.categories.attributesHint')}
        error={errors.attributes}
      >
        {v.attributes.map((a, i) => {
          const at = `attributes[${i}].`;
          const n = i + 1;
          const locked = existing.has(a.key) && category?.attributes[i]?.key === a.key;
          return (
            // biome-ignore lint/suspicious/noArrayIndexKey: rows have no identity before saving
            <div key={i} className="flex flex-col gap-3 rounded-lg bg-secondary p-3">
              <div className="grid gap-3 sm:grid-cols-2">
                <TextInput
                  label={t('sales.categories.fields.label', { n })}
                  value={a.label}
                  maxLength={100}
                  error={errors[`${at}label`]}
                  onChange={(label) =>
                    rows.update(
                      i,
                      locked || a.key !== keyFromLabel(a.label)
                        ? { label }
                        : { label, key: keyFromLabel(label) },
                    )
                  }
                />
                <TextInput
                  label={t('sales.categories.fields.key')}
                  value={a.key}
                  maxLength={40}
                  isDisabled={locked}
                  hint={locked ? t('sales.categories.keyLocked') : t('sales.categories.keyHint')}
                  error={errors[`${at}key`]}
                  onChange={(key) => rows.update(i, { key: key.toLowerCase() })}
                />
                <SelectField
                  label={t('sales.categories.fields.type')}
                  value={a.type}
                  error={errors[`${at}type`]}
                  onChange={(type) => rows.update(i, { type: type as AttributeType })}
                  options={ATTRIBUTE_TYPES.map((x) => ({
                    id: x,
                    label: t(`sales.attributeTypes.${x}`),
                  }))}
                />
                <div className="flex items-end justify-between gap-3">
                  <CheckboxField
                    className="mb-2"
                    label={t('sales.categories.fields.required')}
                    checked={a.required}
                    onChange={(required) => rows.update(i, { required })}
                  />
                  <RemoveButton
                    label={t('sales.categories.removeAttribute', { n })}
                    onPress={() => rows.remove(i)}
                  />
                </div>
              </div>
              {a.type === 'enum' && (
                <TextAreaField
                  label={t('sales.categories.fields.options')}
                  hint={t('sales.categories.optionsHint')}
                  rows={3}
                  value={a.options}
                  error={errors[`${at}options`]}
                  onChange={(options) => rows.update(i, { options })}
                />
              )}
            </div>
          );
        })}
        <AddButton
          label={t('sales.categories.addAttribute')}
          isDisabled={v.attributes.length >= MAX_ATTRIBUTES}
          onPress={() =>
            rows.add({ key: '', label: '', type: 'text', required: false, options: '' })
          }
        />
      </Section>
    </FormModal>
  );
}
