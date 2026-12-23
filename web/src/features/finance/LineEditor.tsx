import { Button } from '@ui/base/buttons/button';
import { ButtonUtility } from '@ui/base/buttons/button-utility';
import { cx } from '@ui/utils/cx';
import { Plus, Trash01 } from '@untitledui/icons';
import type { ReactNode } from 'react';
import { useTranslation } from 'react-i18next';
import { AdjustmentBadge, Cell, LineFields } from './LineFields';
import { emptyRow, type LineRow, previewTotals } from './lineRows';
import { TotalsView } from './TotalsView';

export interface LineEditorProps {
  rows: LineRow[];
  onChange: (rows: LineRow[]) => void;
  /** Field errors keyed like the server (`lines[0].quantity`). */
  errors?: Record<string, string>;
  /** Extra content of a line (e.g. inventory item picker). */
  extra?: (row: LineRow, update: (patch: Partial<LineRow>) => void, index: number) => ReactNode;
}

/** Editable flat lines (one card per line, responsive) with a live totals preview. */
export function LineEditor({ rows, onChange, errors = {}, extra }: LineEditorProps) {
  const { t, i18n } = useTranslation();
  return (
    <fieldset className="m-0 flex min-w-0 flex-col gap-3 border-0 p-0" data-ui>
      <legend className="mb-2 font-semibold text-md text-primary">
        {t('finance.lines.title')}
      </legend>
      {errors.lines && (
        <p className="text-error-primary text-sm" role="alert">
          {t('finance.lines.countError')}
        </p>
      )}
      <ol className="flex flex-col gap-3">
        {rows.map((row, i) => {
          const at = `lines[${i}].`;
          const set = (patch: Partial<LineRow>) =>
            onChange(rows.map((r) => (r.key === row.key ? { ...r, ...patch } : r)));
          return (
            <li
              key={row.key}
              className="flex flex-col gap-3 rounded-xl bg-secondary p-3 ring-1 ring-secondary"
            >
              {row.adjustment && <AdjustmentBadge />}
              <div className="flex items-start gap-2">
                <Cell
                  field="description"
                  line={i + 1}
                  error={errors[`${at}description`]}
                  className="flex-1"
                >
                  {(a) => (
                    <textarea
                      {...a}
                      className={cx(a.className, 'h-auto min-h-10 py-2')}
                      rows={2}
                      maxLength={1000}
                      value={row.description}
                      onChange={(e) => set({ description: e.target.value })}
                    />
                  )}
                </Cell>
                <ButtonUtility
                  className="mt-6"
                  color="tertiary"
                  size="xs"
                  icon={Trash01}
                  tooltip={t('finance.lines.remove', { n: i + 1 })}
                  aria-label={t('finance.lines.remove', { n: i + 1 })}
                  onPress={() => onChange(rows.filter((r) => r.key !== row.key))}
                />
              </div>
              {extra?.(row, set, i)}
              <LineFields row={row} n={i + 1} at={at} errors={errors} onChange={set} />
            </li>
          );
        })}
      </ol>
      <div>
        <Button
          color="secondary"
          size="sm"
          iconLeading={Plus}
          onPress={() => onChange([...rows, emptyRow(i18n.language)])}
        >
          {t('finance.lines.add')}
        </Button>
      </div>
      <TotalsView totals={previewTotals(rows)} title={t('finance.totals.preview')} live />
    </fieldset>
  );
}
