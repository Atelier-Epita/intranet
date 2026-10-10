import type { ReactNode } from 'react';
import { useTranslation } from 'react-i18next';
import { ITEM_KINDS, UNITS } from '../../api/inventoryTypes';
import { DateField } from '../../components/form/DateField';
import { CheckboxField, SelectField, TextAreaField, TextInput } from '../../components/form/fields';
import { ProjectField } from '../common/ProjectField';
import { SiteField } from '../common/SiteField';
import { useTrainingTypes } from '../members/queries';
import type { ItemValues } from './itemForm';
import { LocationSelect } from './LocationSelect';

export interface ItemFormFieldsProps {
  values: ItemValues;
  onChange: (values: ItemValues) => void;
  errors: Record<string, string>;
  /** Creation also sets the kind, site, location and initial quantity. */
  create: boolean;
}

type TextKey = 'name' | 'category' | 'brand' | 'model' | 'serial' | 'tags' | 'supplier';
type DecimalKey = 'price' | 'quantity' | 'low_stock_threshold' | 'unit_cost';

function Group({ legend, children }: { legend: string; children: ReactNode }) {
  return (
    <fieldset className="flex flex-col gap-4 border-secondary border-t pt-4">
      <legend className="pr-2 font-semibold text-primary text-sm">{legend}</legend>
      <div className="grid gap-4 sm:grid-cols-2">{children}</div>
    </fieldset>
  );
}

/** Fields of the item create / edit form. */
export function ItemFormFields({ values, onChange, errors, create }: ItemFormFieldsProps) {
  const { t } = useTranslation();
  const trainings = useTrainingTypes();
  const set =
    <K extends keyof ItemValues>(key: K) =>
    (value: ItemValues[K]) =>
      onChange({ ...values, [key]: value });
  const consumable = values.kind === 'consumable';

  const text = (key: TextKey, required = false, hint?: string) => (
    <TextInput
      key={key}
      name={key}
      label={t(`inventory.form.${key}`)}
      isRequired={required}
      hint={hint}
      error={errors[key]}
      value={values[key]}
      onChange={set(key)}
    />
  );
  const decimal = (key: DecimalKey) => (
    <TextInput
      key={key}
      name={key}
      label={t(`inventory.form.${key}`)}
      inputMode="decimal"
      error={errors[key]}
      value={values[key]}
      onChange={set(key)}
    />
  );

  return (
    <>
      <div className="grid gap-4 sm:grid-cols-2">
        {create && (
          <SelectField
            label={t('inventory.fields.kind')}
            isRequired
            options={ITEM_KINDS.map((k) => ({ id: k, label: t(`inventory.kinds.${k}`) }))}
            value={values.kind}
            onChange={(kind) => set('kind')(kind as ItemValues['kind'])}
          />
        )}
        {text('name', true)}
        {create && (
          <SiteField
            defaultToMember
            label={t('inventory.fields.site')}
            isRequired
            error={errors.site_id}
            value={values.site_id}
            onChange={(site_id) => onChange({ ...values, site_id, location_id: '' })}
          />
        )}
        {text('category')}
        {text('brand')}
        {text('model')}
        {text('serial')}
        <ProjectField
          label={t('inventory.form.project_id')}
          value={values.project_id}
          site={values.site_id || undefined}
          error={errors.project_id}
          onChange={set('project_id')}
        />
        {text('tags', false, t('inventory.form.tagsHint'))}
      </div>
      {create && (
        <LocationSelect
          key={values.site_id}
          site={values.site_id || undefined}
          value={values.location_id}
          label={t('inventory.fields.location')}
          onChange={set('location_id')}
        />
      )}
      <TextAreaField
        label={t('inventory.fields.description')}
        maxLength={4000}
        rows={3}
        value={values.description}
        onChange={set('description')}
      />
      {consumable && (
        <Group legend={t('inventory.form.stock')}>
          {create && (
            <SelectField
              label={t('inventory.form.unit')}
              isRequired
              options={UNITS.map((u) => ({ id: u, label: t(`inventory.units.${u}`) }))}
              value={values.unit}
              onChange={(unit) => set('unit')(unit as ItemValues['unit'])}
            />
          )}
          {create && decimal('quantity')}
          {decimal('low_stock_threshold')}
          {decimal('unit_cost')}
        </Group>
      )}
      <Group legend={t('inventory.form.purchase')}>
        {text('supplier')}
        {decimal('price')}
        <DateField
          label={t('inventory.form.purchase_date')}
          value={values.purchase_date}
          onChange={set('purchase_date')}
        />
      </Group>
      {!consumable && (trainings.data?.length ?? 0) > 0 && (
        <fieldset className="flex flex-col gap-3 border-secondary border-t pt-4">
          <legend className="pr-2 font-semibold text-primary text-sm">
            {t('inventory.form.trainings')}
          </legend>
          {trainings.data?.map((tr) => (
            <CheckboxField
              key={tr.id}
              label={tr.name}
              checked={values.required_training_type_ids.includes(tr.id)}
              onChange={(checked) =>
                set('required_training_type_ids')(
                  checked
                    ? [...values.required_training_type_ids, tr.id]
                    : values.required_training_type_ids.filter((x) => x !== tr.id),
                )
              }
            />
          ))}
        </fieldset>
      )}
      <TextAreaField
        label={t('inventory.form.custom_fields')}
        hint={t('inventory.form.customHint')}
        error={errors.custom_fields}
        rows={3}
        value={values.custom_fields}
        onChange={set('custom_fields')}
      />
    </>
  );
}
