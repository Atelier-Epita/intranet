import { cx } from '@ui/utils/cx';
import { useTranslation } from 'react-i18next';
import type { Attribute } from '../../api/salesTypes';
import { formatMoney } from '../../lib/money';
import type { Priced } from './pricing';
import { comboKey } from './variantForm';

/** What the grid shows of an existing combination. */
export interface GridCell extends Priced {
  active: boolean;
  /** Its price or its cost is not the one of the article. */
  isOwn: boolean;
  hasError: boolean;
}

interface VariantGridProps {
  /** First axis in rows, second in columns, one table for each value of the third. */
  axes: readonly Attribute[];
  valuesOf: (axis: Attribute) => readonly string[];
  /** Existing combinations; the others are not sold. */
  cells: ReadonlyMap<string, GridCell>;
  selected: ReadonlySet<string>;
  onToggle: (keys: readonly string[]) => void;
}

const HEAD =
  'cursor-pointer rounded-md px-2 py-1.5 font-medium text-secondary text-sm outline-focus-ring hover:bg-primary_hover focus-visible:outline-2';

/** Combinations of the axis values with their sale price; selecting them lets the panel edit them. */
export function VariantGrid({ axes, valuesOf, cells, selected, onToggle }: VariantGridProps) {
  const { t } = useTranslation();
  const [rowAxis, columnAxis, layerAxis] = axes;
  if (!rowAxis) return null;
  const rows = valuesOf(rowAxis);
  const columns = columnAxis ? valuesOf(columnAxis) : [''];
  const layers = layerAxis ? valuesOf(layerAxis) : [''];
  const keyOf = (row: string, column: string, layer: string) =>
    comboKey(axes, {
      [rowAxis.key]: row,
      ...(columnAxis && { [columnAxis.key]: column }),
      ...(layerAxis && { [layerAxis.key]: layer }),
    });

  return layers.map((layer) => (
    <div key={layer} className="ring-secondary overflow-x-auto rounded-lg ring-1">
      <table className="w-full border-separate border-spacing-1">
        <caption className={layerAxis ? 'px-3 pt-2 text-left text-sm font-semibold' : 'sr-only'}>
          {layerAxis ? `${layerAxis.label} : ${layer}` : t('sales.variants.grid')}
        </caption>
        <thead>
          <tr>
            <th className="bg-primary sticky left-0 z-10 text-left">
              <button
                type="button"
                className={HEAD}
                onClick={() =>
                  onToggle(rows.flatMap((r) => columns.map((c) => keyOf(r, c, layer))))
                }
              >
                {t('sales.variants.selectAll')}
              </button>
            </th>
            {columns.map((column) => (
              <th key={column} scope="col">
                {columnAxis ? (
                  <button
                    type="button"
                    className={HEAD}
                    onClick={() => onToggle(rows.map((r) => keyOf(r, column, layer)))}
                  >
                    {column}
                  </button>
                ) : (
                  <span className="text-tertiary text-sm font-medium">
                    {t('sales.products.priceHT')}
                  </span>
                )}
              </th>
            ))}
          </tr>
        </thead>
        <tbody>
          {rows.map((row) => (
            <tr key={row}>
              <th scope="row" className="bg-primary sticky left-0 z-10 text-left">
                <button
                  type="button"
                  className={HEAD}
                  onClick={() => onToggle(columns.map((c) => keyOf(row, c, layer)))}
                >
                  {row}
                </button>
              </th>
              {columns.map((column) => {
                const key = keyOf(row, column, layer);
                return (
                  <td key={column} className="p-0">
                    <Cell
                      name={[row, column, layer].filter(Boolean).join(' / ')}
                      cell={cells.get(key)}
                      isSelected={selected.has(key)}
                      onPress={() => onToggle([key])}
                    />
                  </td>
                );
              })}
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  ));
}

function Cell({
  name,
  cell,
  isSelected,
  onPress,
}: {
  name: string;
  cell?: GridCell;
  isSelected: boolean;
  onPress: () => void;
}) {
  const { t, i18n } = useTranslation();
  const price = cell?.price === undefined ? '?' : formatMoney(cell.price, i18n.language);
  const states = [
    cell && !cell.active && t('sales.products.inactive'),
    cell?.isOwn && t('sales.variants.own'),
    cell?.hasError && t('sales.lines.toFix'),
  ].filter(Boolean);
  const text = cell ? [price, ...states].join(', ') : t('sales.variants.missing');
  return (
    <button
      type="button"
      aria-pressed={isSelected}
      aria-label={`${name} : ${text}`}
      title={text}
      onClick={onPress}
      className={cx(
        'outline-focus-ring h-10 w-full min-w-20 cursor-pointer rounded-md px-2 text-sm whitespace-nowrap tabular-nums focus-visible:outline-2 pointer-coarse:h-11',
        cell
          ? 'bg-secondary text-primary hover:bg-secondary_hover'
          : 'border-primary text-quaternary hover:bg-primary_hover border border-dashed',
        cell?.isOwn && 'text-brand-secondary font-semibold',
        cell && !cell.active && 'text-quaternary line-through',
        cell?.hasError && 'bg-error-primary text-error-primary ring-error_subtle ring-1 ring-inset',
        isSelected && 'ring-brand ring-2 ring-inset',
      )}
    >
      {cell ? price : '—'}
    </button>
  );
}
