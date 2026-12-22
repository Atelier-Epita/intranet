import { createFileRoute } from '@tanstack/react-router';
import { LabelQueuePage } from '../../../features/devices/LabelQueuePage';
import { memberHead } from '../../../lib/head';

export const Route = createFileRoute('/app/devices/labels')({
  head: memberHead('devices.labels.title'),
  component: LabelQueuePage,
});
