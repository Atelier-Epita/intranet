import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { Button } from '@ui/base/buttons/button';
import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import { listPurchases } from '../../api/financeOps';
import { getOrder } from '../../api/sales';
import {
  getOrderMargin,
  getOrderTrace,
  linkPurchase,
  listPurchaseLinks,
  refreshPurchaseLink,
  unlinkPurchase,
} from '../../api/salesFollow';
import type { OrderMargin, PurchaseLink } from '../../api/salesProductionTypes';
import { ProblemAlert } from '../../app/ProblemAlert';
import { QueryState } from '../../app/QueryState';
import { useSession } from '../../app/SessionContext';
import { DetailList } from '../../components/DetailList';
import { SelectField, TextInput } from '../../components/form/fields';
import { AppSlideout } from '../../components/overlay/AppSlideout';
import { useRouteOverlay } from '../../components/overlay/useRouteOverlay';
import { ActionRow, PanelSection } from '../../components/PanelSection';
import { formatMoney, formatRate } from '../../lib/money';
import { Permissions as P } from '../../lib/permissions';
import { salesKeys } from './access';

const WHOLE = 'order';

/** Purchases, trace and margin of an order (`?panel=purchases`), for `sales.dashboard.read`. */
export function PurchasesPanel({ order }: { order: string }) {
  const { t } = useTranslation();
  const panel = useRouteOverlay('purchases', { param: 'panel' });
  return (
    <AppSlideout
      isOpen={panel.isOpen}
      onOpenChange={panel.onOpenChange}
      size="lg"
      title={t('sales.purchases.title')}
      description={t('sales.purchases.description')}
    >
      {panel.isOpen && <PurchasesBody order={order} />}
    </AppSlideout>
  );
}

function Margin({ m, lang }: { m: OrderMargin; lang: string }) {
  const { t } = useTranslation();
  return (
    <DetailList
      items={[
        { label: t('sales.purchases.revenue'), value: formatMoney(m.revenue_cents, lang) },
        { label: t('sales.purchases.cost'), value: formatMoney(m.purchases_cents, lang) },
        {
          label: t('sales.purchases.margin'),
          value: `${formatMoney(m.margin_cents, lang)} (${formatRate(m.margin_bp, lang)})`,
        },
        {
          label: t('sales.purchases.rework'),
          value: t('sales.purchases.reworkValue', {
            failed: m.failed_units,
            units: m.units,
            rate: formatRate(m.rework_bp, lang),
          }),
        },
        ...(m.pending > 0
          ? [{ label: t('sales.purchases.pending'), value: String(m.pending) }]
          : []),
      ]}
    />
  );
}

function PurchasesBody({ order }: { order: string }) {
  const { t, i18n } = useTranslation();
  const { can } = useSession();
  const client = useQueryClient();
  const canLink = can(P.salesOrderUpdate);
  const margin = useQuery({
    queryKey: salesKeys.margin(order),
    queryFn: ({ signal }) => getOrderMargin(order, signal),
  });
  const trace = useQuery({
    queryKey: salesKeys.trace(order),
    queryFn: ({ signal }) => getOrderTrace(order, signal),
  });
  const links = useQuery({
    queryKey: salesKeys.links(order),
    queryFn: ({ signal }) => listPurchaseLinks(order, signal),
  });
  const refresh = () => {
    for (const key of [salesKeys.margin(order), salesKeys.trace(order), salesKeys.links(order)]) {
      void client.invalidateQueries({ queryKey: key });
    }
  };
  const reload = useMutation({
    mutationFn: (l: PurchaseLink) => refreshPurchaseLink(order, l.id),
    onSuccess: refresh,
  });
  const unlink = useMutation({
    mutationFn: (l: PurchaseLink) => unlinkPurchase(order, l.id),
    onSuccess: refresh,
  });
  return (
    <div className="flex flex-col gap-6">
      <PanelSection title={t('sales.purchases.marginTitle')}>
        <QueryState query={margin} lines={4}>
          {(m) => <Margin m={m} lang={i18n.language} />}
        </QueryState>
      </PanelSection>
      <PanelSection title={t('sales.purchases.traceTitle')}>
        <QueryState query={trace} lines={4}>
          {(tr) => (
            <ul className="flex flex-col gap-3">
              {tr.lines.map((l) => (
                <li key={l.line_id} className="rounded-lg border border-secondary p-3 text-sm">
                  <p className="font-medium">{l.description}</p>
                  <p className="text-secondary">
                    {t('sales.purchases.lineSummary', {
                      items: l.items.length,
                      failed: l.failed,
                      cost: formatMoney(
                        l.purchases.reduce(
                          (n, p) => n + (p.kind === 'purchase' ? p.amount_cents : 0),
                          0,
                        ),
                        i18n.language,
                      ),
                    })}
                  </p>
                  {l.items
                    .filter((i) => i.status === 'failed')
                    .map((i) => (
                      <p key={i.id} className="text-tertiary">
                        {i.code} — {i.failure_reason}
                      </p>
                    ))}
                </li>
              ))}
              {tr.documents.length > 0 && (
                <li className="text-secondary text-sm">
                  {t('sales.purchases.documents', {
                    list: tr.documents.map((d) => d.number ?? d.kind).join(', '),
                  })}
                </li>
              )}
            </ul>
          )}
        </QueryState>
      </PanelSection>
      <PanelSection title={t('sales.purchases.linked')}>
        <QueryState query={links} lines={3}>
          {(list) =>
            list.length === 0 ? (
              <p className="text-sm text-tertiary">{t('sales.purchases.empty')}</p>
            ) : (
              <ul className="flex flex-col gap-2">
                {list.map((l) => (
                  <li
                    key={l.id}
                    className="flex flex-col gap-2 rounded-lg border border-secondary p-3 text-sm"
                  >
                    <span className="font-medium">
                      {l.kind === 'purchase' ? (l.title ?? l.ref_id) : t('sales.purchases.need')}
                    </span>
                    <span className="text-secondary">
                      {l.kind === 'purchase'
                        ? `${formatMoney(l.amount_cents, i18n.language)} · ${l.status ?? ''}`
                        : t('sales.purchases.needHint')}
                      {l.note ? ` · ${l.note}` : ''}
                    </span>
                    {canLink && (
                      <ActionRow>
                        {l.kind === 'purchase' && (
                          <Button size="sm" color="secondary" onPress={() => reload.mutate(l)}>
                            {t('sales.purchases.refresh')}
                          </Button>
                        )}
                        <Button
                          size="sm"
                          color="tertiary-destructive"
                          onPress={() => unlink.mutate(l)}
                        >
                          {t('sales.purchases.unlink')}
                        </Button>
                      </ActionRow>
                    )}
                  </li>
                ))}
              </ul>
            )
          }
        </QueryState>
        {reload.isError && <ProblemAlert error={reload.error} />}
        {unlink.isError && <ProblemAlert error={unlink.error} />}
      </PanelSection>
      {canLink && <LinkForm order={order} onDone={refresh} />}
    </div>
  );
}

function LinkForm({ order, onDone }: { order: string; onDone: () => void }) {
  const { t } = useTranslation();
  const [purchase, setPurchase] = useState('');
  const [target, setTarget] = useState(WHOLE);
  const [note, setNote] = useState('');
  const orderQuery = useQuery({
    queryKey: salesKeys.order(order),
    queryFn: ({ signal }) => getOrder(order, signal),
  });
  const purchases = useQuery({
    queryKey: ['sales', 'purchases', 'choices'],
    queryFn: ({ signal }) => listPurchases({}, signal),
  });
  const link = useMutation({
    mutationFn: () =>
      linkPurchase(order, {
        kind: 'purchase',
        ref_id: purchase,
        line_id: target === WHOLE ? undefined : target,
        note: note.trim() || undefined,
      }),
    onSuccess: () => {
      setPurchase('');
      setNote('');
      onDone();
    },
  });
  return (
    <PanelSection title={t('sales.purchases.link')}>
      <div className="flex flex-col gap-3">
        <SelectField
          label={t('sales.purchases.purchase')}
          value={purchase}
          onChange={setPurchase}
          options={(purchases.data?.items ?? []).map((p) => ({
            id: p.id,
            label: `${p.title} (${p.status})`,
          }))}
        />
        <SelectField
          label={t('sales.purchases.target')}
          value={target}
          onChange={setTarget}
          options={[
            { id: WHOLE, label: t('sales.purchases.wholeOrder') },
            ...(orderQuery.data?.lines ?? []).map((l) => ({ id: l.id, label: l.description })),
          ]}
        />
        <TextInput
          label={t('sales.purchases.note')}
          value={note}
          onChange={setNote}
          maxLength={500}
        />
        <ActionRow>
          <Button isDisabled={!purchase} isLoading={link.isPending} onPress={() => link.mutate()}>
            {t('sales.purchases.link')}
          </Button>
        </ActionRow>
        {link.isError && <ProblemAlert error={link.error} />}
      </div>
    </PanelSection>
  );
}
