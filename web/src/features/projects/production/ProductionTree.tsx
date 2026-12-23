import { useMemo, useState } from 'react';
import { useTranslation } from 'react-i18next';
import type { ProductionLine } from '../../../api/projectProductionTypes';
import type { RowAction } from '../../../components/data-table/RowActionsMenu';
import { EmptyState } from '../../../components/EmptyState';
import { TreeView } from '../../../components/tree/TreeView';
import { ItemRow } from './ItemRow';
import { isLive } from './items';
import { LineRow } from './LineRow';
import {
  itemNodes,
  lineNodeId,
  lineNodes,
  optionLineNodes,
  type ProductionTreeNode,
} from './nodes';
import {
  type ProductionRights,
  useItemModal,
  useProductionDialog,
  useProductionState,
} from './ProductionContext';
import { type ItemSource, useProductionItems } from './useProductionItems';

/** Lines "Expand all" may open: each one reads its items. */
const MAX_EXPANDED_LINES = 8;

export interface ProductionTreeProps {
  project: string;
  lines: readonly ProductionLine[];
  rights: ProductionRights;
  /** Rows after the lines: groups, items out of the order; or the only one, for search results. */
  folders: readonly { source: ItemSource; name: string }[];
}

const folderId = (source: ItemSource) => `folder:${source.key}`;

/** Sold lines, then their units, then the options of each unit, read when they are opened. */
export function ProductionTree({ project, lines, rights, folders }: ProductionTreeProps) {
  const { t } = useTranslation();
  const itemModal = useItemModal();
  const statusDialog = useProductionDialog('production-status');
  const printDialog = useProductionDialog('production-print');
  const failureDialog = useProductionDialog('production-failure');
  const { select } = useProductionState();
  const roots = useMemo(() => lineNodes(lines), [lines]);
  const [expanded, setExpanded] = useState<Set<string>>(() => initialOpen(roots, folders, lines));

  const openLines = roots.flatMap(({ id, data }) =>
    data.type === 'line' && data.source && expanded.has(id)
      ? [{ id, ...data, source: data.source }]
      : [],
  );
  const openFolders = folders.filter((f) => expanded.has(folderId(f.source)));
  const loaded = useProductionItems(project, [
    ...openLines.map((l) => l.source),
    ...openFolders.map((f) => f.source),
  ]);

  const nodes: ProductionTreeNode[] = [
    ...roots,
    ...openLines.flatMap(({ id, line, isOption, source }) =>
      isOption
        ? optionLineNodes(loaded.items(source), line.line_id, id)
        : itemNodes(loaded.items(source), id),
    ),
    ...folders.map(({ source, name }) => ({
      id: folderId(source),
      parentId: null,
      label: name,
      data: { type: 'folder' as const, source, name },
      isBranch: true,
      group: 1,
    })),
    ...openFolders.flatMap(({ source }) => itemNodes(loaded.items(source), folderId(source))),
  ];

  const holders = new Set(roots.map((n) => n.parentId));
  const lineIds = roots.filter((n) => n.isBranch || holders.has(n.id)).map((n) => n.id);
  const expandable = [
    ...(lineIds.length <= MAX_EXPANDED_LINES ? lineIds : []),
    ...nodes.filter((n) => n.data.type === 'item' && n.isBranch).map((n) => n.id),
  ];

  const toggle = (id: string) =>
    setExpanded((current) => {
      const next = new Set(current);
      if (!next.delete(id)) next.add(id);
      return next;
    });

  function rowActions({ id, data }: ProductionTreeNode): RowAction[] {
    if (data.type === 'folder') return [];
    if (data.type === 'item') {
      const { item } = data;
      const can = item.capabilities;
      return [
        {
          id: 'open',
          label: t('projects.production.openItem'),
          onAction: () => itemModal.open({ item: item.id }),
        },
        ...(isLive(item)
          ? [
              {
                id: 'print',
                label: t('projects.production.labels.one'),
                onAction: () => printDialog.open({ on: `item:${item.id}` }),
              },
            ]
          : []),
        ...(rights.fail && can.report_failure && item.kind !== 'group'
          ? [
              {
                id: 'fail',
                label: t('projects.production.failure.open'),
                destructive: true,
                onAction: () => failureDialog.open({ on: `item:${item.id}` }),
              },
            ]
          : []),
      ];
    }
    const { line, isOption, source } = data;
    if (!source) return [];
    const shown = nodes.flatMap((n) =>
      n.parentId === id && n.data.type === 'item' && isLive(n.data.item) ? [n.data.item] : [],
    );
    return [
      ...(rights.task
        ? [
            {
              id: 'status',
              label: t('projects.production.wholeLine'),
              onAction: () => statusDialog.open({ on: `line:${line.line_id}` }),
            },
          ]
        : []),
      ...(shown.length > 0
        ? [
            {
              id: 'select',
              label: t('projects.production.selectShown', { count: shown.length }),
              onAction: () => select(shown, true),
            },
          ]
        : []),
      ...(isOption
        ? []
        : [
            {
              id: 'print',
              label: t('projects.production.labels.line'),
              onAction: () => printDialog.open({ on: `line:${line.line_id}` }),
            },
          ]),
    ];
  }

  return (
    <TreeView
      label={t('projects.production.tree')}
      nodes={nodes}
      className="@container"
      expanded={expanded}
      onExpandedChange={setExpanded}
      expandable={expandable}
      onAction={(node) =>
        node.data.type === 'item' ? itemModal.open({ item: node.data.item.id }) : toggle(node.id)
      }
      branch={({ data }) => {
        if (data.type === 'item' || !data.source) return undefined;
        const branch = loaded.branch(data.source);
        return branch && { ...branch, empty: t('projects.production.noItems') };
      }}
      rowActions={rowActions}
      empty={<EmptyState compact title={t('projects.production.empty')} />}
      renderRow={({ parentId, data }) => {
        if (data.type === 'line') return <LineRow line={data.line} isOption={data.isOption} />;
        if (data.type === 'folder') {
          const searched = loaded.searched(data.source);
          return (
            <span className="flex min-w-0 flex-col">
              <span className="font-semibold text-primary text-sm">{data.name}</span>
              {searched > 0 && (
                <span className="text-tertiary text-xs">
                  {t('projects.production.searched', { count: searched })}
                </span>
              )}
            </span>
          );
        }
        return (
          <ItemRow
            item={data.item}
            host={data.host}
            isLoose={parentId?.startsWith('folder:') === true}
            past={data.past}
            canChange={rights.task}
            selectable={rights.task || rights.update || rights.print}
          />
        );
      }}
    />
  );
}

/** Headings of bundles are open, and what stands alone too. */
function initialOpen(
  roots: readonly ProductionTreeNode[],
  folders: ProductionTreeProps['folders'],
  lines: readonly ProductionLine[],
) {
  if (lines.length === 0) return new Set(folders.map((f) => folderId(f.source)));
  const top = roots.filter((n) => n.parentId === null);
  const headings = lines
    .filter((l) => !l.producible && l.kind !== 'option')
    .map((l) => lineNodeId(l.line_id));
  return new Set([...headings, ...(top.length === 1 ? top.map((n) => n.id) : [])]);
}
