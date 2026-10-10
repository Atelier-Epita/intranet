import { act, screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { useState } from 'react';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { mockApi, page, renderApp } from '../../test/app';
import { chooseOption } from '../../test/fields';
import { SiteField } from './SiteField';

const sites = [
  { id: 'paris', name: 'Paris', address: '' },
  { id: 'strasbourg', name: 'Strasbourg', address: '' },
];
function Form({ initial = '', defaults = true }: { initial?: string; defaults?: boolean }) {
  const [site, setSite] = useState(initial);
  return (
    <>
      <SiteField label="Site" value={site} onChange={setSite} defaultToMember={defaults} />
      <output>{site}</output>
    </>
  );
}
afterEach(() => vi.unstubAllGlobals());

describe('creation site defaults', () => {
  it('uses the first configured site attached to the member rather than the first list entry', async () => {
    mockApi({
      'GET /v1/authz/settings/sites': page(sites),
      'GET /v1/members/me': { site_ids: ['gone', 'strasbourg', 'paris'] },
    });
    renderApp(<Form />);
    await waitFor(() => expect(screen.getByRole('status')).toHaveTextContent('strasbourg'));
  });

  it('does not overwrite a choice made before the member response arrives', async () => {
    let resolve: (value: unknown) => void = () => {};
    mockApi({
      'GET /v1/authz/settings/sites': page(sites),
      'GET /v1/members/me': () =>
        new Promise((done) => {
          resolve = done;
        }),
    });
    renderApp(<Form />);
    await chooseOption(userEvent.setup(), 'Site', 'Paris');
    await act(async () => resolve({ site_ids: ['strasbourg'] }));
    expect(screen.getByRole('status')).toHaveTextContent('paris');
  });

  it.each([
    { initial: 'paris', defaults: true },
    { initial: '', defaults: false },
  ])('keeps explicit or editing values: %o', async (props) => {
    const api = mockApi({
      'GET /v1/authz/settings/sites': page(sites),
      'GET /v1/members/me': { site_ids: ['strasbourg'] },
    });
    renderApp(<Form {...props} />);
    await waitFor(() => expect(api.find('GET /v1/authz/settings/sites')).toHaveLength(1));
    expect(screen.getByRole('status').textContent).toBe(props.initial);
    expect(api.find('GET /v1/members/me')).toHaveLength(0);
  });
});
