import { useQuery } from '@tanstack/react-query';
import { Link } from '@tanstack/react-router';
import { useTranslation } from 'react-i18next';
import { getParty } from '../../api/finance';
import { getProject } from '../../api/projects';
import { useSession } from '../../app/SessionContext';
import { Permissions } from '../../lib/permissions';
import { projectKeys } from '../projects/queries';
import { financeKeys } from './queries';
import { type DetailItem, DetailList, useSiteName } from './ui';

interface DocLike {
  site_id: string;
  customer_id?: string;
  supplier_id?: string;
  project_id?: string;
  subject?: string;
  /** Sales order the document was generated from. */
  order_id?: string;
}

const LINK = 'font-medium text-brand-secondary hover:underline';

/** Site, customer / supplier, project and subject of a document, plus extra rows. */
export function DocHeader({ doc, extra = [] }: { doc: DocLike; extra?: readonly DetailItem[] }) {
  const { t } = useTranslation();
  const { can } = useSession();
  const siteName = useSiteName();
  const role = doc.supplier_id ? 'suppliers' : 'customers';
  const partyId = doc.supplier_id ?? doc.customer_id ?? '';
  const party = useQuery({
    queryKey: financeKeys.detail(role, partyId),
    queryFn: ({ signal }) => getParty(role, partyId, signal),
    enabled: Boolean(partyId),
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
  return (
    <DetailList
      items={[
        { label: t('finance.fields.site'), value: siteName(doc.site_id) },
        {
          label: t(doc.supplier_id ? 'finance.fields.supplier' : 'finance.fields.customer'),
          value: partyId ? (
            <Link
              to={role === 'suppliers' ? '/app/finance/suppliers' : '/app/finance/customers'}
              search={{ modal: 'party', id: partyId }}
              className={LINK}
            >
              {party.data?.name ?? partyId}
            </Link>
          ) : (
            t('finance.notSet')
          ),
        },
        doc.project_id
          ? {
              label: t('finance.fields.project'),
              value: (
                <Link
                  to="/app/projects"
                  search={{ panel: 'project', id: doc.project_id }}
                  className={LINK}
                >
                  {project.data?.name ?? doc.project_id}
                </Link>
              ),
            }
          : undefined,
        doc.order_id && can(Permissions.salesOrderRead)
          ? {
              label: t('finance.fields.order'),
              value: (
                <Link
                  to="/app/sales/orders"
                  search={{ panel: 'order', id: doc.order_id }}
                  className={LINK}
                >
                  {t('finance.seeOrder')}
                </Link>
              ),
            }
          : undefined,
        doc.subject ? { label: t('finance.fields.subject'), value: doc.subject } : undefined,
        ...extra,
      ]}
    />
  );
}
