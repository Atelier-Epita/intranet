import { useMutation, useQuery } from '@tanstack/react-query';
import { Button } from '@ui/base/buttons/button';
import { Download01, Printer } from '@untitledui/icons';
import { type FormEvent, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { itemLabel, listLabelTemplates, printLabel } from '../../api/inventory';
import type { Item, LabelTemplateID } from '../../api/inventoryTypes';
import { ProblemAlert } from '../../app/ProblemAlert';
import { useSession } from '../../app/SessionContext';
import { SelectField, TextInput } from '../../components/form/fields';
import { Skeleton } from '../../components/Skeleton';
import { toast } from '../../components/toast';
import { saveDownload } from '../../lib/download';
import { Permissions } from '../../lib/permissions';
import { useObjectUrl } from '../../lib/useObjectUrl';
import { inventoryKeys } from './queries';

/** Label tab: SVG preview (fetched with the session) and print request. */
export function LabelTab({ item }: { item: Item }) {
  const { t } = useTranslation();
  const { can } = useSession();
  const [copies, setCopies] = useState('1');
  const [template, setTemplate] = useState<LabelTemplateID>('medium');
  const formats = useQuery({
    queryKey: ['inventory', 'label-templates'],
    queryFn: ({ signal }) => listLabelTemplates({ limit: 200 }, signal),
    staleTime: 60 * 60_000,
  });
  const label = useQuery({
    queryKey: [...inventoryKeys.sub(item.id, 'label'), template, item.version],
    queryFn: ({ signal }) => itemLabel(item.id, template, signal),
    staleTime: 5 * 60_000,
  });
  const url = useObjectUrl(label.data?.blob);
  const count = Math.min(50, Math.max(1, Math.trunc(Number(copies)) || 1));
  const print = useMutation({
    mutationFn: (input: { template: LabelTemplateID; copies: number }) =>
      printLabel(item.id, input.copies, input.template),
    onSuccess: (job, input) =>
      toast.success(t('inventory.label.queued', { count: job.copies ?? input.copies })),
  });

  function onSubmit(e: FormEvent) {
    e.preventDefault();
    print.mutate({ template, copies: count });
  }

  return (
    <div className="flex flex-col gap-4">
      <SelectField
        label={t('inventory.label.template')}
        value={template}
        onChange={(value) => {
          setTemplate(value as LabelTemplateID);
          print.reset();
        }}
        options={(formats.data?.items ?? []).map((format) => ({
          id: format.id,
          label: `${t(`inventory.label.templates.${format.id}.name`)} · ${format.width_mm} × ${format.height_mm} mm`,
        }))}
        hint={t(`inventory.label.templates.${template}.description`)}
      />
      {formats.isError && <ProblemAlert error={formats.error} onRetry={() => formats.refetch()} />}
      <div className="flex justify-center rounded-xl bg-white p-4 ring-1 ring-secondary">
        {label.data && url ? (
          <img
            className="max-h-64 w-full max-w-sm object-contain"
            src={url}
            alt={t('inventory.label.alt', { code: item.short_code, name: item.name })}
          />
        ) : label.isPending ? (
          <Skeleton lines={4} />
        ) : null}
      </div>
      <p className="text-sm text-tertiary">{t('inventory.label.scaleHint')}</p>
      {label.isError && <ProblemAlert error={label.error} onRetry={() => void label.refetch()} />}
      <div>
        <Button
          color="secondary"
          size="md"
          iconLeading={Download01}
          isDisabled={!label.data || label.isFetching}
          onPress={() =>
            label.data &&
            saveDownload({ ...label.data, filename: `${item.short_code}-${template}.svg` })
          }
        >
          {t('inventory.label.download')}
        </Button>
      </div>
      {can(Permissions.labelPrint) && (
        <form onSubmit={onSubmit} className="flex flex-wrap items-end gap-3">
          <TextInput
            label={t('inventory.label.copies')}
            type="number"
            inputMode="numeric"
            className="w-36"
            value={copies}
            onChange={setCopies}
          />
          <Button
            type="submit"
            size="md"
            iconLeading={Printer}
            isLoading={print.isPending}
            isDisabled={!label.data || label.isFetching || formats.isError}
          >
            {t('inventory.label.print')}
          </Button>
        </form>
      )}
      {print.isError && <ProblemAlert error={print.error} />}
    </div>
  );
}
