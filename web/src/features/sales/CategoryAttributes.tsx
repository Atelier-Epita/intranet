import { useTranslation } from 'react-i18next';
import { ATTRIBUTE_TYPES, type Attribute, type AttributeType } from '../../api/salesTypes';
import type { FieldErrors } from '../../components/form/errors';
import { CheckboxField, SelectField, TextAreaField, TextInput } from '../../components/form/fields';
import { type AttributeValues, attributeValues, MAX_ATTRIBUTES } from './categoryForm';
import { Inherited } from './Fold';
import { keyFromLabel } from './optionForm';
import { AddButton, RemoveButton, rowEditor, Section } from './rows';
import { canBeAxis } from './variantForm';

/** Attributes of a category; an inherited one is copied here to change it from here down. */
export function CategoryAttributes({
  attributes,
  saved = [],
  inherited,
  errors,
  onChange,
}: {
  attributes: AttributeValues[];
  /** Attributes stored on the category: their key cannot change. */
  saved?: readonly Attribute[];
  inherited: readonly Attribute[];
  errors: FieldErrors;
  onChange: (attributes: AttributeValues[]) => void;
}) {
  const { t } = useTranslation();
  const rows = rowEditor(attributes, onChange);
  const own = new Set(attributes.map((a) => a.key));
  const above = new Set(inherited.map((a) => a.key));
  return (
    <Section
      title={t('sales.categories.attributes')}
      hint={t('sales.categories.attributesHint')}
      error={errors.attributes}
    >
      <Inherited
        items={inherited.filter((a) => !own.has(a.key)).map((a) => ({ id: a.key, name: a.label }))}
        onOverride={(key) => rows.addAll(attributeValues(inherited.filter((a) => a.key === key)))}
      />
      {attributes.map((a, i) => {
        const at = `attributes[${i}].`;
        const n = i + 1;
        const overrides = above.has(a.key);
        const locked = overrides || (a.key !== '' && saved[i]?.key === a.key);
        return (
          // biome-ignore lint/suspicious/noArrayIndexKey: rows have no identity before saving
          <div key={i} className="bg-secondary flex flex-col gap-3 rounded-lg p-3">
            <div className="grid gap-3 @md:grid-cols-2">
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
                hint={t(
                  overrides
                    ? 'sales.categories.keyInherited'
                    : locked
                      ? 'sales.categories.keyLocked'
                      : 'sales.categories.keyHint',
                )}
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
            {canBeAxis(a) && (
              <CheckboxField
                label={t('sales.categories.fields.variant')}
                hint={t('sales.categories.variantHint')}
                checked={a.variant}
                onChange={(variant) => rows.update(i, { variant })}
              />
            )}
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
        isDisabled={attributes.length >= MAX_ATTRIBUTES}
        onPress={() =>
          rows.add({
            key: '',
            label: '',
            type: 'text',
            required: false,
            options: '',
            variant: false,
          })
        }
      />
    </Section>
  );
}
