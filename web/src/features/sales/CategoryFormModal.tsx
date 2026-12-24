import { useTranslation } from 'react-i18next';
import { createCategory, updateCategory } from '../../api/sales';
import type { Category } from '../../api/salesTypes';
import { FormModal } from '../../components/form/FormModal';
import { SelectField, TextAreaField, TextInput } from '../../components/form/fields';
import { bindFields, useFormValues } from '../../components/form/formValues';
import { useFormSave } from '../../components/form/useFormSave';
import { salesKeys } from './access';
import { CategoryAttributes } from './CategoryAttributes';
import { CategoryDefaultsSection } from './CategoryDefaultsSection';
import { categoryFieldErrors, categoryInput, categoryValues } from './categoryForm';
import { parentOptions } from './categoryTree';
import { OptionGroupsSection, PersonalizationSection } from './OptionSections';
import { useAllCategories, useEffectiveCategory } from './queries';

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
  const { t, i18n } = useTranslation();
  const [v, set] = useFormValues(() => categoryValues(category, parent, i18n.language));
  const categories = useAllCategories();
  const above = useEffectiveCategory(v.parent_id).data;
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
      <CategoryAttributes
        attributes={v.attributes}
        saved={category?.attributes}
        inherited={above?.attributes ?? []}
        errors={errors}
        onChange={(attributes) => set({ attributes })}
      />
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
