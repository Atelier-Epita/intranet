import { useInfiniteQuery, useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { Button } from '@ui/base/buttons/button';
import { cx } from '@ui/utils/cx';
import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import { actOnTasks, getOrder, listTasks } from '../../api/orders';
import type { Task, TaskActionName } from '../../api/orderTypes';
import { ProblemAlert } from '../../app/ProblemAlert';
import { QueryState } from '../../app/QueryState';
import { useSession } from '../../app/SessionContext';
import { EmptyState } from '../../components/EmptyState';
import { TextInput } from '../../components/form/fields';
import { AppSlideout } from '../../components/overlay/AppSlideout';
import { Skeleton } from '../../components/Skeleton';
import { StatusBadge } from '../../components/StatusBadge';
import { toast } from '../../components/toast';
import { useTodoPanel } from './overlays';
import { orderKeys } from './shared';
import { openFile, TaskFile } from './TaskFile';

/**
 * One operation to run on a machine: instructions, files and the garments left. Pick some, then
 * take them or mark them done; the actions stay under the thumb.
 */
export function TodoPanel() {
  const { t } = useTranslation();
  const panel = useTodoPanel();
  const id = panel.id ?? '';
  const operationId = panel.get('operation') ?? '';
  const open = panel.isOpen && id !== '' && operationId !== '';
  const order = useQuery({
    queryKey: orderKeys.detail(id),
    queryFn: ({ signal }) => getOrder(id, signal),
    enabled: open,
  });
  const article = order.data?.articles.find((a) => a.operations.some((o) => o.id === operationId));
  const operation = article?.operations.find((o) => o.id === operationId);

  return (
    <Work
      key={operationId}
      id={id}
      operationId={operationId}
      isOpen={open}
      onOpenChange={panel.onOpenChange}
      title={operation?.label ?? t('orders.todo.title')}
      description={
        article &&
        `${[article.label, article.color].filter(Boolean).join(' ')}, ${order.data?.name}`
      }
    >
      <QueryState query={order}>
        {() =>
          operation && (
            <Instructions
              notes={operation.notes}
              files={[
                { id: operation.file_id, label: t('orders.files.machine') },
                { id: article?.sheet_file_id, label: t('orders.files.sheet') },
                ...(article?.mockup_file_ids ?? []).map((fid, i) => ({
                  id: fid,
                  label: t('orders.files.mockup', { number: i + 1 }),
                })),
              ]}
            />
          )
        }
      </QueryState>
    </Work>
  );
}

function Instructions({
  notes,
  files,
}: {
  notes?: string;
  files: { id?: string; label: string }[];
}) {
  const [error, setError] = useState<unknown>(null);
  async function show(fileId: string) {
    setError(null);
    try {
      await openFile(fileId);
    } catch (err) {
      setError(err);
    }
  }
  return (
    <div className="mb-4 flex flex-col gap-3">
      {notes && <p className="whitespace-pre-line text-md text-primary">{notes}</p>}
      <div className="flex flex-wrap gap-2">
        {files.map(
          (f) =>
            f.id && (
              <Button key={f.id} color="secondary" size="sm" onPress={() => show(f.id as string)}>
                {f.label}
              </Button>
            ),
        )}
      </div>
      {error ? <ProblemAlert error={error} /> : null}
    </div>
  );
}

interface WorkProps {
  id: string;
  operationId: string;
  isOpen: boolean;
  onOpenChange: (open: boolean) => void;
  title: string;
  description?: string;
  children: React.ReactNode;
}

function Work({ id, operationId, isOpen, onOpenChange, children, ...header }: WorkProps) {
  const { t } = useTranslation();
  const { me } = useSession();
  const client = useQueryClient();
  const [selected, setSelected] = useState<ReadonlySet<string>>(new Set());
  const [reason, setReason] = useState<string | null>(null);
  const tasks = useInfiniteQuery({
    queryKey: [...orderKeys.sub(id, 'tasks'), operationId],
    queryFn: ({ pageParam, signal }) =>
      listTasks(id, { operation: operationId, cursor: pageParam, limit: 50 }, signal),
    initialPageParam: undefined as string | undefined,
    getNextPageParam: (last) => last.next_cursor,
    enabled: isOpen,
  });
  const rows = tasks.data?.pages.flatMap((p) => p.items) ?? [];
  const picked = rows.filter((r) => selected.has(r.id));
  const act = useMutation({
    mutationFn: ({ action, why }: { action: TaskActionName; why?: string }) =>
      actOnTasks(
        id,
        action,
        picked.map((r) => r.id),
        why,
      ),
    onSuccess: (_, { action }) => {
      toast.success(t(`orders.todo.toast.${action}`, { count: picked.length }));
      setSelected(new Set());
      setReason(null);
    },
    // Also after an error: someone else may have taken the task meanwhile.
    onSettled: () => client.invalidateQueries({ queryKey: orderKeys.all }),
  });
  const mine = (r: Task) => r.status === 'claimed' && r.assignee_id === me.id;
  const toggle = (taskId: string) => {
    const next = new Set(selected);
    if (!next.delete(taskId)) next.add(taskId);
    setSelected(next);
  };

  const footer = picked.length > 0 && (
    <div className="flex w-full flex-col gap-3">
      {reason !== null && (
        <TextInput label={t('orders.todo.reason')} value={reason} onChange={setReason} autoFocus />
      )}
      {act.isError && <ProblemAlert error={act.error} />}
      <div className="grid grid-cols-2 gap-2">
        {reason !== null ? (
          <>
            <Button color="secondary" size="lg" onPress={() => setReason(null)}>
              {t('ui.form.cancel')}
            </Button>
            <Button
              color="primary-destructive"
              size="lg"
              isDisabled={!reason.trim() || act.isPending}
              onPress={() => act.mutate({ action: 'fail', why: reason.trim() })}
            >
              {t('orders.todo.confirmFail')}
            </Button>
          </>
        ) : (
          <>
            {picked.every(mine) ? (
              <Button color="secondary" size="lg" onPress={() => act.mutate({ action: 'release' })}>
                {t('orders.todo.release')}
              </Button>
            ) : (
              <Button color="secondary" size="lg" onPress={() => act.mutate({ action: 'claim' })}>
                {t('orders.todo.claim', { count: picked.length })}
              </Button>
            )}
            <Button size="lg" onPress={() => act.mutate({ action: 'done' })}>
              {t('orders.todo.done', { count: picked.length })}
            </Button>
            <Button color="link-destructive" className="col-span-2" onPress={() => setReason('')}>
              {t('orders.todo.fail')}
            </Button>
          </>
        )}
      </div>
    </div>
  );

  return (
    <AppSlideout isOpen={isOpen} onOpenChange={onOpenChange} footer={footer} {...header}>
      {children}
      {tasks.isPending && <Skeleton lines={5} />}
      {tasks.isError && <ProblemAlert error={tasks.error} onRetry={() => tasks.refetch()} />}
      {tasks.data && !rows.length && <EmptyState compact title={t('orders.todo.allDone')} />}
      <ul className="flex flex-col gap-2">
        {rows.map((r) => (
          <li key={r.id}>
            <label
              className={cx(
                'flex min-h-16 cursor-pointer items-center gap-3 rounded-xl p-3 ring-1 ring-secondary ring-inset',
                selected.has(r.id) && 'bg-primary_hover ring-2 ring-brand',
              )}
            >
              <input
                type="checkbox"
                className="size-6 shrink-0 accent-brand-500"
                checked={selected.has(r.id)}
                onChange={() => toggle(r.id)}
              />
              <span className="min-w-0 flex-1">
                {/* What gets typed into the machine reads first. */}
                {r.text && (
                  <span className="block break-words font-bold text-lg text-primary">{r.text}</span>
                )}
                <span className="block text-secondary text-sm">
                  {r.recipient}, {r.size}
                </span>
                {r.reason && <span className="block text-error-primary text-sm">{r.reason}</span>}
              </span>
              {r.status !== 'todo' && (
                <StatusBadge tone={r.status === 'failed' ? 'error' : mine(r) ? 'blue' : 'gray'}>
                  {mine(r) ? t('orders.todo.yours') : t(`orders.taskStatuses.${r.status}`)}
                </StatusBadge>
              )}
            </label>
            {r.text && <TaskFile projectId={id} task={r} />}
          </li>
        ))}
      </ul>
      {tasks.hasNextPage && (
        <Button color="secondary" className="mt-3" onPress={() => tasks.fetchNextPage()}>
          {t('orders.more')}
        </Button>
      )}
    </AppSlideout>
  );
}
