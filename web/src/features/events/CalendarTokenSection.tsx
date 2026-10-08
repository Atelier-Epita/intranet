import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import { ApiError } from '../../api/client';
import { getCalendarToken, issueCalendarToken, revokeCalendarToken } from '../../api/events';
import type { IssuedCalendarToken } from '../../api/eventTypes';
import { ProblemAlert } from '../../app/ProblemAlert';
import { CalendarSubscribe } from '../../components/CalendarSubscribe';
import { ConfirmAction } from '../../components/ConfirmAction';
import { Skeleton } from '../../components/Skeleton';
import { Spoiler } from '../../components/Spoiler';
import { formatDateTime } from '../../lib/dates';
import { eventKeys } from './queries';

/** Personal tokenised ICS feed: issue, rotate (URL shown once) and revoke. */
export function CalendarTokenSection() {
  const { t, i18n } = useTranslation();
  const client = useQueryClient();
  const [issued, setIssued] = useState<IssuedCalendarToken>();
  const query = useQuery({
    queryKey: eventKeys.token(),
    queryFn: async ({ signal }) => {
      try {
        return await getCalendarToken(signal);
      } catch (err) {
        if (err instanceof ApiError && err.status === 404) return null;
        throw err;
      }
    },
  });
  const issue = useMutation({
    mutationFn: issueCalendarToken,
    onSuccess: (token) => {
      setIssued(token);
      client.setQueryData(eventKeys.token(), { created_at: token.created_at });
    },
  });
  const revoke = useMutation({
    mutationFn: revokeCalendarToken,
    onSuccess: () => {
      setIssued(undefined);
      client.setQueryData(eventKeys.token(), null);
    },
  });

  const info = query.data;
  return (
    <section className="section" aria-labelledby="calendar">
      <h2 id="calendar" tabIndex={-1}>
        {t('calendarToken.title')}
      </h2>
      <p className="muted">{t('calendarToken.lead')}</p>
      {query.isPending && <Skeleton lines={2} />}
      {query.isError && <ProblemAlert error={query.error} onRetry={() => query.refetch()} />}
      {query.isSuccess && (
        <>
          <p role="status">
            {info
              ? t('calendarToken.active', { date: formatDateTime(info.created_at, i18n.language) })
              : t('calendarToken.none')}
          </p>
          {issued && (
            <div className="secret">
              <p className="warning" role="note">
                {t('calendarToken.once')}
              </p>
              <Spoiler label={t('calendarToken.url')}>
                <code>{issued.url}</code>
              </Spoiler>
              <CalendarSubscribe url={issued.url} hideUrl />
            </div>
          )}
          <div className="actions">
            {info ? (
              <>
                <ConfirmAction
                  label={t('calendarToken.rotate')}
                  message={t('calendarToken.rotateConfirm')}
                  onConfirm={() => issue.mutateAsync()}
                />
                <ConfirmAction
                  danger
                  label={t('calendarToken.revoke')}
                  message={t('calendarToken.revokeConfirm')}
                  onConfirm={() => revoke.mutateAsync()}
                />
              </>
            ) : (
              <button
                type="button"
                className="button button-primary"
                disabled={issue.isPending}
                onClick={() => issue.mutate()}
              >
                {t('calendarToken.create')}
              </button>
            )}
          </div>
          {issue.isError && <ProblemAlert error={issue.error} />}
          {revoke.isError && <ProblemAlert error={revoke.error} />}
        </>
      )}
    </section>
  );
}
