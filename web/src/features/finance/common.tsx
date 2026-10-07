import { useMutation } from '@tanstack/react-query';
import { useId } from 'react';
import { useTranslation } from 'react-i18next';
import type { Download } from '../../api/client';
import { ProblemAlert } from '../../app/ProblemAlert';
import { saveDownload } from '../../lib/download';
import { formatMoney } from '../../lib/money';
import { useSites } from '../members/queries';
import { statusClass } from './queries';

/** Amount in euro cents, formatted for the current language. */
export function Money({ cents }: { cents: number | undefined }) {
  const { i18n } = useTranslation();
  return <>{formatMoney(cents ?? 0, i18n.language)}</>;
}

export type StatusKind = 'quote' | 'invoice' | 'purchase' | 'expense' | 'match' | 'connection';

/** Translated status badge. */
export function StatusBadge({ kind, status }: { kind: StatusKind; status: string }) {
  const { t } = useTranslation();
  return (
    <span className={statusClass(status)}>
      {t(`finance.statuses.${kind}.${status}` as 'finance.statuses.quote.brouillon', {
        defaultValue: status,
      })}
    </span>
  );
}

export interface SiteSelectProps {
  value: string;
  onChange: (site: string) => void;
  /** Label of the empty option; no empty option when omitted. */
  emptyLabel?: string;
  label?: string;
  required?: boolean;
  error?: string;
}

/** Site selector (sites from the organisation settings). */
export function SiteSelect({
  value,
  onChange,
  emptyLabel,
  label,
  required,
  error,
}: SiteSelectProps) {
  const { t } = useTranslation();
  const sites = useSites();
  const id = useId();
  return (
    <div className="field">
      <label htmlFor={id}>
        {label ?? t('finance.fields.site')}
        {required && <span aria-hidden="true"> *</span>}
      </label>
      <select
        id={id}
        className="input"
        value={value}
        aria-invalid={error ? true : undefined}
        onChange={(e) => onChange(e.target.value)}
      >
        {(emptyLabel !== undefined || !value) && <option value="">{emptyLabel ?? '—'}</option>}
        {sites.data?.map((s) => (
          <option key={s.id} value={s.id}>
            {s.name}
          </option>
        ))}
      </select>
      {error && (
        <span className="field-error">
          {t(`validation.${error}` as 'validation.invalid', {
            defaultValue: t('validation.invalid'),
          })}
        </span>
      )}
    </div>
  );
}

/** Button downloading a file through the API (PDF, XML, FEC…). */
export function DownloadButton({
  label,
  fetch,
  className = 'button',
}: {
  label: string;
  fetch: () => Promise<Download>;
  className?: string;
}) {
  const { t } = useTranslation();
  const mutation = useMutation({ mutationFn: fetch, onSuccess: saveDownload });
  return (
    <span>
      <button
        type="button"
        className={className}
        disabled={mutation.isPending}
        onClick={() => mutation.mutate()}
      >
        {label}
      </button>
      {mutation.isPending && (
        <span role="status" className="muted hint">
          {' '}
          {t('common.loading')}
        </span>
      )}
      {mutation.isError && <ProblemAlert error={mutation.error} />}
    </span>
  );
}

/** Notice displayed next to sensitive actions (passkey step-up may be requested). */
export function SensitiveHint() {
  const { t } = useTranslation();
  return <p className="muted hint">{t('finance.sensitiveHint')}</p>;
}
