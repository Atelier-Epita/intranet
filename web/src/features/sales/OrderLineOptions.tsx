import { useTranslation } from 'react-i18next';
import { optionsOf } from '../lines/lineOrder';
import { OptionGroups } from '../lines/OptionGroups';
import { type LineEditing, OrderLineCard } from './OrderLineCard';
import { type LineValues, lineFromProduct, newLine, withVariant } from './orderLines';

/** Options of a line, by group accepted by its article. */
export function OrderLineOptions({
  line,
  at,
  editing,
}: {
  line: LineValues;
  at: string;
  editing: LineEditing;
}) {
  const { i18n } = useTranslation();
  const lang = i18n.language;
  const place = editing.places.get(line.key);
  return (
    <OptionGroups<LineValues>
      catalogue={editing.catalogue}
      line={line}
      number={place?.number ?? ''}
      level={place?.path.length ?? 1}
      options={optionsOf(editing.lines, line.key)}
      refOf={(l) => l}
      error={editing.errors[`${at}options`]}
      onAdd={({ product, variant }) => {
        const option = lineFromProduct(product, newLine(line.key), lang);
        editing.add(withVariant(product, option, variant, lang));
      }}
    >
      {(option) => <OrderLineCard line={option} editing={editing} />}
    </OptionGroups>
  );
}
