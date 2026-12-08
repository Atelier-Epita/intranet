import { useInfiniteQuery, useMutation, useQueryClient } from '@tanstack/react-query';
import { Button } from '@ui/base/buttons/button';
import { Plus } from '@untitledui/icons';
import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import { createItems, deleteItem, handoverItem, listItems } from '../../api/orders';
import { ITEM_STATUSES, type ItemStatus, type OrderSummary } from '../../api/orderTypes';
import { ProblemAlert } from '../../app/ProblemAlert';
import { EmptyState } from '../../components/EmptyState';
import { FormModal } from '../../components/form/FormModal';
import { SelectField, TextInput } from '../../components/form/fields';
import { useConfirm } from '../../components/overlay/ConfirmDialog';
import { Skeleton } from '../../components/Skeleton';
import { StatusBadge } from '../../components/StatusBadge';
import { useDebouncedValue } from '../../lib/useDebouncedValue';
import { fieldErrors, ITEM_TONES, orderKeys } from './shared';

const ALL = 'all';

/** Garments of an order: search, filter, hand over, add and remove. */
export function ItemsTab({ id, order }: { id: string; order: OrderSummary }) {
  const { t } = useTranslation();
  const client = useQueryClient();
  const confirm = useConfirm();
  const [search, setSearch] = useState('');
  const [status, setStatus] = useState<ItemStatus | ''>('');
  const [adding, setAdding] = useState(false);
  const q = useDebouncedValue(search.trim(), 300);
  const filters = { q: q.length >= 2 ? q : undefined, status: status || undefined };
  const query = useInfiniteQuery({
    queryKey: [...orderKeys.sub(id, 'items'), filters],
    queryFn: ({ pageParam, signal }) =>
      listItems(id, { ...filters, cursor: pageParam, limit: 50 }, signal),
    initialPageParam: undefined as string | undefined,
    getNextPageParam: (last) => last.next_cursor,
  });
  const refresh = () => client.invalidateQueries({ queryKey: orderKeys.all });
  const give = useMutation({
    mutationFn: ({ itemId, given }: { itemId: string; given: boolean }) =>
      handoverItem(id, itemId, given),
    onSettled: refresh,
  });
  const remove = useMutation({
    mutationFn: (itemId: string) => deleteItem(id, itemId),
    onSettled: refresh,
  });
  const rows = query.data?.pages.flatMap((p) => p.items) ?? [];
  const { manage, produce } = order.capabilities;
  const failure = give.error ?? remove.error;

  return (
    <div className="flex flex-col gap-4">
      <div className="grid gap-3 sm:grid-cols-[1fr_auto_auto] sm:items-end">
        <TextInput label={t('orders.items.search')} value={search} onChange={setSearch} />
        <SelectField
          label={t('orders.items.status')}
          value={status || ALL}
          onChange={(v) => setStatus(v === ALL ? '' : (v as ItemStatus))}
          options={[
            { id: ALL, label: t('orders.items.all') },
            ...ITEM_STATUSES.map((s) => ({ id: s, label: t(`orders.itemStatuses.${s}`) })),
          ]}
        />
        {manage && order.articles.length > 0 && (
          <Button iconLeading={Plus} onPress={() => setAdding(true)}>
            {t('orders.items.add')}
          </Button>
        )}
      </div>
      {failure ? <ProblemAlert error={failure} /> : null}
      {query.isPending && <Skeleton lines={5} />}
      {query.isError && <ProblemAlert error={query.error} onRetry={() => query.refetch()} />}
      {query.data && !rows.length && <EmptyState compact title={t('orders.items.empty')} />}
      <ul className="divide-y divide-secondary">
        {rows.map((it) => {
          const article = order.articles.find((a) => a.id === it.article_id);
          return (
            <li key={it.id} className="flex flex-wrap items-center gap-3 py-3">
              <div className="min-w-0 flex-1 basis-48">
                <p className="font-semibold text-md text-primary">{it.recipient}</p>
                <p className="break-words text-secondary text-sm">
                  {[article?.label, it.size, ...Object.values(it.texts)].filter(Boolean).join(', ')}
                </p>
              </div>
              <StatusBadge tone={ITEM_TONES[it.status]}>
                {t(`orders.itemStatuses.${it.status}`)}
              </StatusBadge>
              {produce && (it.status === 'finished' || it.status === 'given') && (
                <Button
                  size="sm"
                  color={it.status === 'given' ? 'link-gray' : 'secondary'}
                  onPress={() => give.mutate({ itemId: it.id, given: it.status !== 'given' })}
                >
                  {t(it.status === 'given' ? 'orders.items.takeBack' : 'orders.items.give')}
                </Button>
              )}
              {manage && it.status === 'not_started' && (
                <Button
                  size="sm"
                  color="link-destructive"
                  onPress={async () => {
                    const ok = await confirm({
                      title: t('orders.items.removeTitle', { name: it.recipient }),
                      destructive: true,
                    });
                    if (ok) remove.mutate(it.id);
                  }}
                >
                  {t('orders.items.remove')}
                </Button>
              )}
            </li>
          );
        })}
      </ul>
      {query.hasNextPage && (
        <Button color="secondary" className="self-center" onPress={() => query.fetchNextPage()}>
          {t('orders.more')}
        </Button>
      )}
      {adding && <AddItem id={id} order={order} onClose={() => setAdding(false)} />}
    </div>
  );
}

function AddItem({ id, order, onClose }: { id: string; order: OrderSummary; onClose: () => void }) {
  const { t } = useTranslation();
  const client = useQueryClient();
  const [articleId, setArticle] = useState(order.articles[0]?.id ?? '');
  const [recipient, setRecipient] = useState('');
  const [size, setSize] = useState('');
  const [quantity, setQuantity] = useState('1');
  const [texts, setTexts] = useState<Record<string, string>>({});
  const article = order.articles.find((a) => a.id === articleId);
  const personal = article?.operations.filter((o) => o.personalised) ?? [];
  const save = useMutation({
    mutationFn: () =>
      createItems(id, [
        {
          article_id: articleId,
          recipient,
          size,
          quantity: Number(quantity) || 1,
          texts: Object.fromEntries(personal.map((o) => [o.id, texts[o.id] ?? ''])),
        },
      ]),
    onSuccess: () => {
      void client.invalidateQueries({ queryKey: orderKeys.all });
      onClose();
    },
  });
  const errors = fieldErrors(save.error);
  return (
    <FormModal
      isOpen
      onOpenChange={(open) => !open && onClose()}
      title={t('orders.items.add')}
      onSubmit={() => save.mutate()}
      isSubmitting={save.isPending}
      error={save.error}
    >
      <SelectField
        label={t('orders.fields.article')}
        value={articleId}
        onChange={(v) => {
          setArticle(v);
          setSize('');
        }}
        options={order.articles.map((a) => ({ id: a.id, label: a.label }))}
      />
      <TextInput
        label={t('orders.fields.recipient')}
        error={errors['items[0].recipient']}
        value={recipient}
        onChange={setRecipient}
        isRequired
      />
      <SelectField
        label={t('orders.fields.size')}
        error={errors['items[0].size']}
        value={size}
        onChange={setSize}
        options={(article?.sizes ?? []).map((s) => ({ id: s, label: s }))}
      />
      <TextInput
        label={t('orders.fields.quantity')}
        error={errors['items[0].quantity']}
        value={quantity}
        onChange={setQuantity}
        inputMode="numeric"
      />
      {personal.map((o) => (
        <TextInput
          key={o.id}
          label={o.label}
          value={texts[o.id] ?? ''}
          onChange={(v) => setTexts({ ...texts, [o.id]: v })}
        />
      ))}
    </FormModal>
  );
}
