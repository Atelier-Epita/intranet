import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { Button } from '@ui/base/buttons/button';
import { Plus } from '@untitledui/icons';
import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import { getSiteSettings, putSiteSettings } from '../../api/inventory';
import { deleteLocation } from '../../api/inventoryOps';
import type { Location } from '../../api/inventoryTypes';
import { ProblemAlert, useProblemMessage } from '../../app/ProblemAlert';
import { useSession } from '../../app/SessionContext';
import { ToggleField } from '../../components/form/fields';
import { useConfirmDelete } from '../../components/overlay/ConfirmDialog';
import { RouteModal } from '../../components/overlay/RouteModal';
import { useRouteOverlay } from '../../components/overlay/useRouteOverlay';
import { toast } from '../../components/toast';
import { Permissions } from '../../lib/permissions';
import { SiteField } from '../common/SiteField';
import { useSites } from '../members/queries';
import { LocationFormModal, LocationMoveModal } from './LocationModals';
import { LocationTree, type NodeCommand } from './LocationTree';
import { LocationTypesEditor } from './LocationTypesEditor';
import { InventoryOverlays, inventoryKeys } from './queries';

/** Locations management details (`?panel=locations`): tree, node types, low-stock alerts. */
export function LocationsDetails() {
  const { t } = useTranslation();
  return (
    <RouteModal
      name={InventoryOverlays.locations}
      param="panel"
      size="xl"
      title={t('inventory.locations.title')}
      description={t('inventory.locations.lead')}
    >
      <LocationsManager />
    </RouteModal>
  );
}

type Dialog = { command: Exclude<NodeCommand, 'delete' | 'open'> | 'root'; node?: Location } | null;

function LocationsManager() {
  const { t } = useTranslation();
  const { can } = useSession();
  const sites = useSites();
  const client = useQueryClient();
  const confirmDelete = useConfirmDelete();
  const problem = useProblemMessage();
  const details = useRouteOverlay(InventoryOverlays.location, { param: 'panel' });
  const [chosen, setChosen] = useState('');
  const [dialog, setDialog] = useState<Dialog>(null);
  const site = chosen || sites.data?.[0]?.id || '';
  const remove = useMutation({
    mutationFn: (node: Location) => deleteLocation(node.id),
    onSuccess: () => {
      toast.success(t('inventory.locations.deleted'));
      return client.invalidateQueries({ queryKey: inventoryKeys.locations() });
    },
    onError: (err) => toast.error(problem(err)),
  });

  async function onCommand(command: NodeCommand, node: Location) {
    if (command === 'open') {
      details.open({ id: node.id });
      return;
    }
    if (command !== 'delete') {
      setDialog({ command, node });
      return;
    }
    if (await confirmDelete(t('inventory.locations.deleteConfirm', { name: node.name })))
      remove.mutate(node);
  }

  const close = () => setDialog(null);
  return (
    <div className="flex flex-col gap-6">
      <div className="flex flex-wrap items-end gap-3">
        <SiteField className="w-full sm:w-56" value={site} onChange={setChosen} />
        {site && can(Permissions.locationCreate) && (
          <Button size="md" iconLeading={Plus} onPress={() => setDialog({ command: 'root' })}>
            {t('inventory.locations.addRoot')}
          </Button>
        )}
      </div>
      {site && (
        <div key={site} className="flex flex-col gap-6">
          {can(Permissions.inventoryUpdate) && <LowStockSetting site={site} />}
          <section aria-labelledby="locations-tree" className="flex flex-col gap-2">
            <h3 id="locations-tree" className="font-semibold text-md text-primary">
              {t('inventory.locations.tree')}
            </h3>
            <p className="text-sm text-tertiary">{t('inventory.locations.treeHint')}</p>
            <LocationTree site={site} onCommand={onCommand} />
          </section>
          {can(Permissions.locationUpdate) && <LocationTypesEditor site={site} />}
        </div>
      )}
      {dialog?.command === 'root' && <LocationFormModal site={site} onClose={close} />}
      {dialog?.command === 'add' && (
        <LocationFormModal site={site} parent={dialog.node} onClose={close} />
      )}
      {dialog?.command === 'edit' && (
        <LocationFormModal site={site} location={dialog.node} onClose={close} />
      )}
      {dialog?.command === 'move' && dialog.node && (
        <LocationMoveModal node={dialog.node} onClose={close} />
      )}
    </div>
  );
}

/** Low-stock alerts of a site (disabled by default). */
function LowStockSetting({ site }: { site: string }) {
  const { t } = useTranslation();
  const client = useQueryClient();
  const query = useQuery({
    queryKey: inventoryKeys.settings(site),
    queryFn: ({ signal }) => getSiteSettings(site, signal),
  });
  const mutation = useMutation({
    mutationFn: (value: boolean) => putSiteSettings(site, value),
    onSuccess: (next) => client.setQueryData(inventoryKeys.settings(site), next),
  });
  return (
    <div className="flex flex-col gap-2 rounded-xl bg-secondary p-4 ring-1 ring-secondary">
      <ToggleField
        label={t('inventory.settings.lowStock')}
        hint={t('inventory.settings.lowStockHint')}
        isDisabled={!query.data || mutation.isPending}
        checked={query.data?.low_stock_alerts ?? false}
        onChange={(v) => mutation.mutate(v)}
      />
      {(query.error || mutation.error) && <ProblemAlert error={query.error ?? mutation.error} />}
    </div>
  );
}
