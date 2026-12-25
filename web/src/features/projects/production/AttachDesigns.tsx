import { useMutation } from '@tanstack/react-query';
import { Button } from '@ui/base/buttons/button';
import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import { attachDesigns } from '../../../api/projectProduction';
import type { DesignScope, ProductionLine } from '../../../api/projectProductionTypes';
import { SelectField, TextAreaField } from '../../../components/form/fields';
import { ActionRow, PanelSection } from '../../../components/PanelSection';
import { toast } from '../../../components/toast';
import { type DesignAsset, parseMapping } from './designForm';
import { ProductionProblem } from './productionUi';

export interface AttachDesignsProps {
  project: string;
  assets: DesignAsset[];
  lines: readonly ProductionLine[];
  /** Items targeted by the "selection" scope. */
  selected: string[];
  onDone: () => void;
}

/** Attaches a file to the order, a line or items; or many at once from a list of codes. */
export function AttachDesigns(props: AttachDesignsProps) {
  const { t } = useTranslation();
  if (props.assets.length === 0) {
    return (
      <PanelSection title={t('projects.production.designs.attach')}>
        <p className="text-tertiary text-sm">{t('projects.production.designs.noFile')}</p>
      </PanelSection>
    );
  }
  return (
    <>
      <AttachOne {...props} />
      <AttachList {...props} />
    </>
  );
}

function AttachOne({ project, assets, lines, selected, onDone }: AttachDesignsProps) {
  const { t } = useTranslation();
  const [asset, setAsset] = useState('');
  const [scope, setScope] = useState<DesignScope>(selected.length > 0 ? 'items' : 'order');
  const [line, setLine] = useState('');
  const attach = useMutation({
    mutationFn: () =>
      attachDesigns(project, {
        asset_id: asset,
        scope,
        line_id: scope === 'line' ? line : undefined,
        item_ids: scope === 'items' ? selected : undefined,
      }),
    onSuccess: () => {
      toast.success(t('projects.production.designs.attachedToast'));
      onDone();
    },
  });
  const scopes: DesignScope[] = [
    ...(selected.length > 0 ? (['items'] as const) : []),
    'order',
    'line',
  ];
  return (
    <PanelSection title={t('projects.production.designs.attach')}>
      <SelectField
        label={t('projects.production.designs.asset')}
        value={asset}
        onChange={setAsset}
        options={assets.map((a) => ({ id: a.id, label: a.name }))}
      />
      <SelectField
        label={t('projects.production.designs.scope')}
        value={scope}
        onChange={(v) => setScope(v as DesignScope)}
        options={scopes.map((s) => ({
          id: s,
          label: t(`projects.production.designs.scopes.${s}`, { count: selected.length }),
        }))}
      />
      {scope === 'line' && (
        <SelectField
          label={t('projects.production.designs.line')}
          value={line}
          onChange={setLine}
          options={lines
            .filter((l) => l.producible)
            .map((l) => ({ id: l.line_id, label: `${l.quantity} × ${l.name}` }))}
        />
      )}
      {attach.isError && <ProductionProblem error={attach.error} />}
      <ActionRow>
        <Button
          size="md"
          isDisabled={asset === '' || (scope === 'line' && line === '')}
          isLoading={attach.isPending}
          onPress={() => attach.mutate()}
        >
          {t('projects.production.designs.attach')}
        </Button>
      </ActionRow>
    </PanelSection>
  );
}

/** List of "code;file name", one line per item. */
function AttachList({ project, assets, onDone }: AttachDesignsProps) {
  const { t } = useTranslation();
  const [text, setText] = useState('');
  const [bad, setBad] = useState<number[]>([]);
  const map = useMutation({
    mutationFn: (mapping: { code: string; asset_id: string }[]) =>
      attachDesigns(project, { mapping }),
    onSuccess: () => {
      setText('');
      toast.success(t('projects.production.designs.attachedToast'));
      onDone();
    },
  });
  function submit() {
    const parsed = parseMapping(text, assets);
    if (parsed.errors.length > 0) setBad(parsed.errors);
    else map.mutate(parsed.mapping);
  }
  return (
    <PanelSection title={t('projects.production.designs.mappingTitle')}>
      <TextAreaField
        label={t('projects.production.designs.mapping')}
        hint={t('projects.production.designs.mappingHint')}
        placeholder="P-7K3QZ0MD;Logo club.dst"
        value={text}
        onChange={(v) => {
          setText(v);
          setBad([]);
        }}
      />
      {bad.length > 0 && (
        <p role="alert" className="text-error-primary text-sm">
          {t('projects.production.designs.mappingErrors', { lines: bad.join(', ') })}
        </p>
      )}
      {map.isError && <ProductionProblem error={map.error} />}
      <ActionRow>
        <Button
          size="md"
          color="secondary"
          isDisabled={!text.trim()}
          isLoading={map.isPending}
          onPress={submit}
        >
          {t('projects.production.designs.attachMapping')}
        </Button>
      </ActionRow>
    </PanelSection>
  );
}
