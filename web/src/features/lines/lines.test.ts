import { describe, expect, it } from 'vitest';
import type { PersonalizationField } from '../../api/personalizationTypes';
import { thumbPlaces } from './LinesView';
import { formMoves, placesOf, rootOf, subtreeOf, type TreeLine, withoutLine } from './lineOrder';
import { entriesOf, filesOf, localFile, missingFields, valuesFrom } from './personalization';
import { coversCategory, parentsOf } from './useLineCatalogue';

const lines: TreeLine[] = [
  { key: 'a' },
  { key: 'b' },
  { key: 'a1', parent: 'a' },
  { key: 'a11', parent: 'a1' },
  { key: 'a2', parent: 'a' },
  { key: 'lost', parent: 'gone' },
];
const keys = (list: readonly TreeLine[]) => list.map((l) => l.key);

describe('order of the lines', () => {
  it('numbers them depth first', () => {
    expect(placesOf(lines).map((p) => [p.line.key, p.number])).toEqual([
      ['a', '1'],
      ['a1', '1.1'],
      ['a11', '1.1.1'],
      ['a2', '1.2'],
      ['b', '2'],
      ['lost', '3'],
    ]);
    expect(rootOf(lines, 'a11')).toBe('a');
    expect([...subtreeOf(lines, 'a1')]).toEqual(['a1', 'a11']);
  });

  it('removes a line with its options, or gives them to its parent', () => {
    expect(keys(withoutLine(lines, 'a'))).toEqual(['b', 'lost']);
    expect(withoutLine(lines, 'a1', { keepOptions: true })).toContainEqual({
      key: 'a11',
      parent: 'a',
    });
    expect(placesOf(withoutLine(lines, 'a', { keepOptions: true }))).toHaveLength(5);
  });

  it('moves lines at once and refuses the forbidden places', () => {
    let next: TreeLine[] = lines;
    const moves = formMoves({
      lines,
      labelOf: (l) => l.key,
      canDrop: (line, parent) => line.parent === parent?.key || parent?.key === 'b',
      onChange: (l) => {
        next = l;
      },
    });
    const node = (id: string) => {
      const found = moves.nodes.find((n) => n.id === id);
      if (!found) throw new Error(id);
      return found;
    };
    moves.move(node('b'), { parentId: null, anchor: { id: 'a', side: 'before' } });
    expect(keys(next)).toEqual(['b', 'a', 'a1', 'a11', 'a2', 'lost']);
    moves.move(node('a1'), { parentId: 'b' });
    expect(keys(next)).toEqual(['a', 'a2', 'b', 'a1', 'a11', 'lost']);
    next = lines;
    moves.move(node('a1'), { parentId: 'a2' });
    moves.move(node('a'), { parentId: 'a11' });
    expect(next).toBe(lines);
  });
});

describe('personalisation', () => {
  const fields: PersonalizationField[] = [
    { key: 'text', label: 'Texte', type: 'text', required: true, max_length: 20 },
    { key: 'design', label: 'Visuel', type: 'image', required: true },
  ];

  it('keeps the values of the fields the article no longer has', () => {
    const values = valuesFrom([
      { key: 'old', label: 'Ancien', type: 'text', text: 'x' },
      { key: 'text', label: 'Texte', type: 'text', text: ' ' },
    ]);
    expect(entriesOf(fields, values).map((e) => [e.key, e.maxLength, e.maxFiles])).toEqual([
      ['text', 20, 1],
      ['design', 500, 1],
      ['old', 2000, 0],
    ]);
    expect(missingFields(fields, values).map((f) => f.key)).toEqual(['text', 'design']);
  });

  it('lists each file once, new ones included', () => {
    const file = localFile(new File(['x'], 'plan.stl'));
    expect(file).toMatchObject({ name: 'plan.stl', content_type: 'application/octet-stream' });
    const value = { key: 'f', label: 'F', type: 'file' as const, text: '', files: [file] };
    expect(filesOf([{ personalization: [value] }, { personalization: [value] }])).toEqual([file]);
  });

  it('shows a picture once and only a few of them', () => {
    const line = (key: string, ...ids: string[]) => ({
      key,
      personalization: [
        {
          key: 'd',
          label: 'D',
          type: 'image' as const,
          files: ids.map((id) => ({ id, name: id, content_type: 'image/webp' })),
        },
      ],
    });
    expect([...thumbPlaces([line('a', 'F1'), line('b', 'F1', 'F2')])]).toEqual(['a F1', 'b F2']);
    expect(thumbPlaces([line('a', '1', '2', '3', '4', '5', '6', '7', '8')]).size).toBe(6);
  });
});

describe('coversCategory', () => {
  it('covers the subcategories, and survives a loop', () => {
    const parents = parentsOf([
      { id: 'A', parent_id: '' },
      { id: 'B', parent_id: 'A' },
      { id: 'X', parent_id: 'Y' },
      { id: 'Y', parent_id: 'X' },
    ]);
    expect(coversCategory(parents, 'A', 'B')).toBe(true);
    expect(coversCategory(parents, 'B', 'A')).toBe(false);
    expect(coversCategory(parents, 'A', 'X')).toBe(false);
  });
});
