import { useMutation, useQueryClient } from '@tanstack/react-query';
import { useNavigate } from '@tanstack/react-router';
import { Button } from '@ui/base/buttons/button';
import { useTranslation } from 'react-i18next';
import { ApiError } from '../../../api/client';
import { getItem, ungroupItem } from '../../../api/projectProduction';
import type { ProductionItem } from '../../../api/projectProductionTypes';
import { ActionBar } from '../../../components/ActionBar';
import { DetailList } from '../../../components/DetailList';
import { Notice } from '../../../components/Notice';
import { DocModal } from '../../../components/overlay/DocModal';
import { PanelSection } from '../../../components/PanelSection';
import { TreeView } from '../../../components/tree/TreeView';
import { useStacked } from '../../../lib/useStacked';
import { useProjectPanel } from '../overlays';
import { projectKeys } from '../queries';
import { ItemHistory } from './ItemHistory';
import { ItemLabel } from './ItemLabel';
import { ItemNotes } from './ItemNotes';
import { ItemRow } from './ItemRow';
import { ItemTasks } from './ItemTasks';
import { isLive, itemTitle } from './items';
import { itemNodes } from './nodes';
import { useItemModal, useProductionDialog } from './ProductionContext';
import { ItemStatusBadge, ProductionProblem } from './productionUi';
import { productionKeys, refreshProduction, useProduction } from './queries';
import { StatusControl } from './StatusMenu';
import { ToApply } from './ToApply';

/** Window of an item, over its project: what to apply, options, tasks, notes, label and history. */
export function ItemModal() {
  const { t } = useTranslation();
  const client = useQueryClient();
  const navigate = useNavigate();
  const projectId = useProjectPanel().id;
  const modal = useItemModal();
  const isOpen = useStacked(modal.isOpen);
  // Someone who scanned a label may not read the project underneath: nothing to go back to.
  const close = () => {
    const error = projectId && client.getQueryState(projectKeys.detail(projectId))?.error;
    if (error instanceof ApiError && [403, 404].includes(error.status)) {
      void navigate({ href: '/app/projects', replace: true });
    } else modal.close();
  };
  return (
    <DocModal<ProductionItem>
      panel={{ ...modal, isOpen, close }}
      size="lg"
      queryKey={productionKeys.item}
      load={getItem}
      title={(item) => (item ? itemTitle(item) : t('projects.production.item'))}
      status={(item) => (
        <span className="flex flex-wrap items-center gap-2">
          <ItemStatusBadge item={item} />
          <code>{item.code}</code>
        </span>
      )}
      lines={6}
    >
      {/* Another item starts afresh: no text typed for the previous one. */}
      {(item) => <ItemDetails key={item.id} item={item} />}
    </DocModal>
  );
}

function ItemDetails({ item }: { item: ProductionItem }) {
  const { t } = useTranslation();
  const client = useQueryClient();
  const modal = useItemModal();
  const failure = useProductionDialog('production-failure');
  const print = useProductionDialog('production-print');
  // Items do not know that the order is closed.
  const production = useProduction(item.project_id);
  const locked = production.data?.locked ?? false;
  const can = (action: string) => !locked && item.capabilities[action] === true;
  const isGroup = item.kind === 'group';
  const live = isLive(item);
  const refresh = () => refreshProduction(client, item.project_id);
  const ungroup = useMutation({
    mutationFn: () => ungroupItem(item.id),
    onSuccess: () => {
      // A group is gone once its units left it.
      if (isGroup) modal.close();
      return refresh();
    },
  });
  const open = (id: string) => modal.open({ item: id });
  const related: [string, string | undefined][] = [
    [t('projects.production.related.host'), item.host_id],
    [t('projects.production.related.group'), item.parent_id],
    [t('projects.production.related.replaces'), item.replaces_id],
  ];
  const tree = (items: readonly ProductionItem[], title: string) =>
    items.length > 0 && (
      <PanelSection title={title}>
        <TreeView
          label={title}
          className="@container"
          nodes={itemNodes(items, null)}
          defaultExpanded={items.length > 20 ? [] : 'all'}
          onAction={({ data }) => data.type === 'item' && open(data.item.id)}
          renderRow={({ data }) =>
            data.type === 'item' && (
              <ItemRow item={data.item} past={data.past} canChange={!locked} />
            )
          }
        />
      </PanelSection>
    );

  return (
    // `relative`: hidden texts are positioned, and would stretch the window from outside.
    <div className="relative flex flex-col gap-6">
      {live && can('update_task') && (
        <div className="bg-secondary flex flex-wrap items-center justify-between gap-2 rounded-lg px-3 py-2">
          <span className="text-secondary text-sm font-medium">
            {t('projects.production.changeStatus')}
          </span>
          <StatusControl item={item} canChange />
        </div>
      )}
      {item.surplus && (
        <Notice tone="warning" role="note">
          <p className="font-semibold">{t('projects.production.surplus.label')}</p>
          <p>
            {t(
              live && (item.overall ?? item.status) !== 'done'
                ? 'projects.production.surplus.open'
                : 'projects.production.surplus.kept',
            )}
          </p>
        </Notice>
      )}
      {item.status === 'waiting' && item.waiting_note && (
        <p className="text-warning-primary text-sm whitespace-pre-line">{item.waiting_note}</p>
      )}
      {item.failure_reason && (
        <p className="text-error-primary text-sm">
          {t('projects.production.failure.because', { reason: item.failure_reason })}
        </p>
      )}
      <ToApply item={item} />
      {tree(item.options ?? [], t('projects.production.options'))}
      {tree(item.children ?? [], t('projects.production.members'))}
      <ItemTasks item={item} canChange={live && can('update_task')} onChanged={refresh} />
      <ItemNotes item={item} canEdit={live && can('update')} onChanged={refresh} />
      <DetailList
        rows={[
          ...(item.index && item.count
            ? [
                [
                  t('projects.production.rank'),
                  t('projects.production.rankValue', { index: item.index, count: item.count }),
                ] as const,
              ]
            : []),
          ...Object.entries(item.attributes),
          ...related.flatMap(([label, id]) =>
            id
              ? [
                  [
                    label,
                    <Button key={label} color="link-color" size="sm" onPress={() => open(id)}>
                      {t('projects.production.openItem')}
                    </Button>,
                  ] as const,
                ]
              : [],
          ),
        ]}
      />
      {live && <ItemLabel item={item} />}
      <ItemHistory item={item.id} />
      {ungroup.isError && <ProductionProblem error={ungroup.error} />}
      <ActionBar>
        {live && (
          <Button color="secondary" size="sm" onPress={() => print.open({ on: `item:${item.id}` })}>
            {t('projects.production.labels.one')}
          </Button>
        )}
        {can('update') && (item.parent_id || isGroup) && (
          <Button
            color="secondary"
            size="sm"
            isLoading={ungroup.isPending}
            onPress={() => ungroup.mutate()}
          >
            {t(isGroup ? 'projects.production.disband' : 'projects.production.leaveGroup')}
          </Button>
        )}
        {live && can('report_failure') && !isGroup && (
          <Button
            color="secondary-destructive"
            size="sm"
            onPress={() => failure.open({ on: `item:${item.id}` })}
          >
            {t('projects.production.failure.open')}
          </Button>
        )}
      </ActionBar>
    </div>
  );
}
