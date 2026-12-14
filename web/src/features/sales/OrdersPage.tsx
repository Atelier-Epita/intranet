import { Button } from '@ui/base/buttons/button';
import { Plus } from '@untitledui/icons';
import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import { listOrders } from '../../api/sales';
import { ORDER_STATUSES, type Order, type OrderFilters } from '../../api/salesTypes';
import { useSession } from '../../app/SessionContext';
import { DataTable } from '../../components/data-table/DataTable';
import { EmptyState } from '../../components/EmptyState';
import { FilterBar } from '../../components/FilterBar';
import { SelectField } from '../../components/form/fields';
import { useRouteOverlay } from '../../components/overlay/useRouteOverlay';
import { PageHeader } from '../../components/PageHeader';
import { Permissions as P } from '../../lib/permissions';
import { useDebouncedValue } from '../../lib/useDebouncedValue';
import { PartyPicker } from '../finance/pickers';
import { SiteField } from '../finance/ui';
import { usePagedList } from '../finance/usePagedList';
import { NEW, salesKeys } from './access';
import { OrderFormModal } from './OrderFormModal';
import { OrderPanel } from './OrderPanel';
import { useOrderColumns } from './orderColumns';

const ALL = 'all';

/** Customer orders: filters, list, slide-out details and editor. */
export function OrdersPage() {
  const { t } = useTranslation();
  const { can } = useSession();
  const panel = useRouteOverlay('order', { param: 'panel', keys: ['tab'] });
  const editor = useRouteOverlay('order-edit', { idKey: 'doc' });
  const [search, setSearch] = useState('');
  const [site, setSite] = useState('');
  const [status, setStatus] = useState('');
  const [customer, setCustomer] = useState('');
  const q = useDebouncedValue(search.trim(), 300);
  const filters: OrderFilters = {
    q: q.length >= 2 ? q : undefined,
    site: site || undefined,
    status: status || undefined,
    customer: customer || undefined,
  };
  const { query, pagination } = usePagedList(salesKeys.orders(), filters, listOrders);
  const columns = useOrderColumns();
  const filtered = Boolean(search || site || status || customer);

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
          value: search,
          onChange: setSearch,
          label: t('sales.orders.search'),
          placeholder: t('sales.orders.searchPlaceholder'),
          count: query.data?.items.length,
        }}
        onReset={
          filtered
            ? () => {
                setSearch('');
                setSite('');
                setStatus('');
                setCustomer('');
              }
            : undefined
        }
      >
        <SiteField withAll value={site} onChange={setSite} label={t('sales.orders.fields.site')} />
        <SelectField
          label={t('sales.orders.fields.status')}
          value={status || ALL}
          onChange={(s) => setStatus(s === ALL ? '' : s)}
          options={[
            { id: ALL, label: t('sales.all') },
            ...ORDER_STATUSES.map((s) => ({ id: s, label: t(`sales.orders.statuses.${s}`) })),
          ]}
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
        label={t('sales.sections.orders')}
        columns={columns}
        rows={query.data?.items}
        getRowId={(o) => o.id}
        isLoading={query.isPending}
        error={query.error}
        onRetry={() => void query.refetch()}
        empty={<EmptyState compact title={t('sales.orders.empty')} />}
        onRowAction={(o) => panel.open({ id: o.id })}
        pagination={pagination}
      />
      <OrderPanel />
      {editor.isOpen && editor.id && (
        <OrderFormModal
          key={editor.id}
          id={editor.id === NEW ? undefined : editor.id}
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
