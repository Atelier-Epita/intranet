import { type CalendarDate, parseDate } from '@internationalized/date';
import { Calendar } from '@ui/application/date-picker/calendar';
import { RangeCalendar } from '@ui/application/date-picker/range-calendar';
import { HintText } from '@ui/base/input/hint-text';
import { Label } from '@ui/base/input/label';
import { cx } from '@ui/utils/cx';
import { Calendar as CalendarIcon } from '@untitledui/icons';
import type { ReactNode } from 'react';
import {
  Button as AriaButton,
  DateInput as AriaDateInput,
  DatePicker as AriaDatePicker,
  DateRangePicker as AriaDateRangePicker,
  DateSegment as AriaDateSegment,
  Dialog as AriaDialog,
  Group as AriaGroup,
  Popover as AriaPopover,
} from 'react-aria-components';
import { useTranslation } from 'react-i18next';
import { useErrorMessage } from './errors';

/** Parses `YYYY-MM-DD` (empty or invalid → null). */
export function toCalendarDate(value: string | undefined): CalendarDate | null {
  if (!value) return null;
  try {
    return parseDate(value.slice(0, 10));
  } catch {
    return null;
  }
}

interface DateFieldBase {
  label: string;
  error?: string;
  hint?: ReactNode;
  isRequired?: boolean;
  isDisabled?: boolean;
  /** Bounds as `YYYY-MM-DD`. */
  min?: string;
  max?: string;
  className?: string;
}

const POPOVER =
  'rounded-2xl bg-primary p-4 shadow-xl ring-1 ring-secondary_alt entering:fade-in entering:animate-in exiting:fade-out exiting:animate-out';

const GROUP =
  'flex min-h-10 items-center gap-1 rounded-lg bg-primary pl-3 shadow-xs ring-1 ring-primary ring-inset focus-within:ring-2 focus-within:ring-brand invalid:ring-error_subtle';

/** Typed date segments (day / month / year, localized order). */
function Segments({ slot }: { slot?: 'start' | 'end' }) {
  return (
    <AriaDateInput slot={slot} className="text-md flex min-w-0 py-2 sm:text-sm">
      {(segment) => (
        <AriaDateSegment
          segment={segment}
          className={cx(
            'text-primary focus:bg-brand-solid rounded px-0.5 tabular-nums caret-transparent focus:text-black focus:outline-hidden',
            segment.isPlaceholder && 'text-placeholder',
            segment.type === 'literal' && 'text-fg-quaternary',
          )}
        />
      )}
    </AriaDateInput>
  );
}

function CalendarButton() {
  const { t } = useTranslation();
  return (
    <AriaButton
      aria-label={t('ui.date.open')}
      className="touch-target text-fg-quaternary outline-focus-ring hover:bg-primary_hover relative mr-1 inline-flex size-8 shrink-0 cursor-pointer items-center justify-center rounded-md focus-visible:outline-2"
    >
      <CalendarIcon className="size-4" aria-hidden="true" />
    </AriaButton>
  );
}

export interface DateFieldProps extends DateFieldBase {
  /** `YYYY-MM-DD` ('' when empty). */
  value: string;
  onChange: (value: string) => void;
}

/** Date input (typed segments, localized) with a calendar popover (Untitled UI calendar). */
export function DateField({
  label,
  value,
  onChange,
  error,
  hint,
  min,
  max,
  className,
  ...props
}: DateFieldProps) {
  const message = useErrorMessage()(error);
  return (
    <AriaDatePicker
      {...props}
      className={cx('flex flex-col gap-1.5', className)}
      value={toCalendarDate(value)}
      onChange={(date) => onChange(date ? date.toString() : '')}
      minValue={toCalendarDate(min)}
      maxValue={toCalendarDate(max)}
      isInvalid={Boolean(error)}
      validationBehavior="aria"
    >
      <Label isRequired={props.isRequired}>{label}</Label>
      <AriaGroup className={GROUP}>
        <div className="flex-1">
          <Segments />
        </div>
        <CalendarButton />
      </AriaGroup>
      {(message ?? hint) && <HintText isInvalid={Boolean(error)}>{message ?? hint}</HintText>}
      <AriaPopover placement="bottom start" offset={8} className={POPOVER}>
        <AriaDialog className="outline-hidden">
          <Calendar>
            <span />
          </Calendar>
        </AriaDialog>
      </AriaPopover>
    </AriaDatePicker>
  );
}

export interface DateRange {
  start: string;
  end: string;
}

export interface DateRangeFieldProps extends DateFieldBase {
  value: DateRange | null;
  onChange: (value: DateRange | null) => void;
}

/** Date range input with a two-month calendar on wide screens (one on phones). */
export function DateRangeField({
  label,
  value,
  onChange,
  error,
  hint,
  min,
  max,
  className,
  ...props
}: DateRangeFieldProps) {
  const message = useErrorMessage()(error);
  const start = toCalendarDate(value?.start);
  const end = toCalendarDate(value?.end);
  return (
    <AriaDateRangePicker
      {...props}
      className={cx('flex flex-col gap-1.5', className)}
      value={start && end ? { start, end } : null}
      onChange={(range) =>
        onChange(range ? { start: range.start.toString(), end: range.end.toString() } : null)
      }
      minValue={toCalendarDate(min)}
      maxValue={toCalendarDate(max)}
      isInvalid={Boolean(error)}
      validationBehavior="aria"
    >
      <Label isRequired={props.isRequired}>{label}</Label>
      <AriaGroup className={cx(GROUP, 'flex-wrap')}>
        <Segments slot="start" />
        <span aria-hidden="true" className="text-quaternary">
          –
        </span>
        <Segments slot="end" />
        <span className="ml-auto">
          <CalendarButton />
        </span>
      </AriaGroup>
      {(message ?? hint) && <HintText isInvalid={Boolean(error)}>{message ?? hint}</HintText>}
      <AriaPopover placement="bottom start" offset={8} className={cx(POPOVER, 'p-0')}>
        <AriaDialog className="outline-hidden">
          <RangeCalendar />
        </AriaDialog>
      </AriaPopover>
    </AriaDateRangePicker>
  );
}
