import { createFileRoute } from '@tanstack/react-router';
import { LabelQueuePage } from '../../../features/devices/LabelQueuePage';

export const Route = createFileRoute('/app/devices/labels')({
  component: LabelQueuePage,
});
