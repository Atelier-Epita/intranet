import { useQuery } from '@tanstack/react-query';
import { Link } from '@tanstack/react-router';
import { SwitchHorizontal01 } from '@untitledui/icons';
import { useTranslation } from 'react-i18next';
import { listSheets } from '../../api/borrowing';
import { StatusBadge } from '../../components/StatusBadge';
import { formatDateTime } from '../../lib/dates';
import { borrowingKeys } from '../borrowing/queries';
import { rowLink, Widget, WidgetList, WidgetRow } from './Widget';

const DUE_SOON_MS = 2 * 24 * 3600_000;

/** The user's checked-out sheets, overdue and due-soon ones flagged. */
export function BorrowingsWidget() {
  const { t, i18n } = useTranslation();
  const filters = { mine: true, status: 'checked_out' as const, limit: 5 };
  const query = useQuery({
    queryKey: [...borrowingKeys.all, 'dashboard', filters],
    queryFn: ({ signal }) => listSheets(filters, signal),
  });
  const now = Date.now();
  return (
    <Widget
      title={t('dashboard.borrowings.title')}
      icon={SwitchHorizontal01}
      more={{ to: '/app/borrowing' }}
      query={query}
      empty={t('dashboard.borrowings.empty')}
      isEmpty={(page) => page.items.length === 0}
    >
      {(page) => (
        <WidgetList>
          {page.items.map((sheet) => {
            const dueSoon = !sheet.overdue && Date.parse(sheet.due_at) - now < DUE_SOON_MS;
            return (
              <WidgetRow
                key={sheet.id}
                title={
                  <Link
                    to="/app/borrowing"
                    search={{ panel: 'sheet', id: sheet.id }}
                    className={rowLink}
                  >
                    {sheet.purpose ||
                      t('dashboard.borrowings.items', { count: sheet.lines.length })}
                  </Link>
                }
                meta={t('dashboard.borrowings.due', {
                  date: formatDateTime(sheet.due_at, i18n.language),
                })}
                aside={
                  sheet.overdue ? (
                    <StatusBadge tone="error">{t('dashboard.borrowings.overdue')}</StatusBadge>
                  ) : dueSoon ? (
                    <StatusBadge tone="warning">{t('dashboard.borrowings.dueSoon')}</StatusBadge>
                  ) : null
                }
              />
            );
          })}
        </WidgetList>
      )}
    </Widget>
  );
}
