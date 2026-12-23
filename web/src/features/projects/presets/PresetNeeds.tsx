import { Button } from '@ui/base/buttons/button';
import { Plus, Trash01 } from '@untitledui/icons';
import { useTranslation } from 'react-i18next';
import { NEED_KINDS, type NeedKind } from '../../../api/projectTypes';
import { SelectField, TextInput } from '../../../components/form/fields';
import { PanelSection } from '../../../components/PanelSection';
import { MAX_NEEDS, type PresetNeedValues } from './presetForm';

interface Props {
  value: readonly PresetNeedValues[];
  onChange: (needs: PresetNeedValues[]) => void;
  /** By `needs[<index>].<field>`. */
  errors: Partial<Record<string, string>>;
}

/** Needs added to each project made from the preset. */
export function PresetNeeds({ value, onChange, errors }: Props) {
  const { t } = useTranslation();
  const set = (index: number, change: Partial<PresetNeedValues>) =>
    onChange(value.map((n, i) => (i === index ? { ...n, ...change } : n)));
  const add = () =>
    onChange([
      ...value,
      {
        key: Math.max(-1, ...value.map((n) => n.key)) + 1,
        kind: 'material',
        description: '',
        quantity: '1',
        unit: '',
      },
    ]);
  return (
    <PanelSection title={t('projects.presets.needs')}>
      <ul className="flex flex-col gap-3 empty:hidden">
        {value.map((n, i) => (
          <li key={n.key} className="flex flex-col gap-3 rounded-lg border border-secondary p-3">
            <TextInput
              label={t('projects.needs.description')}
              value={n.description}
              onChange={(description) => set(i, { description })}
              error={errors[`needs[${i}].description`]}
              maxLength={500}
              isRequired
            />
            <div className="grid @md:grid-cols-3 grid-cols-2 gap-3">
              <SelectField
                label={t('projects.needs.kind')}
                value={n.kind}
                onChange={(kind) => set(i, { kind: kind as NeedKind })}
                options={NEED_KINDS.map((k) => ({ id: k, label: t(`projects.needKinds.${k}`) }))}
                className="@max-md:col-span-2"
              />
              <TextInput
                label={t('projects.needs.quantity')}
                inputMode="decimal"
                value={n.quantity}
                onChange={(quantity) => set(i, { quantity })}
                error={errors[`needs[${i}].quantity`]}
              />
              <TextInput
                label={t('projects.needs.unit')}
                value={n.unit}
                onChange={(unit) => set(i, { unit })}
                error={errors[`needs[${i}].unit`]}
                maxLength={16}
              />
            </div>
            <Button
              color="link-destructive"
              size="sm"
              iconLeading={Trash01}
              className="self-start"
              aria-label={t('projects.presets.removeNeed', {
                name: n.description || String(i + 1),
              })}
              onPress={() => onChange(value.filter((x) => x.key !== n.key))}
            >
              {t('common.delete')}
            </Button>
          </li>
        ))}
      </ul>
      <Button
        color="secondary"
        size="sm"
        iconLeading={Plus}
        className="self-start"
        isDisabled={value.length >= MAX_NEEDS}
        onPress={add}
      >
        {t('projects.needs.add')}
      </Button>
    </PanelSection>
  );
}
