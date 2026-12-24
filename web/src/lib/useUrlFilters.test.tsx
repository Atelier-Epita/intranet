import { act, fireEvent, screen, waitFor } from '@testing-library/react';
import { describe, expect, it } from 'vitest';
import { currentSearch, renderWithRouter } from '../test/router';
import {
  useTextDraft,
  useUrlFilter,
  useUrlFilters,
  useUrlSearch,
  useUrlSort,
  useUrlToggle,
} from './useUrlFilters';

interface Filters {
  site?: string;
  year?: string;
  overdue?: boolean;
}
const KEYS = ['site', 'year', 'overdue'] as const;

function Page() {
  const [status, setStatus] = useUrlFilter('status', 'active');
  const [mine, setMine] = useUrlToggle('mine');
  const [filters, setFilters] = useUrlFilters<Filters>(KEYS);
  const search = useUrlSearch();
  const sort = useUrlSort('-date');
  const [tag, setTag] = useUrlFilter('tag');
  const [draft, setDraft] = useTextDraft(tag, setTag);
  const values = { status, mine, filters, q: search.q, order: sort.order, sort: sort.table.sort };
  return (
    <>
      <output>{JSON.stringify(values)}</output>
      <input aria-label="q" value={search.text} onChange={(e) => search.setText(e.target.value)} />
      <input aria-label="tag" value={draft} onChange={(e) => setDraft(e.target.value)} />
      <button type="button" onClick={() => setStatus('')}>
        any
      </button>
      <button
        type="button"
        onClick={() => {
          search.setText('');
          setStatus('active');
          setMine(false);
          setFilters({});
        }}
      >
        reset
      </button>
      <button
        type="button"
        onClick={() => {
          setMine(true);
          setFilters({ site: 'paris', year: '2024', overdue: true });
        }}
      >
        fill
      </button>
      <button
        type="button"
        onClick={() => sort.table.onSortChange({ column: 'name', direction: 'ascending' })}
      >
        name
      </button>
      <button
        type="button"
        onClick={() => sort.table.onSortChange({ column: 'date', direction: 'descending' })}
      >
        date
      </button>
    </>
  );
}

const values = () => JSON.parse(screen.getByRole('status').textContent ?? '');
const click = (name: string) => fireEvent.click(screen.getByRole('button', { name }));
const type = (label: string, value: string) =>
  fireEvent.change(screen.getByLabelText(label), { target: { value } });

describe('list state in the URL', () => {
  it('uses the defaults without parameters', async () => {
    renderWithRouter(<Page />, { url: '/list' });
    await screen.findByRole('status');
    expect(values()).toEqual({
      status: 'active',
      mine: false,
      filters: {},
      q: '',
      order: '-date',
      sort: { column: 'date', direction: 'descending' },
    });
  });

  it('restores everything from a shared link, numbers and quoted texts included', async () => {
    renderWithRouter(<Page />, {
      url: '/list?status=&mine=true&site=paris&year=2024&overdue=true&q=2024&sort=name&tag=%22true%22',
    });
    await screen.findByRole('status');
    expect(values()).toEqual({
      status: '',
      mine: true,
      filters: { site: 'paris', year: '2024', overdue: true },
      q: '2024',
      order: 'name',
      sort: { column: 'name', direction: 'ascending' },
    });
    expect(screen.getByLabelText('q')).toHaveValue('2024');
    expect(screen.getByLabelText('tag')).toHaveValue('true');
  });

  it('keeps every change made at once, the other parameters, the fragment and the history', async () => {
    const { router, history } = renderWithRouter(<Page />, { url: '/list?panel=x&id=1#part' });
    await screen.findByRole('status');
    click('fill');
    await waitFor(() =>
      expect(currentSearch(router)).toBe(
        '?panel=x&id=1&mine=true&site=paris&year=2024&overdue=true',
      ),
    );
    expect(history.location.hash).toBe('#part');
    click('any');
    click('name');
    await waitFor(() => expect(currentSearch(router)).toContain('&status=&sort=name'));
    click('date');
    click('reset');
    await waitFor(() => expect(currentSearch(router)).toBe('?panel=x&id=1'));
    expect(values().status).toBe('active');
    expect(history.length).toBe(1);
  });

  it('writes the search once typing stops, and never over what is being typed', async () => {
    const { router } = renderWithRouter(<Page />, { url: '/list' });
    await screen.findByRole('status');
    type('q', 'd');
    type('tag', 'x');
    await waitFor(() => expect(currentSearch(router)).toBe('?tag=x'));
    type('q', 'du');
    await waitFor(() => expect(currentSearch(router)).toContain('q=du'));
    type('q', 'dup');
    expect(screen.getByLabelText('q')).toHaveValue('dup');
    await waitFor(() => expect(values().q).toBe('dup'));
    type('q', '');
    expect(values().q).toBe('');
    await waitFor(() => expect(currentSearch(router)).toBe('?tag=x'));
  });

  it('follows the URL when it changes from elsewhere', async () => {
    const { router, history } = renderWithRouter(<Page />, { url: '/list?q=dupont' });
    await screen.findByRole('status');
    act(() => history.push('/list?q=martin&panel=x'));
    await waitFor(() => expect(screen.getByLabelText('q')).toHaveValue('martin'));
    act(() => history.back());
    await waitFor(() => expect(screen.getByLabelText('q')).toHaveValue('dupont'));
    await waitFor(() => expect(currentSearch(router)).toBe('?q=dupont'));
  });

  it('leaves the next page alone', async () => {
    const { router } = renderWithRouter(<Page />, { url: '/list?mine=true' });
    await screen.findByRole('status');
    await act(() => router.navigate({ href: '/other?status=x' }));
    click('any');
    await act(async () => {});
    expect(router.state.location.href).toBe('/other?status=x');
  });
});
