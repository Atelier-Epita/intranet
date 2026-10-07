import { keepPreviousData, useQuery } from '@tanstack/react-query';
import { type FormEvent, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { getAuditRecord, listAuditRecords } from '../../api/audit';
import type { AuditFilters, AuditRecord } from '../../api/authzTypes';
import { ApiError } from '../../api/client';
import { QueryState } from '../../app/QueryState';
import { Field } from '../../components/Field';
import { Pagination } from '../../components/Pagination';
import { formatDateTime } from '../../lib/dates';
import { compact } from '../../lib/forms';
import { useCursorPagination } from '../../lib/useCursorPagination';

const TEXT_FILTERS = ['actor_id', 'resource', 'action'] as const;

/** Converts a `datetime-local` value to an ISO instant. */
function toIso(local: string): string | undefined {
  if (!local) return undefined;
  const d = new Date(local);
  return Number.isNaN(d.getTime()) ? undefined : d.toISOString();
}

/** Audit log viewer (sensitive: may require a passkey step-up). */
export function AuditPage() {
  const { t, i18n } = useTranslation();
  const [draft, setDraft] = useState<Record<string, string>>({});
  const [filters, setFilters] = useState<AuditFilters>({});
  const [openId, setOpenId] = useState<string | null>(null);
  const pager = useCursorPagination(JSON.stringify(filters));
  const query = useQuery({
    queryKey: ['audit', 'records', filters, pager.cursor],
    queryFn: ({ signal }) => listAuditRecords({ ...filters, cursor: pager.cursor }, signal),
    placeholderData: keepPreviousData,
  });

  function onSubmit(e: FormEvent) {
    e.preventDefault();
    setFilters(
      compact({
        actor_id: draft.actor_id?.trim() || undefined,
        resource: draft.resource?.trim() || undefined,
        action: draft.action?.trim() || undefined,
        from: toIso(draft.from ?? ''),
        to: toIso(draft.to ?? ''),
      }),
    );
  }

  return (
    <section aria-labelledby="audit-title">
      <h2 id="audit-title">{t('admin.sections.audit')}</h2>
      <form className="toolbar" onSubmit={onSubmit} aria-label={t('audit.filters')}>
        {TEXT_FILTERS.map((name) => (
          <Field key={name} name={name} label={t(`audit.fields.${name}`)}>
            {(a11y) => (
              <input
                {...a11y}
                className="input"
                maxLength={name === 'resource' ? 256 : 96}
                value={draft[name] ?? ''}
                onChange={(e) => setDraft({ ...draft, [name]: e.target.value })}
              />
            )}
          </Field>
        ))}
        {(['from', 'to'] as const).map((name) => (
          <Field key={name} name={name} label={t(`audit.fields.${name}`)}>
            {(a11y) => (
              <input
                {...a11y}
                className="input"
                type="datetime-local"
                value={draft[name] ?? ''}
                onChange={(e) => setDraft({ ...draft, [name]: e.target.value })}
              />
            )}
          </Field>
        ))}
        <button type="submit" className="button">
          {t('audit.apply')}
        </button>
      </form>
      <QueryState query={query} lines={8}>
        {(page) =>
          page.items.length === 0 ? (
            <p className="muted">{t('audit.empty')}</p>
          ) : (
            <>
              <div className="table-wrap">
                <table className="table">
                  <thead>
                    <tr>
                      <th scope="col">{t('audit.fields.time')}</th>
                      <th scope="col">{t('audit.fields.action')}</th>
                      <th scope="col">{t('audit.fields.outcome')}</th>
                      <th scope="col">{t('audit.fields.actor_id')}</th>
                      <th scope="col">{t('audit.fields.resource')}</th>
                      <th scope="col">{t('common.actions')}</th>
                    </tr>
                  </thead>
                  <tbody>
                    {page.items.map((r) => (
                      <tr key={r.id}>
                        <td>{formatDateTime(r.time, i18n.language)}</td>
                        <td>
                          <code>{r.action}</code>
                        </td>
                        <td>
                          <span
                            className={r.outcome === 'success' ? 'badge' : 'badge badge-danger'}
                          >
                            {t(`audit.outcomes.${r.outcome}`)}
                          </span>
                        </td>
                        <td>
                          {t(`audit.actors.${r.actor_kind}`)}{' '}
                          {r.actor_id && <code>{r.actor_id}</code>}{' '}
                          {r.admin_mode && <span className="badge">{t('audit.adminMode')}</span>}
                        </td>
                        <td>{r.resource ? <code>{r.resource}</code> : '—'}</td>
                        <td>
                          <button
                            type="button"
                            className="button button-small"
                            aria-expanded={openId === r.id}
                            onClick={() => setOpenId(openId === r.id ? null : r.id)}
                          >
                            {t('audit.details')}
                          </button>
                        </td>
                      </tr>
                    ))}
                  </tbody>
                </table>
              </div>
              <Pagination {...pager.props(page.next_cursor)} />
            </>
          )
        }
      </QueryState>
      {openId && <AuditRecordDetail id={openId} />}
    </section>
  );
}

/** One record, verified against the immudb state. */
export function AuditRecordDetail({ id }: { id: string }) {
  const { t, i18n } = useTranslation();
  const query = useQuery({
    queryKey: ['audit', 'record', id],
    queryFn: ({ signal }) => getAuditRecord(id, signal),
    retry: false,
  });
  if (query.isError && query.error instanceof ApiError && query.error.status === 409) {
    return (
      <p className="alert" role="alert">
        <span className="badge badge-danger">{t('audit.notVerified')}</span> {t('audit.tampered')}
      </p>
    );
  }
  return (
    <section className="section" aria-label={t('audit.details')}>
      <QueryState query={query}>
        {(r: AuditRecord) => (
          <>
            <p>
              <span className={r.verified ? 'badge badge-accent' : 'badge badge-danger'}>
                {r.verified ? t('audit.verified') : t('audit.notVerified')}
              </span>
            </p>
            <dl className="dl">
              <dt>{t('audit.fields.time')}</dt>
              <dd>{formatDateTime(r.time, i18n.language)}</dd>
              {(
                [
                  'id',
                  'service',
                  'action',
                  'outcome',
                  'actor_kind',
                  'actor_id',
                  'owner_kind',
                  'owner_id',
                  'resource',
                  'ip',
                  'request_id',
                  'trace_id',
                ] as const
              )
                .filter((k) => r[k])
                .map((k) => [
                  <dt key={`${k}-t`}>{t(`audit.fields.${k}`)}</dt>,
                  <dd key={`${k}-d`}>
                    <code>{String(r[k])}</code>
                  </dd>,
                ])}
              {Object.entries(r.refs ?? {}).map(([k, v]) => [
                <dt key={`ref-${k}-t`}>{k}</dt>,
                <dd key={`ref-${k}-d`}>
                  <code>{v}</code>
                </dd>,
              ])}
            </dl>
          </>
        )}
      </QueryState>
    </section>
  );
}
