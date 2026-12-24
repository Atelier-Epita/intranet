import { useMutation } from '@tanstack/react-query';
import { Button } from '@ui/base/buttons/button';
import { cx } from '@ui/utils/cx';
import { Download01 } from '@untitledui/icons';
import type { ReactNode } from 'react';
import { useTranslation } from 'react-i18next';
import type { Download } from '../../api/client';
import type { Invoice } from '../../api/financeTypes';
import { ProblemAlert } from '../../app/ProblemAlert';
import { StatusBadge } from '../../components/StatusBadge';
import { saveDownload } from '../../lib/download';
import { formatMoney } from '../../lib/money';
import { provisionalCover, receivedTone, statusTone } from './queries';

/** Amount in euro cents, formatted for the current language. */
export function Money({ cents }: { cents: number | undefined }) {
  const { i18n } = useTranslation();
  return <span className="tabular-nums">{formatMoney(cents ?? 0, i18n.language)}</span>;
}

export type StatusKind =
  | 'quote'
  | 'invoice'
  | 'purchase'
  | 'expense'
  | 'received'
  | 'match'
  | 'connection';

/** Translated, coloured status pill of a finance document. */
export function FinanceStatus({ kind, status }: { kind: StatusKind; status: string }) {
  const { t } = useTranslation();
  return (
    <StatusBadge tone={kind === 'received' ? receivedTone(status) : statusTone(status)}>
      {t(`finance.statuses.${kind}.${status}` as 'finance.statuses.quote.draft', {
        defaultValue: status,
      })}
    </StatusBadge>
  );
}

/** Invoice status: orange when the payment is only matched provisionally and still to confirm. */
export function InvoiceStatus({ invoice }: { invoice: Invoice }) {
  const { t } = useTranslation();
  const cover = provisionalCover(invoice);
  if (!cover) return <FinanceStatus kind="invoice" status={invoice.status} />;
  return (
    <StatusBadge tone="warning">{t(`finance.statuses.invoice.provisional_${cover}`)}</StatusBadge>
  );
}

/** Warning callout (irreversible effects, consent expiry…). */
export function Callout({
  tone = 'warning',
  children,
}: {
  tone?: 'warning' | 'error' | 'success';
  children: ReactNode;
}) {
  const tones = {
    warning: 'bg-warning-primary text-warning-primary ring-warning-secondary',
    error: 'bg-error-primary text-error-primary ring-error_subtle',
    success: 'bg-success-primary text-success-primary ring-secondary',
  };
  return (
    <div className={cx('rounded-lg px-3 py-2 text-sm ring-1', tones[tone])} data-ui>
      {children}
    </div>
  );
}

/** Button downloading a file through the API (PDF, XML, FEC…). */
export function DownloadButton({
  label,
  fetch,
  color = 'secondary',
}: {
  label: string;
  fetch: () => Promise<Download>;
  color?: 'primary' | 'secondary';
}) {
  const mutation = useMutation({ mutationFn: fetch, onSuccess: saveDownload });
  return (
    <span className="flex flex-col gap-2">
      <Button
        color={color}
        size="sm"
        iconLeading={Download01}
        isLoading={mutation.isPending}
        showTextWhileLoading
        onPress={() => mutation.mutate()}
      >
        {label}
      </Button>
      {mutation.isError && <ProblemAlert error={mutation.error} />}
    </span>
  );
}

export { FileButton } from '../../components/FileButton';

/** Row of a DetailList; falsy values are skipped. */
export type DetailItem = { label: string; value: ReactNode } | false | null | undefined | '';

/** Label / value rows of a details section. */
export function DetailList({ items }: { items: readonly DetailItem[] }) {
  return (
    <div className="@container" data-ui>
      <dl className="grid @4xl:grid-cols-4 @xl:grid-cols-3 @xs:grid-cols-2 gap-x-6 gap-y-3">
        {items.map((item) =>
          item ? (
            <div key={item.label} className="min-w-0">
              <dt className="text-sm text-tertiary">{item.label}</dt>
              <dd className="mt-0.5 break-words text-primary text-sm max-sm:text-md">
                {item.value}
              </dd>
            </div>
          ) : null,
        )}
      </dl>
    </div>
  );
}

export { ActionRow, PanelSection } from '../../components/PanelSection';
