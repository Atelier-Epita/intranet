import { keepPreviousData, useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import type { TFunction } from 'i18next';
import { useId, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { confirmMatch, ignoreMatch, listMatchTransactions } from '../../api/financeOps';
import {
  MATCH_STATUSES,
  type MatchStatus,
  type MatchSuggestion,
  type MatchTransaction,
} from '../../api/financeOpsTypes';
import { ProblemAlert } from '../../app/ProblemAlert';
import { QueryState } from '../../app/QueryState';
import { Pagination } from '../../components/Pagination';
import { formatDate } from '../../lib/dates';
import { useCursorPagination } from '../../lib/useCursorPagination';
import { Money, SensitiveHint, StatusBadge } from './common';
import { financeKeys, PAGE_SIZE } from './queries';

/** Readable matching criteria of a suggestion (`amount+number` → "amount + reference number"). */
function reasonLabel(reason: string, t: TFunction): string {
  return reason
    .split('+')
    .map((p) =>
      t(`finance.payments.reasons.${p}` as 'finance.payments.reasons.amount', { defaultValue: p }),
    )
    .join(' + ');
}

/** Confidence label of a suggestion score (0–100). */
export function confidence(score: number): 'high' | 'medium' | 'low' {
  if (score >= 80) return 'high';
  if (score >= 50) return 'medium';
  return 'low';
}

/** Bank transactions to reconcile, with match suggestions to confirm or ignore. */
export function MatchList({ site }: { site: string }) {
  const { t } = useTranslation();
  const id = useId();
  const [status, setStatus] = useState<MatchStatus | ''>('suggested');
  const pager = useCursorPagination(`${site}-${status}`);
  const query = useQuery({
    queryKey: [...financeKeys.list('matches'), site, status, pager.cursor],
    queryFn: ({ signal }) =>
      listMatchTransactions(
        { site, status: status || undefined, cursor: pager.cursor, limit: PAGE_SIZE },
        signal,
      ),
    placeholderData: keepPreviousData,
  });
  return (
    <section aria-labelledby={`${id}-title`}>
      <h3 id={`${id}-title`}>{t('finance.payments.tabs.match')}</h3>
      <SensitiveHint />
      <div className="field">
        <label htmlFor={`${id}-status`}>{t('finance.fields.status')}</label>
        <select
          id={`${id}-status`}
          className="input"
          value={status}
          onChange={(e) => setStatus(e.target.value as MatchStatus)}
        >
          <option value="">{t('finance.all')}</option>
          {MATCH_STATUSES.map((s) => (
            <option key={s} value={s}>
              {t(`finance.statuses.match.${s}`)}
            </option>
          ))}
        </select>
      </div>
      <QueryState query={query} lines={6}>
        {(page) =>
          page.items.length === 0 ? (
            <p className="muted">{t('finance.payments.noTransactions')}</p>
          ) : (
            <>
              <ul className="list-plain">
                {page.items.map((tx) => (
                  <MatchItem key={tx.id} tx={tx} />
                ))}
              </ul>
              <Pagination {...pager.props(page.next_cursor)} />
            </>
          )
        }
      </QueryState>
    </section>
  );
}

function MatchItem({ tx }: { tx: MatchTransaction }) {
  const { t, i18n } = useTranslation();
  const client = useQueryClient();
  const done = () => client.invalidateQueries({ queryKey: ['finance'] });
  const confirm = useMutation({
    mutationFn: (s?: MatchSuggestion) =>
      confirmMatch(
        tx.id,
        s ? { allocations: [{ kind: s.kind, id: s.id, amount_cents: s.amount_cents }] } : {},
      ),
    onSuccess: done,
  });
  const ignore = useMutation({ mutationFn: () => ignoreMatch(tx.id), onSuccess: done });
  const open = tx.status === 'new' || tx.status === 'suggested';
  const pending = confirm.isPending || ignore.isPending;
  return (
    <li>
      <div>
        <p>
          <strong>
            <Money cents={tx.amount_cents} />
          </strong>{' '}
          {formatDate(tx.booking_date, i18n.language)} · {tx.counterparty || '—'}{' '}
          <StatusBadge kind="match" status={tx.status} />
        </p>
        {tx.remittance && <p className="muted hint">{tx.remittance}</p>}
        {open && (tx.suggestions ?? []).length > 0 && (
          <ul aria-label={t('finance.payments.suggestions')}>
            {(tx.suggestions ?? []).map((s) => (
              <li key={`${s.kind}-${s.id}`}>
                {t(`finance.payments.kinds.${s.kind}` as 'finance.payments.kinds.invoice')}{' '}
                {s.reference ?? s.id} — <Money cents={s.amount_cents} />{' '}
                <span className="badge">
                  {t(`finance.payments.confidence.${confidence(s.score)}`, { score: s.score })}
                </span>{' '}
                {s.reason && <span className="muted hint">{reasonLabel(s.reason, t)}</span>}{' '}
                <button
                  type="button"
                  className="button button-small button-primary"
                  disabled={pending}
                  onClick={() => confirm.mutate(s)}
                >
                  {t('finance.payments.confirm')}
                </button>
              </li>
            ))}
          </ul>
        )}
        {open && (
          <div className="actions">
            <button
              type="button"
              className="button button-small"
              disabled={pending}
              onClick={() => ignore.mutate()}
            >
              {t('finance.payments.ignore')}
            </button>
          </div>
        )}
        {confirm.isError && <ProblemAlert error={confirm.error} />}
        {ignore.isError && <ProblemAlert error={ignore.error} />}
      </div>
    </li>
  );
}
