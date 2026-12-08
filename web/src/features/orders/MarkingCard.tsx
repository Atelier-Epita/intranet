import { useMutation, useQueryClient } from '@tanstack/react-query';
import { Button } from '@ui/base/buttons/button';
import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import { actOnTask } from '../../api/orders';
import type { Garment, Marking, TaskActionName } from '../../api/orderTypes';
import { ProblemAlert } from '../../app/ProblemAlert';
import { useSession } from '../../app/SessionContext';
import { CopyButton } from '../../components/CopyButton';
import { TextInput } from '../../components/form/fields';
import { StatusBadge, type StatusTone } from '../../components/StatusBadge';
import { toast } from '../../components/toast';
import { duration, fieldErrors, orderKeys } from './shared';
import { openFile, TaskFile } from './TaskFile';

const TONES: Record<Marking['status'], StatusTone> = {
  todo: 'gray',
  claimed: 'blue',
  done: 'success',
  failed: 'error',
};

/** Whole minutes since the current step started, when they can mean the work. */
export function elapsed(since: string | undefined, now = Date.now()): string {
  if (!since) return '';
  const minutes = Math.round((now - Date.parse(since)) / 60_000);
  return minutes >= 1 && minutes <= 600 ? String(minutes) : '';
}

interface Props {
  garment: Garment;
  marking: Marking;
  /** The caller reserved this garment and may report its markings. */
  holding: boolean;
}

/** One marking: what to run (text, file, instructions), then report it. */
export function MarkingCard({ garment, marking, holding }: Props) {
  const { t } = useTranslation();
  const { me } = useSession();
  const { operation, status } = marking;
  const show = useMutation({ mutationFn: openFile });
  return (
    <article className="flex flex-col gap-3 rounded-xl p-4 ring-1 ring-secondary ring-inset">
      <header className="flex items-start justify-between gap-3">
        <div>
          <h4 className="font-semibold text-md text-primary">{operation.label}</h4>
          <p className="text-sm text-tertiary">
            {t(`orders.techniques.${operation.technique}`)}, {t(`orders.zones.${operation.zone}`)},{' '}
            {t('orders.garments.planned', { time: duration(operation.minutes, t) })}
          </p>
        </div>
        <StatusBadge tone={TONES[status]}>{t(`orders.taskStatuses.${status}`)}</StatusBadge>
      </header>
      {marking.text && (
        <div className="flex items-center justify-between gap-3 rounded-lg bg-secondary p-3">
          <p className="min-w-0 whitespace-pre-line break-words font-bold text-primary text-xl">
            <span className="sr-only">{t('orders.garments.text')} : </span>
            {marking.text}
          </p>
          <CopyButton value={marking.text} />
        </div>
      )}
      {operation.notes && (
        <p className="whitespace-pre-line text-primary text-sm">{operation.notes}</p>
      )}
      {marking.reason && <p className="text-error-primary text-sm">{marking.reason}</p>}
      {marking.text ? (
        <TaskFile projectId={garment.project_id} task={marking} />
      ) : (
        operation.file_id && (
          <Button
            className="self-start"
            color="secondary"
            size="sm"
            onPress={() => show.mutate(operation.file_id as string)}
          >
            {t('orders.files.machine')}
          </Button>
        )
      )}
      {show.isError && <ProblemAlert error={show.error} />}
      {holding && status !== 'done' && <Report garment={garment} marking={marking} />}
      {status === 'done' && marking.assignee_id === me.id && (
        <Reopen projectId={garment.project_id} taskId={marking.id} />
      )}
    </article>
  );
}

function useReport(projectId: string, taskId: string, done: () => void) {
  const { t } = useTranslation();
  const client = useQueryClient();
  return useMutation({
    mutationFn: ({
      action,
      ...detail
    }: {
      action: TaskActionName;
      reason?: string;
      comment?: string;
      minutes?: number;
    }) => actOnTask(projectId, action, taskId, detail),
    onSuccess: () => {
      toast.success(t('orders.garments.saved'));
      done();
    },
    onSettled: () => client.invalidateQueries({ queryKey: orderKeys.all }),
  });
}

function Reopen({ projectId, taskId }: { projectId: string; taskId: string }) {
  const { t } = useTranslation();
  const report = useReport(projectId, taskId, () => {});
  return (
    <>
      <Button
        className="self-start"
        color="link-gray"
        isLoading={report.isPending}
        onPress={() => report.mutate({ action: 'reopen' })}
      >
        {t('orders.garments.reopen')}
      </Button>
      {report.isError && <ProblemAlert error={report.error} />}
    </>
  );
}

function Report({ garment, marking }: { garment: Garment; marking: Marking }) {
  const { t } = useTranslation();
  const [mode, setMode] = useState<'done' | 'fail' | null>(null);
  const [minutes, setMinutes] = useState('');
  const [note, setNote] = useState('');
  const report = useReport(garment.project_id, marking.id, () => setMode(null));
  const errors = fieldErrors(report.error);

  const start = (next: 'done' | 'fail') => {
    report.reset();
    setMode(next);
    setNote('');
    setMinutes(elapsed(garment.step_at));
  };
  const send = () => {
    const spent = Number(minutes) > 0 ? Math.round(Number(minutes)) : undefined;
    report.mutate(
      mode === 'fail'
        ? { action: 'fail', reason: note.trim(), minutes: spent }
        : { action: 'done', comment: note.trim() || undefined, minutes: spent },
    );
  };

  if (!mode)
    return (
      <div className="grid grid-cols-[2fr_1fr] gap-2">
        <Button size="lg" onPress={() => start('done')}>
          {t('orders.garments.done')}
        </Button>
        <Button size="lg" color="secondary-destructive" onPress={() => start('fail')}>
          {t('orders.garments.fail')}
        </Button>
      </div>
    );
  return (
    <form
      className="flex flex-col gap-3"
      onSubmit={(e) => {
        e.preventDefault();
        send();
      }}
    >
      <TextInput
        label={t('orders.garments.minutes')}
        hint={t('orders.garments.minutesHint')}
        error={errors.minutes}
        value={minutes}
        onChange={setMinutes}
        inputMode="numeric"
      />
      <TextInput
        label={t(mode === 'fail' ? 'orders.garments.reason' : 'orders.garments.comment')}
        error={errors.reason ?? errors.comment}
        value={note}
        onChange={setNote}
        autoFocus={mode === 'fail'}
      />
      {report.isError && <ProblemAlert error={report.error} />}
      <div className="grid grid-cols-[1fr_2fr] gap-2">
        <Button size="lg" color="secondary" onPress={() => setMode(null)}>
          {t('ui.form.cancel')}
        </Button>
        <Button
          size="lg"
          type="submit"
          color={mode === 'fail' ? 'primary-destructive' : 'primary'}
          isLoading={report.isPending}
          isDisabled={mode === 'fail' && !note.trim()}
        >
          {t(mode === 'fail' ? 'orders.garments.signal' : 'orders.garments.validate')}
        </Button>
      </div>
    </form>
  );
}
