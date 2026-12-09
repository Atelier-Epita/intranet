import { describe, expect, it } from 'vitest';
import { parseMapping } from './designForm';

const assets = [
  { id: 'A1', name: 'Dos club.dst' },
  { id: 'A2', name: 'Logo.svg' },
];

describe('parseMapping', () => {
  it('reads code and file name with any separator', () => {
    const got = parseMapping(
      'P-00000001;Dos club.dst\nP-00000002, logo.svg \r\n\nP-00000003\tLOGO.SVG',
      assets,
    );
    expect(got.errors).toEqual([]);
    expect(got.mapping).toEqual([
      { code: 'P-00000001', asset_id: 'A1' },
      { code: 'P-00000002', asset_id: 'A2' },
      { code: 'P-00000003', asset_id: 'A2' },
    ]);
  });

  it('reports the lines it cannot use', () => {
    const got = parseMapping(
      'P-00000001;inconnu.svg\nP-00000002\n;Logo.svg\nP-00000004;Logo.svg',
      assets,
    );
    expect(got.errors).toEqual([1, 2, 3]);
    expect(got.mapping).toEqual([{ code: 'P-00000004', asset_id: 'A2' }]);
  });
});
