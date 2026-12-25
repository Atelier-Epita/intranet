import { useMutation, useQuery } from '@tanstack/react-query';
import { Button } from '@ui/base/buttons/button';
import { useTranslation } from 'react-i18next';
import { checkInvoice, type InvoiceCheck, type InvoiceChecks } from '../../api/eInvoicing';
import { issueInvoice } from '../../api/finance';
import type { Invoice } from '../../api/financeTypes';
import { ProblemAlert } from '../../app/ProblemAlert';
import { QueryState } from '../../app/QueryState';
import { useStepUpRetry } from '../../app/stepUp';
import { AppModal } from '../../components/overlay/AppModal';
import { toast } from '../../components/toast';
import { financeKeys } from './queries';
import { Callout } from './ui';
import { useStoreDoc } from './useStoreDoc';

/** Confirmation of the issuing (sensitive), with what is missing on the draft. */
export function IssueInvoiceModal({
  invoice,
  title,
  onClose,
}: {
  invoice: Invoice;
  title: string;
  onClose: () => void;
}) {
  const { t } = useTranslation();
  const store = useStoreDoc('invoices');
  const retry = useStepUpRetry();
  const checks = useQuery({
    queryKey: [...financeKeys.detail('invoices', invoice.id), 'checks'],
    queryFn: ({ signal }) => checkInvoice(invoice.id, signal),
    gcTime: 0,
    retry: false,
  });
  const issue = useMutation({
    mutationFn: () => retry(() => issueInvoice(invoice.id, invoice.version)),
    onSuccess: (issued) => {
      toast.success(t('finance.invoices.issued'));
      onClose();
      void store(issued);
    },
  });
  const blocked = checks.data?.checks.some((c) => c.severity === 'error');
  return (
    <AppModal
      onClose={() => !issue.isPending && onClose()}
      title={title}
      size="md"
      footer={
        <>
          <Button color="secondary" size="md" onPress={onClose} isDisabled={issue.isPending}>
            {t('ui.form.cancel')}
          </Button>
          <Button
            size="md"
            isDisabled={checks.isPending || blocked}
            isLoading={issue.isPending}
            showTextWhileLoading
            onPress={() => issue.mutate()}
          >
            {title}
          </Button>
        </>
      }
    >
      <div className="flex flex-col gap-4">
        <QueryState query={checks} lines={3}>
          {(report) => <Report report={report} />}
        </QueryState>
        <Callout>{t('finance.invoices.issueWarning')}</Callout>
        {issue.isError && <ProblemAlert error={issue.error} />}
      </div>
    </AppModal>
  );
}

function Report({ report }: { report: InvoiceChecks }) {
  const { t } = useTranslation();
  const errors = report.checks.filter((c) => c.severity === 'error');
  const warnings = report.checks.filter((c) => c.severity === 'warning');
  return (
    <>
      {errors.length > 0 && (
        <Callout tone="error">
          <CheckList title={t('finance.eInvoicing.errors')} checks={errors} />
        </Callout>
      )}
      {warnings.length > 0 && (
        <Callout>
          <CheckList title={t('finance.eInvoicing.warnings')} checks={warnings} />
        </Callout>
      )}
      {report.checks.length === 0 && (
        <Callout tone="success">{t('finance.eInvoicing.complete')}</Callout>
      )}
      {report.regime && (
        <p className="text-tertiary text-sm">
          {t(`finance.eInvoicing.regimes.${report.regime}`)}{' '}
          {report.platform && t('finance.eInvoicing.willSend')}
        </p>
      )}
    </>
  );
}

function CheckList({ title, checks }: { title: string; checks: InvoiceCheck[] }) {
  const { t } = useTranslation();
  return (
    <>
      <p className="font-semibold">{title}</p>
      <ul className="mt-1 list-disc pl-5">
        {checks.map(({ code }) => (
          <li key={code}>
            {t(`finance.eInvoicing.checks.${code}` as 'finance.eInvoicing.checks.customer', {
              defaultValue: code,
            })}
          </li>
        ))}
      </ul>
    </>
  );
}
