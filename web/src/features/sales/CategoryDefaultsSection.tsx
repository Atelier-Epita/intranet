import { useTranslation } from 'react-i18next';
import { type CategoryDefaults, PRODUCT_KINDS, SOURCINGS } from '../../api/salesTypes';
import type { FieldErrors } from '../../components/form/errors';
import { SelectField, TextInput } from '../../components/form/fields';
import { formatRate, VAT_RATES } from '../../lib/money';
import type { DefaultsValues } from './categoryForm';
import { Fold } from './Fold';
import { errorsUnder } from './optionForm';
import { TasksEditor } from './TasksEditor';

/** Values the articles created in the category start with. */
export function CategoryDefaultsSection({
  v,
  set,
  errors: all,
  inherited = {},
}: {
  v: DefaultsValues;
  set: (patch: Partial<DefaultsValues>) => void;
  errors: FieldErrors;
  inherited?: CategoryDefaults;
}) {
  const { t, i18n } = useTranslation();
  const errors = errorsUnder(all, 'defaults.');
  const filled = [v.kind, v.unit, v.vat, v.sourcing].filter(Boolean).length + v.tasks.length;
  const vat = inherited.vat_rate_bp;
  const none = (value?: string) =>
    value ? t('sales.options.inheritedValue', { value }) : t('sales.options.noDefault');
  return (
    <Fold
      title={t('sales.options.defaults')}
      hint={t('sales.options.defaultsHint')}
      count={filled}
      defaultOpen={filled > 0}
      hasErrors={Object.keys(errors).length > 0}
    >
      <div className="grid @md:grid-cols-2 gap-4">
        <SelectField
          label={t('sales.products.fields.kind')}
          value={v.kind}
          error={errors.kind}
          onChange={(kind) => set({ kind: kind as DefaultsValues['kind'] })}
          placeholder={none(inherited.kind && t(`sales.kinds.${inherited.kind}`))}
          options={[
            { id: '', label: none(inherited.kind && t(`sales.kinds.${inherited.kind}`)) },
            ...PRODUCT_KINDS.map((k) => ({ id: k, label: t(`sales.kinds.${k}`) })),
          ]}
        />
        <TextInput
          label={t('sales.products.fields.unit')}
          maxLength={16}
          placeholder={inherited.unit || t('sales.products.unitPlaceholder')}
          value={v.unit}
          error={errors.unit}
          onChange={(unit) => set({ unit })}
        />
        <SelectField
          label={t('sales.products.fields.vat')}
          value={v.vat}
          error={errors.vat_rate_bp}
          onChange={(rate) => set({ vat: rate })}
          placeholder={none(typeof vat === 'number' ? formatRate(vat, i18n.language) : undefined)}
          options={[
            {
              id: '',
              label: none(typeof vat === 'number' ? formatRate(vat, i18n.language) : undefined),
            },
            ...VAT_RATES.map((r) => ({ id: String(r), label: formatRate(r, i18n.language) })),
          ]}
        />
        <SelectField
          label={t('sales.orders.fields.sourcing')}
          value={v.sourcing}
          error={errors.sourcing}
          onChange={(sourcing) => set({ sourcing: sourcing as DefaultsValues['sourcing'] })}
          placeholder={none(
            inherited.sourcing && t(`sales.orders.sourcings.${inherited.sourcing}`),
          )}
          options={[
            {
              id: '',
              label: none(inherited.sourcing && t(`sales.orders.sourcings.${inherited.sourcing}`)),
            },
            ...SOURCINGS.map((s) => ({ id: s, label: t(`sales.orders.sourcings.${s}`) })),
          ]}
        />
      </div>
      <p className="font-medium text-secondary text-sm">{t('sales.products.tasks')}</p>
      <TasksEditor tasks={v.tasks} onChange={(tasks) => set({ tasks })} errors={errors} />
    </Fold>
  );
}
