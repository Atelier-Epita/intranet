import { useMutation } from '@tanstack/react-query';
import { Button } from '@ui/base/buttons/button';
import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import { itemLabel } from '../../../api/projectProduction';
import type { ProductionItem } from '../../../api/projectProductionTypes';
import { SelectField } from '../../../components/form/fields';
import { PanelSection } from '../../../components/PanelSection';
import { saveDownload } from '../../../lib/download';
import { chunk } from './items';
import { printHtml, type SheetLayout, sheetHtml } from './printSheet';
import { ProductionProblem } from './productionUi';

/** Labels printed at once by the browser: each one is a request. */
const BATCH = 50;

/** Prints with the browser, on plain paper or any printer it knows; or downloads the picture. */
export function BrowserPrint({
  items,
  current,
  template,
}: {
  items: ProductionItem[];
  current: ProductionItem;
  template: string;
}) {
  const { t } = useTranslation();
  const [layout, setLayout] = useState<SheetLayout>('sheet');
  const [part, setPart] = useState('0');
  const parts = chunk(items, BATCH);
  const chosen = parts[Number(part)] ?? items;
  const print = useMutation({
    mutationFn: async () => {
      const svgs: string[] = [];
      // A few at a time, to spare the server.
      for (const few of chunk(chosen, 6)) {
        const labels = await Promise.all(few.map((i) => itemLabel(i.id, template || undefined)));
        svgs.push(...(await Promise.all(labels.map((l) => l.blob.text()))));
      }
      await printHtml(sheetHtml(svgs, layout, t('projects.production.labels.title')));
    },
  });
  const download = useMutation({
    mutationFn: async () => {
      const { blob } = await itemLabel(current.id, template || undefined);
      saveDownload({ blob, filename: `${current.code}.svg` });
    },
  });
  const error = print.error ?? download.error;
  return (
    <PanelSection title={t('projects.production.labels.browser')}>
      <div className="grid gap-3 @md:grid-cols-2">
        <SelectField
          label={t('projects.production.labels.paper')}
          value={layout}
          onChange={(v) => setLayout(v as SheetLayout)}
          options={(['sheet', 'single'] as const).map((l) => ({
            id: l,
            label: t(`projects.production.labels.layouts.${l}`),
          }))}
        />
        {parts.length > 1 && (
          <SelectField
            label={t('projects.production.labels.part')}
            value={part}
            onChange={setPart}
            options={parts.map((p, i) => ({
              id: String(i),
              label: t('projects.production.labels.range', {
                from: i * BATCH + 1,
                to: i * BATCH + p.length,
              }),
            }))}
          />
        )}
      </div>
      {error ? <ProductionProblem error={error} /> : null}
      <div className="flex flex-wrap gap-2">
        <Button
          color="secondary"
          size="md"
          isLoading={print.isPending}
          showTextWhileLoading
          onPress={() => print.mutate()}
        >
          {t('projects.production.labels.printHere', { count: chosen.length })}
        </Button>
        <Button
          color="tertiary"
          size="md"
          isLoading={download.isPending}
          onPress={() => download.mutate()}
        >
          {t('projects.production.labels.download')}
        </Button>
      </div>
    </PanelSection>
  );
}
