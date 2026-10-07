import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { Link, useNavigate } from '@tanstack/react-router';
import { type FormEvent, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { createItem, getItem, updateItem } from '../../api/inventory';
import type { Item } from '../../api/inventoryTypes';
import { ProblemAlert } from '../../app/ProblemAlert';
import { QueryState } from '../../app/QueryState';
import { serverFieldErrors } from '../../lib/forms';
import { ItemFormFields } from './ItemFormFields';
import { EMPTY_ITEM, type ItemValues, toInput, toPatch, validateItem, valuesOf } from './itemForm';
import { inventoryKeys } from './queries';

/** Item creation page. */
export function ItemCreatePage() {
  const { t } = useTranslation();
  return (
    <section aria-labelledby="item-form-title">
      <div className="page-header">
        <h1 id="item-form-title">{t('inventory.createTitle')}</h1>
        <Link to="/app/inventaire">{t('inventory.backToList')}</Link>
      </div>
      <ItemForm initial={EMPTY_ITEM} />
    </section>
  );
}

/** Item edition page (site, location and status are changed from the item page). */
export function ItemEditPage({ itemId }: { itemId: string }) {
  const { t } = useTranslation();
  const query = useQuery({
    queryKey: inventoryKeys.item(itemId),
    queryFn: ({ signal }) => getItem(itemId, signal),
  });
  return (
    <section aria-labelledby="item-form-title">
      <div className="page-header">
        <h1 id="item-form-title">{t('inventory.editTitle')}</h1>
        <Link to="/app/inventaire/$itemId" params={{ itemId }}>
          {t('inventory.backToItem')}
        </Link>
      </div>
      <QueryState query={query} lines={8}>
        {(item) => <ItemForm key={item.version} initial={valuesOf(item)} item={item} />}
      </QueryState>
    </section>
  );
}

function ItemForm({ initial, item }: { initial: ItemValues; item?: Item }) {
  const { t } = useTranslation();
  const client = useQueryClient();
  const navigate = useNavigate();
  const [values, setValues] = useState(initial);
  const [errors, setErrors] = useState<Record<string, string>>({});
  const mutation = useMutation({
    mutationFn: () =>
      item ? updateItem(item.id, toPatch(values, item.version)) : createItem(toInput(values)),
    onSuccess: (saved) => {
      client.setQueryData(inventoryKeys.item(saved.id), saved);
      void client.invalidateQueries({ queryKey: inventoryKeys.lists() });
      void navigate({ to: '/app/inventaire/$itemId', params: { itemId: saved.id } });
    },
    onError: (err) => setErrors(serverFieldErrors(err)),
  });

  function onSubmit(e: FormEvent) {
    e.preventDefault();
    const found = validateItem(values, !item);
    setErrors(found);
    if (Object.keys(found).length === 0) mutation.mutate();
  }

  return (
    <form noValidate onSubmit={onSubmit}>
      <ItemFormFields values={values} onChange={setValues} errors={errors} create={!item} />
      {mutation.isError && <ProblemAlert error={mutation.error} />}
      <button type="submit" className="button button-primary" disabled={mutation.isPending}>
        {item ? t('common.save') : t('inventory.create')}
      </button>
    </form>
  );
}
