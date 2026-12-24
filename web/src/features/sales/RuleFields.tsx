import { useTranslation } from 'react-i18next';
import type { PriceMode } from '../../api/salesTypes';
import { SelectField, TextInput } from '../../components/form/fields';
import type { RuleValues } from './pricing';

export interface RuleFieldsProps {
  label: string;
  /** Mode '' shows the placeholder: nothing chosen, or several values. */
  rule: RuleValues;
  modes: readonly { id: PriceMode | ''; label: string }[];
  onChange: (rule: RuleValues) => void;
  /** A fixed rule has its price here too. */
  typed?: boolean;
  placeholder?: string;
  valuePlaceholder?: string;
  hint?: string;
  errors: { mode?: string; value?: string };
}

/** How a price is set, with its amount or percentage. */
export function RuleFields({
  label,
  rule,
  modes,
  onChange,
  typed = true,
  placeholder,
  valuePlaceholder,
  hint,
  errors,
}: RuleFieldsProps) {
  const { t } = useTranslation();
  const { mode } = rule;
  const hasValue = mode === 'amount' || mode === 'percent' || (typed && mode === 'fixed');
  return (
    <>
      <SelectField
        label={label}
        value={mode}
        placeholder={placeholder}
        error={errors.mode}
        hint={hint}
        onChange={(next) => next !== mode && onChange({ mode: next as PriceMode, value: '' })}
        options={modes}
      />
      {hasValue && (
        <TextInput
          label={t(`sales.pricing.values.${mode}`)}
          isRequired
          inputMode="decimal"
          placeholder={valuePlaceholder}
          value={rule.value}
          error={errors.value}
          onChange={(value) => onChange({ mode, value })}
        />
      )}
    </>
  );
}
