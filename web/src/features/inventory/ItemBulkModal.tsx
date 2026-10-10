import { useMutation, useQueryClient } from '@tanstack/react-query';
import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import { bulkItems } from '../../api/inventory';
import {
  type BulkAction,
  ITEM_STATUSES,
  type ItemBulkInput,
  type ItemBulkResult,
  type ItemPatch,
} from '../../api/inventoryTypes';
import { useAdminMode } from '../../app/useAdminMode';
import { FormModal } from '../../components/form/FormModal';
import { CheckboxField, SelectField, TextInput } from '../../components/form/fields';
import { Notice } from '../../components/Notice';
import { toast } from '../../components/toast';
import { ProjectField } from '../common/ProjectField';
import { SiteField } from '../common/SiteField';
import { LocationSelect } from './LocationSelect';
import { inventoryKeys, splitList } from './queries';

export interface ItemBulkModalProps {
  /** Action to apply; the modal is open while set. */
  action: BulkAction | null;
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
  const client = useQueryClient();
  const [v, setV] = useState(EMPTY);
  const [reason, setReason] = useState('');
  const [force, setForce] = useState(false);
  const [errors, setErrors] = useState<Record<string, string>>({});
  const [result, setResult] = useState<ItemBulkResult | null>(null);
  const set = (key: keyof typeof EMPTY) => (value: string) =>
    setV((cur) => ({ ...cur, [key]: value }));

  const mutation = useMutation({
    mutationFn: (input: ItemBulkInput) => bulkItems(input),
    onSuccess: (res) => {
      void client.invalidateQueries({ queryKey: inventoryKeys.all });
      const ok = res.results.filter((r) => r.ok).length;
      if (ok === res.results.length) {
        toast.success(t('inventory.bulk.done', { ok }));
        close();
        onDone();
      } else setResult(res);
    },
  });

  function close() {
    setV(EMPTY);
    setReason('');
    setForce(false);
    setErrors({});
    setResult(null);
    mutation.reset();
    onClose();
  }

  function submit() {
    if (!action) return;
    const found: Record<string, string> = {};
    if (action === 'move' && !v.site) found.site = 'required';
    if (action === 'status' && !v.status) found.status = 'required';
    setErrors(found);
    if (Object.keys(found).length > 0) return;
    setResult(null);
    const input: ItemBulkInput = { ids, action };
    if (action === 'update') {
      const patch: ItemPatch = {};
      if (v.category.trim()) patch.category = v.category.trim();
      if (v.project_id) patch.project_id = v.project_id;
      if (v.tags.trim()) patch.tags = splitList(v.tags);
      input.patch = patch;
    }
    if (action === 'move') Object.assign(input, { site_id: v.site, location_id: v.location });
    if (action === 'status') {
      Object.assign(input, { status: v.status, reason: reason.trim() || undefined });
    }
    if (action === 'delete' && force) input.force = true;
    mutation.mutate(input);
  }

  const failures = result?.results.filter((r) => !r.ok) ?? [];
  return (
    <FormModal
      isOpen={action !== null}
      onOpenChange={(open) => !open && close()}
      title={action ? t(`inventory.bulk.actions.${action}`) : ''}
      description={t('inventory.bulk.selected', { count: ids.length })}
      onSubmit={submit}
      isSubmitting={mutation.isPending}
      error={mutation.error}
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
            label={t('inventory.fields.site')}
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
