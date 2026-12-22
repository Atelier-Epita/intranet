import { useTranslation } from 'react-i18next';
import { useSession } from '../../app/SessionContext';
import { Permissions } from '../../lib/permissions';
import { useSiteName } from '../common/SiteField';
import { ResourceLink } from '../hovercard/HoverCard';
import { type DetailItem, DetailList } from './ui';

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
  const partyId = doc.supplier_id ?? doc.customer_id ?? '';
  return (
    <DetailList
      items={[
        { label: t('finance.fields.site'), value: siteName(doc.site_id) },
        {
          label: t(doc.supplier_id ? 'finance.fields.supplier' : 'finance.fields.customer'),
          value: partyId ? (
            <ResourceLink
              kind={doc.supplier_id ? 'supplier' : 'customer'}
              id={partyId}
              className={LINK}
            />
          ) : (
            t('finance.notSet')
          ),
        },
        doc.project_id
          ? {
              label: t('finance.fields.project'),
              value: <ResourceLink kind="project" id={doc.project_id} className={LINK} />,
            }
          : undefined,
        doc.order_id && can(Permissions.salesOrderRead)
          ? {
              label: t('finance.fields.order'),
              value: (
                <ResourceLink kind="order" id={doc.order_id} className={LINK}>
                  {t('finance.seeOrder')}
                </ResourceLink>
              ),
            }
          : undefined,
        doc.subject ? { label: t('finance.fields.subject'), value: doc.subject } : undefined,
        ...extra,
      ]}
    />
  );
}
