import { useMutation, useQueryClient } from '@tanstack/react-query';
import { type FormEvent, useId, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { createLocationType, deleteLocationType, updateLocationType } from '../../api/inventoryOps';
import type { LocationType } from '../../api/inventoryTypes';
import { ProblemAlert } from '../../app/ProblemAlert';
import { QueryState } from '../../app/QueryState';
import { ConfirmAction } from '../../components/ConfirmAction';
import { inventoryKeys, useLocationTypes } from './queries';

const KEY = /^[a-z][a-z0-9_]{0,31}$/;

/** Node types of a site (key immutable; rename, reorder, add, delete unused). */
export function LocationTypesEditor({ site }: { site: string }) {
  const { t } = useTranslation();
  const types = useLocationTypes(site);
  return (
    <section className="section" aria-labelledby="location-types">
      <h2 id="location-types">{t('inventory.locationTypes.title')}</h2>
      <QueryState query={types}>
        {(list) => (
          <ul className="list-plain">
            {list.map((ty) => (
              <TypeRow key={ty.id} type={ty} />
            ))}
          </ul>
        )}
      </QueryState>
      <TypeForm site={site} next={(types.data?.length ?? 0) * 10} />
    </section>
  );
}

function TypeRow({ type }: { type: LocationType }) {
  const { t } = useTranslation();
  const client = useQueryClient();
  const id = useId();
  const [name, setName] = useState(type.name);
  const [order, setOrder] = useState(String(type.order));
  const refresh = () => client.invalidateQueries({ queryKey: inventoryKeys.types(type.site_id) });
  const save = useMutation({
    mutationFn: () => updateLocationType(type.id, { key: type.key, name, order: Number(order) }),
    onSuccess: refresh,
  });
  const remove = useMutation({ mutationFn: () => deleteLocationType(type.id), onSuccess: refresh });
  return (
    <li>
      <code>{type.key}</code>
      <form
        className="actions"
        onSubmit={(e) => {
          e.preventDefault();
          if (name.trim()) save.mutate();
        }}
      >
        <label htmlFor={`${id}-name`} className="visually-hidden">
          {t('inventory.locationTypes.name')}
        </label>
        <input
          id={`${id}-name`}
          className="input"
          maxLength={64}
          value={name}
          onChange={(e) => setName(e.target.value)}
        />
        <label htmlFor={`${id}-order`} className="visually-hidden">
          {t('inventory.locationTypes.order')}
        </label>
        <input
          id={`${id}-order`}
          className="input"
          type="number"
          min={0}
          max={10000}
          value={order}
          onChange={(e) => setOrder(e.target.value)}
        />
        <button type="submit" className="button button-small" disabled={save.isPending}>
          {t('common.save')}
        </button>
        <ConfirmAction
          danger
          label={t('common.delete')}
          message={t('inventory.locationTypes.deleteConfirm', { name: type.name })}
          onConfirm={() => remove.mutateAsync()}
        />
      </form>
      {(save.error || remove.error) && <ProblemAlert error={save.error ?? remove.error} />}
    </li>
  );
}

function TypeForm({ site, next }: { site: string; next: number }) {
  const { t } = useTranslation();
  const client = useQueryClient();
  const id = useId();
  const [key, setKey] = useState('');
  const [name, setName] = useState('');
  const mutation = useMutation({
    mutationFn: () => createLocationType(site, { key, name: name.trim(), order: next }),
    onSuccess: () => {
      setKey('');
      setName('');
      return client.invalidateQueries({ queryKey: inventoryKeys.types(site) });
    },
  });
  const badKey = key !== '' && !KEY.test(key);
  function onSubmit(e: FormEvent) {
    e.preventDefault();
    if (KEY.test(key) && name.trim()) mutation.mutate();
  }
  return (
    <form className="toolbar" onSubmit={onSubmit} aria-label={t('inventory.locationTypes.add')}>
      <div className="field">
        <label htmlFor={`${id}-key`}>{t('inventory.locationTypes.key')}</label>
        <input
          id={`${id}-key`}
          className="input"
          required
          value={key}
          aria-invalid={badKey || undefined}
          aria-describedby={`${id}-key-hint`}
          onChange={(e) => setKey(e.target.value)}
        />
        <span id={`${id}-key-hint`} className={badKey ? 'field-error' : 'muted hint'}>
          {t('inventory.locationTypes.keyHint')}
        </span>
      </div>
      <div className="field">
        <label htmlFor={`${id}-name`}>{t('inventory.locationTypes.name')}</label>
        <input
          id={`${id}-name`}
          className="input"
          required
          maxLength={64}
          value={name}
          onChange={(e) => setName(e.target.value)}
        />
      </div>
      <button type="submit" className="button" disabled={mutation.isPending}>
        {t('inventory.locationTypes.add')}
      </button>
      {mutation.isError && <ProblemAlert error={mutation.error} />}
    </form>
  );
}
