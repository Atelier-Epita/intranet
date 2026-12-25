import { useTranslation } from 'react-i18next';
import {
  FIELD_TYPES,
  type FieldType,
  type PersonalizationField,
} from '../../api/personalizationTypes';
import type { Category, EffectiveOptionGroup } from '../../api/salesTypes';
import type { FieldErrors } from '../../components/form/errors';
import { CheckboxField, SelectField, TextInput } from '../../components/form/fields';
import { categoryOptions } from './categoryTree';
import { Fold, Inherited } from './Fold';
import {
  EMPTY_FIELD,
  type FieldValues,
  fieldValues,
  type GroupValues,
  groupValues,
  MAX_FIELDS,
} from './optionForm';
import { AddButton, RemoveButton, rowEditor } from './rows';

const hasErrorsAt = (errors: FieldErrors, at: string) =>
  Object.keys(errors).some((key) => key.startsWith(at));

/** Categories whose articles can be added to the articles sold ("options"). */
export function OptionGroupsSection({
  groups,
  onChange,
  errors,
  categories,
  inherited = [],
}: {
  groups: GroupValues[];
  onChange: (groups: GroupValues[]) => void;
  errors: FieldErrors;
  categories: readonly Category[];
  inherited?: readonly EffectiveOptionGroup[];
}) {
  const { t } = useTranslation();
  const rows = rowEditor(groups, onChange);
  const options = categoryOptions(categories);
  const used = new Set(groups.map((g) => g.category_id));
  const above = inherited.filter((g) => !used.has(g.category_id));
  return (
    <Fold
      title={t('sales.options.groups')}
      hint={t('sales.options.groupsHint')}
      count={groups.length + above.length}
      defaultOpen={groups.length > 0}
      hasErrors={hasErrorsAt(errors, 'option_groups[')}
      error={errors.option_groups}
    >
      <Inherited
        items={above.map((g) => ({ id: g.category_id, name: g.name }))}
        onOverride={(id) => rows.addAll(groupValues(above.filter((g) => g.category_id === id)))}
      />
      {groups.map((group, i) => {
        const at = `option_groups[${i}].`;
        const n = i + 1;
        return (
          <div
            // biome-ignore lint/suspicious/noArrayIndexKey: rows have no identity before saving
            key={i}
            className="bg-secondary flex flex-wrap items-end gap-3 rounded-lg p-3"
          >
            <SelectField
              className="min-w-48 flex-[2]"
              label={t('sales.options.groupCategory', { n })}
              value={group.category_id}
              error={errors[`${at}category_id`]}
              onChange={(category_id) => rows.update(i, { category_id })}
              options={options.filter((o) => o.id === group.category_id || !used.has(o.id))}
            />
            <TextInput
              className="w-32"
              label={t('sales.options.max')}
              placeholder={t('sales.options.unlimited')}
              inputMode="numeric"
              value={group.max}
              error={errors[`${at}max`]}
              onChange={(max) => rows.update(i, { max })}
            />
            <CheckboxField
              className="mb-2"
              label={t('sales.options.required')}
              checked={group.required}
              onChange={(required) => rows.update(i, { required })}
            />
            <RemoveButton
              label={t('sales.options.removeGroup', { n })}
              onPress={() => rows.remove(i)}
            />
          </div>
        );
      })}
      <AddButton
        label={t('sales.options.addGroup')}
        isDisabled={options.length === 0}
        onPress={() => rows.add({ category_id: '', required: false, max: '' })}
      />
    </Fold>
  );
}

/** Texts, files and pictures asked for when the article is sold. */
export function PersonalizationSection({
  fields,
  onChange,
  errors,
  inherited = [],
}: {
  fields: FieldValues[];
  onChange: (fields: FieldValues[]) => void;
  errors: FieldErrors;
  inherited?: readonly PersonalizationField[];
}) {
  const { t } = useTranslation();
  const rows = rowEditor(fields, onChange);
  const above = inherited.filter((f) => !fields.some((own) => own.key === f.key));
  return (
    <Fold
      title={t('sales.options.personalization')}
      hint={t('sales.options.personalizationHint')}
      count={fields.length + above.length}
      defaultOpen={fields.length > 0}
      hasErrors={hasErrorsAt(errors, 'fields[')}
      error={errors.fields}
    >
      <Inherited
        items={above.map((f) => ({ id: f.key, name: f.label }))}
        onOverride={(key) => rows.addAll(fieldValues(above.filter((f) => f.key === key)))}
      />
      {fields.map((field, i) => {
        const at = `fields[${i}].`;
        const n = i + 1;
        const limit = field.type === 'text' ? 'max_length' : 'max_files';
        return (
          <div
            // biome-ignore lint/suspicious/noArrayIndexKey: rows have no identity before saving
            key={i}
            className="bg-secondary flex flex-col gap-3 rounded-lg p-3"
          >
            <div className="grid gap-3 @md:grid-cols-2">
              <TextInput
                label={t('sales.options.fieldLabel', { n })}
                value={field.label}
                maxLength={100}
                error={errors[`${at}label`] ?? errors[`${at}key`]}
                onChange={(label) => rows.update(i, { label })}
              />
              <SelectField
                label={t('sales.options.fieldType')}
                value={field.type}
                error={errors[`${at}type`]}
                onChange={(type) => rows.update(i, { type: type as FieldType })}
                options={FIELD_TYPES.map((x) => ({
                  id: x,
                  label: t(`sales.options.fieldTypes.${x}`),
                }))}
              />
              <TextInput
                label={t('sales.options.help')}
                value={field.help}
                maxLength={300}
                error={errors[`${at}help`]}
                onChange={(help) => rows.update(i, { help })}
              />
              <TextInput
                label={t(`sales.options.${limit}`)}
                inputMode="numeric"
                value={field[limit]}
                error={errors[at + limit]}
                onChange={(value) => rows.update(i, { [limit]: value })}
              />
            </div>
            <div className="flex items-end justify-between gap-3">
              <CheckboxField
                className="mb-2"
                label={t('sales.options.required')}
                checked={field.required}
                onChange={(required) => rows.update(i, { required })}
              />
              <RemoveButton
                label={t('sales.options.removeField', { n })}
                onPress={() => rows.remove(i)}
              />
            </div>
          </div>
        );
      })}
      <AddButton
        label={t('sales.options.addField')}
        isDisabled={fields.length >= MAX_FIELDS}
        onPress={() => rows.add(EMPTY_FIELD)}
      />
    </Fold>
  );
}
