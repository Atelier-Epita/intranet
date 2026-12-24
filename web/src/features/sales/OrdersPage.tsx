import { Button } from '@ui/base/buttons/button';
import { Plus } from '@untitledui/icons';
import { useTranslation } from 'react-i18next';
import { listOrders } from '../../api/sales';
import { ORDER_STATUSES, type Order } from '../../api/salesTypes';
import { useSession } from '../../app/SessionContext';
import { DataTable } from '../../components/data-table/DataTable';
import { EmptyState } from '../../components/EmptyState';
import { FilterBar } from '../../components/FilterBar';
import { useRouteOverlay } from '../../components/overlay/useRouteOverlay';
import { PageHeader } from '../../components/PageHeader';
import { Permissions as P } from '../../lib/permissions';
import { usePagedList } from '../../lib/usePagedList';
import { useUrlFilter, useUrlSearch, useUrlSort } from '../../lib/useUrlFilters';
import { FilterSelect } from '../common/FilterSelect';
import { SiteField } from '../common/SiteField';
import { PartyPicker } from '../finance/pickers';
import { NEW, salesKeys } from './access';
import { OrderFormModal } from './OrderFormModal';
import { OrderPanel } from './OrderPanel';
import { useOrderColumns } from './orderColumns';

/** Customer orders: filters, list, details and editor. */
export function OrdersPage() {
  const { t } = useTranslation();
  const { can } = useSession();
  const panel = useRouteOverlay('order', { param: 'panel', keys: ['tab'] });
  const editor = useRouteOverlay('order-edit', { idKey: 'doc', keys: ['line'] });
  const { text, setText, q } = useUrlSearch();
  const [site, setSite] = useUrlFilter('site');
  const [status, setStatus] = useUrlFilter('status');
  const [customer, setCustomer] = useUrlFilter('customer');
  const sort = useUrlSort('-date');
  const list = usePagedList(
    salesKeys.orders(),
    { q, site, status, customer, sort: sort.order },
    listOrders,
  );
  const columns = useOrderColumns();

  function reset() {
    setText('');
    setSite('');
    setStatus('');
    setCustomer('');
  }

  return (
    <section aria-labelledby="orders-title" data-ui>
      <PageHeader
        titleId="orders-title"
        title={t('sales.sections.orders')}
        actions={
          can(P.salesOrderCreate) && (
            <Button iconLeading={Plus} size="md" onPress={() => editor.open({ doc: NEW })}>
              {t('sales.orders.new')}
            </Button>
          )
        }
      />
      <FilterBar
        search={{
          value: text,
          onChange: setText,
          label: t('sales.orders.search'),
          placeholder: t('sales.orders.searchPlaceholder'),
          count: list.query.data?.items.length,
        }}
        onReset={text || site || status || customer ? reset : undefined}
      >
        <SiteField
          allowAll={t('ui.filters.allSites')}
          value={site}
          onChange={setSite}
          label={t('sales.orders.fields.site')}
        />
        <FilterSelect
          label={t('sales.orders.fields.status')}
          value={status}
          onChange={setStatus}
          options={ORDER_STATUSES.map((s) => ({ id: s, label: t(`sales.orders.statuses.${s}`) }))}
        />
        {can(P.customerRead) && (
          <PartyPicker
            party="customers"
            label={t('sales.orders.fields.customer')}
            value={customer}
            onChange={setCustomer}
          />
        )}
      </FilterBar>
      <DataTable<Order>
        {...list}
        {...sort.table}
        label={t('sales.sections.orders')}
        columns={columns}
        getRowId={(o) => o.id}
        empty={<EmptyState compact title={t('sales.orders.empty')} />}
        onRowAction={(o) => panel.open({ id: o.id })}
      />
      <OrderPanel />
      {editor.isOpen && editor.id && (
        <OrderFormModal
          key={editor.id}
          id={editor.id === NEW ? undefined : editor.id}
          line={editor.get('line')}
          onClose={(created) =>
            created
              ? panel.open({ id: created, modal: undefined, doc: undefined }, { replace: true })
              : editor.close()
          }
        />
      )}
    </section>
  );
}
