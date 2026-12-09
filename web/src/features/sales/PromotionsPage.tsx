import { useQueryClient } from '@tanstack/react-query';
import { Button } from '@ui/base/buttons/button';
import { Plus } from '@untitledui/icons';
import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import { deletePromotion, listPromotions, restorePromotion } from '../../api/sales';
import type { Promotion, PromotionFilters } from '../../api/salesTypes';
import { useSession } from '../../app/SessionContext';
import { DataTable, type RowAction } from '../../components/data-table/DataTable';
import { EmptyState } from '../../components/EmptyState';
import { FilterBar } from '../../components/FilterBar';
import { SelectField, ToggleField } from '../../components/form/fields';
import { useRouteOverlay } from '../../components/overlay/useRouteOverlay';
import { PageHeader } from '../../components/PageHeader';
import { Permissions as P } from '../../lib/permissions';
import { useDebouncedValue } from '../../lib/useDebouncedValue';
import { useActionDialog } from '../finance/useActionDialog';
import { usePagedList } from '../finance/usePagedList';
import { NEW, salesKeys } from './access';
import { PromotionFormModal } from './PromotionFormModal';
import { usePromotionColumns } from './promotionColumns';

const ALL = 'all';

/** Promotions: discount rules orders can apply (search, state filter, trash). */
export function PromotionsPage() {
  const { t } = useTranslation();
  const { can } = useSession();
  const client = useQueryClient();
  const dialog = useActionDialog();
  const modal = useRouteOverlay('promotion');
  const [search, setSearch] = useState('');
  const [active, setActive] = useState<'' | 'true' | 'false'>('');
  const [trash, setTrash] = useState(false);
  const q = useDebouncedValue(search.trim(), 300);
  const filters: PromotionFilters = {
    q: q.length >= 2 ? q : undefined,
    active: active || undefined,
    deleted: trash || undefined,
  };
  const { query, pagination } = usePagedList(salesKeys.promotions(), filters, listPromotions);
  const columns = usePromotionColumns();
  const canCreate = can(P.salesPromotionCreate);
  const canUpdate = can(P.salesPromotionUpdate);
  const canDelete = can(P.salesPromotionDelete);
  const refresh = () => client.invalidateQueries({ queryKey: salesKeys.promotions() });

  const actions = (p: Promotion): RowAction[] => {
    if (p.deleted_at) {
      return canDelete
        ? [
            {
              id: 'restore',
              label: t('sales.restore'),
              onAction: () =>
                dialog.ask({
                  title: t('sales.promotions.restoreConfirm', { name: p.name }),
                  confirmLabel: t('sales.restore'),
                  success: t('sales.restored'),
                  run: async () => {
                    await restorePromotion(p.id);
                    await refresh();
                  },
                }),
            },
          ]
        : [];
    }
    return [
      {
        id: 'open',
        label: canUpdate ? t('common.edit') : t('sales.open'),
        onAction: () => modal.open({ id: p.id }),
      },
      ...(canDelete
        ? [
            {
              id: 'delete',
              label: t('common.delete'),
              destructive: true,
              onAction: () =>
                dialog.ask({
                  title: t('sales.promotions.deleteConfirm', { name: p.name }),
                  description: t('sales.promotions.trashHint'),
                  confirmLabel: t('common.delete'),
                  destructive: true,
                  success: t('sales.deleted'),
                  run: async () => {
                    await deletePromotion(p.id);
                    await refresh();
                  },
                }),
            },
          ]
        : []),
    ];
  };

  const filtered = Boolean(search || active || trash);
  return (
    <section aria-labelledby="promotions-title" data-ui>
      <PageHeader
        titleId="promotions-title"
        title={t('sales.sections.promotions')}
        actions={
          canCreate && (
            <Button iconLeading={Plus} size="md" onPress={() => modal.open({ id: NEW })}>
              {t('sales.promotions.new')}
            </Button>
          )
        }
      />
      <FilterBar
        search={{
          value: search,
          onChange: setSearch,
          label: t('sales.promotions.search'),
          placeholder: t('sales.promotions.searchPlaceholder'),
          count: query.data?.items.length,
        }}
        onReset={
          filtered
            ? () => {
                setSearch('');
                setActive('');
                setTrash(false);
              }
            : undefined
        }
      >
        <SelectField
          label={t('sales.promotions.fields.active')}
          value={active || ALL}
          onChange={(a) => setActive(a === ALL ? '' : (a as 'true' | 'false'))}
          options={[
            { id: ALL, label: t('sales.all') },
            { id: 'true', label: t('sales.promotions.active') },
            { id: 'false', label: t('sales.promotions.inactive') },
          ]}
        />
        {canDelete && <ToggleField label={t('sales.trash')} checked={trash} onChange={setTrash} />}
      </FilterBar>
      <DataTable<Promotion>
        label={t('sales.sections.promotions')}
        columns={columns}
        rows={query.data?.items}
        getRowId={(p) => p.id}
        isLoading={query.isPending}
        error={query.error}
        onRetry={() => void query.refetch()}
        empty={
          <EmptyState
            compact
            title={t(trash ? 'sales.promotions.trashEmpty' : 'sales.promotions.empty')}
          />
        }
        onRowAction={(p) => !p.deleted_at && modal.open({ id: p.id })}
        rowActions={actions}
        pagination={pagination}
      />
      {dialog.element}
      {modal.isOpen && modal.id && (
        <PromotionFormModal
          key={modal.id}
          id={modal.id === NEW ? undefined : modal.id}
          onClose={modal.close}
        />
      )}
    </section>
  );
}
