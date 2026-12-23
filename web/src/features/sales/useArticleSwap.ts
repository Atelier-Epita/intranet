import { useEffect, useState } from 'react';
import type { Product } from '../../api/salesTypes';
import { depthFirst, optionsOf, subtreeOf } from '../lines/lineOrder';
import { isFilled } from '../lines/personalization';
import { acceptsOption, type LineCatalogue } from '../lines/useLineCatalogue';
import { type LineValues, lineFromProduct } from './orderLines';

/** What a line lost when its article changed. */
export interface ArticleSwap {
  /** The line and everything below it, as they were. */
  before: readonly LineValues[];
  /** Article the options are still to be checked against. */
  checking?: string;
  /** Names of the options taken off. */
  options: string[];
  /** Its personalisation was filled. */
  personalization: boolean;
}

/** Options of `line` its article refuses, or has no room for; billed ones stay. */
export function refusedOptions(
  catalogue: LineCatalogue,
  lines: readonly LineValues[],
  line: LineValues,
): LineValues[] {
  const kept: LineValues[] = [];
  return optionsOf(lines, line.key).filter((option) => {
    const accepted = option.invoiced || acceptsOption(catalogue, line, option, kept);
    if (accepted) kept.push(option);
    return !accepted;
  });
}

const without = (lines: readonly LineValues[], dropped: readonly LineValues[]) => {
  const keys = new Set(dropped.flatMap((l) => [...subtreeOf(lines, l.key)]));
  return lines.filter((l) => !keys.has(l.key));
};

/**
 * Changes the article of a line: the options the new one refuses go away, as soon as its settings
 * are known, and can be put back.
 */
export function useArticleSwap(
  lines: readonly LineValues[],
  catalogue: LineCatalogue,
  onChange: (lines: LineValues[]) => void,
) {
  const [swaps, setSwaps] = useState<Readonly<Record<string, ArticleSwap>>>({});

  function set(key: string, swap?: ArticleSwap) {
    setSwaps(({ [key]: _, ...others }) => (swap ? { ...others, [key]: swap } : others));
  }

  /** Without `product` the line becomes a free one. */
  function swap(line: LineValues, product: Product | undefined, lang: string) {
    if (product && product.id === line.product_id) return;
    const inside = subtreeOf(lines, line.key);
    // An article picked after a clear: what the clear took off can still be put back.
    const earlier = line.product_id ? undefined : swaps[line.key];
    const options = optionsOf(lines, line.key);
    set(line.key, {
      before: earlier?.before ?? lines.filter((l) => inside.has(l.key)),
      checking: product && options.length > 0 ? product.id : undefined,
      options: [...(earlier?.options ?? []), ...(product ? [] : options.map((o) => o.description))],
      personalization: Boolean(earlier?.personalization) || line.personalization.some(isFilled),
    });
    const next: LineValues = product
      ? lineFromProduct(product, line, lang)
      : {
          ...line,
          product_id: '',
          category_id: '',
          kind: undefined,
          variant_sku: '',
          attributes: {},
          personalization: [],
          catalog_price: undefined,
          catalog_vat: undefined,
        };
    onChange(without(lines, product ? [] : options).map((l) => (l.key === line.key ? next : l)));
  }

  useEffect(() => {
    if (catalogue.isLoading) return;
    for (const [key, found] of Object.entries(swaps)) {
      const line = lines.find((l) => l.key === key);
      if (!found.checking || !line || line.product_id !== found.checking) continue;
      if (!catalogue.configurationOf(line.product_id)) continue;
      const refused = refusedOptions(catalogue, lines, line);
      set(key, {
        ...found,
        checking: undefined,
        options: [...found.options, ...refused.map((o) => o.description)],
      });
      if (refused.length > 0) onChange(without(lines, refused));
      // One line at a time: the next one starts from the lines without these options.
      return;
    }
  });

  return {
    swap,
    /** What the last change of article took off a line, if anything. */
    lostBy(key: string): ArticleSwap | undefined {
      const found = swaps[key];
      return found && (found.options.length > 0 || found.personalization) ? found : undefined;
    },
    dismiss: (key: string) => set(key),
    /** Puts the line back as it was; the options added since stay. */
    undo(key: string) {
      const found = swaps[key];
      if (!found) return;
      const old = found.before.find((l) => l.key === key);
      const present = new Set(lines.map((l) => l.key));
      onChange(
        depthFirst([
          ...lines.map((l) => (l.key === key ? { ...l, ...old, quantity: l.quantity } : l)),
          ...found.before.filter((l) => !present.has(l.key)),
        ]),
      );
      set(key);
    },
  };
}
