import { useMutation } from '@tanstack/react-query';
import { Button } from '@ui/base/buttons/button';
import { useTranslation } from 'react-i18next';
import { setTaskStatus, updateTask } from '../../../api/projectProduction';
import type { ProductionTask, TaskStatus } from '../../../api/projectProductionTypes';
import { useSession } from '../../../app/SessionContext';
import { ActionRow } from '../../../components/PanelSection';
import { MemberName } from '../MemberName';
import { ProductionProblem, TaskStatusBadge } from './productionUi';

type Step = { status: TaskStatus; key: 'start' | 'finish' | 'skip' | 'stop' | 'reopen' };

/** Next statuses of a task, the usual one first. */
const NEXT: Record<TaskStatus, [Step, ...Step[]]> = {
  todo: [
    { status: 'done', key: 'finish' },
    { status: 'in_progress', key: 'start' },
    { status: 'skipped', key: 'skip' },
  ],
  in_progress: [
    { status: 'done', key: 'finish' },
    { status: 'todo', key: 'stop' },
  ],
  done: [{ status: 'todo', key: 'reopen' }],
  skipped: [{ status: 'todo', key: 'reopen' }],
  failed: [{ status: 'todo', key: 'reopen' }],
};

export interface TaskListProps {
  tasks: readonly ProductionTask[];
  canChange: boolean;
  /** Tasks of a group: each step also goes to the same task of its units. */
  cascade?: boolean;
  onChanged: () => Promise<unknown>;
}

/** Tasks with their next steps, and who does them. */
export function TaskList({ tasks, canChange, cascade = false, onChanged }: TaskListProps) {
  const { t } = useTranslation();
  const { me } = useSession();
  const action = useMutation({
    mutationFn: ({ run }: { task: string; run: () => Promise<unknown> }) => run(),
    onSuccess: onChanged,
  });
  const busy = (task: ProductionTask) => action.isPending && action.variables.task === task.id;
  return (
    <>
      {action.isError && <ProductionProblem error={action.error} />}
      <ul className="flex flex-col gap-2">
        {tasks.map((task) => (
          <li
            key={task.id}
            className="border-secondary flex flex-col gap-2 rounded-lg border p-3"
            aria-busy={busy(task)}
          >
            <div className="flex items-start justify-between gap-2">
              <span className="text-primary min-w-0 text-sm font-medium break-words">
                {task.name}
              </span>
              <TaskStatusBadge status={task.status} />
            </div>
            {task.text && (
              <p className="text-tertiary text-sm break-words whitespace-pre-line">{task.text}</p>
            )}
            {task.assignee_id && (
              <p className="text-tertiary text-sm">
                {t('projects.production.assignedTo')} <MemberName id={task.assignee_id} />
              </p>
            )}
            {canChange && (
              <ActionRow>
                {NEXT[task.status].map((n) => (
                  <Button
                    key={n.key}
                    size="sm"
                    color="secondary"
                    isDisabled={busy(task)}
                    onPress={() =>
                      action.mutate({
                        task: task.id,
                        run: () => setTaskStatus(task.id, n.status, cascade),
                      })
                    }
                  >
                    {t(`projects.production.taskActions.${n.key}`)}
                  </Button>
                ))}
                <Button
                  size="sm"
                  color="tertiary"
                  isDisabled={busy(task)}
                  onPress={() =>
                    action.mutate({
                      task: task.id,
                      run: () =>
                        updateTask(task.id, {
                          assignee_id: task.assignee_id === me.id ? '' : me.id,
                        }),
                    })
                  }
                >
                  {t(
                    task.assignee_id === me.id
                      ? 'projects.production.leaveTask'
                      : 'projects.production.takeTask',
                  )}
                </Button>
              </ActionRow>
            )}
          </li>
        ))}
      </ul>
    </>
  );
}
