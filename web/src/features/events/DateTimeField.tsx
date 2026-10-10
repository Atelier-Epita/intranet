import { useTranslation } from 'react-i18next';
import { DateField } from '../../components/form/DateField';
import { TextInput } from '../../components/form/fields';

export interface DateTimeFieldProps {
  label: string;
  /** `YYYY-MM-DDTHH:mm`, or `YYYY-MM-DD` when `dateOnly`; '' when empty. */
  value: string;
  onChange: (value: string) => void;
  /** All-day events: the time input is hidden. */
  dateOnly?: boolean;
  error?: string;
  isRequired?: boolean;
}

/** Date (calendar popover) and time inputs editing a wall-clock `YYYY-MM-DDTHH:mm` value. */
export function DateTimeField({
  label,
  value,
  onChange,
  dateOnly,
  error,
  isRequired,
}: DateTimeFieldProps) {
  const { t } = useTranslation();
  const day = value.slice(0, 10);
  const time = value.slice(11, 16);
  if (dateOnly) {
    return (
      <DateField
        label={label}
        value={day}
        onChange={onChange}
        error={error}
        isRequired={isRequired}
      />
    );
  }
  return (
    <div className="flex min-w-0 flex-wrap items-start gap-3">
      <DateField
        label={label}
        className="min-w-0 flex-1 basis-40"
        value={day}
        onChange={(d) => onChange(d ? `${d}T${time || '09:00'}` : '')}
        error={error}
        isRequired={isRequired}
      />
      <TextInput
        label={t('eventsApp.fields.time', { label })}
        className="w-32 shrink-0"
        type="time"
        value={time}
        onChange={(next) => onChange(day && next ? `${day}T${next}` : day)}
      />
    </div>
  );
}
