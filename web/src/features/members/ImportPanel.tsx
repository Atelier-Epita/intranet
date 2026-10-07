import { useMutation, useQueryClient } from '@tanstack/react-query';
import { type FormEvent, useId, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { importMembersCsv } from '../../api/members';
import type { ImportReport } from '../../api/memberTypes';
import { ProblemAlert } from '../../app/ProblemAlert';
import { InfoBubble } from '../../components/InfoBubble';
import { memberKeys } from './queries';

const MAX_BYTES = 1024 * 1024;
const COLUMNS = ['first_name', 'last_name', 'personal_email', 'phone', 'poles', 'site', 'status'];

/** CSV import: a dry run validates the whole file first, then the import runs. */
export function ImportPanel({ onClose }: { onClose: () => void }) {
  const { t } = useTranslation();
  const client = useQueryClient();
  const id = useId();
  const [file, setFile] = useState<File | null>(null);
  const [fileError, setFileError] = useState<string | null>(null);
  const [report, setReport] = useState<ImportReport | null>(null);

  const mutation = useMutation({
    mutationFn: ({ f, dryRun }: { f: File; dryRun: boolean }) => importMembersCsv(f, dryRun),
    onSuccess: (res) => {
      setReport(res);
      if (!res.dry_run) void client.invalidateQueries({ queryKey: memberKeys.lists() });
    },
  });

  function onFile(f: File | undefined) {
    setReport(null);
    setFile(f ?? null);
    setFileError(f && f.size > MAX_BYTES ? t('members.import.tooLarge') : null);
  }

  function onSubmit(e: FormEvent) {
    e.preventDefault();
    if (file && !fileError) mutation.mutate({ f: file, dryRun: true });
  }

  const errors = report?.errors ?? [];
  const canImport = report?.dry_run && errors.length === 0 && report.valid > 0;

  return (
    <section className="section" aria-labelledby={`${id}-title`}>
      <h2 id={`${id}-title`}>{t('members.import.title')}</h2>
      <InfoBubble label={t('members.import.formatLabel')}>
        <p>{t('members.import.formatIntro')}</p>
        <table className="table">
          <thead>
            <tr>
              <th scope="col">{t('members.import.column')}</th>
              <th scope="col">{t('members.import.required')}</th>
              <th scope="col">{t('members.import.format')}</th>
            </tr>
          </thead>
          <tbody>
            {COLUMNS.map((c) => (
              <tr key={c}>
                <td>
                  <code>{c}</code>
                </td>
                <td>{c.endsWith('_name') ? t('members.import.yes') : t('members.import.no')}</td>
                <td>{t(`members.import.columns.${c}` as 'members.import.columns.phone')}</td>
              </tr>
            ))}
          </tbody>
        </table>
        <p>{t('members.import.formatOutro')}</p>
      </InfoBubble>
      <form onSubmit={onSubmit}>
        <div className="field">
          <label htmlFor={`${id}-file`}>{t('members.import.file')}</label>
          <input
            id={`${id}-file`}
            type="file"
            accept=".csv,text/csv"
            required
            aria-invalid={fileError ? true : undefined}
            aria-describedby={fileError ? `${id}-file-error` : undefined}
            onChange={(e) => onFile(e.target.files?.[0])}
          />
          {fileError && (
            <span id={`${id}-file-error`} className="field-error">
              {fileError}
            </span>
          )}
        </div>
        <div className="actions">
          <button type="submit" className="button" disabled={!file || mutation.isPending}>
            {t('members.import.validate')}
          </button>
          {canImport && file && (
            <button
              type="button"
              className="button button-primary"
              disabled={mutation.isPending}
              onClick={() => mutation.mutate({ f: file, dryRun: false })}
            >
              {t('members.import.run', { count: report.valid })}
            </button>
          )}
          <button type="button" className="button" onClick={onClose}>
            {t('common.close')}
          </button>
        </div>
      </form>
      {mutation.isError && <ProblemAlert error={mutation.error} />}
      {report && <ImportResult report={report} />}
    </section>
  );
}

function ImportResult({ report }: { report: ImportReport }) {
  const { t } = useTranslation();
  const errors = [...(report.errors ?? [])].sort((a, b) => a.line - b.line);
  if (errors.length > 0) {
    return (
      <div className="alert" role="alert">
        <p>{t('members.import.invalid', { count: errors.length })}</p>
        <ul>
          {errors.map((e) => (
            <li key={`${e.line}-${e.column ?? ''}`}>
              {t('members.import.lineError', { line: e.line, column: e.column ?? '—' })}{' '}
              {t(`validation.${e.message}`, { defaultValue: e.message })}
            </li>
          ))}
        </ul>
      </div>
    );
  }
  if (report.dry_run) {
    return (
      <p className="success" role="status">
        {t('members.import.dryRunOk', { count: report.valid })}
      </p>
    );
  }
  const failed = (report.lines ?? []).filter((l) => l.error);
  return (
    <div className="success" role="status">
      <p>{t('members.import.done', { count: (report.lines ?? []).length - failed.length })}</p>
      {failed.length > 0 && (
        <ul>
          {failed.map((l) => (
            <li key={l.line}>
              {t('members.import.lineFailed', { line: l.line, error: l.error ?? '' })}
            </li>
          ))}
        </ul>
      )}
    </div>
  );
}
