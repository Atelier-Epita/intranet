import { AlertCircle, CheckCircle } from '@untitledui/icons';
import type { ReactNode } from 'react';
import { useTranslation } from 'react-i18next';
import type { ImportReport } from '../../api/memberTypes';

function Box({ tone, children }: { tone: 'error' | 'success'; children: ReactNode }) {
  const Icon = tone === 'error' ? AlertCircle : CheckCircle;
  return (
    <div
      role={tone === 'error' ? 'alert' : 'status'}
      className={
        tone === 'error'
          ? 'bg-error-primary ring-error_subtle flex gap-3 rounded-xl p-4 text-sm ring-1'
          : 'bg-success-primary ring-success_subtle flex gap-3 rounded-xl p-4 text-sm ring-1'
      }
    >
      <Icon
        aria-hidden="true"
        className={
          tone === 'error'
            ? 'text-fg-error-primary size-5 shrink-0'
            : 'text-fg-success-primary size-5 shrink-0'
        }
      />
      <div className="text-primary min-w-0 flex-1">{children}</div>
    </div>
  );
}

/** Dry-run or import report: per-line errors, ready count or imported count. */
export function ImportResult({ report }: { report: ImportReport }) {
  const { t } = useTranslation();
  const errors = [...(report.errors ?? [])].sort((a, b) => a.line - b.line);
  if (errors.length > 0) {
    return (
      <Box tone="error">
        <p className="font-semibold">{t('members.import.invalid', { count: errors.length })}</p>
        <ul className="mt-2 max-h-60 list-disc overflow-y-auto pl-5">
          {errors.map((e) => (
            <li key={`${e.line}-${e.column ?? ''}`}>
              {t('members.import.lineError', { line: e.line, column: e.column ?? '—' })}{' '}
              {t(`validation.${e.message}` as 'validation.invalid', { defaultValue: e.message })}
            </li>
          ))}
        </ul>
      </Box>
    );
  }
  if (report.dry_run) {
    return (
      <Box tone="success">
        <p className="font-semibold">{t('members.import.dryRunOk', { count: report.valid })}</p>
      </Box>
    );
  }
  const lines = report.lines ?? [];
  const failed = lines.filter((l) => l.error);
  return (
    <Box tone={failed.length > 0 ? 'error' : 'success'}>
      <p className="font-semibold">
        {t('members.import.done', { count: lines.length - failed.length })}
      </p>
      {failed.length > 0 && (
        <ul className="mt-2 list-disc pl-5">
          {failed.map((l) => (
            <li key={l.line}>
              {t('members.import.lineFailed', { line: l.line, error: l.error ?? '' })}
            </li>
          ))}
        </ul>
      )}
    </Box>
  );
}
