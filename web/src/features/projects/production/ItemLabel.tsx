import { useQuery } from '@tanstack/react-query';
import { useTranslation } from 'react-i18next';
import { itemLabel } from '../../../api/projectProduction';
import type { ProductionItem } from '../../../api/projectProductionTypes';
import { useObjectUrl } from '../../../lib/useObjectUrl';
import { Fold } from '../../sales/Fold';
import { itemTitle } from './items';
import { ProductionProblem } from './productionUi';
import { productionKeys } from './queries';

/** Picture of the label of an item; without a template, the format the server suits to it. */
export function LabelPreview({ item, template }: { item: ProductionItem; template: string }) {
  const { t } = useTranslation();
  const query = useQuery({
    queryKey: productionKeys.label(item.id, template),
    queryFn: ({ signal }) => itemLabel(item.id, template || undefined, signal),
    retry: false,
  });
  const url = useObjectUrl(query.data?.blob);
  if (query.isError) return <ProductionProblem error={query.error} />;
  if (!url) {
    return <span className="block h-48 w-full animate-pulse rounded-lg bg-secondary" aria-busy />;
  }
  return (
    <img
      src={url}
      alt={t('projects.production.labels.of', { name: itemTitle(item), code: item.code })}
      className="mx-auto max-h-96 w-auto max-w-full rounded-lg ring-1 ring-secondary"
    />
  );
}

/** Label of the item window, drawn when unfolded. */
export function ItemLabel({ item }: { item: ProductionItem }) {
  const { t } = useTranslation();
  return (
    <Fold defaultOpen={false} title={t('projects.production.labels.label')}>
      <LabelPreview item={item} template="" />
    </Fold>
  );
}
