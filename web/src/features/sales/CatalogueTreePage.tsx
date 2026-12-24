import { keepPreviousData, useQuery, useQueryClient } from '@tanstack/react-query';
import { Button } from '@ui/base/buttons/button';
import { Folder, Plus, Trash01 } from '@untitledui/icons';
import { useMemo, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { deleteCategory, deleteProduct, getCategory, listProducts } from '../../api/sales';
import type { Product } from '../../api/salesTypes';
import { ProblemAlert } from '../../app/ProblemAlert';
import { QueryState } from '../../app/QueryState';
import { useSession } from '../../app/SessionContext';
import type { RowAction } from '../../components/data-table/RowActionsMenu';
import { EmptyState } from '../../components/EmptyState';
import { FilterBar } from '../../components/FilterBar';
import { LoadedForm } from '../../components/form/LoadedForm';
import { matchesQuery } from '../../components/NarrowSearch';
import { useActionDialog } from '../../components/overlay/useActionDialog';
import { useRouteOverlay } from '../../components/overlay/useRouteOverlay';
import { PageHeader } from '../../components/PageHeader';
import { StatusBadge } from '../../components/StatusBadge';
import { indexTree, pathOf } from '../../components/tree/model';
import { TreeSaveBar } from '../../components/tree/TreeSaveBar';
import { TreeView } from '../../components/tree/TreeView';
import { Permissions as P } from '../../lib/permissions';
import { useSearchText } from '../../lib/useSearchText';
import { NEW, salesKeys } from './access';
import { CatalogueViewSwitch } from './CatalogueViewSwitch';
import { CategoryFormModal } from './CategoryFormModal';
import { CategoryTrashModal } from './CategoryTrashModal';
import { type CatalogueNode, catalogueNodes, productNode, UNCATEGORISED } from './catalogueNodes';
import { MAX_CATEGORY_DEPTH } from './categoryTree';
import { ProductFormModal } from './ProductFormModal';
import { ProductPrice } from './ProductPrice';
import { useCategoriesQuery } from './queries';
import { useCatalogueMoves } from './useCatalogueMoves';
import { useCatalogueProducts } from './useCatalogueProducts';

const OVERLAY = { keys: ['parent'] } as const;
const RESULTS = 50;
/** Above it, "Expand all" leaves closed the categories without subcategories. */
const EXPAND_ALL_LIMIT = 30;

/** Catalogue as a tree of categories and articles, rearranged by drag and drop. */
export function CatalogueTreePage() {
  const { t } = useTranslation();
  const { can } = useSession();
  const client = useQueryClient();
  const dialog = useActionDialog();
  const productModal = useRouteOverlay('product', OVERLAY);
  const categoryModal = useRouteOverlay('category', OVERLAY);
  const { text, setText, q } = useSearchText();
  const [trash, setTrash] = useState(false);
  const [expanded, setExpandedKeys] = useState<Set<string>>(new Set());
  // Closing a category keeps its products: moves among them may be pending.
  const [opened, setOpened] = useState<ReadonlySet<string>>(new Set());
  const setExpanded = (next: Set<string>) => {
    setExpandedKeys(next);
    setOpened(new Set([...opened, ...next]));
  };
  const canCreate = can(P.salesProductCreate);
  const canUpdate = can(P.salesProductUpdate);
  const canDelete = can(P.salesProductDelete);

  const query = useCategoriesQuery();
  const categories = useMemo(() => query.data ?? [], [query.data]);
  const open = [...categories.map((c) => c.id), UNCATEGORISED].filter((id) => opened.has(id));
  const { products, branch, loadAll } = useCatalogueProducts(open);
  const saved = catalogueNodes(categories, products, t('sales.catalogue.uncategorised'));
  const moves = useCatalogueMoves({ nodes: saved, categories, products, loadAll });

  const found = useQuery({
    queryKey: [...salesKeys.products(), 'tree-search', q],
    queryFn: ({ signal }) => listProducts({ q, limit: RESULTS }, signal),
    enabled: q !== '',
    placeholderData: keepPreviousData,
  });
  const results = found.data?.items ?? [];

  /** Matching categories and products with the categories above them. */
  function searchNodes(): CatalogueNode[] {
    const { byId } = indexTree(moves.nodes);
    const hits = results.map((p) =>
      productNode(p, moves.parentOf(p.id, p.category_id || UNCATEGORISED) ?? UNCATEGORISED),
    );
    const shown = new Set(hits.flatMap((n) => pathOf(byId, n.parentId)));
    for (const n of moves.nodes) {
      if (n.data.kind === 'category' && matchesQuery(n.label, q)) {
        for (const id of pathOf(byId, n.id)) shown.add(id);
      }
    }
    const above = moves.nodes.filter((n) => shown.has(n.id));
    return [...above.map((n) => ({ ...n, isBranch: false })), ...hits];
  }

  const refresh = () => client.invalidateQueries({ queryKey: salesKeys.all });
  const remove = (kind: 'products' | 'categories', id: string, name: string) =>
    dialog.askDelete({
      title: t(`sales.${kind}.deleteConfirm`, { name }),
      description: t(kind === 'products' ? 'sales.trashHint' : 'sales.categories.deleteHint'),
      success: t('sales.deleted'),
      run: async () => {
        await (kind === 'products' ? deleteProduct(id) : deleteCategory(id));
        await refresh();
      },
    });

  const tree = indexTree(moves.nodes);
  function rowActions({ id, data, label }: CatalogueNode): RowAction[] {
    const actions: RowAction[] = [];
    if (data.kind === 'product') {
      actions.push({
        id: 'open',
        label: canUpdate ? t('common.edit') : t('sales.open'),
        onAction: () => productModal.open({ id }),
      });
    } else {
      const parent = data.kind === 'category' ? id : undefined;
      if (canCreate) {
        actions.push({
          id: 'add-product',
          label: t('sales.catalogue.addProduct'),
          onAction: () => productModal.open({ id: NEW, parent }),
        });
      }
      if (canCreate && parent && pathOf(tree.byId, id).length < MAX_CATEGORY_DEPTH) {
        actions.push({
          id: 'add-category',
          label: t('sales.catalogue.addCategory'),
          onAction: () => categoryModal.open({ id: NEW, parent }),
        });
      }
      if (canUpdate && parent) {
        actions.push({
          id: 'edit',
          label: t('common.edit'),
          onAction: () => categoryModal.open({ id }),
        });
      }
    }
    if (canDelete && data.kind !== 'none') {
      actions.push({
        id: 'delete',
        label: t('common.delete'),
        destructive: true,
        onAction: () => remove(data.kind === 'product' ? 'products' : 'categories', id, label),
      });
    }
    return actions;
  }

  function toggle(id: string) {
    const next = new Set(expanded);
    if (!next.delete(id)) next.add(id);
    setExpanded(next);
  }

  const parents = new Set(categories.map((c) => c.parent_id));
  const expandable =
    categories.length > EXPAND_ALL_LIMIT
      ? categories.filter((c) => parents.has(c.id)).map((c) => c.id)
      : [...categories.map((c) => c.id), UNCATEGORISED];
  const common = {
    label: t('sales.catalogue.treeLabel'),
    rootLabel: t('sales.catalogue.root'),
    moves: canUpdate ? moves : undefined,
    rowActions,
    renderRow: (node: CatalogueNode) => <CatalogueRow node={node} />,
  };

  return (
    <section aria-labelledby="catalogue-title" data-ui>
      <PageHeader
        titleId="catalogue-title"
        title={t('sales.sections.products')}
        actions={
          canCreate && (
            <>
              <Button
                color="secondary"
                size="md"
                iconLeading={Plus}
                onPress={() => categoryModal.open({ id: NEW })}
              >
                {t('sales.categories.new')}
              </Button>
              <Button size="md" iconLeading={Plus} onPress={() => productModal.open({ id: NEW })}>
                {t('sales.products.new')}
              </Button>
            </>
          )
        }
      />
      <FilterBar
        search={{
          value: text,
          onChange: setText,
          label: t('sales.catalogue.search'),
          placeholder: t('sales.catalogue.searchPlaceholder'),
        }}
        end={
          <>
            {canDelete && (
              <Button
                color="tertiary"
                size="sm"
                iconLeading={Trash01}
                onPress={() => setTrash(true)}
              >
                {t('sales.categories.trash')}
              </Button>
            )}
            <CatalogueViewSwitch />
          </>
        }
      />
      <QueryState query={query}>
        {() =>
          q ? (
            <>
              {found.isError ? (
                <ProblemAlert error={found.error} onRetry={() => found.refetch()} />
              ) : null}
              {found.data?.next_cursor && (
                <p className="mb-2 text-sm text-tertiary">
                  {t('sales.catalogue.partial', { count: RESULTS })}
                </p>
              )}
              <TreeView
                {...common}
                key={`search:${q}`}
                nodes={searchNodes()}
                dragDisabled
                onAction={(n) => n.data.kind === 'product' && productModal.open({ id: n.id })}
                empty={
                  <EmptyState
                    compact
                    title={t(found.isPending ? 'common.loading' : 'sales.catalogue.noMatch')}
                  />
                }
              />
            </>
          ) : (
            <TreeView
              {...common}
              key="browse"
              nodes={moves.nodes}
              expanded={expanded}
              onExpandedChange={setExpanded}
              expandable={expandable}
              branch={(n) => ({
                status: 'idle',
                ...branch(n.id),
                empty: t('sales.catalogue.categoryEmpty'),
              })}
              onAction={(n) =>
                n.data.kind === 'product' ? productModal.open({ id: n.id }) : toggle(n.id)
              }
            />
          )
        }
      </QueryState>
      {canUpdate && <TreeSaveBar moves={moves} />}
      {dialog.element}
      {trash && <CategoryTrashModal onClose={() => setTrash(false)} />}
      {productModal.isOpen && productModal.id && (
        <ProductFormModal
          key={productModal.id}
          id={productModal.id === NEW ? undefined : productModal.id}
          category={productModal.get('parent')}
          onClose={productModal.close}
        />
      )}
      {categoryModal.isOpen &&
        categoryModal.id &&
        (categoryModal.id === NEW ? canCreate : canUpdate) && (
          <LoadedForm
            key={categoryModal.id}
            id={categoryModal.id === NEW ? undefined : categoryModal.id}
            queryKey={salesKeys.category}
            load={getCategory}
            onClose={categoryModal.close}
            title={t('sales.open')}
            size="lg"
            lines={4}
          >
            {(category) => (
              <CategoryFormModal
                category={category}
                parent={categoryModal.get('parent')}
                onClose={categoryModal.close}
              />
            )}
          </LoadedForm>
        )}
    </section>
  );
}

/** Content of a row: a category name, or an article with its price, SKU and status. */
function CatalogueRow({ node }: { node: CatalogueNode }) {
  if (node.data.kind === 'product') return <ProductRow product={node.data.product} />;
  return (
    <>
      <Folder className="size-4 shrink-0 text-fg-quaternary max-sm:hidden" aria-hidden="true" />
      <span className="min-w-0 flex-1 truncate font-semibold text-primary text-sm">
        {node.label}
      </span>
    </>
  );
}

function ProductRow({ product: p }: { product: Product }) {
  const { t } = useTranslation();
  return (
    <>
      <span className="flex min-w-0 flex-1 flex-col">
        <span className="truncate font-medium text-primary text-sm">{p.name}</span>
        {p.sku && <code className="truncate text-tertiary text-xs">{p.sku}</code>}
      </span>
      <span className="shrink-0 text-secondary text-sm tabular-nums">
        <ProductPrice product={p} />
      </span>
      <StatusBadge tone={p.active ? 'success' : 'gray'} className="shrink-0 max-sm:hidden">
        {t(p.active ? 'sales.products.active' : 'sales.products.inactive')}
      </StatusBadge>
      {!p.active && <span className="sr-only sm:hidden">{t('sales.products.inactive')}</span>}
    </>
  );
}
