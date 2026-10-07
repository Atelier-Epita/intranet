import { keepPreviousData, useQuery } from '@tanstack/react-query';
import { Link } from '@tanstack/react-router';
import { useId, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { listParties } from '../../api/finance';
import { PARTY_KINDS, type PartyKind, type PartyRole } from '../../api/financeTypes';
import { QueryState } from '../../app/QueryState';
import { useSession } from '../../app/SessionContext';
import { NarrowSearch } from '../../components/NarrowSearch';
import { Pagination } from '../../components/Pagination';
import { Permissions } from '../../lib/permissions';
import { useCursorPagination } from '../../lib/useCursorPagination';
import { useDebouncedValue } from '../../lib/useDebouncedValue';
import { financeKeys, PAGE_SIZE } from './queries';

const ROUTES = {
  customers: {
    list: '/app/finances/clients',
    create: '/app/finances/clients/nouveau',
    detail: '/app/finances/clients/$partyId',
    perm: Permissions.customerCreate,
  },
  suppliers: {
    list: '/app/finances/fournisseurs',
    create: '/app/finances/fournisseurs/nouveau',
    detail: '/app/finances/fournisseurs/$partyId',
    perm: Permissions.supplierCreate,
  },
} as const;

/** Customers or suppliers: search (name, SIREN, SIRET, account code), kind filter, pagination. */
export function PartiesPage({ party: role }: { party: PartyRole }) {
  const { t } = useTranslation();
  const { can } = useSession();
  const id = useId();
  const routes = ROUTES[role];
  const [search, setSearch] = useState('');
  const [kind, setKind] = useState<PartyKind | ''>('');
  const q = useDebouncedValue(search.trim(), 300);
  const filters = { q: q.length >= 2 ? q : undefined, kind: kind || undefined };
  const pager = useCursorPagination(JSON.stringify(filters));
  const query = useQuery({
    queryKey: [...financeKeys.list(role), filters, pager.cursor],
    queryFn: ({ signal }) =>
      listParties(role, { ...filters, cursor: pager.cursor, limit: PAGE_SIZE }, signal),
    placeholderData: keepPreviousData,
  });

  return (
    <section aria-labelledby={`${id}-title`}>
      <div className="page-header">
        <h2 id={`${id}-title`}>{t(`finance.sections.${role}`)}</h2>
        {can(routes.perm) && (
          <Link to={routes.create} className="button button-primary">
            {t(`finance.parties.${role}.new`)}
          </Link>
        )}
      </div>
      <div className="toolbar">
        <NarrowSearch
          value={search}
          onChange={setSearch}
          label={t('finance.parties.search')}
          placeholder={t('finance.parties.searchPlaceholder')}
          count={query.data?.items.length}
        />
        <div className="field">
          <label htmlFor={`${id}-kind`}>{t('finance.parties.fields.kind')}</label>
          <select
            id={`${id}-kind`}
            className="input"
            value={kind}
            onChange={(e) => setKind(e.target.value as PartyKind)}
          >
            <option value="">{t('finance.all')}</option>
            {PARTY_KINDS.map((k) => (
              <option key={k} value={k}>
                {t(`finance.parties.kinds.${k}`)}
              </option>
            ))}
          </select>
        </div>
      </div>
      <QueryState query={query} lines={6}>
        {(page) =>
          page.items.length === 0 ? (
            <p className="muted">{t('finance.parties.empty')}</p>
          ) : (
            <>
              <div className="table-wrap">
                <table className="table">
                  <thead>
                    <tr>
                      <th scope="col">{t('finance.parties.fields.name')}</th>
                      <th scope="col">{t('finance.parties.fields.kind')}</th>
                      <th scope="col">{t('finance.parties.fields.siret')}</th>
                      <th scope="col">{t('finance.parties.fields.emails')}</th>
                      <th scope="col">{t('finance.parties.account')}</th>
                    </tr>
                  </thead>
                  <tbody>
                    {page.items.map((p) => (
                      <tr key={p.id}>
                        <td>
                          <Link to={routes.detail} params={{ partyId: p.id }}>
                            {p.name}
                          </Link>
                        </td>
                        <td>{t(`finance.parties.kinds.${p.kind}`)}</td>
                        <td>{p.siret ?? '—'}</td>
                        <td>{p.emails?.join(', ') || '—'}</td>
                        <td>
                          <code>{p.account_code ?? ''}</code>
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
    </section>
  );
}
