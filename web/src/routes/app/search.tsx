import { createFileRoute } from '@tanstack/react-router';
import { parseTypes } from '../../features/search/results';
import { SearchPage } from '../../features/search/SearchPage';
import { memberHead } from '../../lib/head';
import { searchText } from '../../lib/searchText';

export const Route = createFileRoute('/app/search')({
  head: memberHead('search.page.title'),
  validateSearch: (search: Record<string, unknown>): { q?: string; types?: string } => ({
    q: searchText(search.q),
    types: searchText(search.types),
  }),
  component: SearchRoute,
});

function SearchRoute() {
  const { q = '', types } = Route.useSearch();
  return <SearchPage key={`${q}|${types ?? ''}`} q={q} types={parseTypes(types)} />;
}
