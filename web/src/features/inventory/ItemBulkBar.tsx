import { useMutation, useQueryClient } from '@tanstack/react-query';
import { type FormEvent, useId, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { bulkItems } from '../../api/inventory';
import {
  type BulkAction,
  ITEM_STATUSES,
  type ItemBulkInput,
  type ItemBulkResult,
  type ItemPatch,
  type ItemStatus,
} from '../../api/inventoryTypes';
import { ProblemAlert } from '../../app/ProblemAlert';
import { useSession } from '../../app/SessionContext';
import { useAdminMode } from '../../app/useAdminMode';
import { Permissions } from '../../lib/permissions';
import { useSites } from '../members/queries';
import { ProjectPicker } from '../projects/ProjectPicker';
import { LocationSelect } from './LocationSelect';
import { inventoryKeys, splitList } from './queries';

/** Applies one action to the selected items and reports per-item failures. */
export function ItemBulkBar({ ids, onDone }: { ids: string[]; onDone: () => void }) {
  const { t } = useTranslation();
  const { can } = useSession();
  const [adminMode] = useAdminMode();
  const client = useQueryClient();
  const sites = useSites();
  const id = useId();
  const choices: BulkAction[] = [
    ...(can(Permissions.inventoryUpdate) ? (['update', 'move', 'status'] as const) : []),
    ...(can(Permissions.inventoryDelete) ? (['delete', 'restore'] as const) : []),
  ];
  const [choice, setChoice] = useState<BulkAction | undefined>(choices[0]);
  const [patch, setPatch] = useState({ category: '', project_id: '', tags: '' });
  const [site, setSite] = useState('');
  const [location, setLocation] = useState('');
  const [status, setStatus] = useState<ItemStatus | ''>('');
  const [reason, setReason] = useState('');
  const [force, setForce] = useState(false);
  const [result, setResult] = useState<ItemBulkResult | null>(null);

  const mutation = useMutation({
    mutationFn: (input: ItemBulkInput) => bulkItems(input),
    onSuccess: (res) => {
      setResult(res);
      void client.invalidateQueries({ queryKey: inventoryKeys.all });
      if (res.results.every((r) => r.ok)) onDone();
    },
  });

  if (!choice) return null;

  function onSubmit(e: FormEvent) {
    e.preventDefault();
    setResult(null);
    const input: ItemBulkInput = { ids, action: choice as BulkAction };
    if (choice === 'update') {
      const p: ItemPatch = {};
      if (patch.category.trim()) p.category = patch.category.trim();
      if (patch.project_id.trim()) p.project_id = patch.project_id.trim();
      if (patch.tags.trim()) p.tags = splitList(patch.tags);
      input.patch = p;
    }
    if (choice === 'move') Object.assign(input, { site_id: site, location_id: location });
    if (choice === 'status') Object.assign(input, { status, reason: reason || undefined });
    if (choice === 'delete' && force) input.force = true;
    mutation.mutate(input);
  }

  const failures = result?.results.filter((r) => !r.ok) ?? [];
  return (
    <form className="toolbar" aria-label={t('inventory.bulk.label')} onSubmit={onSubmit}>
      <strong>{t('inventory.bulk.selected', { count: ids.length })}</strong>
      <div className="field">
        <label htmlFor={`${id}-action`}>{t('inventory.bulk.action')}</label>
        <select
          id={`${id}-action`}
          className="input"
          value={choice}
          onChange={(e) => setChoice(e.target.value as BulkAction)}
        >
          {choices.map((c) => (
            <option key={c} value={c}>
              {t(`inventory.bulk.actions.${c}`)}
            </option>
          ))}
        </select>
      </div>
      {choice === 'update' &&
        (['category', 'project_id', 'tags'] as const).map((key) => (
          <div className="field" key={key}>
            <label htmlFor={`${id}-${key}`}>{t(`inventory.bulk.fields.${key}`)}</label>
            {key === 'project_id' ? (
              <ProjectPicker
                id={`${id}-${key}`}
                value={patch.project_id}
                onChange={(project) => setPatch({ ...patch, project_id: project })}
              />
            ) : (
              <input
                id={`${id}-${key}`}
                className="input"
                value={patch[key]}
                onChange={(e) => setPatch({ ...patch, [key]: e.target.value })}
              />
            )}
          </div>
        ))}
      {choice === 'move' && (
        <>
          <div className="field">
            <label htmlFor={`${id}-site`}>{t('inventory.fields.site')}</label>
            <select
              id={`${id}-site`}
              className="input"
              required
              value={site}
              onChange={(e) => {
                setSite(e.target.value);
                setLocation('');
              }}
            >
              <option value="">{t('inventory.bulk.choose')}</option>
              {sites.data?.map((s) => (
                <option key={s.id} value={s.id}>
                  {s.name}
                </option>
              ))}
            </select>
          </div>
          <LocationSelect
            key={site}
            site={site || undefined}
            value={location}
            label={t('inventory.fields.location')}
            onChange={setLocation}
          />
        </>
      )}
      {choice === 'status' && (
        <>
          <div className="field">
            <label htmlFor={`${id}-status`}>{t('inventory.fields.status')}</label>
            <select
              id={`${id}-status`}
              className="input"
              required
              value={status}
              onChange={(e) => setStatus(e.target.value as ItemStatus)}
            >
              <option value="">{t('inventory.bulk.choose')}</option>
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
        </>
      )}
      {choice === 'delete' && (
        <>
          <p className="warning">{t('inventory.bulk.deleteWarning')}</p>
          {adminMode && (
            <label>
              <input type="checkbox" checked={force} onChange={(e) => setForce(e.target.checked)} />{' '}
              {t('inventory.bulk.force')}
            </label>
          )}
        </>
      )}
      <button type="submit" className="button button-primary" disabled={mutation.isPending}>
        {t('inventory.bulk.apply')}
      </button>
      {mutation.isError && <ProblemAlert error={mutation.error} />}
      {result && (
        <div role="status">
          <p>{t('inventory.bulk.done', { ok: result.results.length - failures.length })}</p>
          {failures.length > 0 && (
            <ul>
              {failures.map((f) => (
                <li key={f.id}>
                  {f.id} : {t(`problem.${f.error}`, { defaultValue: f.error ?? '' })}
                </li>
              ))}
            </ul>
          )}
        </div>
      )}
    </form>
  );
}
