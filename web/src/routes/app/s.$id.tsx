import { createFileRoute } from '@tanstack/react-router';
import { ShortLinkPage } from '../../features/shortlinks/ShortLinkPage';

export const Route = createFileRoute('/app/s/$id')({
  component: ShortLinkRoute,
});

function ShortLinkRoute() {
  const { id } = Route.useParams();
  return <ShortLinkPage key={id} id={id} />;
}
