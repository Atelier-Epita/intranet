import { useTranslation } from 'react-i18next';
import { ITEM_KINDS, UNITS } from '../../api/inventoryTypes';
import { Field } from '../../components/Field';
import { useSites, useTrainingTypes } from '../members/queries';
import { ProjectPicker } from '../projects/ProjectPicker';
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

/** Fields of the item create / edit form. */
export function ItemFormFields({ values, onChange, errors, create }: ItemFormFieldsProps) {
  const { t } = useTranslation();
  const sites = useSites();
  const trainings = useTrainingTypes();
  const set = <K extends keyof ItemValues>(key: K, value: ItemValues[K]) =>
    onChange({ ...values, [key]: value });
  const consumable = values.kind === 'consumable';

  const text = (key: TextKey, required = false, hint?: string) => (
    <Field
      key={key}
      name={key}
      label={t(`inventory.form.${key}`)}
      error={errors[key]}
      required={required}
      hint={hint}
    >
      {(a11y) => (
        <input
          {...a11y}
          className="input"
          value={values[key]}
          onChange={(e) => set(key, e.target.value)}
        />
      )}
    </Field>
  );
  const decimal = (key: 'price' | 'quantity' | 'low_stock_threshold' | 'unit_cost') => (
    <Field key={key} name={key} label={t(`inventory.form.${key}`)} error={errors[key]}>
      {(a11y) => (
        <input
          {...a11y}
          className="input"
          inputMode="decimal"
          value={values[key]}
          onChange={(e) => set(key, e.target.value)}
        />
      )}
    </Field>
  );

  return (
    <>
      <div className="form-grid">
        {create && (
          <Field name="kind" label={t('inventory.fields.kind')} required>
            {(a11y) => (
              <select
                {...a11y}
                className="input"
                value={values.kind}
                onChange={(e) => set('kind', e.target.value as ItemValues['kind'])}
              >
                {ITEM_KINDS.map((k) => (
                  <option key={k} value={k}>
                    {t(`inventory.kinds.${k}`)}
                  </option>
                ))}
              </select>
            )}
          </Field>
        )}
        {text('name', true)}
        {create && (
          <Field name="site_id" label={t('inventory.fields.site')} error={errors.site_id} required>
            {(a11y) => (
              <select
                {...a11y}
                className="input"
                value={values.site_id}
                onChange={(e) => onChange({ ...values, site_id: e.target.value, location_id: '' })}
              >
                <option value="">{t('inventory.bulk.choose')}</option>
                {sites.data?.map((s) => (
                  <option key={s.id} value={s.id}>
                    {s.name}
                  </option>
                ))}
              </select>
            )}
          </Field>
        )}
        {text('category')}
        {text('brand')}
        {text('model')}
        {text('serial')}
        <Field name="project_id" label={t('inventory.form.project_id')} error={errors.project_id}>
          {(a11y) => (
            <ProjectPicker
              {...a11y}
              value={values.project_id}
              site={values.site_id || undefined}
              onChange={(id) => set('project_id', id)}
            />
          )}
        </Field>
        {text('tags', false, t('inventory.form.tagsHint'))}
      </div>
      {create && (
        <LocationSelect
          key={values.site_id}
          site={values.site_id || undefined}
          value={values.location_id}
          label={t('inventory.fields.location')}
          onChange={(id) => set('location_id', id)}
        />
      )}
      <Field name="description" label={t('inventory.fields.description')}>
        {(a11y) => (
          <textarea
            {...a11y}
            className="input"
            maxLength={4000}
            value={values.description}
            onChange={(e) => set('description', e.target.value)}
          />
        )}
      </Field>
      {consumable && (
        <fieldset>
          <legend>{t('inventory.form.stock')}</legend>
          <div className="form-grid">
            {create && (
              <Field name="unit" label={t('inventory.form.unit')} required>
                {(a11y) => (
                  <select
                    {...a11y}
                    className="input"
                    value={values.unit}
                    onChange={(e) => set('unit', e.target.value as ItemValues['unit'])}
                  >
                    {UNITS.map((u) => (
                      <option key={u} value={u}>
                        {t(`inventory.units.${u}`)}
                      </option>
                    ))}
                  </select>
                )}
              </Field>
            )}
            {create && decimal('quantity')}
            {decimal('low_stock_threshold')}
            {decimal('unit_cost')}
          </div>
        </fieldset>
      )}
      <fieldset>
        <legend>{t('inventory.form.purchase')}</legend>
        <div className="form-grid">
          {text('supplier')}
          {decimal('price')}
          <Field name="purchase_date" label={t('inventory.form.purchase_date')}>
            {(a11y) => (
              <input
                {...a11y}
                type="date"
                className="input"
                value={values.purchase_date}
                onChange={(e) => set('purchase_date', e.target.value)}
              />
            )}
          </Field>
        </div>
      </fieldset>
      {!consumable && (trainings.data?.length ?? 0) > 0 && (
        <fieldset className="checks">
          <legend>{t('inventory.form.trainings')}</legend>
          {trainings.data?.map((tr) => (
            <label key={tr.id}>
              <input
                type="checkbox"
                checked={values.required_training_type_ids.includes(tr.id)}
                onChange={(e) =>
                  set(
                    'required_training_type_ids',
                    e.target.checked
                      ? [...values.required_training_type_ids, tr.id]
                      : values.required_training_type_ids.filter((x) => x !== tr.id),
                  )
                }
              />
              {tr.name}
            </label>
          ))}
        </fieldset>
      )}
      <Field
        name="custom_fields"
        label={t('inventory.form.custom_fields')}
        hint={t('inventory.form.customHint')}
        error={errors.custom_fields}
      >
        {(a11y) => (
          <textarea
            {...a11y}
            className="input"
            value={values.custom_fields}
            onChange={(e) => set('custom_fields', e.target.value)}
          />
        )}
      </Field>
    </>
  );
}
