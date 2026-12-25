import { useQueryClient } from '@tanstack/react-query';
import { Button } from '@ui/base/buttons/button';
import { Plus } from '@untitledui/icons';
import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import { addMovement, listMovements } from '../../api/inventory';
import type { Item, MovementType } from '../../api/inventoryTypes';
import { useSession } from '../../app/SessionContext';
import { DataTable } from '../../components/data-table/DataTable';
import { EmptyState } from '../../components/EmptyState';
import { FormModal } from '../../components/form/FormModal';
import { SelectField, TextInput } from '../../components/form/fields';
import { useFormSave } from '../../components/form/useFormSave';
import { StatusBadge } from '../../components/StatusBadge';
import { formatDateTime } from '../../lib/dates';
import { Permissions } from '../../lib/permissions';
import { usePagedList } from '../../lib/usePagedList';
import { ProjectField } from '../common/ProjectField';
import { formatQuantity, inventoryKeys } from './queries';

/** Stock of a consumable: current quantity, movements (newest first) and a movement modal. */
export function StockTab({ item }: { item: Item }) {
  const { t, i18n } = useTranslation();
  const { can } = useSession();
  const [open, setOpen] = useState(false);
  const unit = t(`inventory.units.${item.unit ?? 'piece'}`);
  const lang = i18n.language;
  const list = usePagedList(
    inventoryKeys.sub(item.id, 'movements'),
    {},
    (params, signal) => listMovements(item.id, params, signal),
    { limit: null },
  );
  return (
    <div className="flex flex-col gap-4">
      <div className="flex flex-wrap items-center justify-between gap-3">
        <p className="text-secondary flex flex-wrap items-center gap-2">
          <span>{t('inventory.fields.quantity')} :</span>
          <strong className="text-primary text-lg">
            {formatQuantity(item.quantity, unit, lang)}
          </strong>
          {item.low_stock && <StatusBadge tone="error">{t('inventory.lowStock')}</StatusBadge>}
        </p>
        {item.reserved !== undefined && item.quantity !== undefined && (
          <p className="text-secondary text-sm">
            {t('inventory.stock.reserved')} :{' '}
            <strong className="text-primary">{formatQuantity(item.reserved, unit, lang)}</strong> ·{' '}
            {t('inventory.stock.available')} :{' '}
            <strong className="text-primary">
              {formatQuantity(item.quantity - item.reserved, unit, lang)}
            </strong>
          </p>
        )}
        {can(Permissions.stockAdjust) && !item.deleted_at && (
          <Button size="sm" iconLeading={Plus} onPress={() => setOpen(true)}>
            {t('inventory.stock.add')}
          </Button>
        )}
      </div>
      {item.reservations && item.reservations.length > 0 && (
        <section aria-label={t('inventory.stock.reservations')}>
          <h3 className="mb-1 text-sm font-semibold">{t('inventory.stock.reservations')}</h3>
          <ul className="text-secondary flex flex-col gap-1 text-sm">
            {item.reservations.map((r) => (
              <li key={r.key}>
                {formatQuantity(r.quantity, unit, lang)}
                {r.reason ? ` — ${r.reason}` : ''}
              </li>
            ))}
          </ul>
        </section>
      )}
      <DataTable
        {...list}
        label={t('inventory.stock.movements')}
        getRowId={(m) => m.id}
        empty={<EmptyState compact title={t('inventory.stock.empty')} />}
        columns={[
          {
            id: 'at',
            header: t('inventory.stock.at'),
            className: 'whitespace-nowrap',
            cell: (m) => formatDateTime(m.at, lang),
          },
          {
            id: 'type',
            header: t('inventory.stock.type'),
            cell: (m) => t(`inventory.stock.types.${m.type}`),
          },
          {
            id: 'delta',
            header: t('inventory.stock.delta'),
            isRowHeader: true,
            cell: (m) => (m.delta > 0 ? `+${m.delta}` : m.delta),
          },
          {
            id: 'balance',
            header: t('inventory.stock.balance'),
            hideBelow: 'sm',
            className: 'whitespace-nowrap',
            cell: (m) => formatQuantity(m.balance, unit, lang),
          },
          {
            id: 'project',
            header: t('inventory.stock.project'),
            hideBelow: 'md',
            cell: (m) => m.project_id,
          },
          {
            id: 'reason',
            header: t('inventory.stock.reason'),
            hideBelow: 'md',
            cell: (m) => [m.reason, m.reference].filter(Boolean).join(' · '),
          },
        ]}
      />
      {open && <MovementModal item={item} onClose={() => setOpen(false)} />}
    </div>
  );
}

function MovementModal({ item, onClose }: { item: Item; onClose: () => void }) {
  const { t } = useTranslation();
  const client = useQueryClient();
  const [type, setType] = useState<MovementType>('out');
  const [quantity, setQuantity] = useState('');
  const [project, setProject] = useState(item.project_id ?? '');
  const [reference, setReference] = useState('');
  const [reason, setReason] = useState('');
  const { errors, modal } = useFormSave({
    validate: () => {
      const value = Number(quantity.replace(',', '.'));
      let code: string | undefined;
      if (quantity.trim() === '') code = 'required';
      else if (!Number.isFinite(value) || (type !== 'adjust' && value <= 0)) code = 'invalid';
      return {
        input: {
          type,
          quantity: value,
          project_id: type === 'out' && project ? project : undefined,
          reference: reference.trim() || undefined,
          reason: reason.trim() || undefined,
          version: item.version,
        },
        errors: { quantity: code },
      };
    },
    save: (input) => addMovement(item.id, input),
    invalidate: [inventoryKeys.sub(item.id, 'movements'), inventoryKeys.lists()],
    success: t('inventory.stock.saved'),
    onSaved: (res) => {
      client.setQueryData(inventoryKeys.item(item.id), res.item);
      onClose();
    },
  });

  return (
    <FormModal
      {...modal}
      onClose={onClose}
      title={t('inventory.stock.add')}
      description={item.name}
      submitLabel={t('inventory.stock.save')}
    >
      <SelectField
        label={t('inventory.stock.type')}
        options={(['in', 'out', 'adjust'] as const).map((m) => ({
          id: m,
          label: t(`inventory.stock.types.${m}`),
        }))}
        value={type}
        onChange={(v) => setType(v as MovementType)}
      />
      <TextInput
        label={t('inventory.stock.quantity')}
        isRequired
        inputMode="decimal"
        value={quantity}
        error={errors.quantity}
        hint={t(type === 'adjust' ? 'inventory.stock.adjustHint' : 'inventory.stock.quantityHint')}
        onChange={setQuantity}
      />
      {type === 'out' && (
        <ProjectField
          label={t('inventory.stock.project')}
          value={project}
          site={item.site_id}
          onChange={setProject}
        />
      )}
      <TextInput
        label={t('inventory.stock.reference')}
        maxLength={200}
        value={reference}
        onChange={setReference}
      />
      <TextInput
        label={t('inventory.stock.reason')}
        maxLength={500}
        value={reason}
        onChange={setReason}
      />
    </FormModal>
  );
}
