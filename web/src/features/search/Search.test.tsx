import { act, configure, fireEvent, screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { search } from '../../api/search';
import type { SearchResult } from '../../api/types';
import { SearchBar } from '../../app/SearchBar';
import { mockApi, page, problem, renderApp } from '../../test/app';
import { routerMock } from '../../test/routerMock';
import { groupResults, parseTypes, resultsHref, typeIcon, typeLabelKey } from './results';
import { SearchPage } from './SearchPage';

configure({ asyncUtilTimeout: 3000 });
vi.mock('@tanstack/react-router', async () =>
  (await import('../../test/routerMock')).mockRouterModule(),
);
afterEach(() => {
  vi.unstubAllGlobals();
  vi.useRealTimers();
  routerMock.navigate.mockClear();
});

const result = (over: Partial<SearchResult> = {}): SearchResult => ({
  type: 'item',
  id: 'i1',
  title: 'Perceuse',
  subtitle: 'A-7K3QZ0MD',
  url: '/app/inventory/i1',
  ...over,
});

const results = [
  result(),
  result({
    type: 'member',
    id: 'u1',
    title: 'Zoé Martin',
    subtitle: undefined,
    url: '/app/members/u1',
  }),
  result({ id: 'i2', title: 'Perforateur', url: '/app/inventory/i2' }),
  result({ type: 'sheet', id: 's1', title: '', subtitle: 'Tournage', url: '/app/borrowing/s1' }),
];

describe('results helpers', () => {
  it('groups by type in rank order with a flat keyboard index', () => {
    const groups = groupResults(results);
    expect(groups.map((g) => g.type)).toEqual(['item', 'member', 'sheet']);
    expect(groups[0]?.results.map((r) => [r.item.id, r.index])).toEqual([
      ['i1', 0],
      ['i2', 1],
    ]);
    expect(groups[2]?.results[0]?.index).toBe(3);
  });

  it('parses types and builds links', () => {
    expect(parseTypes('item, nope,invoice')).toEqual(['item', 'invoice']);
    expect(parseTypes(undefined)).toEqual([]);
    expect(resultsHref(' perc ', ['item', 'event'])).toBe('/app/search?q=perc&types=item%2Cevent');
    expect(resultsHref('perc')).toBe('/app/search?q=perc');
    expect(typeIcon('weird')).toBe('•');
    expect(typeLabelKey('weird')).toBe('search.types.other');
    expect(typeLabelKey('invoice')).toBe('search.types.invoice');
  });

  it('sends types, limit and cursor', async () => {
    const api = mockApi({ 'GET /v1/search': page([]) });
    await search('ab', undefined, { types: ['item', 'event'], limit: 20, cursor: 'c1' });
    const q = api.find('GET /v1/search')[0]?.query;
    expect([q?.get('q'), q?.get('types'), q?.get('limit'), q?.get('cursor')]).toEqual([
      'ab',
      'item,event',
      '20',
      'c1',
    ]);
  });
});

describe('SearchBar', () => {
  async function typeQuery(value: string) {
    renderApp(<SearchBar />);
    const input = screen.getByRole('combobox');
    fireEvent.change(input, { target: { value } });
    await act(() => vi.advanceTimersByTimeAsync(300));
    return input;
  }

  it('groups results with type labels and opens the full results page', async () => {
    vi.useFakeTimers();
    const api = mockApi({ 'GET /v1/search': page(results) });
    const input = await typeQuery('perc');
    expect(api.find('GET /v1/search')[0]?.query.get('limit')).toBe('10');
    const listbox = screen.getByRole('listbox');
    const groups = within(listbox).getAllByRole('group');
    const label = (g: HTMLElement) =>
      document.getElementById(g.getAttribute('aria-labelledby') ?? '')?.textContent;
    expect(groups.map(label)).toEqual(['Objets', 'Membres', "Fiches d'emprunt"]);
    expect(within(listbox).getByRole('option', { name: /Sans titre/ })).toBeInTheDocument();
    // ArrowUp from nothing selects the last option: "see all".
    fireEvent.keyDown(input, { key: 'ArrowUp' });
    expect(input.getAttribute('aria-activedescendant')).toMatch(/-4$/);
    fireEvent.keyDown(input, { key: 'Enter' });
    expect(routerMock.navigate).toHaveBeenCalledWith({ href: '/app/search?q=perc' });
  });

  it('opens a result on click and the results page on Enter without selection', async () => {
    vi.useFakeTimers();
    mockApi({ 'GET /v1/search': page(results) });
    const input = await typeQuery('perc');
    fireEvent.click(screen.getByRole('option', { name: /Zoé Martin/ }));
    expect(routerMock.navigate).toHaveBeenCalledWith({ href: '/app/members/u1' });
    fireEvent.change(input, { target: { value: 'zoe' } });
    await act(() => vi.advanceTimersByTimeAsync(300));
    fireEvent.keyDown(input, { key: 'ArrowDown' });
    fireEvent.keyDown(input, { key: 'ArrowDown' });
    fireEvent.click(screen.getByRole('option', { name: 'Voir tous les résultats' }));
    expect(routerMock.navigate).toHaveBeenLastCalledWith({ href: '/app/search?q=zoe' });
    fireEvent.change(input, { target: { value: 'zoe' } });
    fireEvent.keyDown(input, { key: 'Enter' });
    expect(routerMock.navigate).toHaveBeenLastCalledWith({ href: '/app/search?q=zoe' });
  });

  it('shows no "see all" option without results', async () => {
    vi.useFakeTimers();
    mockApi({ 'GET /v1/search': page([]) });
    const input = await typeQuery('zz');
    fireEvent.keyDown(input, { key: 'ArrowDown' });
    expect(screen.queryByRole('option')).not.toBeInTheDocument();
    expect(screen.getByRole('status')).toHaveTextContent('Aucun résultat');
  });

  it('focuses the input on Ctrl+K and Cmd+K', () => {
    renderApp(<SearchBar />);
    const input = screen.getByRole('combobox');
    expect(input).not.toHaveFocus();
    fireEvent.keyDown(document.body, { key: 'k', ctrlKey: true });
    expect(input).toHaveFocus();
    input.blur();
    fireEvent.keyDown(document.body, { key: 'K', metaKey: true });
    expect(input).toHaveFocus();
  });
});

describe('SearchPage', () => {
  it('lists results with pagination and type filters', async () => {
    const user = userEvent.setup();
    const api = mockApi({
      'GET /v1/search': (call: { query: URLSearchParams }) =>
        call.query.get('cursor')
          ? page([result({ id: 'i3', title: 'Ponceuse', url: '/app/inventory/i3' })])
          : page(results, 'next'),
    });
    renderApp(<SearchPage q="perc" types={['item']} />);
    expect(await screen.findByRole('link', { name: /Perceuse/ })).toHaveAttribute(
      'href',
      '/app/inventory/i1',
    );
    const first = api.find('GET /v1/search')[0]?.query;
    expect([first?.get('types'), first?.get('limit')]).toEqual(['item', '20']);
    expect(screen.getByRole('link', { name: /Zoé Martin/ })).toHaveTextContent('Membres');
    await user.click(screen.getByRole('button', { name: /Page suivante/ }));
    expect(await screen.findByRole('link', { name: /Ponceuse/ })).toBeInTheDocument();
    expect(api.find('GET /v1/search')[1]?.query.get('cursor')).toBe('next');

    await user.click(screen.getByRole('link', { name: /Ponceuse/ }));
    expect(routerMock.navigate).toHaveBeenCalledWith({ href: '/app/inventory/i3' });

    await user.click(screen.getByRole('checkbox', { name: /Objets/ }));
    await user.click(screen.getByRole('checkbox', { name: /Factures/ }));
    const box = screen.getByRole('searchbox');
    await user.clear(box);
    await user.type(box, 'facture');
    await user.click(screen.getByRole('button', { name: 'Rechercher' }));
    expect(routerMock.navigate).toHaveBeenLastCalledWith({
      href: '/app/search?q=facture&types=invoice',
    });
  });

  it('keeps modified clicks to the browser', async () => {
    mockApi({ 'GET /v1/search': page([result()]) });
    renderApp(<SearchPage q="perc" types={[]} />);
    const link = await screen.findByRole('link', { name: /Perceuse/ });
    fireEvent.click(link, { ctrlKey: true });
    expect(routerMock.navigate).not.toHaveBeenCalled();
  });

  it('handles short queries, empty results and errors', async () => {
    const api = mockApi({ 'GET /v1/search': page([]) });
    const { unmount } = renderApp(<SearchPage q="a" types={[]} />);
    expect(screen.getByText('Saisissez au moins 2 caractères.')).toBeInTheDocument();
    expect(api.calls).toHaveLength(0);
    unmount();
    renderApp(<SearchPage q="zz" types={[]} />);
    expect(await screen.findByText('Aucun résultat')).toBeInTheDocument();
    mockApi({ 'GET /v1/search': problem(503, 'unavailable') });
    renderApp(<SearchPage q="yy" types={[]} />);
    await waitFor(() => expect(screen.getByRole('alert')).toBeInTheDocument());
  });
});
