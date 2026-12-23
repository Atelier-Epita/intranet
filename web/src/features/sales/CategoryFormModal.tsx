import { useTranslation } from 'react-i18next';
import { createCategory, updateCategory } from '../../api/sales';
import { ATTRIBUTE_TYPES, type AttributeType, type Category } from '../../api/salesTypes';
import { FormModal } from '../../components/form/FormModal';
import { CheckboxField, SelectField, TextAreaField, TextInput } from '../../components/form/fields';
import { bindFields, useFormValues } from '../../components/form/formValues';
import { useFormSave } from '../../components/form/useFormSave';
import { salesKeys } from './access';
import { CategoryDefaultsSection } from './CategoryDefaultsSection';
import { categoryFieldErrors, categoryInput, categoryValues, MAX_ATTRIBUTES } from './categoryForm';
import { parentOptions } from './categoryTree';
import { Inherited } from './Fold';
import { OptionGroupsSection, PersonalizationSection } from './OptionSections';
import { keyFromLabel } from './optionForm';
import { useAllCategories, useEffectiveCategory } from './queries';
import { AddButton, RemoveButton, rowEditor, Section } from './rows';

/** Creation or edition of a category: place, attributes, options and default settings. */
export function CategoryFormModal({
  category,
  parent,
  onClose,
}: {
  category?: Category;
  /** Parent of a new category. */
  parent?: string;
  onClose: () => void;
}) {
  const { t } = useTranslation();
  const [v, set] = useFormValues(() => categoryValues(category, parent));
  const categories = useAllCategories();
  const above = useEffectiveCategory(v.parent_id).data;
  const inherited = (above?.attributes ?? []).filter(
    (a) => !v.attributes.some((own) => own.key === a.key),
  );
  const form = useFormSave({
    validate: () =>
      categoryInput(
        v,
        (above?.fields ?? []).map((f) => f.key),
      ),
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
      <SelectField
        label={t('sales.categories.fields.parent_id')}
        hint={t('sales.categories.parentHint')}
        placeholder={t('sales.categories.noParent')}
        {...field('parent_id')}
        options={[
          { id: '', label: t('sales.categories.noParent') },
          ...parentOptions(categories, category?.id),
        ]}
      />
      <Section
        title={t('sales.categories.attributes')}
        hint={t('sales.categories.attributesHint')}
        error={errors.attributes}
      >
        <Inherited names={inherited.map((a) => a.label)} />
        {v.attributes.map((a, i) => {
          const at = `attributes[${i}].`;
          const n = i + 1;
          const locked = existing.has(a.key) && category?.attributes[i]?.key === a.key;
          return (
            // biome-ignore lint/suspicious/noArrayIndexKey: rows have no identity before saving
            <div key={i} className="flex flex-col gap-3 rounded-lg bg-secondary p-3">
              <div className="grid @md:grid-cols-2 gap-3">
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
      <OptionGroupsSection
        groups={v.option_groups}
        onChange={(option_groups) => set({ option_groups })}
        errors={errors}
        categories={categories}
        inherited={above?.option_groups}
      />
      <PersonalizationSection
        fields={v.fields}
        onChange={(fields) => set({ fields })}
        errors={errors}
        inherited={above?.fields}
      />
      <CategoryDefaultsSection
        v={v.defaults}
        set={(patch) => set({ defaults: { ...v.defaults, ...patch } })}
        errors={errors}
        inherited={above?.defaults}
      />
    </FormModal>
  );
}
