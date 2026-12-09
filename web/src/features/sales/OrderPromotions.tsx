import { useQuery } from '@tanstack/react-query';
import { Button } from '@ui/base/buttons/button';
import { Trash01 } from '@untitledui/icons';
import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import { listPromotions } from '../../api/sales';
import { useSession } from '../../app/SessionContext';
import { CheckboxField, SelectField, TextInput } from '../../components/form/fields';
import { Permissions as P } from '../../lib/permissions';
import { salesKeys } from './access';
import { type LineValues, type PromotionValues, toggleIndex } from './orderForm';

interface PromotionsProps {
  promotions: PromotionValues[];
  lines: LineValues[];
  error?: string;
  onChange: (promotions: PromotionValues[]) => void;
}

/** Promotions applied to an order: picked from the active ones, or entered by code. */
export function OrderPromotions({ promotions, lines, error, onChange }: PromotionsProps) {
  const { t } = useTranslation();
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
  const add = (use: PromotionValues) => {
    onChange([...promotions, use]);
    setPick('');
    setCode('');
  };
  const set = (i: number, patch: Partial<PromotionValues>) =>
    onChange(promotions.map((p, j) => (j === i ? { ...p, ...patch } : p)));

  return (
    <section className="flex flex-col gap-3" aria-label={t('sales.orders.promotions')}>
      <h3 className="font-semibold text-md text-primary">{t('sales.orders.promotions')}</h3>
      {error && (
        <p className="text-error-primary text-sm">
          {t(`validation.${error}`, { defaultValue: t('validation.invalid') })}
        </p>
      )}
      <ul className="flex flex-col gap-2">
        {promotions.map((p, i) => {
          const scope = active.data?.items.find((x) => x.id === p.promotion_id)?.scope;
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
                  onPress={() => onChange(promotions.filter((_, j) => j !== i))}
                />
              </div>
              {(scope === 'line' || p.lines.length > 0) && (
                <fieldset className="mt-2 flex flex-col gap-1.5">
                  <legend className="mb-1 text-sm text-tertiary">
                    {t('sales.orders.promotionLines')}
                  </legend>
                  {lines.map((l, n) => (
                    <CheckboxField
                      key={l.key}
                      label={l.description || t('sales.orders.lineN', { n: n + 1 })}
                      checked={p.lines.includes(n)}
                      onChange={(on) => set(i, { lines: toggleIndex(p.lines, n, on) })}
                    />
                  ))}
                </fieldset>
              )}
            </li>
          );
        })}
      </ul>
      <div className="grid items-end gap-3 sm:grid-cols-[1fr_auto]">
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
