import { screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { mockApi, problem, renderApp } from '../test/app';
import { imageFile, removeCamera } from '../test/camera';
import { PhotoGallery } from './PhotoGallery';
import { PhotoUpload } from './PhotoUpload';

afterEach(() => {
  vi.unstubAllGlobals();
  vi.restoreAllMocks();
});

describe('PhotoGallery', () => {
  it('shows presigned thumbnails, opens originals and removes photos', async () => {
    const open = vi.spyOn(window, 'open').mockReturnValue(null);
    mockApi({
      'GET /v1/files/f1/url': (c: { query: URLSearchParams }) => ({
        url: `https://s3.example/f1-${c.query.get('variant')}`,
        variant: c.query.get('variant'),
        expires_at: '2026-10-07T10:00:00Z',
      }),
      'GET /v1/files/f2/url': problem(404, 'not_found'),
    });
    const onRemove = vi.fn();
    renderApp(<PhotoGallery fileIds={['f1', 'f2']} alt="Photo de sortie" onRemove={onRemove} />);
    const img = await screen.findByRole('img', { name: 'Photo de sortie n° 1' });
    expect(img).toHaveAttribute('src', 'https://s3.example/f1-thumb');
    expect(await screen.findByText('Photo indisponible.')).toBeInTheDocument();
    await userEvent.click(img);
    await waitFor(() =>
      expect(open).toHaveBeenCalledWith('https://s3.example/f1-original', '_blank', 'noopener'),
    );
    await userEvent.click(screen.getByRole('button', { name: 'Retirer Photo de sortie n° 2' }));
    expect(onRemove).toHaveBeenCalledWith('f2');
  });

  it('renders the empty state', () => {
    renderApp(<PhotoGallery fileIds={[]} alt="x" />);
    expect(screen.getByText('Aucune photo.')).toBeInTheDocument();
  });
});

describe('PhotoUpload', () => {
  it('uploads picked photos under the owner and reports errors', async () => {
    removeCamera();
    let fail = false;
    const api = mockApi({
      'POST /v1/files': () => (fail ? problem(413, 'payload_too_large') : { id: 'f9' }),
    });
    const onUploaded = vi.fn();
    renderApp(
      <PhotoUpload
        label="Ajouter"
        owner="atl:inventory:paris:item/i1"
        purpose="photo"
        onUploaded={onUploaded}
      />,
    );
    await userEvent.upload(screen.getByLabelText('Ajouter'), imageFile());
    await waitFor(() => expect(onUploaded).toHaveBeenCalledWith({ id: 'f9' }));
    const form = api.calls[0]?.body as FormData;
    expect(form.get('owner')).toBe('atl:inventory:paris:item/i1');
    fail = true;
    await userEvent.upload(screen.getByLabelText('Ajouter'), imageFile());
    expect(await screen.findByText('Le fichier est trop volumineux.')).toBeInTheDocument();
  });
});
