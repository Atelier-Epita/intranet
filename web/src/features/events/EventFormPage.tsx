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
import { eventKeys, isConflict, refetchOnConflict, useEvent } from './queries';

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

/**
 * Event edition page. The patch carries the loaded version: on a conflict the event is
 * reloaded, the form reset to the latest version and the conflict reported above it.
 */
export function EventEditPage({ eventId }: { eventId: string }) {
  const { t } = useTranslation();
  const query = useEvent(eventId);
  const [conflict, setConflict] = useState<unknown>(null);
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
            <>
              {conflict ? <ProblemAlert error={conflict} /> : null}
              <EventForm
                key={event.version}
                initial={valuesOf(event)}
                event={event}
                onConflict={setConflict}
              />
            </>
          )
        }
      </QueryState>
    </section>
  );
}

interface EventFormProps {
  initial: EventValues;
  event?: CalEvent;
  /** Called with the error when an update hits a stale version (the event is reloaded). */
  onConflict?: (err: unknown) => void;
}

function EventForm({ initial, event, onConflict }: EventFormProps) {
  const { t } = useTranslation();
  const client = useQueryClient();
  const navigate = useNavigate();
  const [values, setValues] = useState(initial);
  const [errors, setErrors] = useState<Record<string, string>>({});
  const mutation = useMutation({
    mutationFn: () =>
      event ? updateEvent(event.id, event.version, toPatch(values)) : createEvent(toInput(values)),
    onSuccess: (saved) => {
      client.setQueryData(eventKeys.detail(saved.id), saved);
      void client.invalidateQueries({ queryKey: eventKeys.occurrences() });
      void navigate({ to: '/app/evenements/$eventId', params: { eventId: saved.id } });
    },
    onError: (err) => {
      if (event && refetchOnConflict(client, event.id, err)) {
        onConflict?.(err);
        return;
      }
      setErrors(formFieldErrors(serverFieldErrors(err)));
    },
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
      {mutation.isError && !(onConflict && isConflict(mutation.error)) && (
        <ProblemAlert error={mutation.error} />
      )}
      <button type="submit" className="button button-primary" disabled={mutation.isPending}>
        {event ? t('common.save') : t('eventsApp.create')}
      </button>
    </form>
  );
}
