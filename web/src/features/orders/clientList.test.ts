import { describe, expect, it } from 'vitest';
import { type Articles, isFilled, type Row, sortRows, summarize, textColumns } from './clientList';

const articles: Articles = [
  {
    id: 'pull',
    label: 'Pull',
    color: 'Noir',
    sizes: ['S', 'M', 'XL'],
    operations: [{ id: 'q', label: 'Quote', zone: 'back', personalised: true }],
  },
  { id: 'tee', label: 'T-shirt', sizes: ['S', 'M'], operations: [] },
];

const row = (key: number, recipient: string, size: string, article_id = 'pull'): Row => ({
  key,
  article_id,
  recipient,
  size,
  texts: {},
});

const names = (rows: Row[]) => rows.map((r) => r.recipient);

describe('client list', () => {
  const zoe = row(1, 'Zoé', 'XL');
  const eli = row(3, 'Éli', 'S', 'tee');
  const rows = [zoe, row(2, '', ''), eli, row(4, 'Ada', 'M')];

  it('has one column per personalised marking', () => {
    expect(textColumns(articles)).toEqual(['Quote']);
  });

  it('sorts names with accents and keeps empty lines at the bottom', () => {
    const by = (descending: boolean) =>
      names(sortRows(rows, articles, { column: 'recipient', descending }));
    expect(by(false)).toEqual(['Ada', 'Éli', 'Zoé', '']);
    expect(by(true)).toEqual(['Zoé', 'Éli', 'Ada', '']);
  });

  it('sorts sizes in the order of the article, not the alphabet', () => {
    const sorted = sortRows(rows, articles, { column: 'size', descending: false });
    expect(sorted.map((r) => r.size)).toEqual(['S', 'M', 'XL', '']);
  });

  it('counts garments per article and size', () => {
    const quoted = { ...row(5, '', 'M'), texts: { q: 'Salut' } };
    expect(isFilled(quoted)).toBe(true);
    const got = summarize([zoe, eli, quoted], articles);
    expect(got).toMatchObject({ total: 3, texts: 1, incomplete: 1 });
    expect(got.articles).toEqual([
      {
        id: 'pull',
        label: 'Pull Noir',
        total: 2,
        sizes: [
          { size: 'M', count: 1 },
          { size: 'XL', count: 1 },
        ],
      },
      { id: 'tee', label: 'T-shirt', total: 1, sizes: [{ size: 'S', count: 1 }] },
    ]);
  });
});
