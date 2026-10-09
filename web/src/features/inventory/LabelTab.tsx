import { useMutation, useQuery } from '@tanstack/react-query';
import { Button } from '@ui/base/buttons/button';
import { Printer } from '@untitledui/icons';
import { type FormEvent, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { itemLabel, printLabel } from '../../api/inventory';
import type { Item } from '../../api/inventoryTypes';
import { ProblemAlert } from '../../app/ProblemAlert';
import { useSession } from '../../app/SessionContext';
import { TextInput } from '../../components/form/fields';
import { Skeleton } from '../../components/Skeleton';
import { toast } from '../../components/toast';
import { Permissions } from '../../lib/permissions';
import { useObjectUrl } from '../../lib/useObjectUrl';
import { inventoryKeys } from './queries';

/** Label tab: SVG preview (fetched with the session) and print request. */
export function LabelTab({ item }: { item: Item }) {
  const { t } = useTranslation();
  const { can } = useSession();
  const [copies, setCopies] = useState('1');
  const label = useQuery({
    queryKey: inventoryKeys.sub(item.id, 'label'),
    queryFn: () => itemLabel(item.id),
    staleTime: Number.POSITIVE_INFINITY,
  });
  const url = useObjectUrl(label.data?.blob);
  const count = Math.min(50, Math.max(1, Number(copies) || 1));
  const print = useMutation({
    mutationFn: () => printLabel(item.id, count),
    onSuccess: (job) => toast.success(t('inventory.label.queued', { count: job.copies ?? count })),
  });

  function onSubmit(e: FormEvent) {
    e.preventDefault();
    print.mutate();
  }

  return (
    <div className="flex flex-col gap-4">
      <div className="flex justify-center rounded-xl bg-white p-4 ring-1 ring-secondary">
        {url ? (
          <img
            className="max-h-64 w-full max-w-sm object-contain"
            src={url}
            alt={t('inventory.label.alt', { code: item.short_code, name: item.name })}
          />
        ) : label.isPending ? (
          <Skeleton lines={4} />
        ) : null}
      </div>
      {label.isError && <ProblemAlert error={label.error} onRetry={() => void label.refetch()} />}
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
          <Button type="submit" size="md" iconLeading={Printer} isLoading={print.isPending}>
            {t('inventory.label.print')}
          </Button>
        </form>
      )}
      {print.isError && <ProblemAlert error={print.error} />}
    </div>
  );
}
