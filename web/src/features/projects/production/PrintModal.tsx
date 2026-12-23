import { useMutation, useQuery } from '@tanstack/react-query';
import { Button } from '@ui/base/buttons/button';
import { ChevronLeft, ChevronRight } from '@untitledui/icons';
import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import { printItemLabels } from '../../../api/projectProduction';
import type { ProductionItem, ProductionLine } from '../../../api/projectProductionTypes';
import { QueryState } from '../../../app/QueryState';
import { useSession } from '../../../app/SessionContext';
import { SelectField, TextInput } from '../../../components/form/fields';
import { AppModal } from '../../../components/overlay/AppModal';
import { PanelSection } from '../../../components/PanelSection';
import { toast } from '../../../components/toast';
import { Permissions as P } from '../../../lib/permissions';
import { BrowserPrint } from './BrowserPrint';
import { LabelPreview } from './ItemLabel';
import { chunk, isLive, itemTitle, MAX_LABELS } from './items';
import { useProductionState } from './ProductionContext';
import type { DialogContext } from './ProductionDialogs';
import { ProductionProblem } from './productionUi';
import { productionKeys } from './queries';
import { useLabelPrinters } from './useLabelPrinters';
import { readAllItems } from './useProductionItems';

const FORMATS = ['checklist', 'mini', 'small', 'medium', 'large'] as const;

interface Props extends DialogContext {
  project: string;
  lines: readonly ProductionLine[];
  /** May send jobs to the label printers. */
  canPrint: boolean;
}

/** Labels of an item, a line, the selection or everything: preview, label printer or browser. */
export function PrintModal({ project, lines, target, item, canPrint, onClose }: Props) {
  const { t } = useTranslation();
  const { selected } = useProductionState();
  const known = item ? [item] : target.kind === 'selection' ? [...selected.values()] : undefined;
  const filters = target.kind === 'line' ? { line: target.id } : { roots: true };
  const query = useQuery({
    queryKey: productionKeys.labels(project, filters),
    queryFn: ({ signal }) => readAllItems(project, filters, MAX_LABELS, signal),
    enabled: !known,
  });
  const line = target.kind === 'line' ? lines.find((l) => l.line_id === target.id) : undefined;
  return (
    <AppModal
      onClose={onClose}
      size="md"
      title={t('projects.production.labels.title')}
      description={
        item
          ? `${itemTitle(item)} · ${item.code}`
          : (line?.name ??
            t(
              target.kind === 'all'
                ? 'projects.production.labels.everything'
                : 'projects.production.labels.selection',
            ))
      }
    >
      {known ? (
        <PrintForm project={project} items={known.filter(isLive)} canPrint={canPrint} />
      ) : (
        <QueryState query={query} lines={5}>
          {(items) => (
            <PrintForm
              project={project}
              items={items.filter(isLive)}
              isCut={items.length >= MAX_LABELS}
              canPrint={canPrint}
            />
          )}
        </QueryState>
      )}
    </AppModal>
  );
}

interface FormProps {
  project: string;
  items: ProductionItem[];
  /** There are more labels than what one print holds. */
  isCut?: boolean;
  canPrint: boolean;
}

function PrintForm({ project, items, isCut = false, canPrint }: FormProps) {
  const { t } = useTranslation();
  const { can } = useSession();
  const [template, setTemplate] = useState('');
  const [at, setAt] = useState(0);
  const current = items[Math.min(at, items.length - 1)];
  if (!current) return <p className="text-sm">{t('projects.production.labels.none')}</p>;
  return (
    <div className="relative flex flex-col gap-6">
      <div className="flex flex-col gap-3">
        <SelectField
          label={t('projects.production.labels.format')}
          hint={template === '' ? t('projects.production.labels.autoHint') : undefined}
          value={template || 'auto'}
          onChange={(v) => setTemplate(v === 'auto' ? '' : v)}
          options={['auto' as const, ...FORMATS].map((f) => ({
            id: f,
            label: t(`projects.production.labels.formats.${f}`),
          }))}
        />
        <LabelPreview key={`${current.id}:${template}`} item={current} template={template} />
        <div className="flex items-center justify-between gap-2">
          {items.length > 1 ? (
            <>
              <Button
                color="secondary"
                size="sm"
                iconLeading={ChevronLeft}
                aria-label={t('projects.production.labels.previous')}
                isDisabled={at === 0}
                onPress={() => setAt(at - 1)}
              />
              <span className="text-center text-sm text-tertiary" aria-live="polite">
                {t('projects.production.labels.position', { index: at + 1, count: items.length })}
              </span>
              <Button
                color="secondary"
                size="sm"
                iconLeading={ChevronRight}
                aria-label={t('projects.production.labels.next')}
                isDisabled={at >= items.length - 1}
                onPress={() => setAt(at + 1)}
              />
            </>
          ) : null}
        </div>
        {isCut && (
          <p className="text-sm text-warning-primary">
            {t('projects.production.labels.cut', { count: items.length })}
          </p>
        )}
      </div>
      {canPrint && (
        <PrinterSection
          project={project}
          items={items}
          template={template}
          canList={can(P.devicesRead)}
        />
      )}
      <BrowserPrint items={items} current={current} template={template} />
    </div>
  );
}

/** Sends the labels to a label printer of the site. */
function PrinterSection({
  project,
  items,
  template,
  canList,
}: {
  project: string;
  items: ProductionItem[];
  template: string;
  canList: boolean;
}) {
  const { t } = useTranslation();
  const [printer, setPrinter] = useState('auto');
  const [copies, setCopies] = useState('1');
  const printers = useLabelPrinters(items[0]?.site_id ?? '', canList);
  const send = useMutation({
    mutationFn: async () => {
      const count = Math.min(50, Math.max(1, Math.trunc(Number(copies)) || 1));
      for (const part of chunk(items, MAX_LABELS)) {
        await printItemLabels(project, {
          item_ids: part.map((i) => i.id),
          template: template || undefined,
          copies: count,
          printer_id: printer === 'auto' ? undefined : printer,
        });
      }
    },
    onSuccess: () => toast.success(t('projects.production.labels.sent', { count: items.length })),
  });
  if (printers.data?.length === 0) {
    return <p className="text-sm text-tertiary">{t('projects.production.labels.noPrinter')}</p>;
  }
  return (
    <PanelSection title={t('projects.production.labels.printer')}>
      <div className="grid @md:grid-cols-2 gap-3">
        {(printers.data?.length ?? 0) > 1 && (
          <SelectField
            label={t('projects.production.labels.choosePrinter')}
            value={printer}
            onChange={setPrinter}
            options={[
              { id: 'auto', label: t('projects.production.labels.anyPrinter') },
              ...(printers.data ?? []).map((d) => ({ id: d.id, label: d.name })),
            ]}
          />
        )}
        <TextInput
          label={t('projects.production.labels.copies')}
          type="number"
          inputMode="numeric"
          value={copies}
          onChange={setCopies}
        />
      </div>
      {send.isError && <ProductionProblem error={send.error} />}
      <Button
        size="md"
        className="@md:self-start"
        isLoading={send.isPending}
        showTextWhileLoading
        onPress={() => send.mutate()}
      >
        {t('projects.production.labels.send', { count: items.length })}
      </Button>
    </PanelSection>
  );
}
