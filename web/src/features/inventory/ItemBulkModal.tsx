import { useState } from 'react';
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
import { useAdminMode } from '../../app/useAdminMode';
import { FormModal } from '../../components/form/FormModal';
import { CheckboxField, SelectField, TextInput } from '../../components/form/fields';
import { useFormSave } from '../../components/form/useFormSave';
import { Notice } from '../../components/Notice';
import { toast } from '../../components/toast';
import { ProjectField } from '../common/ProjectField';
import { SiteField } from '../common/SiteField';
import { LocationSelect } from './LocationSelect';
import { inventoryKeys, splitList } from './queries';

interface ItemBulkModalProps {
  action: BulkAction;
  ids: string[];
  onClose: () => void;
  /** Every item succeeded (the selection can be cleared). */
  onDone: () => void;
}

const EMPTY = { category: '', project_id: '', tags: '', site: '', location: '', status: '' };

/** Applies one action to the selected items and reports per-item failures. */
export function ItemBulkModal({ action, ids, onClose, onDone }: ItemBulkModalProps) {
  const { t } = useTranslation();
  const [adminMode] = useAdminMode();
  const [v, setV] = useState(EMPTY);
  const [reason, setReason] = useState('');
  const [force, setForce] = useState(false);
  const [result, setResult] = useState<ItemBulkResult | null>(null);
  const set = (key: keyof typeof EMPTY) => (value: string) =>
    setV((cur) => ({ ...cur, [key]: value }));

  function input(): ItemBulkInput {
    switch (action) {
      case 'update': {
        const patch: ItemPatch = {};
        if (v.category.trim()) patch.category = v.category.trim();
        if (v.project_id) patch.project_id = v.project_id;
        if (v.tags.trim()) patch.tags = splitList(v.tags);
        return { ids, action, patch };
      }
      case 'move':
        return { ids, action, site_id: v.site, location_id: v.location };
      case 'status':
        return {
          ids,
          action,
          status: v.status as ItemStatus,
          reason: reason.trim() || undefined,
        };
      default:
        return { ids, action, force: (action === 'delete' && force) || undefined };
    }
  }

  const { errors, modal } = useFormSave({
    validate: () => ({
      input: input(),
      errors: {
        site: action === 'move' && !v.site ? 'required' : undefined,
        status: action === 'status' && !v.status ? 'required' : undefined,
      },
    }),
    save: (body) => {
      setResult(null);
      return bulkItems(body);
    },
    invalidate: [inventoryKeys.all],
    success: null,
    onSaved: (res) => {
      if (res.results.some((r) => !r.ok)) {
        setResult(res);
        return;
      }
      toast.success(t('inventory.bulk.done', { ok: res.results.length }));
      onClose();
      onDone();
    },
  });

  const failures = result?.results.filter((r) => !r.ok) ?? [];
  return (
    <FormModal
      {...modal}
      onClose={onClose}
      title={t(`inventory.bulk.actions.${action}`)}
      description={t('inventory.bulk.selected', { count: ids.length })}
      submitLabel={t('inventory.bulk.apply')}
      destructive={action === 'delete'}
    >
      {action === 'update' && (
        <>
          <TextInput
            label={t('inventory.bulk.fields.category')}
            value={v.category}
            onChange={set('category')}
          />
          <ProjectField
            label={t('inventory.bulk.fields.project_id')}
            value={v.project_id}
            onChange={set('project_id')}
          />
          <TextInput
            label={t('inventory.bulk.fields.tags')}
            value={v.tags}
            onChange={set('tags')}
          />
        </>
      )}
      {action === 'move' && (
        <>
          <SiteField
            isRequired
            value={v.site}
            error={errors.site}
            onChange={(site) => setV((cur) => ({ ...cur, site, location: '' }))}
          />
          <LocationSelect
            key={v.site}
            site={v.site || undefined}
            value={v.location}
            label={t('inventory.fields.location')}
            onChange={set('location')}
          />
        </>
      )}
      {action === 'status' && (
        <>
          <SelectField
            label={t('inventory.fields.status')}
            isRequired
            error={errors.status}
            options={ITEM_STATUSES.map((s) => ({ id: s, label: t(`inventory.statuses.${s}`) }))}
            value={v.status}
            onChange={set('status')}
          />
          <TextInput
            label={t('inventory.status.reason')}
            maxLength={500}
            value={reason}
            onChange={setReason}
          />
        </>
      )}
      {action === 'delete' && (
        <>
          <Notice tone="warning">{t('inventory.bulk.deleteWarning')}</Notice>
          {adminMode && (
            <CheckboxField label={t('inventory.bulk.force')} checked={force} onChange={setForce} />
          )}
        </>
      )}
      {action === 'restore' && <p className="text-sm">{t('inventory.bulk.restoreLead')}</p>}
      {result && (
        <Notice tone="warning" role="status">
          <p className="font-semibold">
            {t('inventory.bulk.done', { ok: result.results.length - failures.length })}{' '}
            {t('inventory.bulk.failed', { count: failures.length })}
          </p>
          <ul className="list-disc pl-5">
            {failures.map((f) => (
              <li key={f.id}>
                <code>{f.id}</code> : {t(`problem.${f.error}`, { defaultValue: f.error ?? '' })}
              </li>
            ))}
          </ul>
        </Notice>
      )}
    </FormModal>
  );
}
