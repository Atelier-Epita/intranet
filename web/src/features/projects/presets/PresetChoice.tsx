import { cx } from '@ui/utils/cx';
import { Radio, RadioGroup } from 'react-aria-components';
import { useTranslation } from 'react-i18next';
import type { ProjectPreset } from '../../../api/projectTypes';
import { StatusBadge } from '../../../components/StatusBadge';
import { moduleNames } from '../modules';

export interface PresetChoiceProps {
  presets: readonly ProjectPreset[];
  value: string;
  onChange: (id: string) => void;
}

/** Presets as cards telling what each one brings. */
export function PresetChoice({ presets, value, onChange }: PresetChoiceProps) {
  const { t } = useTranslation();
  return (
    <RadioGroup
      aria-label={t('projects.presets.choose')}
      value={value}
      onChange={onChange}
      className="flex flex-col gap-2"
    >
      {presets.map((p) => (
        <Radio
          key={p.id}
          value={p.id}
          className={({ isSelected, isFocusVisible }) =>
            cx(
              'ring-primary hover:bg-secondary relative flex cursor-pointer flex-col gap-1 rounded-xl p-4 text-sm ring-1 ring-inset',
              isSelected && 'bg-brand-primary ring-brand ring-2',
              isFocusVisible && 'outline-focus-ring outline-2 outline-offset-2',
            )
          }
        >
          <span className="text-primary flex flex-wrap items-center gap-2 font-semibold">
            {p.name}
            {p.is_default && <StatusBadge dot={false}>{t('projects.presets.usual')}</StatusBadge>}
          </span>
          {p.description && <span className="text-secondary">{p.description}</span>}
          <span className="text-tertiary">
            {p.modules.length > 0
              ? t('projects.presets.contains', { modules: moduleNames(t, p.modules) })
              : t('projects.modules.none')}
          </span>
          {p.needs.length > 0 && (
            <span className="text-tertiary">
              {t('projects.presets.needsCount', { count: p.needs.length })}
            </span>
          )}
        </Radio>
      ))}
    </RadioGroup>
  );
}
