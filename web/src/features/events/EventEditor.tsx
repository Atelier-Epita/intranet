import { useMutation, useQueryClient } from '@tanstack/react-query';
import { type ReactNode, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { createEvent, updateEvent } from '../../api/events';
import type { CalEvent } from '../../api/eventTypes';
import { ProblemAlert } from '../../app/ProblemAlert';
import { FormModal } from '../../components/form/FormModal';
import { Skeleton } from '../../components/Skeleton';
import { toast } from '../../components/toast';
import { serverFieldErrors } from '../../lib/forms';
import { EventFormFields } from './EventFormFields';
import { suggestedEnd } from './eventDefaults';
import {
  EMPTY_EVENT,
  type EventValues,
  formFieldErrors,
  toInput,
  toPatch,
  validateEvent,
  valuesOf,
} from './eventForm';
import { eventKeys, refetchOnConflict, useEvent } from './queries';

export interface EventEditorProps {
  /** Event to edit; omitted to create one. */
  eventId?: string;
  /** Pre-filled values of a creation (e.g. the slot clicked in the calendar). */
  initial?: Partial<EventValues>;
  onClose: () => void;
  onSaved: (event: CalEvent) => void;
}

interface FormState {
  values: EventValues;
  /** Version the values were loaded from (edition). */
  version?: number;
}

/**
 * Event creation / edition form in a modal. An update carries the loaded version: on a
 * conflict the event is reloaded, the form reset to the latest version and the conflict shown.
 */
export function EventEditor({ eventId, initial, onClose, onSaved }: EventEditorProps) {
  const { t } = useTranslation();
  const client = useQueryClient();
  const editing = eventId !== undefined;
  const query = useEvent(eventId ?? '', editing);
  const event = editing ? query.data : undefined;
  const [form, setForm] = useState<FormState | null>(() => {
    if (editing) return null;
    const values = { ...EMPTY_EVENT, ...initial };
    if (values.start && !values.end)
      values.end = suggestedEnd(values.start, values.all_day, values.timezone);
    return { values };
  });
  const [conflict, setConflict] = useState(false);
  const [errors, setErrors] = useState<Record<string, string>>({});
  if (event && !event.busy && (!form || (conflict && form.version !== event.version))) {
    setForm({ values: valuesOf(event), version: event.version });
  }

  const mutation = useMutation({
    mutationFn: (values: EventValues) =>
      event ? updateEvent(event.id, event.version, toPatch(values)) : createEvent(toInput(values)),
    onSuccess: (saved) => {
      client.setQueryData(eventKeys.detail(saved.id), saved);
      void client.invalidateQueries({ queryKey: eventKeys.occurrences() });
      toast.success(editing ? t('eventsApp.saved') : t('eventsApp.created'));
      onSaved(saved);
    },
    onError: (err) => {
      if (event && refetchOnConflict(client, event.id, err)) setConflict(true);
    },
  });

  function submit() {
    if (!form) return;
    const found = validateEvent(form.values);
    setErrors(found);
    if (Object.keys(found).length === 0) mutation.mutate(form.values);
  }

  const fieldErrors = { ...errors, ...formFieldErrors(serverFieldErrors(mutation.error)) };
  let body: ReactNode;
  if (form) {
    body = (
      <>
        <EventFormFields
          isNew={!editing}
          values={form.values}
          onChange={(values) => setForm({ ...form, values })}
          errors={fieldErrors}
        />
        {Object.keys(errors).length > 0 && (
          <p role="alert" className="text-error-primary text-sm">
            {t('eventsApp.formErrors')}
          </p>
        )}
      </>
    );
  } else if (query.isError) {
    body = <ProblemAlert error={query.error} onRetry={() => query.refetch()} />;
  } else if (event?.busy) {
    body = (
      <p role="alert" className="text-error-primary text-sm">
        {t('problem.forbidden')}
      </p>
    );
  } else {
    body = <Skeleton lines={8} />;
  }

  return (
    <FormModal
      isOpen
      onOpenChange={(open) => !open && onClose()}
      title={editing ? t('eventsApp.editTitle') : t('eventsApp.createTitle')}
      size="lg"
      onSubmit={submit}
      isSubmitting={mutation.isPending}
      error={mutation.error}
      submitLabel={editing ? undefined : t('eventsApp.createSubmit')}
    >
      {body}
    </FormModal>
  );
}
