import { useNavigate } from '@tanstack/react-router';
import { cx } from '@ui/utils/cx';
import { ChevronRight } from '@untitledui/icons';
import { createContext, useContext, useState } from 'react';
import {
  Button as AriaButton,
  type Key,
  Tree,
  TreeItem,
  TreeItemContent,
} from 'react-aria-components';
import { useTranslation } from 'react-i18next';
import type { Location } from '../../api/inventoryTypes';
import { QueryState } from '../../app/QueryState';
import { useSession } from '../../app/SessionContext';
import { type RowAction, RowActionsMenu } from '../../components/data-table/RowActionsMenu';
import { EmptyState } from '../../components/EmptyState';
import { StatusBadge } from '../../components/StatusBadge';
import { Permissions } from '../../lib/permissions';
import { useLocationChildren, useLocationTypes } from './queries';

/** Command chosen in the menu of a node. */
export type NodeCommand = 'open' | 'add' | 'edit' | 'move' | 'delete';

interface TreeCtx {
  expanded: Set<Key>;
  onCommand: (command: NodeCommand, node: Location) => void;
}

const Ctx = createContext<TreeCtx>({ expanded: new Set(), onCommand: () => {} });

/**
 * Lazily expanded location tree of a site (React Aria Tree: arrow keys expand / collapse,
 * Enter opens the items of a node). Children load when their parent is expanded.
 */
export function LocationTree({
  site,
  onCommand,
}: {
  site: string;
  onCommand: (command: NodeCommand, node: Location) => void;
}) {
  const { t } = useTranslation();
  const navigate = useNavigate();
  const roots = useLocationChildren(site, 'root');
  const [expanded, setExpanded] = useState<Set<Key>>(new Set());
  return (
    <QueryState query={roots}>
      {(nodes) =>
        nodes.length === 0 ? (
          <EmptyState compact title={t('inventory.locations.empty')} />
        ) : (
          <Ctx.Provider value={{ expanded, onCommand }}>
            <Tree
              aria-label={t('inventory.locations.tree')}
              expandedKeys={expanded}
              onExpandedChange={setExpanded}
              onAction={(key) =>
                void navigate({ to: '/app/inventory', search: { site, location: String(key) } })
              }
              className="bg-primary outline-focus-ring ring-secondary flex flex-col gap-0.5 rounded-xl p-1.5 ring-1 focus-visible:outline-2"
            >
              {nodes.map((node) => (
                <Node key={node.id} node={node} />
              ))}
            </Tree>
          </Ctx.Provider>
        )
      }
    </QueryState>
  );
}

function Node({ node }: { node: Location }) {
  const { expanded } = useContext(Ctx);
  const isOpen = expanded.has(node.id);
  const children = useLocationChildren(node.site_id, node.id, isOpen);
  return (
    <TreeItem
      id={node.id}
      textValue={node.name}
      hasChildItems={!children.isSuccess || children.data.length > 0}
      className={({ isFocusVisible }) =>
        cx('rounded-lg outline-none', isFocusVisible && 'ring-brand ring-2 ring-inset')
      }
    >
      <TreeItemContent>
        {({ level, isExpanded, hasChildItems }) => (
          <NodeRow
            node={node}
            level={level}
            isExpanded={isExpanded}
            hasChildItems={hasChildItems}
          />
        )}
      </TreeItemContent>
      {isOpen && children.isPending && (
        <TreeItem id={`${node.id}:loading`} textValue="…" isDisabled>
          <TreeItemContent>{({ level }) => <Loading level={level} />}</TreeItemContent>
        </TreeItem>
      )}
      {(children.data ?? []).map((child) => (
        <Node key={child.id} node={child} />
      ))}
    </TreeItem>
  );
}

function Loading({ level }: { level: number }) {
  const { t } = useTranslation();
  return (
    <div
      className="text-tertiary py-2 text-sm"
      style={{ paddingInlineStart: `${level * 1.25 + 0.5}rem` }}
    >
      {t('common.loading')}
    </div>
  );
}

function NodeRow(props: {
  node: Location;
  level: number;
  isExpanded: boolean;
  hasChildItems: boolean;
}) {
  const { node, level, isExpanded, hasChildItems } = props;
  const { t } = useTranslation();
  const { can } = useSession();
  const { onCommand } = useContext(Ctx);
  const types = useLocationTypes(node.site_id);
  const typeName = types.data?.find((ty) => ty.key === node.type)?.name ?? node.type;
  const actions: RowAction[] = [
    { id: 'open', label: t('inventory.locations.open'), onAction: () => onCommand('open', node) },
  ];
  if (can(Permissions.locationCreate)) {
    actions.push({
      id: 'add',
      label: t('inventory.locations.addChild'),
      onAction: () => onCommand('add', node),
    });
  }
  if (can(Permissions.locationUpdate)) {
    actions.push(
      { id: 'edit', label: t('common.edit'), onAction: () => onCommand('edit', node) },
      { id: 'move', label: t('inventory.locations.move'), onAction: () => onCommand('move', node) },
    );
  }
  if (can(Permissions.locationDelete)) {
    actions.push({
      id: 'delete',
      label: t('common.delete'),
      destructive: true,
      onAction: () => onCommand('delete', node),
    });
  }
  return (
    <div
      className="hover:bg-primary_hover flex min-h-11 cursor-pointer items-center gap-2 rounded-lg pr-1"
      style={{ paddingInlineStart: `${(level - 1) * 1.25}rem` }}
    >
      {hasChildItems ? (
        <AriaButton
          slot="chevron"
          aria-label={t(`inventory.locations.${isExpanded ? 'collapse' : 'expand'}`, {
            name: node.name,
          })}
          className="touch-target text-fg-quaternary hover:bg-secondary relative inline-flex size-8 shrink-0 cursor-pointer items-center justify-center rounded-md"
        >
          <ChevronRight
            className={cx('size-4 transition-transform', isExpanded && 'rotate-90')}
            aria-hidden="true"
          />
        </AriaButton>
      ) : (
        <span className="size-8 shrink-0" aria-hidden="true" />
      )}
      <span className="text-primary min-w-0 flex-1 truncate text-sm font-medium">{node.name}</span>
      <StatusBadge dot={false} className="max-sm:hidden">
        {typeName}
      </StatusBadge>
      <RowActionsMenu
        actions={actions}
        label={t('inventory.locations.actions', { name: node.name })}
      />
    </div>
  );
}
