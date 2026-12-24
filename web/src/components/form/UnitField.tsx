import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import { isKnownUnit, UNITS } from '../../lib/units';
import { SelectField, TextInput } from './fields';

const OTHER = 'other';

/** Unit chosen in the usual list, or typed after "Other". */
export function UnitField({
  label,
  value,
  onChange,
  error,
  noneLabel = '—',
}: {
  label: string;
  value: string;
  onChange: (unit: string) => void;
  error?: string;
  /** Text of the empty choice. */
  noneLabel?: string;
}) {
  const { t } = useTranslation();
  const [picked, setPicked] = useState(false);
  const isOther = value === '' ? picked : !isKnownUnit(value);
  return (
    <div className="flex min-w-0 flex-col gap-2">
      <SelectField
        label={label}
        value={isOther ? OTHER : value}
        error={isOther ? undefined : error}
        placeholder={noneLabel}
        onChange={(unit) => {
          setPicked(unit === OTHER);
          onChange(unit === OTHER ? '' : unit);
        }}
        options={[
          { id: '', label: noneLabel },
          ...UNITS.map((u) => ({ id: u, label: u })),
          { id: OTHER, label: t('ui.form.otherUnit') },
        ]}
      />
      {isOther && (
        <TextInput
          label={t('ui.form.unitName')}
          maxLength={16}
          value={value}
          error={error}
          onChange={(unit) => {
            setPicked(true);
            onChange(unit);
          }}
        />
      )}
    </div>
  );
}
