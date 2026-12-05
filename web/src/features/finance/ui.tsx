import { useMutation } from '@tanstack/react-query';
import { Button } from '@ui/base/buttons/button';
import { cx } from '@ui/utils/cx';
import { Download01, File04, ShieldTick } from '@untitledui/icons';
import type { ReactNode } from 'react';
import { useTranslation } from 'react-i18next';
import type { Download } from '../../api/client';
import { fileUrl } from '../../api/files';
import type { Invoice } from '../../api/financeTypes';
import { ProblemAlert } from '../../app/ProblemAlert';
import { SelectField } from '../../components/form/fields';
import { StatusBadge } from '../../components/StatusBadge';
import { saveDownload } from '../../lib/download';
import { formatMoney } from '../../lib/money';
import { useSiteDefault } from '../common/useSiteDefault';
import { useSites } from '../members/queries';
import { provisionalCover, statusTone } from './queries';

/** Value of the "all" option of the filter selects. */
export const ALL = 'all';

/** Amount in euro cents, formatted for the current language. */
export function Money({ cents }: { cents: number | undefined }) {
  const { i18n } = useTranslation();
  return <span className="tabular-nums">{formatMoney(cents ?? 0, i18n.language)}</span>;
}

export type StatusKind = 'quote' | 'invoice' | 'purchase' | 'expense' | 'match' | 'connection';

/** Translated, coloured status pill of a finance document. */
export function FinanceStatus({ kind, status }: { kind: StatusKind; status: string }) {
  const { t } = useTranslation();
  return (
    <StatusBadge tone={statusTone(status)}>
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

/** Notice next to sensitive actions (a passkey step-up may be requested). */
export function SensitiveNotice({ children }: { children?: ReactNode }) {
  const { t } = useTranslation();
  return (
    <p
      className="flex items-start gap-2 rounded-lg bg-secondary px-3 py-2 text-sm text-tertiary ring-1 ring-secondary"
      role="note"
      data-ui
    >
      <ShieldTick className="mt-0.5 size-4 shrink-0 text-fg-brand-primary" aria-hidden="true" />
      <span>{children ?? t('finance.sensitiveHint')}</span>
    </p>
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

/** Opens a stored file through a short-lived presigned URL. */
export function FileButton({ id, label }: { id: string; label: string }) {
  const open = useMutation({
    mutationFn: () => fileUrl(id),
    onSuccess: ({ url }) => {
      window.open(url, '_blank', 'noopener');
    },
  });
  return (
    <span className="flex flex-col gap-2">
      <Button
        color="secondary"
        size="sm"
        iconLeading={File04}
        isLoading={open.isPending}
        showTextWhileLoading
        onPress={() => open.mutate()}
      >
        {label}
      </Button>
      {open.isError && <ProblemAlert error={open.error} />}
    </span>
  );
}

/** Name of a site, falling back to its id. */
export function useSiteName(): (id: string) => string {
  const sites = useSites();
  return (id) => sites.data?.find((s) => s.id === id)?.name ?? id;
}

export interface SiteFieldProps {
  defaultToMember?: boolean;
  value: string;
  onChange: (site: string) => void;
  /** Adds an "all sites" option (filters). */
  withAll?: boolean;
  label?: string;
  isRequired?: boolean;
  error?: string;
}

/** Site select (sites from the organisation settings). */
export function SiteField({
  value,
  onChange,
  withAll,
  label,
  isRequired,
  error,
  defaultToMember = false,
}: SiteFieldProps) {
  const { t } = useTranslation();
  const sites = useSites();
  const change = useSiteDefault(value, onChange, sites.data, defaultToMember && !withAll);
  const options = [
    ...(withAll ? [{ id: ALL, label: t('finance.allSites') }] : []),
    ...(sites.data ?? []).map((s) => ({ id: s.id, label: s.name })),
  ];
  return (
    <SelectField
      label={label ?? t('finance.fields.site')}
      options={options}
      value={withAll ? value || ALL : value}
      onChange={(v) => change(v === ALL ? '' : v)}
      isRequired={isRequired}
      error={error}
    />
  );
}

/** Row of a DetailList; falsy values are skipped. */
export type DetailItem = { label: string; value: ReactNode } | false | null | undefined | '';

/** Label / value rows of a details section. */
export function DetailList({ items }: { items: readonly DetailItem[] }) {
  return (
    <dl className="grid gap-x-6 gap-y-3 sm:grid-cols-2" data-ui>
      {items.map((item) =>
        item ? (
          <div key={item.label} className="min-w-0">
            <dt className="text-sm text-tertiary">{item.label}</dt>
            <dd className="mt-0.5 break-words text-primary text-sm">{item.value}</dd>
          </div>
        ) : null,
      )}
    </dl>
  );
}

/** Titled block of a slide-out. */
export function PanelSection({
  title,
  actions,
  children,
  level: Heading = 'h3',
}: {
  title: string;
  actions?: ReactNode;
  children: ReactNode;
  level?: 'h2' | 'h3';
}) {
  return (
    <section className="flex flex-col gap-3" aria-label={title} data-ui>
      <div className="flex flex-wrap items-center justify-between gap-2">
        <Heading className="font-semibold text-md text-primary">{title}</Heading>
        {actions && <div className="flex flex-wrap gap-2">{actions}</div>}
      </div>
      {children}
    </section>
  );
}

/** Wrapping row of action buttons. */
export function ActionRow({ children }: { children: ReactNode }) {
  return <div className="flex flex-wrap items-start gap-2">{children}</div>;
}
