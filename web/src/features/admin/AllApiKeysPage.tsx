import { keepPreviousData, useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { useId, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { listApiKeys, revokeApiKey } from '../../api/authz';
import { ProblemAlert } from '../../app/ProblemAlert';
import { QueryState } from '../../app/QueryState';
import { useSession } from '../../app/SessionContext';
import { useAdminMode } from '../../app/useAdminMode';
import { ConfirmAction } from '../../components/ConfirmAction';
import { Pagination } from '../../components/Pagination';
import { Permissions } from '../../lib/permissions';
import { useCursorPagination } from '../../lib/useCursorPagination';
import { useDebouncedValue } from '../../lib/useDebouncedValue';
import { ApiKeyTable } from '../authz/ApiKeyTable';
import { authzKeys } from '../authz/queries';

/** Every API key (elevated: only listed in admin mode). */
export function AllApiKeysPage() {
  const { t } = useTranslation();
  const { me, can } = useSession();
  const [adminMode, setAdminMode] = useAdminMode();
  const client = useQueryClient();
  const id = useId();
  const [ownerKind, setOwnerKind] = useState('');
  const [ownerId, setOwnerId] = useState('');
  const owner = useDebouncedValue(ownerId.trim(), 300);
  const filters = { owner_kind: ownerKind || undefined, owner_id: owner || undefined };
  const pager = useCursorPagination(JSON.stringify(filters));
  const query = useQuery({
    queryKey: [...authzKeys.allKeys, filters, pager.cursor, adminMode],
    queryFn: ({ signal }) => listApiKeys({ ...filters, cursor: pager.cursor }, signal),
    placeholderData: keepPreviousData,
    enabled: adminMode,
  });
  const revoke = useMutation({
    mutationFn: revokeApiKey,
    onSuccess: () => client.invalidateQueries({ queryKey: authzKeys.allKeys }),
  });

  return (
    <section aria-labelledby="all-keys-title">
      <h2 id="all-keys-title">{t('admin.sections.apiKeys')}</h2>
      {!adminMode ? (
        <div className="warning" role="status">
          <p>{t('problem.admin_mode_required')}</p>
          {me.can_admin_mode && (
            <button type="button" className="button" onClick={() => setAdminMode(true)}>
              {t('problem.adminModeAction')}
            </button>
          )}
        </div>
      ) : (
        <>
          <div className="toolbar">
            <div className="field">
              <label htmlFor={`${id}-kind`}>{t('apiKeys.ownerKind')}</label>
              <select
                id={`${id}-kind`}
                className="input"
                value={ownerKind}
                onChange={(e) => setOwnerKind(e.target.value)}
              >
                <option value="">{t('members.filters.all')}</option>
                <option value="user">{t('apiKeys.owners.user')}</option>
                <option value="project">{t('apiKeys.owners.project')}</option>
              </select>
            </div>
            <div className="field">
              <label htmlFor={`${id}-owner`}>{t('apiKeys.ownerId')}</label>
              <input
                id={`${id}-owner`}
                className="input"
                value={ownerId}
                onChange={(e) => setOwnerId(e.target.value)}
              />
            </div>
          </div>
          {revoke.isError && <ProblemAlert error={revoke.error} />}
          <QueryState query={query} lines={5}>
            {(page) => (
              <>
                <ApiKeyTable
                  keys={page.items}
                  showOwner
                  actions={
                    can(Permissions.apiKeysRevoke)
                      ? (key) => (
                          <ConfirmAction
                            danger
                            label={t('apiKeys.revoke')}
                            message={t('apiKeys.revokeConfirm', { name: key.name })}
                            onConfirm={() => revoke.mutateAsync(key.id).catch(() => undefined)}
                          />
                        )
                      : undefined
                  }
                />
                <Pagination {...pager.props(page.next_cursor)} />
              </>
            )}
          </QueryState>
        </>
      )}
    </section>
  );
}
