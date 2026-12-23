import { useQuery } from '@tanstack/react-query';
import { useTranslation } from 'react-i18next';
import { listItemHistory } from '../../../api/projectProduction';
import { QueryState } from '../../../app/QueryState';
import { Fold } from '../../sales/Fold';
import { EventList } from './ProductionActivity';
import { productionKeys } from './queries';

/** What happened to an item, read when unfolded. */
export function ItemHistory({ item }: { item: string }) {
  const { t } = useTranslation();
  return (
    <Fold defaultOpen={false} title={t('projects.production.history')}>
      <Events item={item} />
    </Fold>
  );
}

function Events({ item }: { item: string }) {
  const query = useQuery({
    queryKey: productionKeys.history(item),
    queryFn: ({ signal }) => listItemHistory(item, signal),
  });
  return (
    <QueryState query={query} lines={3}>
      {(events) => <EventList events={events} />}
    </QueryState>
  );
}
