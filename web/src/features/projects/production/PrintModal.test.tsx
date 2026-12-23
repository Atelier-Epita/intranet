import { screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { beforeEach, describe, expect, it, vi } from 'vitest';
import type { ProjectProduction } from '../../../api/projectProductionTypes';
import { Permissions } from '../../../lib/permissions';
import { mockApi, page, problem } from '../../../test/app';
import { option, production, unit } from '../../../test/productionFixtures';
import { PROJECT_ID, project } from '../../../test/projectFixtures';
import { renderWithRouter } from '../../../test/router';
import { asset } from '../../../test/salesFixtures';
import { chooseOption } from '../../../test/ui';
import { ProjectPanel } from '../ProjectPanel';
import { printHtml } from './printSheet';

vi.mock('./printSheet', async (original) => ({
  ...(await original<typeof import('./printSheet')>()),
  printHtml: vi.fn(async () => {}),
}));

const P = `/v1/projects/${PROJECT_ID}`;
const units = [
  unit({ options: [option()] }),
  unit({ id: 'U2', index: 2, code: 'P-AAAA0002' }),
  unit({ id: 'U3', index: 3, status: 'failed' }),
];
const svg = () =>
  new Response('<svg width="62mm" height="100mm"/>', {
    headers: { 'Content-Type': 'image/svg+xml' },
  });

beforeEach(() => {
  URL.createObjectURL = () => 'blob:label';
  URL.revokeObjectURL = () => {};
  vi.mocked(printHtml).mockClear();
});

function setup(
  dialog: string,
  data: Partial<ProjectProduction> = {},
  routes: Record<string, unknown> = {},
  permissions: string[] = [Permissions.devicesRead],
) {
  const api = mockApi({
    [`GET ${P}`]: project({ order_id: 'O1', modules: ['production'] }),
    [`GET ${P}/production`]: production(data),
    [`GET ${P}/production/tasks`]: page([]),
    [`GET ${P}/production/items`]: page(units),
    [`POST ${P}/production/labels`]: { requested: 2 },
    'GET /v1/projects/items/U1/label.svg': svg,
    'GET /v1/projects/items/U2/label.svg': svg,
    'GET /v1/devices': page([
      { id: 'D1', name: 'Brother' },
      { id: 'D2', name: 'Zebra' },
    ]),
    ...routes,
  });
  renderWithRouter(<ProjectPanel />, {
    url: `/app/projects?panel=project&id=${PROJECT_ID}&tab=production&dialog=${dialog}`,
    permissions: [Permissions.projectItemRead, ...permissions],
  });
  return { api, user: userEvent.setup() };
}

const labels = () => screen.findByRole('dialog', { name: 'Imprimer des étiquettes' });

describe('labels', () => {
  it('previews then sends the labels of a line, failed items left out', async () => {
    const { api, user } = setup('production-print&on=line%3AL1');
    const dialog = await labels();
    expect(await within(dialog).findByText('1 sur 2')).toBeInTheDocument();
    expect(await within(dialog).findByRole('img', { name: /Mug 1\/20/ })).toBeInTheDocument();
    // The server picks the format: the list of options for those which have some.
    expect(api.find('GET /v1/projects/items/U1/label.svg')[0]?.query.has('template')).toBe(false);
    await user.click(within(dialog).getByRole('button', { name: 'Étiquette suivante' }));
    expect(await within(dialog).findByRole('img', { name: /Mug 2\/20/ })).toBeInTheDocument();
    await chooseOption(user, /Imprimante$/, 'Zebra', dialog);
    await user.click(within(dialog).getByRole('button', { name: 'Envoyer 2 étiquettes' }));
    await waitFor(() =>
      expect(api.find(`POST ${P}/production/labels`)[0]?.body).toEqual({
        item_ids: ['U1', 'U2'],
        copies: 1,
        printer_id: 'D2',
      }),
    );
  });

  it('prints from the browser without a label printer', async () => {
    const { user } = setup('production-print&on=all', {}, { 'GET /v1/devices': page([]) });
    const dialog = await labels();
    expect(await within(dialog).findByText(/Aucune imprimante à étiquettes/)).toBeInTheDocument();
    expect(within(dialog).queryByRole('button', { name: /Envoyer/ })).toBeNull();
    await chooseOption(user, /Papier$/, 'Une étiquette par page', dialog);
    await user.click(within(dialog).getByRole('button', { name: 'Imprimer 2 étiquettes ici' }));
    await waitFor(() => expect(printHtml).toHaveBeenCalledTimes(1));
    expect(vi.mocked(printHtml).mock.calls[0]?.[0]).toContain('@page l62x100');
  });

  it('downloads a label, and explains a format too small', async () => {
    const { user } = setup(
      'production-print&on=item%3AU1',
      { capabilities: {} },
      {
        'GET /v1/projects/items/U1': units[0],
        'GET /v1/projects/items/U1/label.svg': (c: { query: URLSearchParams }) =>
          c.query.get('template') === 'mini' ? problem(422, 'label_too_small') : svg(),
      },
    );
    const click = vi.spyOn(HTMLAnchorElement.prototype, 'click').mockImplementation(() => {});
    const dialog = await labels();
    expect(within(dialog).queryByRole('button', { name: /Envoyer/ })).toBeNull();
    await user.click(await within(dialog).findByRole('button', { name: "Télécharger l'image" }));
    await waitFor(() => expect(click).toHaveBeenCalledTimes(1));
    click.mockRestore();
    await chooseOption(user, /Format$/, 'Mini (20 × 20 mm)', dialog);
    expect(await within(dialog).findByText(/étiquette plus grande/)).toBeInTheDocument();
  });
});

describe('production files', () => {
  it('attaches a file to a line, removes one, and reads a list of codes', async () => {
    const design = { id: 'D1', version: 1, asset_id: 'A1', scope: 'line', line_id: 'L1' };
    const { api, user } = setup(
      'production-designs',
      {},
      {
        [`GET ${P}/production/designs`]: page([design]),
        [`POST ${P}/production/designs`]: page([]),
        [`PATCH ${P}/production/designs/D1`]: design,
        [`DELETE ${P}/production/designs/D1`]: () => new Response(null, { status: 204 }),
        'GET /v1/sales/products/P1/assets': page([asset({ id: 'A1', name: 'Logo club.dst' })]),
      },
      [Permissions.salesAssetRead],
    );
    const dialog = await screen.findByRole('dialog', { name: 'Fichiers de production' });
    expect(await within(dialog).findByText('Ligne : Mug')).toBeInTheDocument();
    await user.click(within(dialog).getByRole('button', { name: 'Étendre à la commande' }));
    await waitFor(() =>
      expect(api.find(`PATCH ${P}/production/designs/D1`)[0]?.body).toEqual({ scope: 'order' }),
    );
    await waitFor(() =>
      expect(within(dialog).getByRole('button', { name: 'Retirer' })).toBeEnabled(),
    );
    await user.click(within(dialog).getByRole('button', { name: 'Retirer' }));
    await waitFor(() => expect(api.find(`DELETE ${P}/production/designs/D1`)).toHaveLength(1));

    await chooseOption(user, /Fichier$/, 'Logo club.dst', dialog);
    await user.click(within(dialog).getByRole('button', { name: 'Rattacher un fichier' }));
    await waitFor(() =>
      expect(api.find(`POST ${P}/production/designs`)[0]?.body).toEqual({
        asset_id: 'A1',
        scope: 'order',
      }),
    );
    const list = within(dialog).getByRole('textbox', { name: /Liste des codes/ });
    await user.type(list, 'P-AAAA0001;inconnu.dst');
    await user.click(within(dialog).getByRole('button', { name: 'Rattacher la liste' }));
    expect(await within(dialog).findByText(/Lignes illisibles/)).toBeInTheDocument();
    await user.clear(list);
    await user.type(list, 'P-AAAA0001;logo club.dst');
    await user.click(within(dialog).getByRole('button', { name: 'Rattacher la liste' }));
    await waitFor(() =>
      expect(api.find(`POST ${P}/production/designs`)[1]?.body).toEqual({
        mapping: [{ code: 'P-AAAA0001', asset_id: 'A1' }],
      }),
    );
  });
});
