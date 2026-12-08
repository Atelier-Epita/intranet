import {
  QueryClient,
  QueryClientProvider,
  useMutation,
  useQuery,
  useQueryClient,
} from '@tanstack/react-query';
import { Button } from '@ui/base/buttons/button';
import { Plus } from '@untitledui/icons';
import { useEffect, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { submitPublicOrder, viewPublicOrder } from '../../api/orders';
import type { PublicOrder } from '../../api/orderTypes';
import { Skeleton } from '../../components/Skeleton';
import { ClientAlert } from './ClientAlert';
import { ClientRows } from './ClientRows';
import { ClientSummary } from './ClientSummary';
import { isFilled, type Row, type Sort, sortRows, summarize } from './clientList';
import { fieldErrors } from './shared';

let nextKey = 0;
const newKey = () => ++nextKey;

/** Public order form of the client referent; the token comes from the URL fragment. */
export function ClientForm() {
  // Public pages sit outside the `/app` shell, so they have no query client of their own.
  const [client] = useState(() => new QueryClient());
  return (
    <QueryClientProvider client={client}>
      <ClientOrder />
    </QueryClientProvider>
  );
}

function ClientOrder() {
  const { t } = useTranslation();
  const [token, setToken] = useState<string | null>(null);
  useEffect(() => setToken(window.location.hash.slice(1)), []);
  const query = useQuery({
    queryKey: ['public-order', token],
    queryFn: ({ signal }) => viewPublicOrder(token ?? '', signal),
    enabled: Boolean(token),
    retry: false,
    refetchOnWindowFocus: false,
  });
  if (token === '') return <p role="alert">{t('orders.client.invalid')}</p>;
  if (query.isError) return <ClientAlert error={query.error} onRetry={() => query.refetch()} />;
  if (!query.data) return <Skeleton lines={6} />;
  return <Editor token={token ?? ''} order={query.data} />;
}

function Editor({ token, order }: { token: string; order: PublicOrder }) {
  const { t } = useTranslation();
  const client = useQueryClient();
  const blank = (articleId = order.articles[0]?.id ?? ''): Row => ({
    key: newKey(),
    article_id: articleId,
    recipient: '',
    size: '',
    texts: {},
  });
  const [rows, setRows] = useState<Row[]>(() => {
    const own = order.items
      .filter((i) => !i.locked)
      .map(({ locked: _, ...item }) => ({ ...item, key: newKey() }));
    return own.length ? own : [blank()];
  });
  const [dirty, setDirty] = useState(false);
  const [sort, setSort] = useState<Sort>();
  const [focus, setFocus] = useState<{ key: number }>();
  const locked = order.items.filter((i) => i.locked);
  const filled = rows.filter(isFilled);
  const send = useMutation({
    mutationFn: (sent: Row[]) =>
      submitPublicOrder(
        token,
        sent.map(({ key: _, ...r }) => r),
      ),
    onSuccess: (next) => {
      setDirty(false);
      client.setQueryData(['public-order', token], next);
    },
  });
  const update = (next: Row[]) => {
    setRows(next);
    setDirty(true);
  };
  const insert = (index: number, row: Row) => {
    update([...rows.slice(0, index), row, ...rows.slice(index)]);
    setFocus({ key: row.key });
  };
  // Errors are keyed by position in the list as it was sent, which may have been sorted since.
  const errors = fieldErrors(send.error);
  const errorOf = (key: number, field: string) =>
    errors[`items[${send.variables?.findIndex((r) => r.key === key)}].${field}`];

  return (
    <form
      noValidate
      className="flex flex-col gap-4"
      onSubmit={(e) => {
        e.preventDefault();
        send.mutate(filled);
      }}
    >
      <div>
        <h1 className="font-bold text-display-xs text-ink">{order.name}</h1>
        <p className="text-ink-muted text-md">
          {t('orders.client.intro')}{' '}
          <span className="hidden md:inline">{t('orders.client.enterHint')}</span>
        </p>
      </div>
      {locked.length > 0 && (
        <p className="text-ink text-sm">
          {t('orders.client.locked', { names: locked.map((i) => i.recipient).join(', ') })}
        </p>
      )}
      <div className="grid items-start gap-4 lg:grid-cols-[minmax(0,1fr)_17rem]">
        <div className="flex min-w-0 flex-col items-start gap-3">
          <div className="w-full">
            <ClientRows
              articles={order.articles}
              rows={rows}
              sort={sort}
              focus={focus}
              errorOf={errorOf}
              onSort={(column) => {
                const next = { column, descending: sort?.column === column && !sort.descending };
                setSort(next);
                setRows(sortRows(rows, order.articles, next));
              }}
              onChange={(key, patch) =>
                update(rows.map((r) => (r.key === key ? { ...r, ...patch } : r)))
              }
              onNext={(index) => {
                const below = rows[index + 1];
                if (below && !isFilled(below)) setFocus({ key: below.key });
                else insert(index + 1, blank(rows[index]?.article_id));
              }}
              onDuplicate={(index) => {
                const current = rows[index];
                if (current) insert(index + 1, { ...current, key: newKey(), recipient: '' });
              }}
              onRemove={(key) => update(rows.filter((r) => r.key !== key))}
            />
          </div>
          <Button
            color="secondary"
            size="sm"
            iconLeading={Plus}
            onPress={() => insert(rows.length, blank(rows.at(-1)?.article_id))}
          >
            {t('orders.client.add')}
          </Button>
        </div>
        <ClientSummary
          summary={summarize([...locked, ...filled], order.articles)}
          locked={locked.length}
        >
          {send.isError && (
            <>
              <ClientAlert error={send.error} />
              <p className="text-primary text-sm">{t('orders.client.check')}</p>
            </>
          )}
          {send.isSuccess && !dirty && (
            <p role="status" className="font-semibold text-primary">
              {t('orders.client.saved', { count: send.data.items.length })}
            </p>
          )}
          <Button type="submit" size="lg" isLoading={send.isPending}>
            {t('orders.client.send', { count: filled.length })}
          </Button>
        </ClientSummary>
      </div>
    </form>
  );
}
