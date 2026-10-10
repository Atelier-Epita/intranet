import { fireEvent, screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { mockApi, page, problem, renderApp } from '../../test/app';
import { imageFile, removeCamera } from '../../test/camera';
import { sites } from '../../test/fixtures';
import { person, stubObjectUrls } from '../../test/stockFixtures';
import { chooseOption } from '../../test/ui';
import { ExternalPersonForm } from './ExternalPersonForm';

vi.mock('@tanstack/react-router', async () =>
  (await import('../../test/routerMock')).mockRouterModule(),
);

beforeEach(() => {
  removeCamera();
  stubObjectUrls();
});

afterEach(() => {
  vi.unstubAllGlobals();
  vi.restoreAllMocks();
});

const B = '/v1/borrowing';

describe('ExternalPersonForm', () => {
  it('reads the ID card, lets the user fix the fields and registers the person', async () => {
    const api = mockApi({
      'GET /v1/authz/settings/sites': page(sites),
      'GET /v1/members/me': { site_ids: ['paris'] },
      [`POST ${B}/identity/extract`]: {
        document_type: 'fr_id_card',
        first_name: 'JEAN',
        last_name: 'DUPONT',
        birth_date: '2001-02-03',
        confidence: 0.9,
        warnings: ['names_not_checksummed', 'custom_warning'],
      },
      [`POST ${B}/persons`]: person(),
    });
    const onCreated = vi.fn();
    renderApp(<ExternalPersonForm onCreated={onCreated} />);
    expect(screen.getByText(/supprimée un jour après le retour complet/)).toBeInTheDocument();
    await userEvent.upload(
      screen.getByLabelText('Choisir une photo de la pièce'),
      imageFile('id-card.jpg'),
    );
    expect(screen.getByRole('img', { name: "Photo de la pièce d'identité" })).toHaveAttribute(
      'src',
      'blob:mock',
    );
    expect(await screen.findByText(/Champs lus automatiquement/)).toBeInTheDocument();
    expect(screen.getByText('Les noms ne sont pas vérifiables : relisez-les.')).toBeInTheDocument();
    expect(screen.getByText('custom_warning')).toBeInTheDocument();
    expect(screen.getByLabelText(/^Prénom/)).toHaveValue('JEAN');
    expect(screen.getByLabelText(/^Date de naissance/)).toHaveValue('2001-02-03');
    const extract = api.find(`POST ${B}/identity/extract`)[0]?.body as FormData;
    expect(extract.get('kind')).toBe('fr_id_card');

    await userEvent.clear(screen.getByLabelText(/^Prénom/));
    await userEvent.type(screen.getByLabelText(/^Prénom/), 'Jean');
    await userEvent.type(screen.getByLabelText(/^E-mail/), 'bad');
    const submit = screen.getByRole('button', { name: 'Enregistrer la personne' });
    expect(submit).toBeDisabled();
    await userEvent.click(screen.getByLabelText(/a été informée/));
    await userEvent.click(submit);
    expect(await screen.findByText('Adresse e-mail invalide.')).toBeInTheDocument();
    await userEvent.clear(screen.getByLabelText(/^E-mail/));
    await userEvent.type(screen.getByLabelText(/^E-mail/), 'jean@example.org');
    await chooseOption(userEvent, 'Site', 'Lyon');
    await userEvent.click(submit);
    await waitFor(() => expect(onCreated).toHaveBeenCalledWith(person()));
    const form = api.find(`POST ${B}/persons`)[0]?.body as FormData;
    expect(form.get('first_name')).toBe('Jean');
    expect(form.get('last_name')).toBe('DUPONT');
    expect(form.get('email')).toBe('jean@example.org');
    expect(form.get('site_id')).toBe('lyon');
    expect(form.get('document_type')).toBe('fr_id_card');
    expect(form.get('photo')).toBeInstanceOf(File);
  });

  it('requires the photo, keeps manual entry for other documents and survives OCR outages', async () => {
    const api = mockApi({
      'GET /v1/authz/settings/sites': page(sites),
      'GET /v1/members/me': { site_ids: ['paris'] },
      [`POST ${B}/identity/extract`]: problem(503, 'vision_unavailable'),
      [`POST ${B}/persons`]: problem(422, 'identity_photo_required'),
    });
    renderApp(<ExternalPersonForm onCreated={vi.fn()} />);
    await userEvent.click(screen.getByLabelText(/a été informée/));
    await userEvent.click(screen.getByRole('button', { name: 'Enregistrer la personne' }));
    expect(screen.getByText('La photo de la pièce est obligatoire.')).toBeInTheDocument();
    expect(screen.getAllByText('Ce champ est obligatoire.')).toHaveLength(3);

    await userEvent.upload(screen.getByLabelText('Choisir une photo de la pièce'), imageFile());
    expect(await screen.findByText(/Saisissez les champs à la main/)).toBeInTheDocument();

    await chooseOption(userEvent, 'Pièce présentée', 'Autre document');
    expect(screen.getByText(/Photo seulement/)).toBeInTheDocument();
    await userEvent.upload(screen.getByLabelText('Choisir une photo de la pièce'), imageFile());
    expect(api.find(`POST ${B}/identity/extract`)).toHaveLength(1);
    await userEvent.type(screen.getByLabelText(/^Prénom/), 'Ana');
    await userEvent.type(screen.getByLabelText(/^Nom/), 'Lima');
    fireEvent.change(screen.getByLabelText(/^Date de naissance/), {
      target: { value: '1990-05-06' },
    });
    await screen.findByRole('button', { name: /Paris/ });
    await userEvent.click(screen.getByRole('button', { name: 'Enregistrer la personne' }));
    expect(
      await screen.findByText(/photo de la pièce d'identité est obligatoire/),
    ).toBeInTheDocument();
  });
});
