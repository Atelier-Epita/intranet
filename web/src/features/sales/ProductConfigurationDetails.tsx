import { useTranslation } from 'react-i18next';
import { DetailList } from '../../components/DetailList';
import { useProductConfiguration } from './queries';

/** Read-only options and personalisation of a product; nothing when it has none. */
export function ProductConfigurationDetails({ id }: { id: string }) {
  const { t } = useTranslation();
  const { data } = useProductConfiguration(id);
  const groups = data?.option_groups ?? [];
  const fields = data?.fields ?? [];
  if (groups.length + fields.length === 0) return null;
  return (
    <DetailList
      items={[
        { label: t('sales.options.groups'), value: groups.map((g) => g.name).join(', ') || '—' },
        {
          label: t('sales.options.personalization'),
          value: fields.map((f) => f.label).join(', ') || '—',
        },
      ]}
    />
  );
}
