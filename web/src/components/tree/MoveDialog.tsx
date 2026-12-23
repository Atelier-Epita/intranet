import { useMemo, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { FormModal } from '../form/FormModal';
import { SelectField } from '../form/fields';
import { indexTree, pathOf, type TreeNode, type TreeTarget } from './model';
import type { TreeMoves } from './useTreeMoves';

const ROOT = ':root';
const FIRST = ':first';
const LAST = ':last';

export interface MoveDialogProps<T> {
  node: TreeNode<T>;
  moves: TreeMoves<T>;
  /** Name of the top level in the list of destinations. */
  rootLabel?: string;
  onMove: (target: TreeTarget) => void;
  onClose: () => void;
}

/** "Move to…": destination and rank picked from lists, for touch screens and keyboards. */
export function MoveDialog<T>({ node, moves, rootLabel, onMove, onClose }: MoveDialogProps<T>) {
  const { t } = useTranslation();
  const { byId, children } = useMemo(() => indexTree(moves.nodes), [moves.nodes]);
  const parents = useMemo(() => {
    const out: { id: string; label: string }[] = [];
    const visit = (parentId: string | null) => {
      for (const n of children.get(parentId) ?? []) {
        const path = pathOf(byId, n.id).map((id) => byId.get(id)?.label ?? '');
        out.push({ id: n.id, label: path.join(' › ') });
        visit(n.id);
      }
    };
    visit(null);
    return out;
  }, [byId, children]);
  const options = [
    ...(moves.canDropAt(node, { parentId: null })
      ? [{ id: ROOT, label: rootLabel ?? t('ui.tree.root') }]
      : []),
    ...parents.filter((p) => moves.canDropAt(node, { parentId: p.id })),
  ];
  const current = moves.parentOf(node.id, node.parentId) ?? ROOT;
  const [parent, setParent] = useState(options.some((o) => o.id === current) ? current : '');
  const [rank, setRank] = useState(LAST);
  const [refusal, setRefusal] = useState<string>();
  const parentId = parent === ROOT ? null : parent;
  // Found by a search, in a branch that is not loaded: its rank there is unknown.
  const isInside = parent === current && !byId.has(node.id);
  const all =
    parent && !isInside
      ? (children.get(parentId) ?? []).filter((n) => (n.group ?? 0) === (node.group ?? 0))
      : [];
  const siblings = all.filter((n) => n.id !== node.id);
  const first = siblings[0];

  function submit() {
    if (!parent) return setRefusal('required');
    if (isInside) return setRefusal('already_inside');
    let to = siblings.findIndex((n) => n.id === rank) + 1;
    if (rank === LAST) to = siblings.length;
    if (parent === current && all.findIndex((n) => n.id === node.id) === to) {
      return setRefusal('same_place');
    }
    if (rank === FIRST && first) onMove({ parentId, anchor: { id: first.id, side: 'before' } });
    else if (rank === LAST || rank === FIRST) onMove({ parentId });
    else onMove({ parentId, anchor: { id: rank, side: 'after' } });
  }

  return (
    <FormModal
      size="sm"
      title={t('ui.tree.moveTitle', { name: node.label })}
      submitLabel={t('ui.tree.move')}
      onSubmit={submit}
      onClose={onClose}
    >
      <SelectField
        label={t('ui.tree.destination')}
        isRequired
        value={parent}
        error={refusal}
        onChange={(id) => {
          setParent(id);
          setRefusal(undefined);
          setRank(LAST);
        }}
        options={options}
      />
      {siblings.length > 0 && (
        <SelectField
          label={t('ui.tree.position')}
          value={rank}
          onChange={(id) => {
            setRank(id);
            setRefusal(undefined);
          }}
          options={[
            { id: FIRST, label: t('ui.tree.first') },
            ...siblings.map((n) => ({ id: n.id, label: t('ui.tree.after', { name: n.label }) })),
            { id: LAST, label: t('ui.tree.last') },
          ]}
        />
      )}
    </FormModal>
  );
}
