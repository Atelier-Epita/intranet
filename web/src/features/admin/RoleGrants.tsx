import { useMutation, useQueryClient } from '@tanstack/react-query';
import { Button } from '@ui/base/buttons/button';
import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import { replaceRoleGrants } from '../../api/authz';
import type { Grant, Role } from '../../api/authzTypes';
import { ProblemAlert } from '../../app/ProblemAlert';
import { QueryState } from '../../app/QueryState';
import { useSession } from '../../app/SessionContext';
import { toast } from '../../components/toast';
import { serverFieldErrors } from '../../lib/forms';
import { Permissions } from '../../lib/permissions';
import { GrantsEditor } from '../authz/GrantsEditor';
import { authzKeys, usePermissionCatalogue } from '../authz/queries';
import { useSites } from '../members/queries';

/** Grants of a role: edited locally, then saved at once (replaces the whole list). */
export function RoleGrants({ role }: { role: Role }) {
  const { t } = useTranslation();
  const { can } = useSession();
  const client = useQueryClient();
  const catalogue = usePermissionCatalogue();
  const sites = useSites();
  const editable = can(Permissions.rolesUpdate);
  const [grants, setGrants] = useState<Grant[]>(role.grants ?? []);
  const mutation = useMutation({
    mutationFn: () => replaceRoleGrants(role.id, grants),
    onSuccess: (r) => {
      client.setQueryData(authzKeys.role(role.id), r);
      void client.invalidateQueries({ queryKey: authzKeys.roles });
      toast.success(t('roles.grantsSaved'));
    },
  });
  const errors = serverFieldErrors(mutation.error);
  const dirty = JSON.stringify(grants) !== JSON.stringify(role.grants ?? []);

  return (
    <div className="flex flex-col gap-4">
      <p className="text-tertiary text-sm">{t('roles.grantsHint')}</p>
      <QueryState query={catalogue}>
        {(perms) => (
          <GrantsEditor
            value={grants}
            onChange={setGrants}
            permissions={perms}
            sites={sites.data ?? []}
            errors={errors}
            readOnly={!editable}
            wildcards
          />
        )}
      </QueryState>
      {mutation.isError && Object.keys(errors).length === 0 && (
        <ProblemAlert error={mutation.error} />
      )}
      {editable && (
        <div className="border-secondary bg-primary sticky bottom-0 -mx-4 flex flex-wrap justify-end gap-3 border-t px-4 py-3 sm:-mx-6 sm:px-6">
          {dirty && (
            <Button color="secondary" onPress={() => setGrants(role.grants ?? [])}>
              {t('roles.resetGrants')}
            </Button>
          )}
          <Button
            onPress={() => mutation.mutate()}
            isDisabled={!dirty}
            isLoading={mutation.isPending}
            showTextWhileLoading
          >
            {t('roles.saveGrants')}
          </Button>
        </div>
      )}
    </div>
  );
}
