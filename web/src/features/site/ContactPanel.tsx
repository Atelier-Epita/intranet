import { Mail01, MarkerPin01 } from '@untitledui/icons';
import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import type { PublicSettings } from '../../api/types';
import { PublicContactEmail } from '../../components/PublicContactEmail';
import { Tabs, tabPanelProps } from '../../components/Tabs';

/** Contact details: the e-mail image and one tab per site. */
export function ContactPanel({ settings }: { settings: PublicSettings | null }) {
  const { t } = useTranslation();
  const sites = settings?.sites ?? [];
  const [selected, setSelected] = useState('');
  const site = sites.find((item) => item.id === selected) ?? sites[0];

  return (
    <div className="flex flex-col gap-4">
      <p>{t('home.contactBody')}</p>
      {!settings && <p role="alert">{t('common.unavailable')}</p>}
      {settings?.contact_email_image && (
        <p className="flex flex-wrap items-center gap-2">
          <Mail01 className="size-5" aria-hidden="true" />
          <span className="font-bold">{t('home.contactEmail')}</span>
          <PublicContactEmail settings={settings} />
        </p>
      )}
      {site && (
        <div>
          <Tabs
            idPrefix="contact-site"
            label={t('home.sitesTitle')}
            tabs={sites.map((item) => ({ key: item.id, label: item.name }))}
            value={site.id}
            onChange={setSelected}
          />
          <div {...tabPanelProps('contact-site', site.id)} className="flex gap-3">
            <MarkerPin01 className="mt-0.5 size-5 shrink-0" aria-hidden="true" />
            <address className="not-italic">{site.address}</address>
          </div>
        </div>
      )}
    </div>
  );
}
