import { useQuery } from '@tanstack/react-query';
import { Button } from '@ui/base/buttons/button';
import { Edit01 } from '@untitledui/icons';
import { useTranslation } from 'react-i18next';
import { getFinanceSettings } from '../../api/finance';
import { ACCOUNT_KEYS, type FinanceSettings, JOURNAL_KEYS } from '../../api/financeOpsTypes';
import { QueryState } from '../../app/QueryState';
import { useSession } from '../../app/SessionContext';
import { Card } from '../../components/Card';
import { useRouteOverlay } from '../../components/overlay/useRouteOverlay';
import { PageHeader } from '../../components/PageHeader';
import { SensitiveNotice } from '../../components/SensitiveNotice';
import { Permissions } from '../../lib/permissions';
import { PlatformCard } from './PlatformCard';
import { QuoteTemplates } from './QuoteTemplates';
import { financeKeys } from './queries';
import { SettingsFormModal } from './SettingsFormModal';
import { DetailList } from './ui';

/** Finance settings overview, edited in a modal (sensitive), and the quote templates. */
export function SettingsPage() {
  const { t } = useTranslation();
  const { can } = useSession();
  const canEdit = can(Permissions.organizationUpdate);
  const modal = useRouteOverlay('settings');
  const query = useQuery({
    queryKey: financeKeys.settings(),
    queryFn: ({ signal }) => getFinanceSettings(signal),
    enabled: canEdit,
  });
  return (
    <section aria-labelledby="fin-settings-title" className="flex flex-col gap-6" data-ui>
      <PageHeader
        className="mb-0"
        titleId="fin-settings-title"
        title={t('finance.sections.settings')}
        actions={
          query.data && (
            <Button iconLeading={Edit01} size="md" onPress={() => modal.open()}>
              {t('common.edit')}
            </Button>
          )
        }
      />
      {canEdit && (
        <>
          <SensitiveNotice />
          <QueryState query={query} lines={8}>
            {(s) => (
              <>
                <SettingsSummary settings={s} />
                {modal.isOpen && (
                  <SettingsFormModal key={s.updated_at ?? ''} initial={s} onClose={modal.close} />
                )}
              </>
            )}
          </QueryState>
        </>
      )}
      {can(Permissions.templateManage) && <QuoteTemplates />}
    </section>
  );
}

function SettingsSummary({ settings: s }: { settings: FinanceSettings }) {
  const { t } = useTranslation();
  const none = t('finance.notSet');
  return (
    <div className="grid gap-4 @2xl:grid-cols-2">
      <Card title={t('finance.settings.invoicing')} titleAs="h2">
        <DetailList
          items={[
            { label: t('finance.settings.vat_number'), value: s.vat_number || none },
            {
              label: t('finance.settings.electronic_address'),
              value: s.electronic_address || none,
            },
            { label: t('finance.settings.iban'), value: s.iban || none },
            { label: t('finance.settings.bic'), value: s.bic || none },
            {
              label: t('finance.settings.payment_terms_days'),
              value: s.payment_terms_days ?? none,
            },
            {
              label: t('finance.settings.fiscal_year_start_month'),
              value: s.fiscal_year_start_month ?? none,
            },
            {
              label: t('finance.settings.vat_on_debits'),
              value: t(s.vat_on_debits ? 'finance.yes' : 'finance.no'),
            },
            { label: t('finance.settings.late_penalty'), value: s.late_penalty || none },
          ]}
        />
      </Card>
      <Card title={t('finance.settings.accounts')} titleAs="h2">
        <DetailList
          items={[
            ...ACCOUNT_KEYS.map((k) => ({
              label: t(`finance.settings.accountKeys.${k}`),
              value: <code>{s.accounts?.[k] || '—'}</code>,
            })),
            ...JOURNAL_KEYS.map((k) => ({
              label: `${t('finance.settings.journal')} · ${t(`finance.settings.journalKeys.${k}`)}`,
              value: <code>{s.journals?.[k] || '—'}</code>,
            })),
          ]}
        />
      </Card>
      <PlatformCard />
    </div>
  );
}
