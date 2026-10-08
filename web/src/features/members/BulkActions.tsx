import { useMutation, useQueryClient } from '@tanstack/react-query';
import { Button } from '@ui/base/buttons/button';
import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import { bulkMembers } from '../../api/members';
import { type BulkInput, type BulkResult, POLES, type Pole } from '../../api/memberTypes';
import { useSession } from '../../app/SessionContext';
import { CheckboxGroup } from '../../components/form/CheckboxGroup';
import { FormModal } from '../../components/form/FormModal';
import { SelectField } from '../../components/form/fields';
import { useConfirm } from '../../components/overlay/ConfirmDialog';
import { toast } from '../../components/toast';
import { Permissions } from '../../lib/permissions';
import { memberKeys, statusLabel, useSites, useStatuses } from './queries';

type Choice = 'status' | 'poles' | 'sites' | 'delete' | 'restore';

export interface BulkActionsProps {
  ids: string[];
  /** Called after a run, with the members that failed (empty when all succeeded). */
  onDone: (failures: BulkResult['results']) => void;
  /** Request failure (shown by the page, e.g. a step-up prompt). */
  onError: (error: unknown) => void;
}

/** Bulk bar buttons: update status / poles / sites (modal), depart or restore (confirmation). */
export function BulkActions({ ids, onDone, onError }: BulkActionsProps) {
  const { t } = useTranslation();
  const { can } = useSession();
  const client = useQueryClient();
  const confirm = useConfirm();
  const [editing, setEditing] = useState<'status' | 'poles' | 'sites' | null>(null);
  const mutation = useMutation({
    mutationFn: (input: BulkInput) => bulkMembers(input),
    onSuccess: (res) => {
      void client.invalidateQueries({ queryKey: memberKeys.all });
      const failures = res.results.filter((r) => !r.ok);
      toast.success(t('members.bulk.done', { ok: res.results.length - failures.length }));
      setEditing(null);
      onDone(failures);
    },
    onError: (err) => {
      setEditing(null);
      onError(err);
    },
  });
  const choices: Choice[] = [
    ...(can(Permissions.membersUpdate) ? (['status', 'poles', 'sites'] as const) : []),
    ...(can(Permissions.membersDelete) ? (['delete', 'restore'] as const) : []),
  ];

  async function run(choice: Choice) {
    if (choice !== 'delete' && choice !== 'restore') return setEditing(choice);
    const ok = await confirm({
      title: t(`members.bulk.actions.${choice}`),
      description:
        choice === 'delete'
          ? t('members.bulk.deleteWarning')
          : t('members.bulk.restoreConfirm', { count: ids.length }),
      confirmLabel: t(`members.bulk.actions.${choice}`),
      destructive: choice === 'delete',
    });
    if (ok) mutation.mutate({ ids, action: choice });
  }

  return (
    <>
      {choices.map((choice) => (
        <Button
          key={choice}
          size="sm"
          color={choice === 'delete' ? 'secondary-destructive' : 'secondary'}
          onPress={() => void run(choice)}
          isDisabled={mutation.isPending}
        >
          {t(`members.bulk.actions.${choice}`)}
        </Button>
      ))}
      {editing && (
        <BulkUpdateModal
          choice={editing}
          count={ids.length}
          isSubmitting={mutation.isPending}
          onClose={() => setEditing(null)}
          onSubmit={(patch) => mutation.mutate({ ids, action: 'update', ...patch })}
        />
      )}
    </>
  );
}

interface BulkUpdateModalProps {
  choice: 'status' | 'poles' | 'sites';
  count: number;
  isSubmitting: boolean;
  onClose: () => void;
  onSubmit: (patch: Omit<BulkInput, 'ids' | 'action'>) => void;
}

function BulkUpdateModal({ choice, count, isSubmitting, onClose, onSubmit }: BulkUpdateModalProps) {
  const { t, i18n } = useTranslation();
  const statuses = useStatuses();
  const sites = useSites();
  const [status, setStatus] = useState('');
  const [poles, setPoles] = useState<Pole[]>([]);
  const [siteIds, setSiteIds] = useState<string[]>([]);
  const [error, setError] = useState<string>();

  function submit() {
    if (choice === 'status' && !status) return setError('required');
    setError(undefined);
    if (choice === 'status') onSubmit({ status });
    else if (choice === 'poles') onSubmit({ poles });
    else onSubmit({ site_ids: siteIds });
  }

  return (
    <FormModal
      isOpen
      onOpenChange={(open) => !open && onClose()}
      title={t(`members.bulk.actions.${choice}`)}
      description={t('members.bulk.selected', { count })}
      onSubmit={submit}
      isSubmitting={isSubmitting}
      submitLabel={t('members.bulk.apply')}
    >
      {choice === 'status' && (
        <SelectField
          label={t('members.fields.status')}
          value={status}
          onChange={setStatus}
          options={(statuses.data ?? []).map((s) => ({
            id: s.key,
            label: statusLabel(statuses.data, s.key, i18n.language),
          }))}
          error={error}
          isRequired
        />
      )}
      {choice === 'poles' && (
        <CheckboxGroup
          legend={t('members.fields.poles')}
          options={POLES.map((p) => ({ id: p, label: t(`members.poles.${p}`) }))}
          value={poles}
          onChange={(v) => setPoles(v as Pole[])}
        />
      )}
      {choice === 'sites' && (
        <CheckboxGroup
          legend={t('members.fields.sites')}
          options={(sites.data ?? []).map((s) => ({ id: s.id, label: s.name }))}
          value={siteIds}
          onChange={setSiteIds}
        />
      )}
    </FormModal>
  );
}
