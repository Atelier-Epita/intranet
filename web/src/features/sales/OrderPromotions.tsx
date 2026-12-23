import { useQuery } from '@tanstack/react-query';
import { Button } from '@ui/base/buttons/button';
import { Trash01 } from '@untitledui/icons';
import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import { listPromotions } from '../../api/sales';
import { useSession } from '../../app/SessionContext';
import { type FieldErrors, useErrorMessage } from '../../components/form/errors';
import { CheckboxField, SelectField, TextInput } from '../../components/form/fields';
import { Permissions as P } from '../../lib/permissions';
import { toggle } from '../../lib/toggle';
import { placesOf } from '../lines/lineOrder';
import { salesKeys } from './access';
import type { PromotionValues } from './orderForm';
import type { LineValues } from './orderLines';
import { rowEditor } from './rows';

interface PromotionsProps {
  promotions: PromotionValues[];
  lines: LineValues[];
  /** By `promotions`, `promotions[<index>]` and the fields below. */
  errors: FieldErrors;
  onChange: (promotions: PromotionValues[]) => void;
}

/** Promotions applied to an order: picked from the active ones, or entered by code. */
export function OrderPromotions({ promotions, lines, errors, onChange }: PromotionsProps) {
  const { t } = useTranslation();
  const message = useErrorMessage();
  const { can } = useSession();
  const [pick, setPick] = useState('');
  const [code, setCode] = useState('');
  const canList = can(P.salesPromotionRead);
  const active = useQuery({
    queryKey: [...salesKeys.promotions(), 'active'],
    queryFn: ({ signal }) => listPromotions({ active: 'true', limit: 100 }, signal),
    enabled: canList,
    staleTime: 60_000,
  });
  const offered = (active.data?.items ?? []).filter(
    (p) => !promotions.some((u) => u.promotion_id === p.id),
  );
  const rows = rowEditor(promotions, onChange);
  const places = placesOf(lines);
  const add = (use: PromotionValues) => {
    rows.add(use);
    setPick('');
    setCode('');
  };

  return (
    <section className="flex flex-col gap-3" aria-label={t('sales.orders.promotions')}>
      <h3 className="font-semibold text-md text-primary">{t('sales.orders.promotions')}</h3>
      {errors.promotions && (
        <p className="text-error-primary text-sm">{message(errors.promotions)}</p>
      )}
      <ul className="flex flex-col gap-2">
        {promotions.map((p, i) => {
          const scope = active.data?.items.find((x) => x.id === p.promotion_id)?.scope;
          const at = `promotions[${i}]`;
          const error = Object.entries(errors).find(
            ([key]) => key === at || key.startsWith(`${at}.`),
          )?.[1];
          return (
            <li
              key={p.promotion_id || p.code}
              className="rounded-lg bg-primary p-3 ring-1 ring-secondary"
            >
              <div className="flex items-center justify-between gap-2">
                <span className="font-medium text-sm">{p.name || p.code}</span>
                <Button
                  size="sm"
                  color="tertiary-destructive"
                  iconLeading={Trash01}
                  aria-label={t('sales.orders.removePromotion', { name: p.name || p.code })}
                  onPress={() => rows.remove(i)}
                />
              </div>
              {error && (
                <p role="alert" className="text-error-primary text-sm">
                  {message(error)}
                </p>
              )}
              {(scope === 'line' || p.lines.length > 0) && (
                <fieldset className="mt-2 flex flex-col gap-1.5">
                  <legend className="mb-1 text-sm text-tertiary">
                    {t('sales.orders.promotionLines')}
                  </legend>
                  {places.map(({ line: l, number, path }) => (
                    <div key={l.key} className={path.length > 1 ? 'pl-6' : undefined}>
                      <CheckboxField
                        label={l.description || t('sales.orders.lineN', { n: number })}
                        checked={p.lines.includes(l.key)}
                        onChange={(on) => rows.update(i, { lines: toggle(p.lines, l.key, on) })}
                      />
                    </div>
                  ))}
                </fieldset>
              )}
            </li>
          );
        })}
      </ul>
      <div className="grid @md:grid-cols-[1fr_auto] items-end gap-3">
        {canList && (
          <SelectField
            label={t('sales.orders.addPromotion')}
            value={pick}
            onChange={(id) => {
              const found = offered.find((p) => p.id === id);
              if (found) add({ promotion_id: found.id, name: found.name, code: '', lines: [] });
            }}
            options={offered.map((p) => ({ id: p.id, label: p.name, supportingText: p.code }))}
          />
        )}
        <div className="flex items-end gap-2">
          <TextInput
            label={t('sales.orders.promotionCode')}
            value={code}
            maxLength={40}
            onChange={(v) => setCode(v.toUpperCase())}
          />
          <Button
            color="secondary"
            size="md"
            isDisabled={!code.trim()}
            onPress={() =>
              add({ promotion_id: '', name: code.trim(), code: code.trim(), lines: [] })
            }
          >
            {t('sales.orders.applyCode')}
          </Button>
        </div>
      </div>
    </section>
  );
}
