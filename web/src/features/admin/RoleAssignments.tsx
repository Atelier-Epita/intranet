import { keepPreviousData, useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { Button } from '@ui/base/buttons/button';
import { Plus } from '@untitledui/icons';
import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import { listRoleAssignments, unassignRole } from '../../api/authz';
import type { Assignment, Subject } from '../../api/authzTypes';
import { getMember } from '../../api/members';
import { ProblemAlert } from '../../app/ProblemAlert';
import { useSession } from '../../app/SessionContext';
import { type Column, DataTable } from '../../components/data-table/DataTable';
import { EmptyState } from '../../components/EmptyState';
import { useConfirm } from '../../components/overlay/ConfirmDialog';
import { StatusBadge } from '../../components/StatusBadge';
import { toast } from '../../components/toast';
import { Permissions } from '../../lib/permissions';
import { useCursorPagination } from '../../lib/useCursorPagination';
import { authzKeys } from '../authz/queries';
import { memberKeys, memberName } from '../members/queries';
import { AssignModal } from './AssignModal';

/** Name of a user subject when members are readable, its ID otherwise. */
function SubjectName({ a }: { a: Assignment }) {
  const { can } = useSession();
  const query = useQuery({
    queryKey: memberKeys.detail(a.subject_id),
    queryFn: ({ signal }) => getMember(a.subject_id, false, signal),
    enabled: a.subject_kind === 'user' && can(Permissions.membersRead),
    retry: false,
    staleTime: 5 * 60_000,
  });
  return query.data ? memberName(query.data) : <code>{a.subject_id}</code>;
}

const subjectKey = (a: Assignment) => `${a.subject_kind}:${a.subject_id}`;

function toSubject(key: string): Subject {
  const [kind, ...rest] = key.split(':');
  return { kind: kind as Subject['kind'], id: rest.join(':') };
}

/** Holders of a role: bulk unassign (manual assignments only) and assignment to members. */
export function RoleAssignments({ roleId }: { roleId: string }) {
  const { t } = useTranslation();
  const { can } = useSession();
  const client = useQueryClient();
  const confirm = useConfirm();
  const pager = useCursorPagination(roleId);
  const [selected, setSelected] = useState<Set<string>>(new Set());
  const [assigning, setAssigning] = useState(false);
  const key = authzKeys.roleAssignments(roleId);
  const query = useQuery({
    queryKey: [...key, pager.cursor],
    queryFn: ({ signal }) => listRoleAssignments(roleId, { cursor: pager.cursor }, signal),
    placeholderData: keepPreviousData,
  });
  const unassign = useMutation({
    mutationFn: (subjects: Subject[]) => unassignRole(roleId, subjects),
    onSuccess: (res) => {
      setSelected(new Set());
      toast.success(t('assignments.removed', { count: res?.removed ?? 0 }));
      return client.invalidateQueries({ queryKey: key });
    },
  });
  const canAssign = can(Permissions.rolesAssign);
  const rows = query.data?.items;
  const manual = new Set((rows ?? []).filter((a) => a.source === 'manual').map(subjectKey));

  async function remove(keys: string[]) {
    const ok = await confirm({
      title: t('assignments.unassign', { count: keys.length }),
      description: t('assignments.unassignConfirm'),
      confirmLabel: t('assignments.unassign', { count: keys.length }),
      destructive: true,
    });
    if (ok) unassign.mutate(keys.map(toSubject));
  }

  const columns: Column<Assignment>[] = [
    {
      id: 'subject',
      header: t('assignments.subject'),
      isRowHeader: true,
      cell: (a) => <SubjectName a={a} />,
    },
    {
      id: 'kind',
      header: t('assignments.kind'),
      hideBelow: 'sm',
      cell: (a) => (
        <StatusBadge dot={false}>{t(`assignments.kinds.${a.subject_kind}`)}</StatusBadge>
      ),
    },
    {
      id: 'source',
      header: t('assignments.source'),
      cell: (a) =>
        a.source === 'keycloak' ? (
          <StatusBadge tone="blue">{t('assignments.fromKeycloak')}</StatusBadge>
        ) : (
          <StatusBadge tone="gray">{t('assignments.manual')}</StatusBadge>
        ),
    },
  ];

  return (
    <div className="flex flex-col gap-4">
      {canAssign && (
        <div>
          <Button size="sm" iconLeading={Plus} onPress={() => setAssigning(true)}>
            {t('assignments.add')}
          </Button>
        </div>
      )}
      {unassign.isError && <ProblemAlert error={unassign.error} />}
      <DataTable
        label={t('assignments.current')}
        columns={columns}
        rows={rows}
        getRowId={subjectKey}
        isLoading={query.isPending}
        error={query.error}
        onRetry={() => query.refetch()}
        empty={<EmptyState compact title={t('assignments.empty')} />}
        rowActions={
          canAssign
            ? (a) =>
                a.source === 'manual'
                  ? [
                      {
                        id: 'remove',
                        label: t('common.remove'),
                        destructive: true,
                        onAction: () => void remove([subjectKey(a)]),
                      },
                    ]
                  : []
            : undefined
        }
        selectedIds={canAssign ? selected : undefined}
        onSelectionChange={
          canAssign
            ? (ids) => setSelected(new Set([...ids].filter((id) => manual.has(id))))
            : undefined
        }
        bulkActions={(ids) => (
          <Button
            size="sm"
            color="secondary-destructive"
            onPress={() => void remove([...ids])}
            isLoading={unassign.isPending}
          >
            {t('assignments.unassign', { count: ids.size })}
          </Button>
        )}
        pagination={pager.props(query.data?.next_cursor)}
      />
      {assigning && (
        <AssignModal
          roleId={roleId}
          onClose={() => setAssigning(false)}
          onAssigned={() => {
            setAssigning(false);
            void client.invalidateQueries({ queryKey: key });
          }}
        />
      )}
    </div>
  );
}
