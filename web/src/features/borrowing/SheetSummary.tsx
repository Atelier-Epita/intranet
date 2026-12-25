import { Link } from '@tanstack/react-router';
import { useTranslation } from 'react-i18next';
import type { Sheet } from '../../api/borrowingTypes';
import { DetailList } from '../../components/DetailList';
import { formatDateTime } from '../../lib/dates';
import { ResourceLink } from '../hovercard/HoverCard';
import { PanelSection } from './PanelSection';
import { BorrowingOverlays } from './queries';

const LINK = 'font-medium text-brand-secondary underline-offset-2 hover:underline';

/** Borrower, return date, site, purpose and project of a sheet. */
export function SheetSummary({ sheet }: { sheet: Sheet }) {
  const { t, i18n } = useTranslation();
  const lang = i18n.language;
  const { borrower } = sheet;
  const person =
    borrower.kind === 'external' && borrower.person_id && !borrower.erased
      ? borrower.person_id
      : null;
  return (
    <DetailList
      rows={[
        [
          t('borrowing.fields.borrower'),
          <span key="b">
            {person ? (
              <Link
                to="/app/borrowing/people"
                search={{ panel: BorrowingOverlays.person, id: person }}
                className={LINK}
              >
                {borrower.display_name}
              </Link>
            ) : (
              borrower.display_name
            )}{' '}
            <span className="text-tertiary font-normal">
              ({t(`borrowing.kinds.${borrower.kind}`)})
            </span>
          </span>,
        ],
        [t('borrowing.fields.due'), formatDateTime(sheet.due_at, lang)],
        [t('inventory.fields.site'), sheet.site_id],
        [t('borrowing.fields.purpose'), sheet.purpose],
        [
          t('borrowing.fields.project'),
          sheet.project_id ? (
            <ResourceLink key="project" kind="project" id={sheet.project_id} />
          ) : undefined,
        ],
      ]}
    />
  );
}

/** Items of a sheet, with the date of those already returned. */
export function SheetLines({ sheet }: { sheet: Sheet }) {
  const { t, i18n } = useTranslation();
  const lang = i18n.language;
  return (
    <PanelSection title={t('borrowing.sheet.lines', { count: sheet.lines.length })}>
      <ul className="divide-secondary ring-secondary divide-y overflow-hidden rounded-xl ring-1">
        {sheet.lines.map((line) => (
          <li
            key={line.item_id}
            className="flex flex-wrap items-center gap-x-3 gap-y-1 px-3 py-2.5 text-sm"
          >
            <ResourceLink
              kind="item"
              id={line.item_id}
              className={`${LINK} min-w-0 flex-1 truncate`}
            >
              {line.name}
            </ResourceLink>
            {line.short_code && <code className="text-tertiary text-xs">{line.short_code}</code>}
            {line.returned_at && (
              <span className="text-success-primary w-full text-xs sm:w-auto">
                {t('borrowing.sheet.returnedAt', {
                  date: formatDateTime(line.returned_at, lang),
                })}
              </span>
            )}
          </li>
        ))}
      </ul>
    </PanelSection>
  );
}
