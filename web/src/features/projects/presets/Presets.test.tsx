import { screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it } from 'vitest';
import { Permissions } from '../../../lib/permissions';
import { mockApi, noContent, page } from '../../../test/app';
import { sites } from '../../../test/fixtures';
import { preset } from '../../../test/presetFixtures';
import { PROJECT_ID, project } from '../../../test/projectFixtures';
import { currentSearch, renderWithRouter } from '../../../test/router';
import { chooseOption } from '../../../test/ui';
import { ProjectsPage } from '../ProjectsPage';
import { presetInput, presetValues } from './presetForm';

const PRESETS = [
  preset(),
  preset({
    id: 'S2',
    name: 'Fabrication',
    description: '',
    modules: ['needs', 'products', 'costs'],
    needs: [{ kind: 'material', description: 'Bois', quantity: 1 }],
    is_default: false,
    position: 1,
  }),
  preset({
    id: 'S3',
    name: 'Commande client',
    purpose: 'sales',
    modules: ['production', 'needs'],
    default_module: 'production',
  }),
];

function setup(url: string, permissions: string[], routes: Record<string, unknown> = {}) {
  const api = mockApi({
    'GET /v1/authz/settings/sites': page(sites),
    'GET /v1/projects': page([]),
    'GET /v1/projects/presets': page(PRESETS),
    'POST /v1/projects': project(),
    [`GET /v1/projects/${PROJECT_ID}`]: project(),
    ...routes,
  });
  const view = renderWithRouter(<ProjectsPage />, {
    url,
    permissions: [Permissions.projectsRead, ...permissions],
  });
  return { api, user: userEvent.setup(), ...view };
}

describe('project creation', () => {
  it('starts with the usual preset: one press goes on', async () => {
    const { api, user } = setup('/app/projects?modal=project-new', [Permissions.projectsCreate]);
    const usual = await screen.findByRole('radio', { name: /Projet simple/ });
    expect(usual).toBeChecked();
    expect(screen.getByText('Modules : Besoins, Produits, Coûts')).toBeInTheDocument();
    expect(screen.getByText('1 besoin ajouté')).toBeInTheDocument();
    // Those of the sales are for the orders.
    expect(screen.queryByRole('radio', { name: /Commande client/ })).toBeNull();
    await user.click(screen.getByRole('button', { name: 'Continuer' }));
    await user.type(await screen.findByRole('textbox', { name: 'Nom' }), 'Table');
    await chooseOption(user, /Choisir un site/, 'Paris');
    await user.click(screen.getByRole('button', { name: 'Créer le projet' }));
    await waitFor(() =>
      expect(api.find('POST /v1/projects')[0]?.body).toMatchObject({
        name: 'Table',
        preset_id: 'S1',
      }),
    );
  });

  it('keeps what was typed when the preset changes', async () => {
    const { api, user } = setup('/app/projects?modal=project-new', [Permissions.projectsCreate]);
    await user.click(await screen.findByRole('button', { name: 'Continuer' }));
    await user.type(await screen.findByRole('textbox', { name: 'Nom' }), 'Table');
    await user.click(screen.getByRole('button', { name: 'Changer' }));
    await user.click(await screen.findByRole('radio', { name: /Fabrication/ }));
    await user.click(screen.getByRole('button', { name: 'Continuer' }));
    expect(await screen.findByText('Modèle : Fabrication')).toBeInTheDocument();
    expect(screen.getByRole('textbox', { name: 'Nom' })).toHaveValue('Table');
    await chooseOption(user, /Choisir un site/, 'Paris');
    await user.click(screen.getByRole('button', { name: 'Créer le projet' }));
    await waitFor(() =>
      expect(api.find('POST /v1/projects')[0]?.body).toMatchObject({ preset_id: 'S2' }),
    );
  });
});

describe('preset management', () => {
  it('is hidden without the permission', async () => {
    setup('/app/projects?modal=project-presets', [Permissions.projectsCreate]);
    expect(await screen.findByRole('button', { name: 'Nouveau projet' })).toBeInTheDocument();
    expect(screen.queryByRole('button', { name: 'Modèles de projet' })).toBeNull();
    expect(screen.queryByRole('dialog')).toBeNull();
  });

  it('edits a preset: modules, opening module and needs', async () => {
    const { api, user, router } = setup('/app/projects', [Permissions.projectPresetManage], {
      'PUT /v1/projects/presets/S2': PRESETS[1],
    });
    await user.click(await screen.findByRole('button', { name: 'Modèles de projet' }));
    await user.click(await screen.findByRole('button', { name: /^Fabrication/ }));
    expect(currentSearch(router)).toBe('?modal=project-presets&dialog=preset-edit&on=S2');
    const form = await screen.findByRole('dialog', { name: 'Modifier le modèle' });
    await user.click(within(form).getByRole('button', { name: 'Retirer : Coûts' }));
    await user.click(within(form).getByRole('button', { name: 'Ajouter : Fichiers' }));
    await user.click(within(form).getByRole('button', { name: 'Monter : Fichiers' }));
    // Nothing to produce without an order.
    expect(within(form).queryByRole('button', { name: 'Ajouter : Production' })).toBeNull();
    await chooseOption(user, /Module ouvert en premier/, 'Fichiers', form);
    await user.click(within(form).getByRole('button', { name: 'Ajouter un besoin' }));
    await user.click(within(form).getByRole('button', { name: 'Enregistrer' }));
    expect(await within(form).findByText('Ce champ est obligatoire.')).toBeInTheDocument();
    const names = within(form).getAllByRole('textbox', { name: 'Description' });
    await user.type(names.at(-1) as HTMLElement, 'Vis');
    await user.click(within(form).getByRole('button', { name: 'Enregistrer' }));
    await waitFor(() =>
      expect(api.find('PUT /v1/projects/presets/S2')[0]?.body).toMatchObject({
        version: 4,
        modules: ['needs', 'files', 'products'],
        default_module: 'files',
        needs: [{ description: 'Bois' }, { kind: 'material', description: 'Vis', quantity: 1 }],
      }),
    );
  });

  it('deletes a preset, never the default one', async () => {
    const { api, user } = setup(
      '/app/projects?modal=project-presets',
      [Permissions.projectPresetManage],
      { 'DELETE /v1/projects/presets/S2': noContent() },
    );
    await user.click(await screen.findByRole('button', { name: 'Actions : Projet simple' }));
    expect(await screen.findByRole('menuitem', { name: 'Supprimer' })).toHaveAttribute(
      'aria-disabled',
      'true',
    );
    await user.keyboard('{Escape}');
    await user.click(await screen.findByRole('button', { name: 'Actions : Fabrication' }));
    await user.click(await screen.findByRole('menuitem', { name: 'Supprimer' }));
    const confirm = await screen.findByRole('dialog', { name: 'Supprimer le modèle' });
    await user.click(within(confirm).getByRole('button', { name: /Supprimer/ }));
    await waitFor(() => expect(api.find('DELETE /v1/projects/presets/S2')).toHaveLength(1));
  });
});

describe('presetInput', () => {
  it('checks the values and forgets an opening module no longer shown', () => {
    const v = presetValues(PRESETS[2]);
    expect(presetInput(v)).toMatchObject({ errors: {}, input: { default_module: 'production' } });
    expect(presetInput({ ...v, modules: ['needs'] }).input.default_module).toBeUndefined();
    const bad = {
      ...presetValues(undefined, 3),
      tags: 'x'.repeat(33),
      needs: [{ key: 0, kind: 'tool' as const, description: 'Scie', quantity: '0', unit: '' }],
    };
    expect(presetInput(bad)).toMatchObject({
      errors: { name: 'required', tags: 'max', 'needs[0].quantity': 'invalid' },
      input: { position: 3 },
    });
  });
});
