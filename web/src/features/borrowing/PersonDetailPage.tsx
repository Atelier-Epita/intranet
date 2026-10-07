import { useQuery } from '@tanstack/react-query';
import { Link } from '@tanstack/react-router';
import { useTranslation } from 'react-i18next';
import { getPerson, listSheets } from '../../api/borrowing';
import type { Person } from '../../api/borrowingTypes';
import { QueryState } from '../../app/QueryState';
import { useSession } from '../../app/SessionContext';
import { Spoiler } from '../../components/Spoiler';
import { formatDateTime } from '../../lib/dates';
import { Permissions } from '../../lib/permissions';
import { IdentityPanel } from './IdentityPanel';
import { borrowingKeys, statusClass } from './queries';

/** External person: status, retention dates, sheets, and the identity behind a spoiler. */
export function PersonDetailPage({ personId }: { personId: string }) {
  const { t } = useTranslation();
  const query = useQuery({
    queryKey: borrowingKeys.person(personId),
    queryFn: ({ signal }) => getPerson(personId, signal),
  });
  return (
    <section aria-labelledby="person-title">
      <p>
        <Link to="/app/emprunts/personnes">{t('borrowing.persons.back')}</Link>
      </p>
      <QueryState query={query}>{(person) => <PersonView person={person} />}</QueryState>
    </section>
  );
}

function PersonView({ person }: { person: Person }) {
  const { t, i18n } = useTranslation();
  const { can } = useSession();
  const lang = i18n.language;
  const sheets = useQuery({
    queryKey: [...borrowingKeys.lists(), 'person', person.id],
    queryFn: ({ signal }) => listSheets({ person_id: person.id, limit: 50 }, signal),
  });
  return (
    <>
      <div className="page-header">
        <h1 id="person-title">{person.display_name}</h1>
        <span className="badge">{t(`borrowing.persons.statuses.${person.status}`)}</span>
      </div>
      <dl className="dl">
        <div className="dl-row">
          <dt>{t('borrowing.person.documentType')}</dt>
          <dd>{t(`borrowing.person.documents.${person.document_type}`)}</dd>
        </div>
        <div className="dl-row">
          <dt>{t('borrowing.persons.channels')}</dt>
          <dd>
            {person.channels.length
              ? person.channels.map((c) => t(`borrowing.persons.channel.${c}`)).join(', ')
              : t('borrowing.persons.noChannel')}
          </dd>
        </div>
        <div className="dl-row">
          <dt>{t('borrowing.persons.photo')}</dt>
          <dd>
            {person.has_photo ? t('borrowing.persons.hasPhoto') : t('borrowing.persons.noPhoto')}
          </dd>
        </div>
        {person.archive_at && (
          <div className="dl-row">
            <dt>{t('borrowing.persons.archiveAt')}</dt>
            <dd>{formatDateTime(person.archive_at, lang)}</dd>
          </div>
        )}
        {person.shred_at && (
          <div className="dl-row">
            <dt>{t('borrowing.persons.shredAt')}</dt>
            <dd>{formatDateTime(person.shred_at, lang)}</dd>
          </div>
        )}
      </dl>
      {can(Permissions.identityRead) && person.status !== 'efface' && (
        <section className="section" aria-labelledby="person-identity">
          <h2 id="person-identity">{t('borrowing.identity.title')}</h2>
          <p className="muted hint">{t('borrowing.identity.notice')}</p>
          <Spoiler label={t('borrowing.identity.title')}>
            <IdentityPanel person={person} />
          </Spoiler>
        </section>
      )}
      <h2>{t('borrowing.persons.sheets')}</h2>
      <QueryState query={sheets}>
        {(page) =>
          page.items.length === 0 ? (
            <p className="muted">{t('borrowing.empty')}</p>
          ) : (
            <ul className="list-plain">
              {page.items.map((s) => (
                <li key={s.id}>
                  <Link to="/app/emprunts/$sheetId" params={{ sheetId: s.id }}>
                    {formatDateTime(s.created_at, lang)}
                  </Link>
                  <span className={statusClass(s)}>{t(`borrowing.statuses.${s.status}`)}</span>
                </li>
              ))}
            </ul>
          )
        }
      </QueryState>
    </>
  );
}
