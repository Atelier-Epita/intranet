import { Checkbox } from '@ui/base/checkbox/checkbox';
import { RadioButton, RadioGroup } from '@ui/base/radio-buttons/radio-buttons';
import { Label as AriaLabel } from 'react-aria-components';
import { useTranslation } from 'react-i18next';
import { VISIBILITIES, type Visibility } from '../../api/eventTypes';
import { SelectField, TextAreaField, TextInput, ToggleField } from '../../components/form/fields';
import { timeZones } from '../../lib/zonedTime';
import { SiteField } from '../common/SiteField';
import { ProjectPicker } from '../projects/ProjectPicker';
import { DateTimeField } from './DateTimeField';
import { EventItemsPicker } from './EventItemsPicker';
import { withStart } from './eventDefaults';
import { type EventValues, ULID, withAllDay } from './eventForm';
import { InviteesPicker } from './InviteesPicker';
import { RecurrenceEditor } from './RecurrenceEditor';

export interface EventFormFieldsProps {
  values: EventValues;
  onChange: (values: EventValues) => void;
  errors: Record<string, string>;
  isNew?: boolean;
}

const ZONES = timeZones();

/** Fields of the event form, laid out in two columns from tablet width. */
export function EventFormFields({
  values: v,
  onChange,
  errors,
  isNew = false,
}: EventFormFieldsProps) {
  const { t } = useTranslation();
  const set = <K extends keyof EventValues>(key: K, value: EventValues[K]) =>
    onChange({ ...v, [key]: value });
  const recurrenceErrors = Object.fromEntries(
    Object.entries(errors)
      .filter(([k]) => k.startsWith('recurrence.'))
      .map(([k, e]) => [k.slice('recurrence.'.length), e]),
  );
  const zones = ZONES.includes(v.timezone) ? ZONES : [v.timezone, ...ZONES];

  return (
    <div className="flex flex-col gap-5">
      <TextInput
        label={t('eventsApp.fields.title')}
        value={v.title}
        onChange={(title) => set('title', title)}
        maxLength={200}
        error={errors.title}
        isRequired
      />
      <TextAreaField
        label={t('eventsApp.fields.description')}
        value={v.description}
        onChange={(description) => set('description', description)}
        rows={4}
        error={errors.description}
      />
      <ToggleField
        label={t('eventsApp.fields.allDay')}
        checked={v.all_day}
        onChange={(allDay) => onChange(withAllDay(v, allDay))}
      />
      <div className="grid @lg:grid-cols-2 gap-4">
        <DateTimeField
          label={t('eventsApp.fields.start')}
          value={v.start}
          onChange={(start) => onChange(withStart(v, start))}
          dateOnly={v.all_day}
          error={errors.start}
          isRequired
        />
        <DateTimeField
          label={v.all_day ? t('eventsApp.fields.lastDay') : t('eventsApp.fields.end')}
          value={v.end}
          onChange={(end) => set('end', end)}
          dateOnly={v.all_day}
          error={errors.end}
          isRequired
        />
      </div>
      <div className="grid @lg:grid-cols-2 gap-4">
        <SiteField
          defaultToMember={isNew}
          label={t('eventsApp.fields.site')}
          placeholder={t('eventsApp.fields.chooseSite')}
          value={v.site_id}
          onChange={(site) => set('site_id', site)}
          error={errors.site_id}
          isRequired
        />
        <SelectField
          label={t('eventsApp.fields.timezone')}
          value={v.timezone}
          onChange={(zone) => set('timezone', zone || v.timezone)}
          options={zones.map((z) => ({ id: z, label: z }))}
          error={errors.timezone}
        />
        <TextInput
          label={t('eventsApp.fields.location')}
          value={v.location}
          onChange={(location) => set('location', location)}
          maxLength={200}
          error={errors.location}
        />
        <ProjectPicker
          label={t('eventsApp.fields.project')}
          hint={t('eventsApp.fields.projectHint')}
          value={v.project_id}
          site={v.site_id || undefined}
          onChange={(project) => set('project_id', project)}
          error={errors.project_id}
        />
      </div>
      <Checkbox
        label={t('eventsApp.fields.externalGuests')}
        isSelected={v.external_guests_allowed}
        onChange={(on) => set('external_guests_allowed', on)}
      />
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
    <div className="flex flex-col gap-4 rounded-xl p-4 ring-1 ring-secondary">
      <RadioGroup
        value={v.visibility}
        onChange={(vis) => onChange({ ...v, visibility: vis as Visibility })}
        className="gap-3"
      >
        <AriaLabel className="font-semibold text-primary text-sm">
          {t('eventsApp.fields.visibility')}
        </AriaLabel>
        {VISIBILITIES.map((vis) => (
          <RadioButton
            key={vis}
            value={vis}
            label={t(`eventsApp.visibility.${vis}`)}
            hint={t(`eventsApp.visibility.${vis}Hint`)}
          />
        ))}
      </RadioGroup>
      {v.visibility === 'private' && (
        <>
          <InviteesPicker
            value={v}
            onChange={(patch) => onChange({ ...v, ...patch })}
            projectId={ULID.test(v.project_id.trim()) ? v.project_id.trim() : undefined}
          />
          <Checkbox
            label={t('eventsApp.fields.inviteHolders')}
            isSelected={v.invite_read_private_holders}
            onChange={(on) => onChange({ ...v, invite_read_private_holders: on })}
          />
          <Checkbox
            label={t('eventsApp.fields.showAsBusy')}
            hint={t('eventsApp.fields.showAsBusyHint')}
            isSelected={v.show_as_busy}
            onChange={(on) => onChange({ ...v, show_as_busy: on })}
          />
        </>
      )}
    </div>
  );
}
