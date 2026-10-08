import { BadgeWithButton } from '@ui/base/badges/badges';
import { Button } from '@ui/base/buttons/button';
import { Checkbox } from '@ui/base/checkbox/checkbox';
import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import { DateField } from '../../components/form/DateField';
import { SelectField, TextInput } from '../../components/form/fields';
import { formatDate, formatDateTime } from '../../lib/dates';
import { zonedToIso } from '../../lib/zonedTime';
import {
  FREQS,
  type Freq,
  type RecurrenceEnd,
  type RecurrenceValues,
  recurrenceSummary,
  WEEKDAYS,
  weekdayName,
} from './rrule';

export interface RecurrenceEditorProps {
  value: RecurrenceValues;
  onChange: (value: RecurrenceValues) => void;
  /** Event start (`YYYY-MM-DDTHH:mm`, or `YYYY-MM-DD` when all-day), used for exceptions. */
  start: string;
  allDay: boolean;
  timeZone: string;
  /** Validation codes keyed by recurrence field. */
  errors?: Record<string, string>;
}

const ENDS: readonly RecurrenceEnd[] = ['never', 'until', 'count'];

/** Recurrence editor: frequency, interval, weekdays, end (date or count) and exceptions. */
export function RecurrenceEditor(props: RecurrenceEditorProps) {
  const { value: v, onChange, errors = {} } = props;
  const { t, i18n } = useTranslation();
  const locale = i18n.language;
  const set = (patch: Partial<RecurrenceValues>) => onChange({ ...v, ...patch });
  const repeats = v.freq !== 'none';
  const simple = repeats && v.freq !== 'custom';

  return (
    <fieldset className="flex min-w-0 flex-col gap-4 rounded-xl p-4 ring-1 ring-secondary">
      <legend className="px-1 font-semibold text-primary text-sm">
        {t('eventsApp.recurrence.title')}
      </legend>
      <div className="grid gap-4 sm:grid-cols-2">
        <SelectField
          label={t('eventsApp.recurrence.freq')}
          value={v.freq}
          onChange={(freq) => set({ freq: (freq || 'none') as Freq })}
          options={FREQS.map((f) => ({ id: f, label: t(`eventsApp.recurrence.freqs.${f}`) }))}
        />
        {simple && (
          <TextInput
            label={t(`eventsApp.recurrence.interval.${v.freq as 'daily' | 'weekly' | 'monthly'}`)}
            type="number"
            inputMode="numeric"
            value={v.interval}
            onChange={(interval) => set({ interval })}
            error={errors.interval}
          />
        )}
      </div>
      {v.freq === 'custom' && (
        <TextInput
          label={t('eventsApp.recurrence.custom')}
          hint={t('eventsApp.recurrence.customHint')}
          value={v.custom}
          onChange={(custom) => set({ custom })}
          error={errors.custom}
        />
      )}
      {v.freq === 'weekly' && (
        <fieldset className="min-w-0">
          <legend className="mb-2 font-medium text-secondary text-sm">
            {t('eventsApp.recurrence.weekdays')}
          </legend>
          <div className="flex flex-wrap gap-x-4 gap-y-2">
            {WEEKDAYS.map((d) => (
              <Checkbox
                key={d}
                label={weekdayName(d, locale)}
                isSelected={v.byDay.includes(d)}
                onChange={(on) =>
                  set({ byDay: on ? [...v.byDay, d] : v.byDay.filter((x) => x !== d) })
                }
              />
            ))}
          </div>
        </fieldset>
      )}
      {simple && (
        <div className="grid gap-4 sm:grid-cols-2">
          <SelectField
            label={t('eventsApp.recurrence.end')}
            value={v.end}
            onChange={(end) => set({ end: (end || 'never') as RecurrenceEnd })}
            options={ENDS.map((e) => ({ id: e, label: t(`eventsApp.recurrence.ends.${e}`) }))}
          />
          {v.end === 'until' && (
            <DateField
              label={t('eventsApp.recurrence.until')}
              value={v.until}
              onChange={(until) => set({ until })}
              error={errors.until}
            />
          )}
          {v.end === 'count' && (
            <TextInput
              label={t('eventsApp.recurrence.count')}
              type="number"
              inputMode="numeric"
              value={v.count}
              onChange={(count) => set({ count })}
              error={errors.count}
            />
          )}
        </div>
      )}
      <p role="status" className="text-sm text-tertiary">
        {recurrenceSummary(v, t, locale)}
      </p>
      {repeats && <Exceptions {...props} />}
    </fieldset>
  );
}

/** Excluded occurrences of the series. */
function Exceptions({ value: v, onChange, start, allDay, timeZone }: RecurrenceEditorProps) {
  const { t, i18n } = useTranslation();
  const locale = i18n.language;
  const [exception, setException] = useState('');
  const time = allDay ? '' : start.slice(10);

  function addException() {
    const iso = zonedToIso(`${exception}${time}`, timeZone);
    if (!iso || v.exdates.some((d) => Date.parse(d) === Date.parse(iso))) return;
    const exdates = [...v.exdates, iso].sort((a, b) => Date.parse(a) - Date.parse(b));
    onChange({ ...v, exdates });
    setException('');
  }

  return (
    <div className="flex flex-col gap-3">
      <h3 className="font-semibold text-primary text-sm">{t('eventsApp.recurrence.exceptions')}</h3>
      {v.exdates.length === 0 ? (
        <p className="text-sm text-tertiary">{t('eventsApp.recurrence.noExceptions')}</p>
      ) : (
        <ul className="flex flex-wrap gap-2">
          {v.exdates.map((d) => {
            const label = allDay ? formatDate(d, locale) : formatDateTime(d, locale, timeZone);
            return (
              <li key={d}>
                <BadgeWithButton
                  color="gray"
                  size="md"
                  buttonLabel={t('eventsApp.recurrence.removeException', { date: label })}
                  onButtonClick={() =>
                    onChange({ ...v, exdates: v.exdates.filter((x) => x !== d) })
                  }
                >
                  {label}
                </BadgeWithButton>
              </li>
            );
          })}
        </ul>
      )}
      <div className="flex flex-wrap items-end gap-3">
        <DateField
          label={t('eventsApp.recurrence.addException')}
          className="min-w-0 flex-1 basis-48"
          value={exception}
          onChange={setException}
        />
        <Button
          color="secondary"
          size="md"
          isDisabled={!exception || (!allDay && !time)}
          onPress={addException}
        >
          {t('eventsApp.recurrence.exclude')}
        </Button>
      </div>
    </div>
  );
}
