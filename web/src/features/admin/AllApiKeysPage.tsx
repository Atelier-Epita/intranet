import { useMutation, useQueryClient } from '@tanstack/react-query';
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
import { useConfirmDelete } from '../../components/overlay/ConfirmDialog';
import { toast } from '../../components/toast';
import { Permissions } from '../../lib/permissions';
import { useDebouncedValue } from '../../lib/useDebouncedValue';
import { usePagedList } from '../../lib/usePagedList';
import { ApiKeysTable } from '../authz/ApiKeysTable';
import { authzKeys } from '../authz/queries';
import { FilterSelect } from '../common/FilterSelect';
import { MemberPicker } from '../devices/pickers';
import { ProjectPicker } from '../projects/ProjectPicker';
import { AdminHeader } from './AdminLayout';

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
  const confirmDelete = useConfirmDelete();
  const [ownerKind, setOwnerKind] = useState('');
  const [ownerId, setOwnerId] = useState('');
  const owner = useDebouncedValue(ownerId.trim(), 300);
  const list = usePagedList(
    authzKeys.allKeys,
    { owner_kind: ownerKind, owner_id: owner },
    listApiKeys,
    { limit: null },
  );
  const revoke = useMutation({
    mutationFn: revokeApiKey,
    onSuccess: () => {
      toast.success(t('apiKeys.revoked'));
      return client.invalidateQueries({ queryKey: authzKeys.allKeys });
    },
  });

  async function onRevoke(key: ApiKey) {
    const label = t('apiKeys.revoke');
    const text = t('apiKeys.revokeConfirm', { name: key.name });
    if (await confirmDelete(label, text, label)) revoke.mutate(key.id);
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
        <FilterSelect
          label={t('apiKeys.ownerKind')}
          value={ownerKind}
          onChange={(kind) => {
            setOwnerKind(kind);
            setOwnerId('');
          }}
          options={[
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
        {...list}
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
      />
    </>
  );
}
