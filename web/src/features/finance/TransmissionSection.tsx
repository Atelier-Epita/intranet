import { Button } from '@ui/base/buttons/button';
import { Send01 } from '@untitledui/icons';
import { useTranslation } from 'react-i18next';
import { transmitInvoice } from '../../api/eInvoicing';
import type { Invoice, TransmissionState } from '../../api/financeTypes';
import { useActionDialog } from '../../components/overlay/useActionDialog';
import { StatusBadge, type StatusTone } from '../../components/StatusBadge';
import { capable } from './access';
import { Lifecycle, PlatformReasons } from './Lifecycle';
import { PanelSection } from './ui';
import { useStoreDoc } from './useStoreDoc';

const TONES: Record<TransmissionState, StatusTone> = {
  not_configured: 'gray',
  manual: 'warning',
  pending: 'brand',
  sent: 'brand',
  accepted: 'success',
  rejected: 'error',
};

/** Follow-up of an issued invoice on the approved e-invoicing platform. */
export function TransmissionSection({ invoice }: { invoice: Invoice }) {
  const { t } = useTranslation();
  const store = useStoreDoc('invoices');
  const dialog = useActionDialog();
  const { transmission, regime } = invoice;
  if (!transmission) return null;
  const { state, reasons = [], events = [] } = transmission;
  const send = t('finance.eInvoicing.send');
  return (
    <PanelSection
      title={t('finance.eInvoicing.title')}
      actions={
        capable(invoice, 'transmit', false) && (
          <Button
            size="sm"
            color="secondary"
            iconLeading={Send01}
            onPress={() =>
              dialog.ask({
                title: send,
                description: t('finance.eInvoicing.sendConfirm'),
                confirmLabel: send,
                sensitive: true,
                success: t('finance.eInvoicing.queued'),
                run: async () => store(await transmitInvoice(invoice.id)),
              })
            }
          >
            {send}
          </Button>
        )
      }
    >
      <div className="flex flex-wrap items-center gap-3">
        <StatusBadge tone={TONES[state]}>{t(`finance.eInvoicing.states.${state}`)}</StatusBadge>
        {regime && (
          <span className="text-tertiary text-sm">{t(`finance.eInvoicing.regimes.${regime}`)}</span>
        )}
      </div>
      {state === 'rejected' && (
        <PlatformReasons title={t('finance.eInvoicing.rejected')} reasons={reasons} />
      )}
      <Lifecycle events={events} />
      {dialog.element}
    </PanelSection>
  );
}
