import { useMutation, useQuery } from '@tanstack/react-query';
import { type FormEvent, useId, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { itemLabel, printLabel } from '../../api/inventory';
import type { Item } from '../../api/inventoryTypes';
import { ProblemAlert } from '../../app/ProblemAlert';
import { useSession } from '../../app/SessionContext';
import { Permissions } from '../../lib/permissions';
import { useObjectUrl } from '../../lib/useObjectUrl';
import { inventoryKeys } from './queries';

/** Label preview (SVG fetched with the session) and print request. */
export function LabelSection({ item }: { item: Item }) {
  const { t } = useTranslation();
  const { can } = useSession();
  const id = useId();
  const [copies, setCopies] = useState(1);
  const label = useQuery({
    queryKey: inventoryKeys.sub(item.id, 'label'),
    queryFn: () => itemLabel(item.id),
    staleTime: Number.POSITIVE_INFINITY,
  });
  const url = useObjectUrl(label.data?.blob);
  const print = useMutation({ mutationFn: () => printLabel(item.id, copies) });

  function onSubmit(e: FormEvent) {
    e.preventDefault();
    print.mutate();
  }

  return (
    <section className="section" aria-labelledby={`${id}-title`}>
      <h2 id={`${id}-title`}>{t('inventory.label.title')}</h2>
      {url && (
        <img
          className="label-preview"
          src={url}
          alt={t('inventory.label.alt', { code: item.short_code, name: item.name })}
        />
      )}
      {label.isError && <ProblemAlert error={label.error} />}
      {can(Permissions.labelPrint) && (
        <form className="toolbar" onSubmit={onSubmit}>
          <div className="field">
            <label htmlFor={`${id}-copies`}>{t('inventory.label.copies')}</label>
            <input
              id={`${id}-copies`}
              className="input"
              type="number"
              min={1}
              max={50}
              value={copies}
              onChange={(e) => setCopies(Math.min(50, Math.max(1, Number(e.target.value) || 1)))}
            />
          </div>
          <button type="submit" className="button" disabled={print.isPending}>
            {t('inventory.label.print')}
          </button>
        </form>
      )}
      {print.isSuccess && (
        <p className="success" role="status">
          {t('inventory.label.queued', { count: print.data.copies ?? copies })}
        </p>
      )}
      {print.isError && <ProblemAlert error={print.error} />}
    </section>
  );
}
