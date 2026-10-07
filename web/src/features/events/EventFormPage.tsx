import { useMutation, useQueryClient } from '@tanstack/react-query';
import { Link, useNavigate } from '@tanstack/react-router';
import { type FormEvent, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { createEvent, updateEvent } from '../../api/events';
import type { CalEvent } from '../../api/eventTypes';
import { ProblemAlert } from '../../app/ProblemAlert';
import { QueryState } from '../../app/QueryState';
import { serverFieldErrors } from '../../lib/forms';
import { EventFormFields } from './EventFormFields';
import {
  EMPTY_EVENT,
  type EventValues,
  formFieldErrors,
  toInput,
  toPatch,
  validateEvent,
  valuesOf,
} from './eventForm';
import { eventKeys, useEvent } from './queries';

/** Event creation page; `initial` pre-fills values (e.g. a day from the planning). */
export function EventCreatePage({ initial }: { initial?: Partial<EventValues> }) {
  const { t } = useTranslation();
  return (
    <section aria-labelledby="event-form-title">
      <div className="page-header">
        <h1 id="event-form-title">{t('eventsApp.createTitle')}</h1>
        <Link to="/app/evenements">{t('eventsApp.backToPlanning')}</Link>
      </div>
      <EventForm initial={{ ...EMPTY_EVENT, ...initial }} />
    </section>
  );
}

/** Event edition page. */
export function EventEditPage({ eventId }: { eventId: string }) {
  const { t } = useTranslation();
  const query = useEvent(eventId);
  return (
    <section aria-labelledby="event-form-title">
      <div className="page-header">
        <h1 id="event-form-title">{t('eventsApp.editTitle')}</h1>
        <Link to="/app/evenements/$eventId" params={{ eventId }}>
          {t('eventsApp.backToEvent')}
        </Link>
      </div>
      <QueryState query={query} lines={8}>
        {(event) =>
          event.busy ? (
            <p className="alert">{t('problem.forbidden')}</p>
          ) : (
            <EventForm key={event.version} initial={valuesOf(event)} event={event} />
          )
        }
      </QueryState>
    </section>
  );
}

function EventForm({ initial, event }: { initial: EventValues; event?: CalEvent }) {
  const { t } = useTranslation();
  const client = useQueryClient();
  const navigate = useNavigate();
  const [values, setValues] = useState(initial);
  const [errors, setErrors] = useState<Record<string, string>>({});
  const mutation = useMutation({
    mutationFn: () =>
      event ? updateEvent(event.id, toPatch(values)) : createEvent(toInput(values)),
    onSuccess: (saved) => {
      client.setQueryData(eventKeys.detail(saved.id), saved);
      void client.invalidateQueries({ queryKey: eventKeys.occurrences() });
      void navigate({ to: '/app/evenements/$eventId', params: { eventId: saved.id } });
    },
    onError: (err) => setErrors(formFieldErrors(serverFieldErrors(err))),
  });

  function onSubmit(e: FormEvent) {
    e.preventDefault();
    const found = validateEvent(values);
    setErrors(found);
    if (Object.keys(found).length === 0) mutation.mutate();
  }

  return (
    <form noValidate onSubmit={onSubmit}>
      <EventFormFields values={values} onChange={setValues} errors={errors} />
      {Object.keys(errors).length > 0 && (
        <p className="field-error" role="alert">
          {t('eventsApp.formErrors')}
        </p>
      )}
      {mutation.isError && <ProblemAlert error={mutation.error} />}
      <button type="submit" className="button button-primary" disabled={mutation.isPending}>
        {event ? t('common.save') : t('eventsApp.create')}
      </button>
    </form>
  );
}
