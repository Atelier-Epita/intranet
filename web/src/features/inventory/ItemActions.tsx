import { useMutation, useQueryClient } from '@tanstack/react-query';
import { useNavigate } from '@tanstack/react-router';
import { type FormEvent, useId, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { deleteItem, moveItem, restoreItem, setItemStatus } from '../../api/inventory';
import { ITEM_STATUSES, type Item, type ItemStatus } from '../../api/inventoryTypes';
import { ProblemAlert } from '../../app/ProblemAlert';
import { useSession } from '../../app/SessionContext';
import { useAdminMode } from '../../app/useAdminMode';
import { ConfirmAction } from '../../components/ConfirmAction';
import { Permissions } from '../../lib/permissions';
import { useSites } from '../members/queries';
import { LocationSelect } from './LocationSelect';
import { inventoryKeys } from './queries';

/** Status change, move, delete and restore of an item (each hidden without permission). */
export function ItemActions({ item }: { item: Item }) {
  const { t } = useTranslation();
  const { can } = useSession();
  const [adminMode] = useAdminMode();
  const client = useQueryClient();
  const navigate = useNavigate();
  const save = (next: Item | undefined) => {
    if (next) client.setQueryData(inventoryKeys.item(item.id), next);
    void client.invalidateQueries({ queryKey: inventoryKeys.lists() });
  };
  const remove = useMutation({
    mutationFn: (force: boolean) => deleteItem(item.id, force),
    onSuccess: (next, force) => {
      save(next);
      if (force) void navigate({ to: '/app/inventaire' });
    },
  });
  const restore = useMutation({ mutationFn: () => restoreItem(item.id), onSuccess: save });
  const canUpdate = can(Permissions.inventoryUpdate) && !item.deleted_at;
  const canDelete = can(Permissions.inventoryDelete);
  if (!canUpdate && !canDelete) return null;

  return (
    <section className="section" aria-labelledby="item-actions">
      <h2 id="item-actions">{t('common.actions')}</h2>
      {canUpdate && <StatusForm item={item} onSaved={save} />}
      {canUpdate && <MoveForm item={item} onSaved={save} />}
      {canDelete && (
        <div className="actions">
          {item.deleted_at ? (
            <button type="button" className="button" onClick={() => restore.mutate()}>
              {t('inventory.restore')}
            </button>
          ) : (
            <ConfirmAction
              danger
              label={t('common.delete')}
              message={t('inventory.deleteConfirm')}
              onConfirm={() => remove.mutateAsync(false)}
            />
          )}
          {adminMode && (
            <ConfirmAction
              danger
              label={t('inventory.forceDelete')}
              message={t('inventory.forceDeleteConfirm')}
              confirmText={item.short_code}
              onConfirm={() => remove.mutateAsync(true)}
            />
          )}
        </div>
      )}
      {remove.isError && <ProblemAlert error={remove.error} />}
      {restore.isError && <ProblemAlert error={restore.error} />}
    </section>
  );
}

function StatusForm({ item, onSaved }: { item: Item; onSaved: (i: Item) => void }) {
  const { t } = useTranslation();
  const id = useId();
  const [status, setStatus] = useState<ItemStatus>(item.status);
  const [reason, setReason] = useState('');
  const mutation = useMutation({
    mutationFn: () => setItemStatus(item.id, status, reason),
    onSuccess: (next) => {
      setReason('');
      onSaved(next);
    },
  });
  function onSubmit(e: FormEvent) {
    e.preventDefault();
    mutation.mutate();
  }
  return (
    <form className="toolbar" onSubmit={onSubmit} aria-label={t('inventory.status.title')}>
      <div className="field">
        <label htmlFor={`${id}-status`}>{t('inventory.fields.status')}</label>
        <select
          id={`${id}-status`}
          className="input"
          value={status}
          onChange={(e) => setStatus(e.target.value as ItemStatus)}
        >
          {ITEM_STATUSES.map((s) => (
            <option key={s} value={s}>
              {t(`inventory.statuses.${s}`)}
            </option>
          ))}
        </select>
      </div>
      <div className="field">
        <label htmlFor={`${id}-reason`}>{t('inventory.status.reason')}</label>
        <input
          id={`${id}-reason`}
          className="input"
          maxLength={500}
          value={reason}
          onChange={(e) => setReason(e.target.value)}
        />
      </div>
      <button
        type="submit"
        className="button"
        disabled={mutation.isPending || status === item.status}
      >
        {t('inventory.status.apply')}
      </button>
      {mutation.isError && <ProblemAlert error={mutation.error} />}
    </form>
  );
}

function MoveForm({ item, onSaved }: { item: Item; onSaved: (i: Item) => void }) {
  const { t } = useTranslation();
  const sites = useSites();
  const id = useId();
  const [site, setSite] = useState(item.site_id);
  const [location, setLocation] = useState(item.location_id ?? '');
  const mutation = useMutation({
    mutationFn: () => moveItem(item.id, site, location),
    onSuccess: onSaved,
  });
  function onSubmit(e: FormEvent) {
    e.preventDefault();
    mutation.mutate();
  }
  return (
    <form onSubmit={onSubmit} aria-label={t('inventory.move.title')}>
      <div className="field">
        <label htmlFor={`${id}-site`}>{t('inventory.move.site')}</label>
        <select
          id={`${id}-site`}
          className="input"
          value={site}
          onChange={(e) => {
            setSite(e.target.value);
            setLocation('');
          }}
        >
          {(sites.data ?? [{ id: item.site_id, name: item.site_id }]).map((s) => (
            <option key={s.id} value={s.id}>
              {s.name}
            </option>
          ))}
        </select>
      </div>
      <LocationSelect
        key={site}
        site={site}
        value={location}
        label={t('inventory.move.location')}
        onChange={setLocation}
      />
      <button type="submit" className="button" disabled={mutation.isPending}>
        {t('inventory.move.apply')}
      </button>
      {mutation.isError && <ProblemAlert error={mutation.error} />}
    </form>
  );
}
