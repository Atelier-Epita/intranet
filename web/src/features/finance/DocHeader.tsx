import { useQuery } from '@tanstack/react-query';
import { Link } from '@tanstack/react-router';
import { useTranslation } from 'react-i18next';
import { getParty } from '../../api/finance';
import { getProject } from '../../api/projects';
import { useSites } from '../members/queries';
import { projectKeys } from '../projects/queries';
import { financeKeys } from './queries';

interface DocLike {
  site_id: string;
  customer_id?: string;
  project_id?: string;
  subject?: string;
}

/** Site, customer, project and subject of a document. */
export function DocHeader({ doc }: { doc: DocLike }) {
  const { t } = useTranslation();
  const sites = useSites();
  const customer = useQuery({
    queryKey: financeKeys.detail('customers', doc.customer_id ?? ''),
    queryFn: ({ signal }) => getParty('customers', doc.customer_id ?? '', signal),
    enabled: Boolean(doc.customer_id),
    retry: false,
    staleTime: 5 * 60_000,
  });
  const project = useQuery({
    queryKey: projectKeys.detail(doc.project_id ?? ''),
    queryFn: ({ signal }) => getProject(doc.project_id ?? '', signal),
    enabled: Boolean(doc.project_id),
    retry: false,
    staleTime: 5 * 60_000,
  });
  const siteName = sites.data?.find((s) => s.id === doc.site_id)?.name ?? doc.site_id;
  return (
    <dl className="dl">
      <div className="dl-row">
        <dt>{t('finance.fields.site')}</dt>
        <dd>{siteName}</dd>
      </div>
      <div className="dl-row">
        <dt>{t('finance.fields.customer')}</dt>
        <dd>
          {doc.customer_id ? (
            <Link to="/app/finance/customers/$partyId" params={{ partyId: doc.customer_id }}>
              {customer.data?.name ?? doc.customer_id}
            </Link>
          ) : (
            t('finance.notSet')
          )}
        </dd>
      </div>
      {doc.project_id && (
        <div className="dl-row">
          <dt>{t('finance.fields.project')}</dt>
          <dd>
            <Link to="/app/projects/$projectId" params={{ projectId: doc.project_id }}>
              {project.data?.name ?? doc.project_id}
            </Link>
          </dd>
        </div>
      )}
      {doc.subject && (
        <div className="dl-row">
          <dt>{t('finance.fields.subject')}</dt>
          <dd>{doc.subject}</dd>
        </div>
      )}
    </dl>
  );
}
