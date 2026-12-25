import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { Button } from '@ui/base/buttons/button';
import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import { ApiError } from '../../api/client';
import { getCalendarToken, issueCalendarToken, revokeCalendarToken } from '../../api/events';
import type { IssuedCalendarToken } from '../../api/eventTypes';
import { ProblemAlert } from '../../app/ProblemAlert';
import { CalendarSubscribe } from '../../components/CalendarSubscribe';
import { useConfirm } from '../../components/overlay/ConfirmDialog';
import { SecretReveal } from '../../components/SecretReveal';
import { Skeleton } from '../../components/Skeleton';
import { toast } from '../../components/toast';
import { formatDateTime } from '../../lib/dates';
import { eventKeys } from './queries';

export interface CalendarTokenSectionProps {
  /** Renders the section title (profile page); the planning modal has its own title. */
  withHeading?: boolean;
}

/** Personal tokenised ICS feed: issue, rotate (URL shown once) and revoke. */
export function CalendarTokenSection({ withHeading = true }: CalendarTokenSectionProps) {
  const { t, i18n } = useTranslation();
  const client = useQueryClient();
  const confirm = useConfirm();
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
      toast.success(t('calendarToken.revoked'));
    },
  });

  async function rotate() {
    if (
      await confirm({
        title: t('calendarToken.rotate'),
        description: t('calendarToken.rotateConfirm'),
      })
    )
      issue.mutate();
  }

  async function revokeFeed() {
    const ok = await confirm({
      title: t('calendarToken.revoke'),
      description: t('calendarToken.revokeConfirm'),
      destructive: true,
    });
    if (ok) revoke.mutate();
  }

  const info = query.data;
  return (
    <section
      className="flex flex-col gap-4"
      aria-labelledby={withHeading ? 'calendar' : undefined}
      data-ui
    >
      {withHeading && (
        <h2 id="calendar" tabIndex={-1} className="text-primary text-lg font-semibold">
          {t('calendarToken.title')}
        </h2>
      )}
      <p className="text-tertiary text-sm">{t('calendarToken.lead')}</p>
      {query.isPending && <Skeleton lines={2} />}
      {query.isError && <ProblemAlert error={query.error} onRetry={() => query.refetch()} />}
      {query.isSuccess && (
        <>
          <p role="status" className="text-primary text-sm font-medium">
            {info
              ? t('calendarToken.active', { date: formatDateTime(info.created_at, i18n.language) })
              : t('calendarToken.none')}
          </p>
          {issued && (
            <div className="ring-secondary flex flex-col gap-3 rounded-xl p-4 ring-1">
              <SecretReveal label={t('calendarToken.url')} value={issued.url} />
              <CalendarSubscribe url={issued.url} hideUrl />
            </div>
          )}
          <div className="flex flex-wrap gap-3">
            {info ? (
              <>
                <Button color="secondary" size="md" isLoading={issue.isPending} onPress={rotate}>
                  {t('calendarToken.rotate')}
                </Button>
                <Button
                  color="secondary-destructive"
                  size="md"
                  isLoading={revoke.isPending}
                  onPress={revokeFeed}
                >
                  {t('calendarToken.revoke')}
                </Button>
              </>
            ) : (
              <Button size="md" isLoading={issue.isPending} onPress={() => issue.mutate()}>
                {t('calendarToken.create')}
              </Button>
            )}
          </div>
          {issue.isError && <ProblemAlert error={issue.error} />}
          {revoke.isError && <ProblemAlert error={revoke.error} />}
        </>
      )}
    </section>
  );
}
