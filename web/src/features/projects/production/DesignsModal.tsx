import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { Button } from '@ui/base/buttons/button';
import { useTranslation } from 'react-i18next';
import { deleteDesign, listDesigns, rescopeDesign } from '../../../api/projectProduction';
import type { Design, ProductionLine } from '../../../api/projectProductionTypes';
import { QueryState } from '../../../app/QueryState';
import { FileButton } from '../../../components/FileButton';
import { AppModal } from '../../../components/overlay/AppModal';
import { ActionRow, PanelSection } from '../../../components/PanelSection';
import { AttachDesigns } from './AttachDesigns';
import type { Target } from './items';
import { useProductionState } from './ProductionContext';
import { ProductionProblem } from './productionUi';
import { productionKeys, refreshProduction } from './queries';
import { useDesignAssets } from './useDesignAssets';

interface Props {
  project: string;
  lines: readonly ProductionLine[];
  target: Target;
  onClose: () => void;
}

/** Files of the catalogue used by the production: what they apply to, and how to attach more. */
export function DesignsModal({ project, lines, target, onClose }: Props) {
  const { t } = useTranslation();
  const client = useQueryClient();
  const { selected } = useProductionState();
  const assets = useDesignAssets(lines.map((l) => l.product_id));
  const designs = useQuery({
    queryKey: productionKeys.designs(project),
    queryFn: ({ signal }) => listDesigns(project, signal),
  });
  const refresh = () => void refreshProduction(client, project);
  const action = useMutation({
    mutationFn: (run: () => Promise<unknown>) => run(),
    onSuccess: refresh,
  });
  const files = new Map(assets.map((a) => [a.id, a]));

  function scopeOf(d: Design): string {
    if (d.scope === 'order') return t('projects.production.designs.scopeOrder');
    if (d.scope === 'items') {
      return t('projects.production.designs.scopeItems', { count: d.item_ids?.length ?? 0 });
    }
    const line = lines.find((l) => l.line_id === d.line_id)?.name ?? '';
    return t('projects.production.designs.scopeLine', { line });
  }

  return (
    <AppModal
      onClose={onClose}
      size="md"
      title={t('projects.production.designs.title')}
      description={t('projects.production.designs.description')}
    >
      <div className="flex flex-col gap-6">
        <PanelSection title={t('projects.production.designs.attached')}>
          <QueryState query={designs} lines={3}>
            {(list) =>
              list.length === 0 ? (
                <p className="text-sm text-tertiary">{t('projects.production.designs.empty')}</p>
              ) : (
                <ul className="flex flex-col gap-2">
                  {list.map((d) => {
                    const file = files.get(d.asset_id);
                    return (
                      <li
                        key={d.id}
                        className="flex flex-col gap-2 rounded-lg border border-secondary p-3"
                      >
                        <span className="break-words font-medium text-primary text-sm">
                          {file?.name ?? t('projects.production.designs.unknown')}
                        </span>
                        <span className="text-secondary text-sm">{scopeOf(d)}</span>
                        <ActionRow>
                          {file && (
                            <FileButton
                              id={file.file_id}
                              label={t('projects.production.designs.openFile')}
                            />
                          )}
                          {d.scope !== 'order' && (
                            <Button
                              size="sm"
                              color="secondary"
                              isDisabled={action.isPending}
                              onPress={() =>
                                action.mutate(() =>
                                  rescopeDesign(project, d.id, { scope: 'order' }),
                                )
                              }
                            >
                              {t('projects.production.designs.promote')}
                            </Button>
                          )}
                          <Button
                            size="sm"
                            color="tertiary-destructive"
                            isDisabled={action.isPending}
                            onPress={() => action.mutate(() => deleteDesign(project, d.id))}
                          >
                            {t('projects.production.designs.remove')}
                          </Button>
                        </ActionRow>
                      </li>
                    );
                  })}
                </ul>
              )
            }
          </QueryState>
          {action.isError && <ProductionProblem error={action.error} />}
        </PanelSection>
        <AttachDesigns
          project={project}
          assets={assets}
          lines={lines}
          selected={target.kind === 'item' ? [target.id] : [...selected.keys()]}
          onDone={refresh}
        />
      </div>
    </AppModal>
  );
}
