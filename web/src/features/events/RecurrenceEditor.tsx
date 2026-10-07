import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import { Field } from '../../components/Field';
import { formatDate, formatDateTime } from '../../lib/dates';
import { zonedToIso } from '../../lib/zonedTime';
import styles from './Events.module.css';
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
  const { value: v, onChange, start, allDay, timeZone, errors = {} } = props;
  const { t, i18n } = useTranslation();
  const locale = i18n.language;
  const [exception, setException] = useState('');
  const set = (patch: Partial<RecurrenceValues>) => onChange({ ...v, ...patch });
  const time = allDay ? '' : start.slice(10);

  function addException() {
    const iso = zonedToIso(`${exception}${time}`, timeZone);
    if (!iso || v.exdates.some((d) => Date.parse(d) === Date.parse(iso))) return;
    set({ exdates: [...v.exdates, iso].sort((a, b) => Date.parse(a) - Date.parse(b)) });
    setException('');
  }

  const repeats = v.freq !== 'none';
  return (
    <fieldset className={styles.recurrence}>
      <legend>{t('eventsApp.recurrence.title')}</legend>
      <Field name="freq" label={t('eventsApp.recurrence.freq')}>
        {(a11y) => (
          <select
            {...a11y}
            className="input"
            value={v.freq}
            onChange={(e) => set({ freq: e.target.value as Freq })}
          >
            {FREQS.map((f) => (
              <option key={f} value={f}>
                {t(`eventsApp.recurrence.freqs.${f}`)}
              </option>
            ))}
          </select>
        )}
      </Field>
      {v.freq === 'custom' && (
        <Field
          name="custom"
          label={t('eventsApp.recurrence.custom')}
          hint={t('eventsApp.recurrence.customHint')}
          error={errors.custom}
        >
          {(a11y) => (
            <input
              {...a11y}
              className="input"
              spellCheck={false}
              value={v.custom}
              onChange={(e) => set({ custom: e.target.value })}
            />
          )}
        </Field>
      )}
      {repeats && v.freq !== 'custom' && (
        <>
          <Field
            name="interval"
            label={t(`eventsApp.recurrence.interval.${v.freq as 'daily' | 'weekly' | 'monthly'}`)}
            error={errors.interval}
          >
            {(a11y) => (
              <input
                {...a11y}
                type="number"
                min={1}
                max={365}
                className="input"
                value={v.interval}
                onChange={(e) => set({ interval: e.target.value })}
              />
            )}
          </Field>
          {v.freq === 'weekly' && (
            <fieldset className={styles.weekdays}>
              <legend>{t('eventsApp.recurrence.weekdays')}</legend>
              {WEEKDAYS.map((d) => (
                <label key={d}>
                  <input
                    type="checkbox"
                    checked={v.byDay.includes(d)}
                    onChange={(e) =>
                      set({
                        byDay: e.target.checked ? [...v.byDay, d] : v.byDay.filter((x) => x !== d),
                      })
                    }
                  />{' '}
                  {weekdayName(d, locale)}
                </label>
              ))}
            </fieldset>
          )}
          <Field name="end" label={t('eventsApp.recurrence.end')}>
            {(a11y) => (
              <select
                {...a11y}
                className="input"
                value={v.end}
                onChange={(e) => set({ end: e.target.value as RecurrenceEnd })}
              >
                {ENDS.map((end) => (
                  <option key={end} value={end}>
                    {t(`eventsApp.recurrence.ends.${end}`)}
                  </option>
                ))}
              </select>
            )}
          </Field>
          {v.end === 'until' && (
            <Field name="until" label={t('eventsApp.recurrence.until')} error={errors.until}>
              {(a11y) => (
                <input
                  {...a11y}
                  type="date"
                  className="input"
                  value={v.until}
                  onChange={(e) => set({ until: e.target.value })}
                />
              )}
            </Field>
          )}
          {v.end === 'count' && (
            <Field name="count" label={t('eventsApp.recurrence.count')} error={errors.count}>
              {(a11y) => (
                <input
                  {...a11y}
                  type="number"
                  min={1}
                  max={1000}
                  className="input"
                  value={v.count}
                  onChange={(e) => set({ count: e.target.value })}
                />
              )}
            </Field>
          )}
        </>
      )}
      <p role="status" className="muted">
        {recurrenceSummary(v, t, locale)}
      </p>
      {repeats && (
        <div>
          <h3>{t('eventsApp.recurrence.exceptions')}</h3>
          {v.exdates.length === 0 ? (
            <p className="muted">{t('eventsApp.recurrence.noExceptions')}</p>
          ) : (
            <ul className={styles.exdates}>
              {v.exdates.map((d) => {
                const label = allDay ? formatDate(d, locale) : formatDateTime(d, locale, timeZone);
                return (
                  <li key={d}>
                    <span>{label}</span>
                    <button
                      type="button"
                      className="button button-small"
                      aria-label={t('eventsApp.recurrence.removeException', { date: label })}
                      onClick={() => set({ exdates: v.exdates.filter((x) => x !== d) })}
                    >
                      {t('common.remove')}
                    </button>
                  </li>
                );
              })}
            </ul>
          )}
          <div className="actions">
            <Field name="exception" label={t('eventsApp.recurrence.addException')}>
              {(a11y) => (
                <input
                  {...a11y}
                  type="date"
                  className="input"
                  value={exception}
                  onChange={(e) => setException(e.target.value)}
                />
              )}
            </Field>
            <button
              type="button"
              className="button"
              disabled={!exception || (!allDay && !time)}
              onClick={addException}
            >
              {t('eventsApp.recurrence.exclude')}
            </button>
          </div>
        </div>
      )}
    </fieldset>
  );
}
