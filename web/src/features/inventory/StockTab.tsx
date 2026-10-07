import { keepPreviousData, useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { type FormEvent, useId, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { addMovement, listMovements } from '../../api/inventory';
import type { Item, MovementType } from '../../api/inventoryTypes';
import { ProblemAlert } from '../../app/ProblemAlert';
import { QueryState } from '../../app/QueryState';
import { useSession } from '../../app/SessionContext';
import { Pagination } from '../../components/Pagination';
import { formatDateTime } from '../../lib/dates';
import { Permissions } from '../../lib/permissions';
import { useCursorPagination } from '../../lib/useCursorPagination';
import { ProjectPicker } from '../projects/ProjectPicker';
import { formatQuantity, inventoryKeys } from './queries';

/** Stock of a consumable: movements (newest first) and a movement form. */
export function StockTab({ item }: { item: Item }) {
  const { t, i18n } = useTranslation();
  const { can } = useSession();
  const pager = useCursorPagination(item.id);
  const unit = t(`inventory.units.${item.unit ?? 'piece'}`);
  const query = useQuery({
    queryKey: [...inventoryKeys.sub(item.id, 'movements'), pager.cursor],
    queryFn: ({ signal }) => listMovements(item.id, { cursor: pager.cursor }, signal),
    placeholderData: keepPreviousData,
  });
  return (
    <>
      <p>
        <strong>{t('inventory.fields.quantity')} :</strong>{' '}
        {formatQuantity(item.quantity, unit, i18n.language)}{' '}
        {item.low_stock && <span className="badge badge-danger">{t('inventory.lowStock')}</span>}
      </p>
      {can(Permissions.stockAdjust) && !item.deleted_at && <MovementForm item={item} />}
      <h2>{t('inventory.stock.movements')}</h2>
      <QueryState query={query}>
        {(page) =>
          page.items.length === 0 ? (
            <p className="muted">{t('inventory.stock.empty')}</p>
          ) : (
            <div className="table-wrap">
              <table className="table">
                <thead>
                  <tr>
                    <th scope="col">{t('inventory.stock.at')}</th>
                    <th scope="col">{t('inventory.stock.type')}</th>
                    <th scope="col">{t('inventory.stock.delta')}</th>
                    <th scope="col">{t('inventory.stock.balance')}</th>
                    <th scope="col">{t('inventory.stock.project')}</th>
                    <th scope="col">{t('inventory.stock.reason')}</th>
                  </tr>
                </thead>
                <tbody>
                  {page.items.map((m) => (
                    <tr key={m.id}>
                      <td>{formatDateTime(m.at, i18n.language)}</td>
                      <td>{t(`inventory.stock.types.${m.type}`)}</td>
                      <td>{m.delta > 0 ? `+${m.delta}` : m.delta}</td>
                      <td>{formatQuantity(m.balance, unit, i18n.language)}</td>
                      <td>{m.project_id}</td>
                      <td>{[m.reason, m.reference].filter(Boolean).join(' · ')}</td>
                    </tr>
                  ))}
                </tbody>
              </table>
              <Pagination {...pager.props(page.next_cursor)} />
            </div>
          )
        }
      </QueryState>
    </>
  );
}

function MovementForm({ item }: { item: Item }) {
  const { t } = useTranslation();
  const client = useQueryClient();
  const id = useId();
  const [type, setType] = useState<MovementType>('out');
  const [quantity, setQuantity] = useState('');
  const [project, setProject] = useState(item.project_id ?? '');
  const [reference, setReference] = useState('');
  const [reason, setReason] = useState('');
  const mutation = useMutation({
    mutationFn: () =>
      addMovement(item.id, {
        type,
        quantity: Number(quantity.replace(',', '.')),
        project_id: type === 'out' && project ? project : undefined,
        reference: reference || undefined,
        reason: reason || undefined,
        version: item.version,
      }),
    onSuccess: (res) => {
      client.setQueryData(inventoryKeys.item(item.id), res.item);
      void client.invalidateQueries({ queryKey: inventoryKeys.sub(item.id, 'movements') });
      setQuantity('');
      setReason('');
      setReference('');
    },
  });
  const value = Number(quantity.replace(',', '.'));
  const invalid = quantity !== '' && (!Number.isFinite(value) || (type !== 'adjust' && value <= 0));

  function onSubmit(e: FormEvent) {
    e.preventDefault();
    if (!invalid && quantity !== '') mutation.mutate();
  }

  return (
    <form className="section" onSubmit={onSubmit} aria-labelledby={`${id}-title`}>
      <h2 id={`${id}-title`}>{t('inventory.stock.add')}</h2>
      <div className="form-grid">
        <div className="field">
          <label htmlFor={`${id}-type`}>{t('inventory.stock.type')}</label>
          <select
            id={`${id}-type`}
            className="input"
            value={type}
            onChange={(e) => setType(e.target.value as MovementType)}
          >
            {(['in', 'out', 'adjust'] as const).map((m) => (
              <option key={m} value={m}>
                {t(`inventory.stock.types.${m}`)}
              </option>
            ))}
          </select>
        </div>
        <div className="field">
          <label htmlFor={`${id}-qty`}>{t('inventory.stock.quantity')}</label>
          <input
            id={`${id}-qty`}
            className="input"
            inputMode="decimal"
            required
            value={quantity}
            aria-invalid={invalid || undefined}
            aria-describedby={`${id}-qty-hint`}
            onChange={(e) => setQuantity(e.target.value)}
          />
          <span id={`${id}-qty-hint`} className="muted hint">
            {t(type === 'adjust' ? 'inventory.stock.adjustHint' : 'inventory.stock.quantityHint')}
          </span>
        </div>
        {type === 'out' && (
          <div className="field">
            <label htmlFor={`${id}-project`}>{t('inventory.stock.project')}</label>
            <ProjectPicker
              id={`${id}-project`}
              value={project}
              site={item.site_id}
              onChange={setProject}
            />
          </div>
        )}
        <div className="field">
          <label htmlFor={`${id}-ref`}>{t('inventory.stock.reference')}</label>
          <input
            id={`${id}-ref`}
            className="input"
            maxLength={200}
            value={reference}
            onChange={(e) => setReference(e.target.value)}
          />
        </div>
        <div className="field">
          <label htmlFor={`${id}-reason`}>{t('inventory.stock.reason')}</label>
          <input
            id={`${id}-reason`}
            className="input"
            maxLength={500}
            value={reason}
            onChange={(e) => setReason(e.target.value)}
          />
        </div>
      </div>
      <button type="submit" className="button button-primary" disabled={mutation.isPending}>
        {t('inventory.stock.save')}
      </button>
      {mutation.isError && <ProblemAlert error={mutation.error} />}
    </form>
  );
}
