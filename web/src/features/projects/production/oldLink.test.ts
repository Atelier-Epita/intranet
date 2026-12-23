import { describe, expect, it } from 'vitest';
import { mockApi } from '../../../test/app';
import { unit } from '../../../test/productionFixtures';
import { order } from '../../../test/salesFixtures';
import { itemHref } from '../overlays';
import { oldProductionLink } from './oldLink';

describe('oldProductionLink', () => {
  it('leads to the item, the project of the order, or the projects', async () => {
    mockApi({
      'GET /v1/projects/items/U1': unit(),
      'GET /v1/sales/orders/O1': order({ project_id: 'PR1' }),
      'GET /v1/sales/orders/O2': order({ project_id: undefined }),
    });
    expect(await oldProductionLink({ panel: 'item', id: 'U1' })).toBe(itemHref(unit()));
    expect(await oldProductionLink({ order: 'O1' })).toBe(
      '/app/projects?panel=project&id=PR1&tab=production',
    );
    expect(await oldProductionLink({ order: 'O2' })).toBe('/app/projects');
    expect(await oldProductionLink({ order: 'unknown' })).toBe('/app/projects');
    expect(await oldProductionLink({})).toBe('/app/projects');
  });
});
