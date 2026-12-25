import { ButtonUtility } from '@ui/base/buttons/button-utility';
import { LinkBroken01, Trash01 } from '@untitledui/icons';
import { useTranslation } from 'react-i18next';
import { type LinePlace, optionsOf } from '../lines/lineOrder';
import { OptionGroups } from '../lines/OptionGroups';
import { PersonalizationInputs } from '../lines/PersonalizationInputs';
import type { FileValue } from '../lines/personalization';
import type { CatalogueRef, LineCatalogue } from '../lines/useLineCatalogue';
import type { Article } from '../sales/orderLines';
import { DesignationField } from './DesignationField';
import { rowFromProduct } from './documentRows';
import { AdjustmentBadge, LineFields } from './LineFields';
import type { LineRow } from './lineRows';

export const refOf = (row: LineRow): CatalogueRef => ({
  product_id: row.productId ?? '',
  category_id: row.categoryId,
});

/** What every line of the document shares. */
export interface RowEditing {
  rows: readonly LineRow[];
  places: ReadonlyMap<string, LinePlace<LineRow>>;
  /** Prefix of the field errors of a line. */
  at: (key: string) => string;
  catalogue: LineCatalogue;
  errors: Record<string, string>;
  update: (key: string, patch: Partial<LineRow>) => void;
  remove: (key: string) => void;
  add: (parent: LineRow, article: Article) => void;
  files: readonly FileValue[];
  /** Omitted until the document exists: files belong to it. */
  attach?: (file: File) => Promise<FileValue>;
}

/** Editor of a line of a quote or an invoice, with its options inside. */
export function DocumentLineCard({ row, editing }: { row: LineRow; editing: RowEditing }) {
  const { t, i18n } = useTranslation();
  const { catalogue, errors, rows } = editing;
  const place = editing.places.get(row.key);
  const n = place?.number ?? '';
  const at = editing.at(row.key);
  const isOption = row.parent !== undefined;
  const patch = (values: Partial<LineRow>) => editing.update(row.key, values);
  const canPick = catalogue.allowed && !isOption && !row.productId && !row.adjustment;
  return (
    <fieldset
      className={
        isOption
          ? 'border-secondary flex min-w-0 flex-col gap-3 border-l-2 pl-3 outline-hidden'
          : 'bg-primary ring-secondary flex min-w-0 flex-col gap-3 rounded-xl p-3 ring-1 outline-hidden'
      }
      aria-label={t('sales.orders.lineN', { n })}
      data-line={row.key}
      tabIndex={-1}
    >
      {row.adjustment && <AdjustmentBadge />}
      <div className="flex items-start gap-2">
        <DesignationField
          n={n}
          value={row.description}
          error={errors[`${at}description`]}
          onChange={(description) => patch({ description })}
          onPick={
            canPick ? (a) => patch(rowFromProduct(a.product, a.variant, i18n.language)) : undefined
          }
        />
        <div className="mt-6 flex">
          {row.productId && !isOption && !row.orderLineId && (
            <ButtonUtility
              color="tertiary"
              size="xs"
              icon={LinkBroken01}
              tooltip={t('finance.lines.unlink', { n })}
              aria-label={t('finance.lines.unlink', { n })}
              onPress={() => patch({ productId: undefined, categoryId: undefined })}
            />
          )}
          <ButtonUtility
            color="tertiary"
            size="xs"
            icon={Trash01}
            tooltip={t('finance.lines.remove', { n })}
            aria-label={t('finance.lines.remove', { n })}
            onPress={() => editing.remove(row.key)}
          />
        </div>
      </div>
      {row.productId && !isOption && (
        <p className="text-tertiary -mt-1 text-xs">{t('finance.lines.linked')}</p>
      )}
      <LineFields row={row} n={n} at={at} errors={errors} onChange={patch} />
      <PersonalizationInputs
        // Nothing is required on a document: the order is what asks for it.
        fields={(catalogue.configurationOf(row.productId ?? '')?.fields ?? []).map((f) => ({
          ...f,
          required: false,
        }))}
        values={row.personalization ?? []}
        onChange={(personalization) => patch({ personalization })}
        errors={errors}
        prefix={`${at}personalization.`}
        known={editing.files}
        attach={editing.attach}
        attachHint={t('finance.lines.attachLater')}
      />
      <OptionGroups<LineRow>
        catalogue={catalogue}
        line={row}
        number={n}
        level={place?.path.length ?? 1}
        options={optionsOf(rows, row.key)}
        refOf={refOf}
        onAdd={(article) => editing.add(row, article)}
      >
        {(option) => <DocumentLineCard row={option} editing={editing} />}
      </OptionGroups>
    </fieldset>
  );
}
