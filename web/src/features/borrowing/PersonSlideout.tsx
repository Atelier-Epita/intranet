import { useQuery } from '@tanstack/react-query';
import { useNavigate } from '@tanstack/react-router';
import { useTranslation } from 'react-i18next';
import { getPerson, listSheets } from '../../api/borrowing';
import type { Person, Sheet } from '../../api/borrowingTypes';
import { QueryState } from '../../app/QueryState';
import { useSession } from '../../app/SessionContext';
import { DetailList } from '../../components/DetailList';
import { DataTable } from '../../components/data-table/DataTable';
import { EmptyState } from '../../components/EmptyState';
import { Notice } from '../../components/Notice';
import { RouteSlideout } from '../../components/overlay/RouteModal';
import { useRouteOverlay } from '../../components/overlay/useRouteOverlay';
import { Spoiler } from '../../components/Spoiler';
import { StatusBadge } from '../../components/StatusBadge';
import { formatDateTime } from '../../lib/dates';
import { Permissions } from '../../lib/permissions';
import { IdentityPanel } from './IdentityPanel';
import { PanelSection } from './PanelSection';
import { BorrowingOverlays, borrowingKeys } from './queries';
import { SheetStatusBadge } from './SheetStatusBadge';

function usePerson(id: string | undefined) {
  return useQuery({
    queryKey: borrowingKeys.person(id ?? ''),
    queryFn: ({ signal }) => getPerson(id ?? '', signal),
    enabled: Boolean(id),
  });
}

function PanelTitle() {
  const { t } = useTranslation();
  const id = useRouteOverlay(BorrowingOverlays.person, { param: 'panel' }).id;
  return <>{usePerson(id).data?.display_name ?? t('borrowing.persons.title')}</>;
}

/** External person slide-out (`?panel=person&id=…`). */
export function PersonSlideout() {
  return (
    <RouteSlideout name={BorrowingOverlays.person} size="md" title={<PanelTitle />}>
      {({ id }) => (id ? <PersonPanel id={id} /> : null)}
    </RouteSlideout>
  );
}

function PersonPanel({ id }: { id: string }) {
  const query = usePerson(id);
  return <QueryState query={query}>{(person) => <PersonView person={person} />}</QueryState>;
}

/** Status, retention dates, the identity behind a spoiler (step-up) and the person's sheets. */
function PersonView({ person }: { person: Person }) {
  const { t, i18n } = useTranslation();
  const { can } = useSession();
  const navigate = useNavigate();
  const lang = i18n.language;
  const sheets = useQuery({
    queryKey: [...borrowingKeys.lists(), 'person', person.id],
    queryFn: ({ signal }) => listSheets({ person_id: person.id, limit: 50 }, signal),
  });
  return (
    <div className="flex flex-col gap-5">
      <DetailList
        rows={[
          [
            t('borrowing.fields.status'),
            <StatusBadge key="s" tone={person.status === 'active' ? 'success' : 'gray'}>
              {t(`borrowing.persons.statuses.${person.status}`)}
            </StatusBadge>,
          ],
          [
            t('borrowing.person.documentType'),
            t(`borrowing.person.documents.${person.document_type}`),
          ],
          [
            t('borrowing.persons.channels'),
            person.channels.length
              ? person.channels.map((c) => t(`borrowing.persons.channel.${c}`)).join(', ')
              : t('borrowing.persons.noChannel'),
          ],
          [
            t('borrowing.persons.photo'),
            person.has_photo ? t('borrowing.persons.hasPhoto') : t('borrowing.persons.noPhoto'),
          ],
          [t('borrowing.persons.archiveAt'), formatDateTime(person.archive_at, lang)],
          [t('borrowing.persons.shredAt'), formatDateTime(person.shred_at, lang)],
        ]}
      />
      {can(Permissions.identityRead) && person.status !== 'erased' && (
        <PanelSection title={t('borrowing.identity.title')}>
          <Notice tone="warning" role="note">
            {t('borrowing.identity.notice')}
          </Notice>
          <Spoiler label={t('borrowing.identity.title')} plain>
            <IdentityPanel person={person} />
          </Spoiler>
        </PanelSection>
      )}
      <PanelSection title={t('borrowing.persons.sheets')}>
        <DataTable<Sheet>
          label={t('borrowing.persons.sheets')}
          rows={sheets.data?.items}
          getRowId={(s) => s.id}
          isLoading={sheets.isPending}
          error={sheets.error}
          onRetry={() => void sheets.refetch()}
          empty={<EmptyState compact title={t('borrowing.empty')} />}
          onRowAction={(s) =>
            void navigate({
              to: '/app/borrowing',
              search: { panel: BorrowingOverlays.sheet, id: s.id },
            })
          }
          columns={[
            {
              id: 'created',
              header: t('borrowing.persons.created'),
              isRowHeader: true,
              cell: (s) => formatDateTime(s.created_at, lang),
            },
            {
              id: 'status',
              header: t('borrowing.fields.status'),
              cell: (s) => <SheetStatusBadge sheet={s} />,
            },
          ]}
        />
      </PanelSection>
    </div>
  );
}
