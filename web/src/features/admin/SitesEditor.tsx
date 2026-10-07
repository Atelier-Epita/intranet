import { useMutation, useQueryClient } from '@tanstack/react-query';
import { type FormEvent, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { deleteSite, putSite } from '../../api/authz';
import type { Site } from '../../api/types';
import { ProblemAlert } from '../../app/ProblemAlert';
import { QueryState } from '../../app/QueryState';
import { useSession } from '../../app/SessionContext';
import { ConfirmAction } from '../../components/ConfirmAction';
import { Field } from '../../components/Field';
import { PATTERNS, serverFieldErrors } from '../../lib/forms';
import { Permissions } from '../../lib/permissions';
import { siteKeys, useSites } from '../members/queries';

const EMPTY: Site = { id: '', name: '', address: '' };

/** Sites list with create / edit / delete (settings.site.manage). */
export function SitesEditor() {
  const { t } = useTranslation();
  const { can } = useSession();
  const client = useQueryClient();
  const sites = useSites();
  const [editing, setEditing] = useState<{ site: Site; isNew: boolean } | null>(null);
  const remove = useMutation({
    mutationFn: deleteSite,
    onSuccess: () => client.invalidateQueries({ queryKey: siteKeys.all }),
  });
  const manage = can(Permissions.sitesManage);

  return (
    <section className="section" aria-labelledby="sites-title">
      <div className="page-header">
        <h3 id="sites-title">{t('organization.sites')}</h3>
        {manage && !editing && (
          <button
            type="button"
            className="button"
            onClick={() => setEditing({ site: EMPTY, isNew: true })}
          >
            {t('organization.addSite')}
          </button>
        )}
      </div>
      {editing && (
        <SiteForm
          key={editing.site.id}
          initial={editing.site}
          isNew={editing.isNew}
          onDone={() => setEditing(null)}
        />
      )}
      {remove.isError && <ProblemAlert error={remove.error} />}
      <QueryState query={sites}>
        {(items) => (
          <ul>
            {items.map((s) => (
              <li key={s.id}>
                <strong>{s.name}</strong> <code>{s.id}</code> — {s.address}{' '}
                {manage && (
                  <span className="actions">
                    <button
                      type="button"
                      className="button button-small"
                      onClick={() => setEditing({ site: s, isNew: false })}
                    >
                      {t('common.edit')}
                    </button>
                    <ConfirmAction
                      danger
                      label={t('common.delete')}
                      message={t('organization.deleteSiteConfirm', { name: s.name })}
                      onConfirm={() => remove.mutateAsync(s.id).catch(() => undefined)}
                    />
                  </span>
                )}
              </li>
            ))}
          </ul>
        )}
      </QueryState>
    </section>
  );
}

function SiteForm({
  initial,
  isNew,
  onDone,
}: {
  initial: Site;
  isNew: boolean;
  onDone: () => void;
}) {
  const { t } = useTranslation();
  const client = useQueryClient();
  const [site, setSite] = useState(initial);
  const [errors, setErrors] = useState<Record<string, string>>({});
  const mutation = useMutation({
    mutationFn: () => putSite({ ...site, name: site.name.trim(), address: site.address.trim() }),
    onSuccess: () => {
      void client.invalidateQueries({ queryKey: siteKeys.all });
      onDone();
    },
    onError: (err) => setErrors(serverFieldErrors(err)),
  });

  function onSubmit(e: FormEvent) {
    e.preventDefault();
    const found: Record<string, string> = {};
    if (!PATTERNS.site.test(site.id)) found.id = 'site';
    if (!site.name.trim()) found.name = 'required';
    else if (site.name.length > 200) found.name = 'max';
    if (site.address.length > 500) found.address = 'max';
    setErrors(found);
    if (Object.keys(found).length === 0) mutation.mutate();
  }

  return (
    <form noValidate onSubmit={onSubmit} aria-label={t('organization.siteForm')}>
      <div className="form-grid">
        <Field
          name="id"
          label={t('organization.siteId')}
          hint={t('organization.siteIdHint')}
          error={errors.id}
          required
        >
          {(a11y) => (
            <input
              {...a11y}
              className="input"
              disabled={!isNew}
              maxLength={64}
              value={site.id}
              onChange={(e) => setSite({ ...site, id: e.target.value })}
            />
          )}
        </Field>
        <Field name="name" label={t('organization.siteName')} error={errors.name} required>
          {(a11y) => (
            <input
              {...a11y}
              className="input"
              maxLength={200}
              value={site.name}
              onChange={(e) => setSite({ ...site, name: e.target.value })}
            />
          )}
        </Field>
        <Field name="address" label={t('organization.address')} error={errors.address}>
          {(a11y) => (
            <input
              {...a11y}
              className="input"
              maxLength={500}
              value={site.address}
              onChange={(e) => setSite({ ...site, address: e.target.value })}
            />
          )}
        </Field>
      </div>
      {mutation.isError && <ProblemAlert error={mutation.error} />}
      <div className="actions">
        <button type="submit" className="button button-primary" disabled={mutation.isPending}>
          {t('common.save')}
        </button>
        <button type="button" className="button" onClick={onDone}>
          {t('confirm.cancel')}
        </button>
      </div>
    </form>
  );
}
