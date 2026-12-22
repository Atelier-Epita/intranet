import { createFileRoute } from '@tanstack/react-router';
import { ShortLinkPage } from '../../features/shortlinks/ShortLinkPage';
import { memberHead } from '../../lib/head';

export const Route = createFileRoute('/app/s/$id')({
  head: memberHead('share.title'),
  component: ShortLinkRoute,
});

function ShortLinkRoute() {
  const { id } = Route.useParams();
  return <ShortLinkPage key={id} id={id} />;
}
