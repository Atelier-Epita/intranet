import { keepPreviousData, useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { Button } from '@ui/base/buttons/button';
import { ShieldTick } from '@untitledui/icons';
import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import { listApiKeys, revokeApiKey } from '../../api/authz';
import type { ApiKey } from '../../api/authzTypes';
import { ProblemAlert } from '../../app/ProblemAlert';
import { useSession } from '../../app/SessionContext';
import { useAdminMode } from '../../app/useAdminMode';
import { Card } from '../../components/Card';
import { EmptyState } from '../../components/EmptyState';
import { FilterBar } from '../../components/FilterBar';
import { SelectField } from '../../components/form/fields';
import { useConfirm } from '../../components/overlay/ConfirmDialog';
import { toast } from '../../components/toast';
import { Permissions } from '../../lib/permissions';
import { useCursorPagination } from '../../lib/useCursorPagination';
import { useDebouncedValue } from '../../lib/useDebouncedValue';
import { ApiKeysTable } from '../authz/ApiKeysTable';
import { authzKeys } from '../authz/queries';
import { MemberPicker } from '../devices/pickers';
import { ProjectPicker } from '../projects/ProjectPicker';
import { AdminHeader } from './AdminLayout';

const ALL = 'all';

/** Every API key (elevated: only listed in admin mode). */
export function AllApiKeysPage() {
  const { t } = useTranslation();
  const { me } = useSession();
  const [adminMode, setAdminMode] = useAdminMode();
  return (
    <section aria-labelledby="admin-apiKeys-title" data-ui>
      <AdminHeader section="apiKeys" />
      {adminMode ? (
        <KeysList />
      ) : (
        <Card>
          <EmptyState
            icon={ShieldTick}
            title={t('problem.admin_mode_required')}
            action={
              me.can_admin_mode && (
                <Button onPress={() => setAdminMode(true)}>{t('problem.adminModeAction')}</Button>
              )
            }
          />
        </Card>
      )}
    </section>
  );
}

function KeysList() {
  const { t } = useTranslation();
  const { can } = useSession();
  const client = useQueryClient();
  const confirm = useConfirm();
  const [ownerKind, setOwnerKind] = useState('');
  const [ownerId, setOwnerId] = useState('');
  const owner = useDebouncedValue(ownerId.trim(), 300);
  const filters = { owner_kind: ownerKind || undefined, owner_id: owner || undefined };
  const pager = useCursorPagination(JSON.stringify(filters));
  const query = useQuery({
    queryKey: [...authzKeys.allKeys, filters, pager.cursor],
    queryFn: ({ signal }) => listApiKeys({ ...filters, cursor: pager.cursor }, signal),
    placeholderData: keepPreviousData,
  });
  const revoke = useMutation({
    mutationFn: revokeApiKey,
    onSuccess: () => {
      toast.success(t('apiKeys.revoked'));
      return client.invalidateQueries({ queryKey: authzKeys.allKeys });
    },
  });

  async function onRevoke(key: ApiKey) {
    const ok = await confirm({
      title: t('apiKeys.revoke'),
      description: t('apiKeys.revokeConfirm', { name: key.name }),
      confirmLabel: t('apiKeys.revoke'),
      destructive: true,
    });
    if (ok) revoke.mutate(key.id);
  }

  return (
    <>
      <FilterBar
        onReset={
          ownerKind || ownerId
            ? () => {
                setOwnerKind('');
                setOwnerId('');
              }
            : undefined
        }
      >
        <SelectField
          label={t('apiKeys.ownerKind')}
          value={ownerKind || ALL}
          onChange={(v) => {
            setOwnerKind(v === ALL ? '' : v);
            setOwnerId('');
          }}
          options={[
            { id: ALL, label: t('members.filters.all') },
            { id: 'user', label: t('apiKeys.owners.user') },
            { id: 'project', label: t('apiKeys.owners.project') },
          ]}
        />
        {ownerKind === 'user' && (
          <MemberPicker label={t('apiKeys.ownerId')} value={ownerId} onChange={setOwnerId} />
        )}
        {ownerKind === 'project' && (
          <ProjectPicker label={t('apiKeys.ownerId')} value={ownerId} onChange={setOwnerId} />
        )}
      </FilterBar>
      {revoke.isError && (
        <div className="mb-4">
          <ProblemAlert error={revoke.error} />
        </div>
      )}
      <ApiKeysTable
        showOwner
        rows={query.data?.items}
        isLoading={query.isPending}
        error={query.error}
        onRetry={() => query.refetch()}
        rowActions={
          can(Permissions.apiKeysRevoke)
            ? (k) => [
                {
                  id: 'revoke',
                  label: t('apiKeys.revoke'),
                  destructive: true,
                  onAction: () => void onRevoke(k),
                },
              ]
            : undefined
        }
        pagination={pager.props(query.data?.next_cursor)}
      />
    </>
  );
}
