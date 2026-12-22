import { useTranslation } from 'react-i18next';
import type { MemberPrivate } from '../../api/memberTypes';
import { DetailList } from '../../components/DetailList';
import { formatDate } from '../../lib/dates';

/** Private fields of a member, to show inside a `Spoiler`. */
export function PrivateDetails({ value }: { value?: MemberPrivate }) {
  const { t, i18n } = useTranslation();
  return (
    <DetailList
      items={[
        { label: t('members.fields.personal_email'), value: value?.personal_email },
        { label: t('members.fields.phone'), value: value?.phone },
        {
          label: t('members.fields.birth_date'),
          value: formatDate(value?.birth_date, i18n.language),
        },
      ]}
    />
  );
}
