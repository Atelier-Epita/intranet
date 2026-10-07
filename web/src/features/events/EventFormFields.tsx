import { useTranslation } from 'react-i18next';
import { VISIBILITIES } from '../../api/eventTypes';
import { Field } from '../../components/Field';
import { timeZones } from '../../lib/zonedTime';
import { useSites } from '../members/queries';
import { ProjectPicker } from '../projects/ProjectPicker';
import { EventItemsPicker } from './EventItemsPicker';
import { type EventValues, ULID, withAllDay } from './eventForm';
import { InviteesPicker } from './InviteesPicker';
import { RecurrenceEditor } from './RecurrenceEditor';

export interface EventFormFieldsProps {
  values: EventValues;
  onChange: (values: EventValues) => void;
  errors: Record<string, string>;
}

const ZONES = timeZones();

/** Fields of the event form. */
export function EventFormFields({ values: v, onChange, errors }: EventFormFieldsProps) {
  const { t } = useTranslation();
  const sites = useSites();
  const set = <K extends keyof EventValues>(key: K, value: EventValues[K]) =>
    onChange({ ...v, [key]: value });
  const dateType = v.all_day ? 'date' : 'datetime-local';
  const recurrenceErrors = Object.fromEntries(
    Object.entries(errors)
      .filter(([k]) => k.startsWith('recurrence.'))
      .map(([k, e]) => [k.slice('recurrence.'.length), e]),
  );

  return (
    <div className="form-grid">
      <Field name="title" label={t('eventsApp.fields.title')} error={errors.title} required>
        {(a11y) => (
          <input
            {...a11y}
            className="input"
            maxLength={200}
            value={v.title}
            onChange={(e) => set('title', e.target.value)}
          />
        )}
      </Field>
      <Field
        name="description"
        label={t('eventsApp.fields.description')}
        error={errors.description}
      >
        {(a11y) => (
          <textarea
            {...a11y}
            className="input"
            rows={4}
            value={v.description}
            onChange={(e) => set('description', e.target.value)}
          />
        )}
      </Field>
      <label>
        <input
          type="checkbox"
          checked={v.all_day}
          onChange={(e) => onChange(withAllDay(v, e.target.checked))}
        />{' '}
        {t('eventsApp.fields.allDay')}
      </label>
      <Field name="start" label={t('eventsApp.fields.start')} error={errors.start} required>
        {(a11y) => (
          <input
            {...a11y}
            type={dateType}
            className="input"
            value={v.start}
            onChange={(e) => set('start', e.target.value)}
          />
        )}
      </Field>
      <Field
        name="end"
        label={v.all_day ? t('eventsApp.fields.lastDay') : t('eventsApp.fields.end')}
        error={errors.end}
        required
      >
        {(a11y) => (
          <input
            {...a11y}
            type={dateType}
            className="input"
            value={v.end}
            onChange={(e) => set('end', e.target.value)}
          />
        )}
      </Field>
      <Field name="timezone" label={t('eventsApp.fields.timezone')} error={errors.timezone}>
        {(a11y) => (
          <select
            {...a11y}
            className="input"
            value={v.timezone}
            onChange={(e) => set('timezone', e.target.value)}
          >
            {(ZONES.includes(v.timezone) ? ZONES : [v.timezone, ...ZONES]).map((z) => (
              <option key={z} value={z}>
                {z}
              </option>
            ))}
          </select>
        )}
      </Field>
      <Field name="site_id" label={t('eventsApp.fields.site')} error={errors.site_id} required>
        {(a11y) => (
          <select
            {...a11y}
            className="input"
            value={v.site_id}
            onChange={(e) => set('site_id', e.target.value)}
          >
            <option value="">{t('eventsApp.fields.chooseSite')}</option>
            {sites.data?.map((s) => (
              <option key={s.id} value={s.id}>
                {s.name}
              </option>
            ))}
          </select>
        )}
      </Field>
      <Field name="location" label={t('eventsApp.fields.location')} error={errors.location}>
        {(a11y) => (
          <input
            {...a11y}
            className="input"
            maxLength={200}
            value={v.location}
            onChange={(e) => set('location', e.target.value)}
          />
        )}
      </Field>
      <Field
        name="project_id"
        label={t('eventsApp.fields.project')}
        hint={t('eventsApp.fields.projectHint')}
        error={errors.project_id}
      >
        {(a11y) => (
          <ProjectPicker
            {...a11y}
            value={v.project_id}
            site={v.site_id || undefined}
            onChange={(project) => set('project_id', project)}
          />
        )}
      </Field>
      <label>
        <input
          type="checkbox"
          checked={v.external_guests_allowed}
          onChange={(e) => set('external_guests_allowed', e.target.checked)}
        />{' '}
        {t('eventsApp.fields.externalGuests')}
      </label>
      <EventItemsPicker
        value={v.item_ids}
        onChange={(ids) => set('item_ids', ids)}
        site={v.site_id || undefined}
      />
      <RecurrenceEditor
        value={v.recurrence}
        onChange={(recurrence) => set('recurrence', recurrence)}
        start={v.start}
        allDay={v.all_day}
        timeZone={v.timezone}
        errors={recurrenceErrors}
      />
      <VisibilityFields values={v} onChange={onChange} />
    </div>
  );
}

function VisibilityFields({ values: v, onChange }: Omit<EventFormFieldsProps, 'errors'>) {
  const { t } = useTranslation();
  return (
    <fieldset className="checks">
      <legend>{t('eventsApp.fields.visibility')}</legend>
      {VISIBILITIES.map((vis) => (
        <label key={vis}>
          <input
            type="radio"
            name="visibility"
            value={vis}
            checked={v.visibility === vis}
            onChange={() => onChange({ ...v, visibility: vis })}
          />{' '}
          {t(`eventsApp.visibility.${vis}`)}{' '}
          <span className="muted hint">{t(`eventsApp.visibility.${vis}Hint`)}</span>
        </label>
      ))}
      {v.visibility === 'private' && (
        <>
          <InviteesPicker
            value={v}
            onChange={(patch) => onChange({ ...v, ...patch })}
            projectId={ULID.test(v.project_id.trim()) ? v.project_id.trim() : undefined}
          />
          <label>
            <input
              type="checkbox"
              checked={v.invite_read_private_holders}
              onChange={(e) => onChange({ ...v, invite_read_private_holders: e.target.checked })}
            />{' '}
            {t('eventsApp.fields.inviteHolders')}
          </label>
          <label>
            <input
              type="checkbox"
              checked={v.show_as_busy}
              onChange={(e) => onChange({ ...v, show_as_busy: e.target.checked })}
            />{' '}
            {t('eventsApp.fields.showAsBusy')}{' '}
            <span className="muted hint">{t('eventsApp.fields.showAsBusyHint')}</span>
          </label>
        </>
      )}
    </fieldset>
  );
}
