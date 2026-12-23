import { Button } from '@ui/base/buttons/button';
import { useTranslation } from 'react-i18next';
import type { Order } from '../../api/salesTypes';
import { type FieldErrors, useErrorMessage } from '../../components/form/errors';
import { Notice } from '../../components/Notice';
import { placesOf } from '../lines/lineOrder';
import { missingLines } from '../lines/missing';
import { useLineCatalogue } from '../lines/useLineCatalogue';
import { orderFieldErrors } from './orderForm';
import { errorPath, linesFromOrder } from './orderLines';

/** Something to fill in before the order can be confirmed. */
export interface MissingItem {
  key: string;
  label: string;
  details: string;
  /** Line to open in the editor. */
  line?: string;
}

/**
 * What a draft still needs: the required fields and options of the catalogue, and what the server
 * answered to the last confirmation (`refused`).
 */
export function useOrderMissing(order: Order, refused: FieldErrors | undefined): MissingItem[] {
  const { t } = useTranslation();
  const message = useErrorMessage();
  const isDraft = order.status === 'draft';
  const places = isDraft ? placesOf(linesFromOrder(order.lines)) : [];
  const catalogue = useLineCatalogue(places.map((p) => p.line));
  if (!isDraft) return [];
  const items = new Map<string, MissingItem>();
  if (!order.customer_id) {
    items.set('customer_id', {
      key: 'customer_id',
      label: t('sales.orders.fields.customer'),
      details: t('validation.required'),
    });
  }
  const nameOf = (place: (typeof places)[number]) =>
    `${t('sales.orders.lineN', { n: place.number })} · ${place.line.description}`;
  for (const { place, labels } of missingLines(catalogue, places)) {
    items.set(place.line.key, {
      key: place.line.key,
      label: nameOf(place),
      details: labels.join(', '),
      line: place.line.id,
    });
  }
  for (const [field, code] of Object.entries(orderFieldErrors(refused ?? {}))) {
    // The deepest line whose path starts the key.
    const place = places.findLast((p) => field.startsWith(`${errorPath(p.path)}.`));
    const key = place?.line.key ?? field;
    if (items.has(key)) continue;
    items.set(key, {
      key,
      label: place
        ? nameOf(place)
        : t(field === 'customer_id' ? 'sales.orders.fields.customer' : 'sales.orders.lines'),
      details: message(code) ?? '',
      line: place?.line.id,
    });
  }
  return [...items.values()];
}

/** List of what is missing, each opening the editor at the right place. */
export function OrderMissing({
  items,
  onOpen,
}: {
  items: readonly MissingItem[];
  /** Omitted when the order cannot be edited. */
  onOpen?: (line: string | undefined) => void;
}) {
  const { t } = useTranslation();
  if (items.length === 0) return null;
  return (
    <Notice tone="warning" role="note">
      <p className="font-medium">{t('sales.missing.title')}</p>
      <ul className="flex flex-col gap-1">
        {items.map((item) => (
          <li key={item.key} className="flex flex-wrap items-baseline gap-x-2">
            {onOpen ? (
              <Button size="sm" color="link-color" onPress={() => onOpen(item.line)}>
                {item.label}
              </Button>
            ) : (
              <span className="font-medium">{item.label}</span>
            )}
            <span>{item.details}</span>
          </li>
        ))}
      </ul>
    </Notice>
  );
}
