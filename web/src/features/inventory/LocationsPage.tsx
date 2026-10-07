import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { Link } from '@tanstack/react-router';
import { useId, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { getSiteSettings, putSiteSettings } from '../../api/inventory';
import { ProblemAlert } from '../../app/ProblemAlert';
import { useSession } from '../../app/SessionContext';
import { Permissions } from '../../lib/permissions';
import { useSites } from '../members/queries';
import { LocationForm } from './LocationForm';
import { LocationTree } from './LocationTree';
import { LocationTypesEditor } from './LocationTypesEditor';
import { inventoryKeys } from './queries';

/** Location tree management per site, node types and the low-stock alerts setting. */
export function LocationsPage() {
  const { t } = useTranslation();
  const { can } = useSession();
  const sites = useSites();
  const id = useId();
  const [chosen, setChosen] = useState('');
  const site = chosen || sites.data?.[0]?.id || '';

  return (
    <section aria-labelledby="locations-title">
      <div className="page-header">
        <h1 id="locations-title">{t('inventory.locations.title')}</h1>
        <Link to="/app/inventaire">{t('inventory.backToList')}</Link>
      </div>
      <div className="field">
        <label htmlFor={`${id}-site`}>{t('inventory.fields.site')}</label>
        <select
          id={`${id}-site`}
          className="input"
          value={site}
          onChange={(e) => setChosen(e.target.value)}
        >
          {sites.data?.map((s) => (
            <option key={s.id} value={s.id}>
              {s.name}
            </option>
          ))}
        </select>
      </div>
      {site && (
        <div key={site}>
          {can(Permissions.inventoryUpdate) && <LowStockSetting site={site} />}
          <h2>{t('inventory.locations.tree')}</h2>
          <LocationTree site={site} />
          {can(Permissions.locationCreate) && (
            <details className="filters-more">
              <summary>{t('inventory.locations.addRoot')}</summary>
              <LocationForm site={site} parent="" />
            </details>
          )}
          {can(Permissions.locationUpdate) && <LocationTypesEditor site={site} />}
        </div>
      )}
    </section>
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
    <div className="section">
      <label>
        <input
          type="checkbox"
          disabled={!query.data || mutation.isPending}
          checked={query.data?.low_stock_alerts ?? false}
          onChange={(e) => mutation.mutate(e.target.checked)}
        />{' '}
        {t('inventory.settings.lowStock')}
      </label>
      <p className="muted hint">{t('inventory.settings.lowStockHint')}</p>
      {(query.error || mutation.error) && <ProblemAlert error={query.error ?? mutation.error} />}
    </div>
  );
}
