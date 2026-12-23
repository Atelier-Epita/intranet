import { useMutation, useQueryClient } from '@tanstack/react-query';
import { Button } from '@ui/base/buttons/button';
import { Plus } from '@untitledui/icons';
import { useTranslation } from 'react-i18next';
import { deleteProjectPreset } from '../../../api/projects';
import { PRESET_PURPOSES, type ProjectPreset } from '../../../api/projectTypes';
import { useProblemMessage } from '../../../app/ProblemAlert';
import { QueryState } from '../../../app/QueryState';
import { useSession } from '../../../app/SessionContext';
import { RowActionsMenu } from '../../../components/data-table/RowActionsMenu';
import { AppModal } from '../../../components/overlay/AppModal';
import { useConfirmDelete } from '../../../components/overlay/ConfirmDialog';
import { useRouteOverlay } from '../../../components/overlay/useRouteOverlay';
import { PanelSection } from '../../../components/PanelSection';
import { StatusBadge } from '../../../components/StatusBadge';
import { toast } from '../../../components/toast';
import { Permissions as P } from '../../../lib/permissions';
import { useStacked } from '../../../lib/useStacked';
import { moduleNames } from '../modules';
import { PresetFormModal } from './PresetFormModal';
import { presetKeys, usePresets } from './queries';

/** Window of the presets of projects: `?modal=project-presets`. */
export const usePresetsModal = () => useRouteOverlay('project-presets', { keys: ['dialog', 'on'] });

const useEditDialog = () => useRouteOverlay('preset-edit', { param: 'dialog', idKey: 'on' });

/** Manages the presets, by what the projects are made for. */
export function PresetsModal() {
  const { t } = useTranslation();
  const { can } = useSession();
  const modal = usePresetsModal();
  const edit = useEditDialog();
  const isOpen = modal.isOpen && can(P.projectPresetManage);
  const presets = usePresets(isOpen);
  const editing = useStacked(isOpen && edit.isOpen);
  const edited = presets.data?.find((p) => p.id === edit.id);
  return (
    <>
      <AppModal
        isOpen={isOpen}
        onClose={modal.close}
        size="md"
        title={t('projects.presets.title')}
        description={t('projects.presets.lead')}
        footer={
          <Button size="md" iconLeading={Plus} onPress={() => edit.open({ on: 'new' })}>
            {t('projects.presets.create')}
          </Button>
        }
      >
        <QueryState query={presets} lines={6}>
          {(list) => (
            <div className="flex flex-col gap-6">
              {PRESET_PURPOSES.map((purpose) => (
                <PanelSection key={purpose} title={t(`projects.presets.purposes.${purpose}`)}>
                  <ul className="flex flex-col gap-2">
                    {list
                      .filter((p) => p.purpose === purpose)
                      .map((p) => (
                        <PresetRow key={p.id} preset={p} onEdit={() => edit.open({ on: p.id })} />
                      ))}
                  </ul>
                </PanelSection>
              ))}
            </div>
          )}
        </QueryState>
      </AppModal>
      {editing && presets.data && (edit.id === 'new' || edited) && (
        <PresetFormModal
          key={edit.id}
          preset={edited}
          position={Math.max(0, ...presets.data.map((p) => p.position + 1))}
          onClose={edit.close}
        />
      )}
    </>
  );
}

function PresetRow({ preset, onEdit }: { preset: ProjectPreset; onEdit: () => void }) {
  const { t } = useTranslation();
  const client = useQueryClient();
  const problem = useProblemMessage();
  const confirmDelete = useConfirmDelete();
  const remove = useMutation({
    mutationFn: () => deleteProjectPreset(preset.id),
    onSuccess: () => {
      toast.success(t('projects.presets.deleted', { name: preset.name }));
      return client.invalidateQueries({ queryKey: presetKeys.all });
    },
    onError: (error) => toast.error(problem(error)),
  });
  async function onDelete() {
    const ok = await confirmDelete(
      t('projects.presets.delete'),
      t('projects.presets.deleteConfirm', { name: preset.name }),
    );
    if (ok) remove.mutate();
  }
  return (
    <li className="flex items-start gap-3 rounded-lg p-3 ring-1 ring-secondary ring-inset">
      <button
        type="button"
        onClick={onEdit}
        className="flex min-w-0 flex-1 cursor-pointer flex-col gap-0.5 rounded text-left text-sm outline-focus-ring focus-visible:outline-2"
      >
        <span className="flex flex-wrap items-center gap-2 font-semibold text-primary">
          {preset.name}
          {preset.is_default && (
            <StatusBadge dot={false}>{t('projects.presets.usual')}</StatusBadge>
          )}
        </span>
        {preset.description && <span className="text-secondary">{preset.description}</span>}
        <span className="text-tertiary">
          {preset.modules.length > 0 ? moduleNames(t, preset.modules) : t('projects.modules.none')}
        </span>
      </button>
      <RowActionsMenu
        label={t('projects.presets.actionsOf', { name: preset.name })}
        actions={[
          { id: 'edit', label: t('common.edit'), onAction: onEdit },
          {
            id: 'delete',
            label: t('common.delete'),
            destructive: true,
            // Each purpose keeps a default one.
            isDisabled: preset.is_default || remove.isPending,
            onAction: () => void onDelete(),
          },
        ]}
      />
    </li>
  );
}
