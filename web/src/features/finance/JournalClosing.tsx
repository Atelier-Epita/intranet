import { useQuery } from '@tanstack/react-query';
import { Button } from '@ui/base/buttons/button';
import { Lock01 } from '@untitledui/icons';
import { useTranslation } from 'react-i18next';
import { closeFiscalYear, getJournalClosing } from '../../api/financeOps';
import { useSession } from '../../app/SessionContext';
import { useActionDialog } from '../../components/overlay/useActionDialog';
import { StatusBadge } from '../../components/StatusBadge';
import { formatDate } from '../../lib/dates';
import { Permissions } from '../../lib/permissions';
import { financeKeys } from './queries';
import { Callout } from './ui';

/** State of a fiscal year, and its closing once it has ended (irreversible). */
export function JournalClosing({ site, year }: { site: string; year: number }) {
  const { t, i18n } = useTranslation();
  const { can } = useSession();
  const dialog = useActionDialog();
  const closing = useQuery({
    queryKey: [...financeKeys.list('journal-closing'), site, year],
    queryFn: ({ signal }) => getJournalClosing(site, year, signal),
  });
  const label = t('finance.accounting.close', { year });
  if (closing.data?.closed_at) {
    return (
      <StatusBadge tone="gray">
        {t('finance.accounting.closedOn', {
          date: formatDate(closing.data.closed_at, i18n.language),
        })}
      </StatusBadge>
    );
  }
  if (!closing.data?.closable || !can(Permissions.journalClose)) return null;
  return (
    <>
      <Button
        color="secondary"
        size="sm"
        iconLeading={Lock01}
        onPress={() =>
          dialog.ask({
            title: label,
            description: <Callout>{t('finance.accounting.closeWarning')}</Callout>,
            confirmLabel: label,
            destructive: true,
            sensitive: true,
            success: t('finance.accounting.closed'),
            run: () => closeFiscalYear(site, year),
            invalidate: financeKeys.list('journal-closing'),
          })
        }
      >
        {label}
      </Button>
      {dialog.element}
    </>
  );
}
