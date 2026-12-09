import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { Button } from '@ui/base/buttons/button';
import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import { getOrder } from '../../api/sales';
import { attachDesigns, deleteDesign, listDesigns, rescopeDesign } from '../../api/salesFollow';
import type { Design, DesignScope } from '../../api/salesProductionTypes';
import { ProblemAlert } from '../../app/ProblemAlert';
import { QueryState } from '../../app/QueryState';
import { SelectField, TextAreaField } from '../../components/form/fields';
import { AppSlideout } from '../../components/overlay/AppSlideout';
import { useRouteOverlay } from '../../components/overlay/useRouteOverlay';
import { ActionRow, PanelSection } from '../../components/PanelSection';
import { toast } from '../../components/toast';
import { salesKeys } from './access';
import { type DesignAsset, parseMapping } from './designForm';
import { useDesignAssets } from './useDesignAssets';

interface Props {
  order: string;
  /** Items selected in the list, targeted by the "selection" scope. */
  selected: string[];
}

/** Designs of an order (`?panel=designs`): the assets attached to its items, and how to attach more. */
export function DesignsPanel({ order, selected }: Props) {
  const { t } = useTranslation();
  const panel = useRouteOverlay('designs', { param: 'panel' });
  return (
    <AppSlideout
      isOpen={panel.isOpen}
      onOpenChange={panel.onOpenChange}
      size="lg"
      title={t('sales.designs.title')}
      description={t('sales.designs.description')}
    >
      {panel.isOpen && <DesignsBody order={order} selected={selected} />}
    </AppSlideout>
  );
}

function DesignsBody({ order, selected }: Props) {
  const { t } = useTranslation();
  const client = useQueryClient();
  const orderQuery = useQuery({
    queryKey: salesKeys.order(order),
    queryFn: ({ signal }) => getOrder(order, signal),
  });
  const { assets } = useDesignAssets(orderQuery.data);
  const designs = useQuery({
    queryKey: salesKeys.designs(order),
    queryFn: ({ signal }) => listDesigns(order, signal),
  });
  const refresh = () => {
    void client.invalidateQueries({ queryKey: salesKeys.designs(order) });
    void client.invalidateQueries({ queryKey: salesKeys.items() });
  };
  const rescope = useMutation({
    mutationFn: (d: Design) => rescopeDesign(d.id, { scope: 'order' }),
    onSuccess: refresh,
  });
  const remove = useMutation({ mutationFn: (d: Design) => deleteDesign(d.id), onSuccess: refresh });
  const names = new Map(assets.map((a) => [a.id, a.name]));
  const lines = orderQuery.data?.lines ?? [];
  return (
    <div className="flex flex-col gap-6">
      <PanelSection title={t('sales.designs.attached')}>
        <QueryState query={designs} lines={3}>
          {(list) =>
            list.length === 0 ? (
              <p className="text-sm text-tertiary">{t('sales.designs.empty')}</p>
            ) : (
              <ul className="flex flex-col gap-2">
                {list.map((d) => (
                  <li
                    key={d.id}
                    className="flex flex-col gap-2 rounded-lg border border-secondary p-3"
                  >
                    <span className="font-medium text-sm">
                      {names.get(d.asset_id) ?? d.asset_id}
                    </span>
                    <span className="text-secondary text-sm">
                      {d.scope === 'order' && t('sales.designs.scopeOrder')}
                      {d.scope === 'line' &&
                        t('sales.designs.scopeLine', {
                          line: lines.find((l) => l.id === d.line_id)?.description ?? '',
                        })}
                      {d.scope === 'items' &&
                        t('sales.designs.scopeItems', { count: d.item_ids?.length ?? 0 })}
                    </span>
                    <ActionRow>
                      {d.scope !== 'order' && (
                        <Button size="sm" color="secondary" onPress={() => rescope.mutate(d)}>
                          {t('sales.designs.promote')}
                        </Button>
                      )}
                      <Button
                        size="sm"
                        color="tertiary-destructive"
                        onPress={() => remove.mutate(d)}
                      >
                        {t('sales.designs.remove')}
                      </Button>
                    </ActionRow>
                  </li>
                ))}
              </ul>
            )
          }
        </QueryState>
        {rescope.isError && <ProblemAlert error={rescope.error} />}
        {remove.isError && <ProblemAlert error={remove.error} />}
      </PanelSection>
      <AttachForm
        order={order}
        assets={assets}
        lines={lines}
        selected={selected}
        onDone={refresh}
      />
    </div>
  );
}

function AttachForm({
  order,
  assets,
  lines,
  selected,
  onDone,
}: Props & {
  assets: DesignAsset[];
  lines: { id: string; description: string }[];
  onDone: () => void;
}) {
  const { t } = useTranslation();
  const [asset, setAsset] = useState('');
  const [scope, setScope] = useState<DesignScope>('order');
  const [line, setLine] = useState('');
  const [text, setText] = useState('');
  const [bad, setBad] = useState<number[]>([]);
  const done = () => {
    toast.success(t('sales.designs.attachedToast'));
    onDone();
  };
  const attach = useMutation({
    mutationFn: () =>
      attachDesigns(order, {
        asset_id: asset,
        scope,
        line_id: scope === 'line' ? line : undefined,
        item_ids: scope === 'items' ? selected : undefined,
      }),
    onSuccess: done,
  });
  const map = useMutation({
    mutationFn: (mapping: { code: string; asset_id: string }[]) =>
      attachDesigns(order, { mapping }),
    onSuccess: () => {
      setText('');
      done();
    },
  });
  const scopes: { id: DesignScope; label: string; off?: boolean }[] = [
    { id: 'order', label: t('sales.designs.scopes.order') },
    { id: 'line', label: t('sales.designs.scopes.line') },
    {
      id: 'items',
      label: t('sales.designs.scopes.items', { count: selected.length }),
      off: selected.length === 0,
    },
  ];
  const ready =
    asset !== '' && (scope !== 'line' || line !== '') && (scope !== 'items' || selected.length > 0);
  return (
    <PanelSection title={t('sales.designs.attach')}>
      <div className="flex flex-col gap-3">
        <SelectField
          label={t('sales.designs.asset')}
          value={asset}
          onChange={setAsset}
          options={assets.map((a) => ({ id: a.id, label: a.name }))}
        />
        <SelectField
          label={t('sales.designs.scope')}
          value={scope}
          onChange={(v) => setScope(v as DesignScope)}
          options={scopes.filter((s) => !s.off).map((s) => ({ id: s.id, label: s.label }))}
        />
        {scope === 'line' && (
          <SelectField
            label={t('sales.designs.line')}
            value={line}
            onChange={setLine}
            options={lines.map((l) => ({ id: l.id, label: l.description }))}
          />
        )}
        <ActionRow>
          <Button isDisabled={!ready} isLoading={attach.isPending} onPress={() => attach.mutate()}>
            {t('sales.designs.attach')}
          </Button>
        </ActionRow>
        {attach.isError && <ProblemAlert error={attach.error} />}
      </div>
      <div className="mt-6 flex flex-col gap-3">
        <TextAreaField
          label={t('sales.designs.mapping')}
          hint={t('sales.designs.mappingHint')}
          placeholder="P-7K3QZ0MD;Dos club.dst"
          value={text}
          onChange={(v) => {
            setText(v);
            setBad([]);
          }}
        />
        {bad.length > 0 && (
          <p role="alert" className="text-error-primary text-sm">
            {t('sales.designs.mappingErrors', { lines: bad.join(', ') })}
          </p>
        )}
        <ActionRow>
          <Button
            color="secondary"
            isDisabled={!text.trim()}
            isLoading={map.isPending}
            onPress={() => {
              const parsed = parseMapping(text, assets);
              if (parsed.errors.length > 0) return setBad(parsed.errors);
              map.mutate(parsed.mapping);
            }}
          >
            {t('sales.designs.attachMapping')}
          </Button>
        </ActionRow>
        {map.isError && <ProblemAlert error={map.error} />}
      </div>
    </PanelSection>
  );
}
