import { useMutation, useQueryClient } from '@tanstack/react-query';
import { Button } from '@ui/base/buttons/button';
import { RefreshCw01 } from '@untitledui/icons';
import { useTranslation } from 'react-i18next';
import { syncProduction } from '../../../api/projectProduction';
import type { ProjectProduction, SyncResult } from '../../../api/projectProductionTypes';
import { useSession } from '../../../app/SessionContext';
import { Notice } from '../../../components/Notice';
import { Permissions as P } from '../../../lib/permissions';
import { useProductionState } from './ProductionContext';
import { ImportingNotice, ProductionProblem } from './productionUi';
import { refreshProduction } from './queries';

/** What the caller should know before working: order changed, order closed, old items being copied. */
export function ProductionBanner({ project, data }: { project: string; data: ProjectProduction }) {
  const { t } = useTranslation();
  const { can } = useSession();
  const client = useQueryClient();
  const { importing } = useProductionState();
  const sync = useMutation({
    mutationFn: () => syncProduction(project),
    onSuccess: () => refreshProduction(client, project),
  });
  // The order is read with the rights of the caller.
  const canSync = data.capabilities?.update === true && can(P.salesOrderRead);
  const first = !data.synced_revision && data.lines.length === 0;
  return (
    <div className="flex flex-col gap-3 empty:hidden">
      {data.locked && (
        <Notice role="note">
          <p className="font-semibold">{t('projects.production.locked.title')}</p>
          <p>{t('projects.production.locked.body')}</p>
        </Notice>
      )}
      {importing && !sync.isError && <ImportingNotice />}
      {data.outdated && !data.locked && (
        <Notice tone="warning" role="status">
          <p className="font-semibold">
            {t(first ? 'projects.production.sync.firstTitle' : 'projects.production.sync.title')}
          </p>
          <p>{t(first ? 'projects.production.sync.firstBody' : 'projects.production.sync.body')}</p>
          {canSync ? (
            <Button
              size="sm"
              className="mt-2 max-w-full text-left whitespace-normal"
              iconLeading={RefreshCw01}
              isLoading={sync.isPending}
              showTextWhileLoading
              onPress={() => sync.mutate()}
            >
              {t('projects.production.sync.action')}
            </Button>
          ) : (
            <p>{t('projects.production.sync.askSales')}</p>
          )}
        </Notice>
      )}
      {sync.isError && <ProductionProblem error={sync.error} />}
      {sync.data && <SyncReport result={sync.data} onClose={() => sync.reset()} />}
    </div>
  );
}

/** What an update from the order did. */
function SyncReport({ result, onClose }: { result: SyncResult; onClose: () => void }) {
  const { t } = useTranslation();
  const lines = (['created', 'updated', 'cancelled', 'kept'] as const).filter((k) => result[k] > 0);
  return (
    <Notice tone="success" role="status">
      <p className="font-semibold">{t('projects.production.sync.done')}</p>
      {lines.length === 0 && <p>{t('projects.production.sync.nothing')}</p>}
      <ul className="list-disc pl-5">
        {lines.map((k) => (
          <li key={k}>{t(`projects.production.sync.${k}`, { count: result[k] })}</li>
        ))}
      </ul>
      <Button color="link-gray" size="sm" onPress={onClose}>
        {t('common.close')}
      </Button>
    </Notice>
  );
}
