import { createFileRoute } from '@tanstack/react-router';
import { MyDocumentsPage } from '../../features/documents/MyDocumentsPage';
import { memberHead } from '../../lib/head';

export const Route = createFileRoute('/app/documents')({
  head: memberHead('documents.title'),
  component: MyDocumentsPage,
});
