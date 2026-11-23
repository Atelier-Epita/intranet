import { screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { useState } from 'react';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { mockApi, page, renderApp } from '../../test/app';
import { sites } from '../../test/fixtures';
import { chooseOption, pickAsync } from '../../test/ui';
import { ProjectField } from './ProjectField';
import { SiteField } from './SiteField';

afterEach(() => {
  vi.unstubAllGlobals();
});

function ControlledProjectField({ onChange }: { onChange: (id: string) => void }) {
  const [value, setValue] = useState('');
  return (
    <ProjectField
      label="Projet"
      value={value}
      site="paris"
      onChange={(id) => {
        setValue(id);
        onChange(id);
      }}
    />
  );
}

describe('ProjectField', () => {
  it('searches projects of the site, shows the selected name and clears it', async () => {
    const user = userEvent.setup();
    const onChange = vi.fn();
    const api = mockApi({
      'GET /v1/projects': page([{ id: 'pr1', name: 'Robot', site_id: 'paris' }]),
      'GET /v1/projects/pr1': { id: 'pr1', name: 'Robot', site_id: 'paris' },
      'GET /v1/projects/pr2': { id: 'pr2', name: 'Drone', site_id: 'paris' },
    });
    const { unmount } = renderApp(<ControlledProjectField onChange={onChange} />);
    await pickAsync(user, 'Projet', 'ro', /Robot/);
    expect(onChange).toHaveBeenCalledWith('pr1');
    expect(api.find('GET /v1/projects')[0]?.query.get('site')).toBe('paris');
    unmount();
    renderApp(<ProjectField label="Projet" value="pr2" onChange={onChange} />);
    expect(await screen.findByDisplayValue('Drone')).toBeInTheDocument();
    await user.click(screen.getByRole('button', { name: 'Effacer : Projet' }));
    expect(onChange).toHaveBeenLastCalledWith('');
  });
});

describe('SiteField', () => {
  it('offers "all" in filters and maps it to an empty value', async () => {
    const user = userEvent.setup();
    const onChange = vi.fn();
    mockApi({ 'GET /v1/authz/settings/sites': page(sites) });
    renderApp(<SiteField allowAll label="Site" value="paris" onChange={onChange} />);
    await screen.findByRole('button', { name: /Paris/ });
    await chooseOption(user, 'Site', 'Tous');
    expect(onChange).toHaveBeenCalledWith('');
  });
});
