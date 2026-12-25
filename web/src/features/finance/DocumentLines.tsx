import { Button } from '@ui/base/buttons/button';
import { Plus } from '@untitledui/icons';
import { useTranslation } from 'react-i18next';
import { uploadFile } from '../../api/files';
import { formatMoney } from '../../lib/money';
import { canMoveLine } from '../lines/canMoveLine';
import { LinesLayout, useLineSelection } from '../lines/LinesLayout';
import { LinesTree } from '../lines/LinesTree';
import { depthFirst, formMoves, placesOf, withoutLine } from '../lines/lineOrder';
import { filesOf } from '../lines/personalization';
import { useLineCatalogue } from '../lines/useLineCatalogue';
import { DocumentLineCard, type RowEditing, refOf } from './DocumentLineCard';
import { followParents, optionRow, withQuantity } from './documentRows';
import { emptyRow, type LineRow, previewTotals, rowNet } from './lineRows';
import { TotalsView } from './TotalsView';

export interface DocumentLinesProps {
  rows: LineRow[];
  onChange: (rows: LineRow[]) => void;
  /** Field errors keyed like the server (`lines[0].quantity`). */
  errors: Record<string, string>;
  /** Saved draft receiving the files; without it, none can be added. */
  owner?: string;
  /** Removing a line keeps its options (credit notes). */
  keepOptions?: boolean;
}

/** Lines of a quote or an invoice: articles with their options, or free text; live totals. */
export function DocumentLines(props: DocumentLinesProps) {
  const { rows, onChange, errors, owner, keepOptions } = props;
  const { t, i18n } = useTranslation();
  const lang = i18n.language;
  const catalogue = useLineCatalogue(rows.map(refOf));
  const places = placesOf(rows);
  const byKey = new Map(places.map((p) => [p.line.key, p]));
  // The document lists its lines depth first, whatever their level.
  const prefixes = new Map(places.map((p, i) => [p.line.key, `lines[${i}].`]));
  const at = (key: string) => prefixes.get(key) ?? '';
  const hasError = (key: string) => Object.keys(errors).some((e) => e.startsWith(at(key)));
  const { selected, select, editors, root } = useLineSelection(places, (p) => hasError(p.line.key));

  const editing: RowEditing = {
    rows,
    places: byKey,
    at,
    catalogue,
    errors,
    update: (key, { quantity, ...patch }) => {
      const next = rows.map((r) => (r.key === key ? { ...r, ...patch } : r));
      onChange(quantity === undefined ? next : withQuantity(next, key, quantity, lang));
    },
    remove: (key) => onChange(withoutLine(rows, key, { keepOptions })),
    add: (parent, article) =>
      onChange(depthFirst([...rows, optionRow(emptyRow(lang), parent, article, lang)])),
    files: filesOf(rows.map((r) => ({ personalization: r.personalization ?? [] }))),
    attach: owner
      ? async (file) => {
          const { id, name, content_type } = await uploadFile(file, { owner });
          return { id, name, content_type };
        }
      : undefined,
  };
  const moves = formMoves({
    lines: rows,
    labelOf: (r) => r.description || t('sales.orders.lineN', { n: byKey.get(r.key)?.number }),
    canDrop: (line, parent) => canMoveLine({ catalogue, places, refOf }, line, parent),
    onChange: (moved) => onChange(followParents(rows, moved, lang)),
  });
  const shown = root ? byKey.get(root)?.line : undefined;

  function addLine() {
    const row = emptyRow(lang);
    onChange([...rows, row]);
    select(row.key);
  }

  return (
    <fieldset className="m-0 flex min-w-0 flex-col gap-3 border-0 p-0" data-ui>
      <legend className="text-md text-primary mb-2 font-semibold">
        {t('finance.lines.title')}
      </legend>
      {errors.lines && (
        <p className="text-error-primary text-sm" role="alert">
          {t('finance.lines.countErrorDocument')}
        </p>
      )}
      <LinesLayout
        editors={editors}
        tree={
          rows.length > 1 && (
            <LinesTree<LineRow>
              moves={moves}
              selected={selected}
              onSelect={select}
              summaryOf={(row) => {
                const net = rowNet(row);
                return {
                  quantity: `× ${row.quantity || '—'}`,
                  amount: net === undefined ? undefined : formatMoney(net, lang),
                  state: hasError(row.key) ? 'error' : undefined,
                };
              }}
              rowActions={(row) => [
                {
                  id: 'delete',
                  label: t('common.delete'),
                  destructive: true,
                  onAction: () => editing.remove(row.key),
                },
              ]}
            />
          )
        }
      >
        {shown && <DocumentLineCard key={shown.key} row={shown} editing={editing} />}
      </LinesLayout>
      <div>
        <Button color="secondary" size="sm" iconLeading={Plus} onPress={addLine}>
          {t('finance.lines.add')}
        </Button>
      </div>
      <TotalsView totals={previewTotals(rows)} title={t('finance.totals.preview')} live />
    </fieldset>
  );
}
