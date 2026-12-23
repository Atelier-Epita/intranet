import { type ReactNode, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { StatusBadge } from '../../components/StatusBadge';
import type { Article } from '../sales/orderLines';
import { ArticlePicker } from '../sales/pickers';
import type { TreeLine } from './lineOrder';
import {
  type CatalogueRef,
  groupOptions,
  type LineCatalogue,
  MAX_OPTION_DEPTH,
} from './useLineCatalogue';

export interface OptionGroupsProps<L extends TreeLine> {
  catalogue: LineCatalogue;
  line: L;
  /** Its number, for the accessible names. */
  number: string;
  /** Level of the line (1 for a root). */
  level: number;
  options: readonly L[];
  refOf: (line: L) => CatalogueRef;
  /** Error of the options as a whole. */
  error?: string;
  /** An article, or a variant, was picked as an option. */
  onAdd: (article: Article) => void;
  /** Editor of an option. */
  children: (option: L) => ReactNode;
}

/** Option groups an article accepts, each with its options and a picker adding one. */
export function OptionGroups<L extends TreeLine>(props: OptionGroupsProps<L>) {
  const { catalogue, line, number, level, options, refOf, error, onAdd, children } = props;
  const { t } = useTranslation();
  // A new picker after each choice: it starts empty again.
  const [added, setAdded] = useState(0);
  const refs = new Map(options.map((o) => [o, refOf(o)]));
  const byRef = new Map([...refs].map(([o, ref]) => [ref, o]));
  const { groups, others } = groupOptions(catalogue, refOf(line), [...refs.values()]);
  const canAdd = catalogue.allowed && level <= MAX_OPTION_DEPTH;
  const editor = (ref: CatalogueRef) => {
    const option = byRef.get(ref);
    return option && <li key={option.key}>{children(option)}</li>;
  };
  // Nothing is said of the options until the article is known.
  const othersLabel = t(
    catalogue.allowed && !catalogue.isLoading && refOf(line).product_id
      ? 'sales.lines.otherOptions'
      : 'sales.lines.options',
  );
  if (groups.length === 0 && options.length === 0) return null;
  return (
    <div className="flex flex-col gap-3">
      {error && (
        <p role="alert" className="text-error-primary text-sm">
          {t(`validation.${error}`, { defaultValue: t('validation.invalid') })}
        </p>
      )}
      {groups.map(({ group, options: own, isFull }) => (
        <section
          key={group.category_id}
          aria-label={t('sales.lines.groupOf', { name: group.name, n: number })}
          className="flex flex-col gap-3 rounded-lg bg-secondary p-3"
        >
          <p className="flex flex-wrap items-center gap-2 font-medium text-secondary text-sm">
            {group.name}
            {group.required && own.length === 0 && (
              <StatusBadge tone="warning">{t('sales.options.required')}</StatusBadge>
            )}
            {group.max > 0 && (
              <span className="font-normal text-tertiary tabular-nums">
                {t('sales.lines.chosen', { n: own.length, max: group.max })}
              </span>
            )}
          </p>
          {own.length > 0 && <ul className="flex flex-col gap-4">{own.map(editor)}</ul>}
          {canAdd && !isFull && (
            <ArticlePicker
              key={added}
              bundles={level < MAX_OPTION_DEPTH}
              category={group.category_id}
              label={t('sales.lines.addOption')}
              placeholder={t('sales.lines.optionPlaceholder', { group: group.name })}
              onPick={(article) => {
                onAdd(article);
                setAdded((n) => n + 1);
              }}
            />
          )}
        </section>
      ))}
      {others.length > 0 && (
        <section
          aria-label={othersLabel}
          className="flex flex-col gap-3 rounded-lg bg-secondary p-3"
        >
          <p className="font-medium text-secondary text-sm">{othersLabel}</p>
          <ul className="flex flex-col gap-4">{others.map(editor)}</ul>
        </section>
      )}
    </div>
  );
}
