import { useMutation, useQueryClient } from '@tanstack/react-query';
import { Button } from '@ui/base/buttons/button';
import { ButtonUtility } from '@ui/base/buttons/button-utility';
import { Plus, Trash01 } from '@untitledui/icons';
import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import { createCategory, updateCategory } from '../../api/sales';
import {
  ATTRIBUTE_TYPES,
  type AttributeType,
  type Category,
  type CategoryInput,
} from '../../api/salesTypes';
import { mergeFieldErrors } from '../../components/form/errors';
import { FormModal } from '../../components/form/FormModal';
import { CheckboxField, SelectField, TextAreaField, TextInput } from '../../components/form/fields';
import { toast } from '../../components/toast';
import { salesKeys } from './access';
import {
  type AttributeValues,
  type CategoryValues,
  categoryFieldErrors,
  categoryInput,
  categoryValues,
  keyFromLabel,
  MAX_ATTRIBUTES,
} from './categoryForm';

/** Creation or edition of a category and its attribute schema. */
export function CategoryFormModal({
  category,
  onClose,
}: {
  category?: Category;
  onClose: () => void;
}) {
  const { t } = useTranslation();
  const client = useQueryClient();
  const [v, setV] = useState<CategoryValues>(() => categoryValues(category));
  const [errors, setErrors] = useState<Record<string, string>>({});
  const save = useMutation({
    mutationFn: (input: CategoryInput) =>
      category ? updateCategory(category.id, input) : createCategory(input),
    onSuccess: async () => {
      await client.invalidateQueries({ queryKey: salesKeys.all });
      toast.success(t('common.saved'));
      onClose();
    },
  });
  const all = categoryFieldErrors(mergeFieldErrors(errors, save.error));
  const existing = new Set(category?.attributes.map((a) => a.key));
  const update = (i: number, patch: Partial<AttributeValues>) =>
    setV((cur) => ({
      ...cur,
      attributes: cur.attributes.map((a, j) => (j === i ? { ...a, ...patch } : a)),
    }));

  return (
    <FormModal
      isOpen
      variant="slideout"
      size="lg"
      onOpenChange={(o) => !o && onClose()}
      title={category ? category.name : t('sales.categories.new')}
      onSubmit={() => {
        const { input, errors: found } = categoryInput(v);
        setErrors(found);
        if (input) save.mutate(input);
      }}
      isSubmitting={save.isPending}
      error={save.error}
    >
      <TextInput
        label={t('sales.categories.fields.name')}
        isRequired
        maxLength={200}
        value={v.name}
        error={all.name}
        onChange={(name) => setV((c) => ({ ...c, name }))}
      />
      <TextAreaField
        label={t('sales.categories.fields.description')}
        rows={2}
        maxLength={5000}
        value={v.description}
        error={all.description}
        onChange={(description) => setV((c) => ({ ...c, description }))}
      />
      <fieldset className="m-0 flex min-w-0 flex-col gap-4 border-0 border-secondary border-t p-0 pt-4">
        <legend className="float-left mb-1 w-full font-semibold text-md text-primary">
          {t('sales.categories.attributes')}
        </legend>
        <p className="-mt-2 text-sm text-tertiary">{t('sales.categories.attributesHint')}</p>
        {all.attributes && (
          <p role="alert" className="text-error-primary text-sm">
            {t(`validation.${all.attributes}` as 'validation.invalid')}
          </p>
        )}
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
                  error={all[`${at}label`]}
                  onChange={(label) =>
                    update(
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
                  error={all[`${at}key`]}
                  onChange={(key) => update(i, { key: key.toLowerCase() })}
                />
                <SelectField
                  label={t('sales.categories.fields.type')}
                  value={a.type}
                  error={all[`${at}type`]}
                  onChange={(type) => update(i, { type: type as AttributeType })}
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
                    onChange={(required) => update(i, { required })}
                  />
                  <ButtonUtility
                    className="mb-1.5"
                    color="tertiary"
                    size="xs"
                    icon={Trash01}
                    tooltip={t('sales.categories.removeAttribute', { n })}
                    aria-label={t('sales.categories.removeAttribute', { n })}
                    onPress={() =>
                      setV((c) => ({ ...c, attributes: c.attributes.filter((_, j) => j !== i) }))
                    }
                  />
                </div>
              </div>
              {a.type === 'enum' && (
                <TextAreaField
                  label={t('sales.categories.fields.options')}
                  hint={t('sales.categories.optionsHint')}
                  rows={3}
                  value={a.options}
                  error={all[`${at}options`]}
                  onChange={(options) => update(i, { options })}
                />
              )}
            </div>
          );
        })}
        <Button
          className="self-start"
          color="secondary"
          size="sm"
          iconLeading={Plus}
          isDisabled={v.attributes.length >= MAX_ATTRIBUTES}
          onPress={() =>
            setV((c) => ({
              ...c,
              attributes: [
                ...c.attributes,
                { key: '', label: '', type: 'text', required: false, options: '' },
              ],
            }))
          }
        >
          {t('sales.categories.addAttribute')}
        </Button>
      </fieldset>
    </FormModal>
  );
}
