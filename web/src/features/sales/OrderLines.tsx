import { Button } from '@ui/base/buttons/button';
import { Plus } from '@untitledui/icons';
import { useTranslation } from 'react-i18next';
import type { FieldErrors } from '../../components/form/errors';
import { formatMoney } from '../../lib/money';
import { canMoveLine } from '../lines/canMoveLine';
import { LinesLayout, useLineSelection } from '../lines/LinesLayout';
import { LinesTree } from '../lines/LinesTree';
import { depthFirst, formMoves, type LinePlace, placesOf, withoutLine } from '../lines/lineOrder';
import { missingParts } from '../lines/missing';
import { filesOf, localFile } from '../lines/personalization';
import { useLineCatalogue } from '../lines/useLineCatalogue';
import { type LineEditing, OrderLineCard } from './OrderLineCard';
import { errorPath, type LineValues, lineAmounts, newLine, sourcingOf } from './orderLines';
import { useArticleSwap } from './useArticleSwap';

interface LinesProps {
  lines: LineValues[];
  errors: FieldErrors;
  onChange: (lines: LineValues[]) => void;
  /** Files can be attached to the order. */
  canAttach: boolean;
  /** Line opened first. */
  initial?: string;
}

/** Lines of an order: catalogue articles with their options and personalisation, or free lines. */
export function OrderLines({ lines, errors, onChange, canAttach, initial }: LinesProps) {
  const { t, i18n } = useTranslation();
  const lang = i18n.language;
  const catalogue = useLineCatalogue(lines);
  const articles = useArticleSwap(lines, catalogue, onChange);
  const places = placesOf(lines);
  const byKey = new Map(places.map((p) => [p.line.key, p]));
  const hasError = ({ path }: LinePlace<LineValues>) => {
    const at = `${errorPath(path)}.`;
    return Object.keys(errors).some(
      (key) => key.startsWith(at) && !key.slice(at.length).startsWith('options['),
    );
  };
  const { selected, select, editors, root } = useLineSelection(places, hasError, initial);
  const amounts = lineAmounts(
    lines,
    (l) => sourcingOf(l, catalogue.effectiveOf(l)?.defaults.sourcing) === 'customer_supplied',
  );
  const total = places
    .filter((p) => p.path.length === 1)
    .reduce((sum, p) => sum + (amounts.get(p.line.key)?.total ?? 0), 0);
  const isIncomplete = (l: LineValues) => {
    const { fields, groups } = missingParts(catalogue, lines, l);
    return fields.length + groups.length > 0;
  };
  const nameOf = (l: LineValues) =>
    l.description || t('sales.orders.lineN', { n: byKey.get(l.key)?.number });

  const editing: LineEditing = {
    lines,
    places: byKey,
    amounts,
    catalogue,
    errors,
    update: (key, patch) => onChange(lines.map((l) => (l.key === key ? { ...l, ...patch } : l))),
    articles,
    remove: (key) => onChange(withoutLine(lines, key)),
    add: (option) => onChange(depthFirst([...lines, option])),
    copyPersonalization: (from) =>
      onChange(
        lines.map((l) =>
          l.product_id === from.product_id ? { ...l, personalization: from.personalization } : l,
        ),
      ),
    files: filesOf(lines),
    attach: canAttach ? localFile : undefined,
  };
  const moves = formMoves({
    lines,
    labelOf: nameOf,
    canDrop: (line, parent) =>
      canMoveLine(
        { catalogue, places, refOf: (l) => l, isLocked: (l) => l.invoiced === true },
        line,
        parent,
      ),
    onChange,
  });
  const shown = root ? byKey.get(root)?.line : undefined;

  function addLine() {
    const line = newLine();
    onChange([...lines, line]);
    select(line.key);
  }

  return (
    <section className="flex flex-col gap-3" aria-label={t('sales.orders.lines')}>
      <div className="flex items-center justify-between gap-2">
        <h3 className="text-md text-primary font-semibold">{t('sales.orders.lines')}</h3>
        <Button size="sm" color="secondary" iconLeading={Plus} onPress={addLine}>
          {t('sales.orders.addLine')}
        </Button>
      </div>
      {lines.length === 0 && (
        <p className={errors.lines ? 'text-error-primary text-sm' : 'text-tertiary text-sm'}>
          {t('sales.orders.noLines')}
        </p>
      )}
      {errors.lines && errors.lines !== 'required' && (
        <p className="text-error-primary text-sm">
          {t(`validation.${errors.lines}`, { defaultValue: t('validation.invalid') })}
        </p>
      )}
      <LinesLayout
        editors={editors}
        tree={
          lines.length > 1 && (
            <LinesTree<LineValues>
              moves={moves}
              selected={selected}
              onSelect={select}
              summaryOf={(l) => {
                const amount = amounts.get(l.key);
                const place = byKey.get(l.key);
                let state: 'error' | 'missing' | undefined;
                if (place && hasError(place)) state = 'error';
                else if (isIncomplete(l)) state = 'missing';
                return {
                  quantity: amount && `× ${amount.quantity}`,
                  amount: amount && formatMoney(amount.net, lang),
                  state,
                };
              }}
              rowActions={(l) => [
                {
                  id: 'delete',
                  label: t('common.delete'),
                  destructive: true,
                  onAction: () => editing.remove(l.key),
                },
              ]}
            />
          )
        }
      >
        {shown && <OrderLineCard key={shown.key} line={shown} editing={editing} />}
      </LinesLayout>
      {lines.length > 1 && (
        <p className="text-primary text-right text-sm font-semibold tabular-nums">
          {t('sales.lines.total', { amount: formatMoney(total, lang) })}
        </p>
      )}
    </section>
  );
}
