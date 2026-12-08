import type { ItemInput, PublicOrder } from '../../api/orderTypes';

/** One line of the referent's list: one garment. */
export type Row = Omit<ItemInput, 'quantity'> & { key: number };

export type Articles = PublicOrder['articles'];

/** `recipient`, `article`, `size`, or the label of a personalised marking. */
export type Sort = { column: string; descending: boolean };

/** Labels of the personalised markings of all articles, one list column each. */
export function textColumns(articles: Articles): string[] {
  const labels = articles.flatMap((a) =>
    a.operations.filter((o) => o.personalised).map((o) => o.label),
  );
  return [...new Set(labels)];
}

/** The marking of the row's article shown in `column`, if it has one. */
export function operationOf(articles: Articles, row: Row, column: string) {
  return articles
    .find((a) => a.id === row.article_id)
    ?.operations.find((o) => o.personalised && o.label === column);
}

/** Whether anything was typed on the line; untouched lines are not sent. */
export const isFilled = (row: Row) =>
  Boolean(row.recipient.trim() || row.size || Object.values(row.texts).some((v) => v.trim()));

/** Sorts a copy of the rows; empty values stay at the bottom in both directions. */
export function sortRows(rows: Row[], articles: Articles, { column, descending }: Sort): Row[] {
  const article = (r: Row) => articles.findIndex((a) => a.id === r.article_id);
  // Sizes follow the order of the article (XS, S, M...), not the alphabet.
  const size = (r: Row) => articles[article(r)]?.sizes.indexOf(r.size) ?? -1;
  const text = (r: Row) =>
    column === 'recipient'
      ? r.recipient.trim()
      : (r.texts[operationOf(articles, r, column)?.id ?? ''] ?? '').trim();
  const empty = (r: Row) => (column === 'size' ? !r.size : column !== 'article' && !text(r));
  const compare = (a: Row, b: Row) => {
    if (column === 'article') return article(a) - article(b) || size(a) - size(b);
    if (column === 'size') return size(a) - size(b) || article(a) - article(b);
    return text(a).localeCompare(text(b), 'fr', { sensitivity: 'base' });
  };
  return [...rows].sort((a, b) => {
    if (empty(a) || empty(b)) return Number(empty(a)) - Number(empty(b));
    return descending ? -compare(a, b) : compare(a, b);
  });
}

type Counted = Pick<Row, 'article_id' | 'size' | 'texts' | 'recipient'>;

/** Garments per article and size, number of texts and of lines still missing a name or a size. */
export function summarize(garments: Counted[], articles: Articles) {
  return {
    total: garments.length,
    texts: garments.flatMap((g) => Object.values(g.texts)).filter((v) => v.trim()).length,
    incomplete: garments.filter((g) => !g.recipient.trim() || !g.size).length,
    articles: articles
      .map((a) => {
        const own = garments.filter((g) => g.article_id === a.id);
        return {
          id: a.id,
          label: [a.label, a.color].filter(Boolean).join(' '),
          total: own.length,
          sizes: a.sizes
            .map((size) => ({ size, count: own.filter((g) => g.size === size).length }))
            .filter((s) => s.count > 0),
        };
      })
      .filter((a) => a.total > 0),
  };
}
