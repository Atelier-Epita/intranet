import { useTranslation } from 'react-i18next';
import { deletePromotion, listPromotions, restorePromotion } from '../../api/sales';
import type { Promotion, PromotionFilters } from '../../api/salesTypes';
import type { PageParams } from '../../api/types';
import { Permissions as P } from '../../lib/permissions';
import { usePagedList } from '../../lib/usePagedList';
import { useUrlFilter, useUrlSearch, useUrlSort, useUrlToggle } from '../../lib/useUrlFilters';
import { FilterSelect } from '../common/FilterSelect';
import { salesKeys } from './access';
import { CataloguePage } from './CataloguePage';
import { PromotionFormModal } from './PromotionFormModal';
import { usePromotionColumns } from './promotionColumns';

/** Promotions: discount rules orders can apply (search, state filter, trash). */
export function PromotionsPage() {
  const { t } = useTranslation();
  const { text, setText, q } = useUrlSearch();
  const [active, setActive] = useUrlFilter('active');
  const [trash, setTrash] = useUrlToggle('deleted');
  const sort = useUrlSort('name');
  const filters: PromotionFilters & PageParams = {
    q,
    active: active as PromotionFilters['active'],
    deleted: trash || undefined,
    sort: sort.order,
  };
  const list = usePagedList(salesKeys.promotions(), filters, listPromotions);
  const columns = usePromotionColumns();

  function reset() {
    setText('');
    setActive('');
    setTrash(false);
  }

  return (
    <CataloguePage<Promotion>
      resource="promotions"
      overlay="promotion"
      permissions={{
        create: P.salesPromotionCreate,
        update: P.salesPromotionUpdate,
        delete: P.salesPromotionDelete,
      }}
      viewable
      remove={deletePromotion}
      restore={restorePromotion}
      invalidate={salesKeys.promotions()}
      trashHint={t('sales.promotions.trashHint')}
      trash={trash}
      onTrash={setTrash}
      search={{
        value: text,
        onChange: setText,
        label: t('sales.promotions.search'),
        placeholder: t('sales.promotions.searchPlaceholder'),
        count: list.query.data?.items.length,
      }}
      onReset={text || active || trash ? reset : undefined}
      filters={
        <FilterSelect
          label={t('sales.promotions.fields.active')}
          value={active}
          onChange={setActive}
          options={[
            { id: 'true', label: t('sales.promotions.active') },
            { id: 'false', label: t('sales.promotions.inactive') },
          ]}
        />
      }
      columns={columns}
      list={{ ...list, ...sort.table }}
      form={(form) => <PromotionFormModal key={form.id} {...form} />}
    />
  );
}
