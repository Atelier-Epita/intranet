import { createFileRoute } from '@tanstack/react-router';
import { parseTypes } from '../../features/search/results';
import { SearchPage } from '../../features/search/SearchPage';

const str = (v: unknown) => (typeof v === 'string' && v ? v : undefined);

export const Route = createFileRoute('/app/search')({
  validateSearch: (search: Record<string, unknown>): { q?: string; types?: string } => ({
    q: str(search.q),
    types: str(search.types),
  }),
  component: SearchRoute,
});

function SearchRoute() {
  const { q = '', types } = Route.useSearch();
  return <SearchPage key={`${q}|${types ?? ''}`} q={q} types={parseTypes(types)} />;
}
