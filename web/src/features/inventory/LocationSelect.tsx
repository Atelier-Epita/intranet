import { Link } from '@tanstack/react-router';
import { cx } from '@ui/utils/cx';
import { ChevronRight } from '@untitledui/icons';
import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import { SelectField } from '../../components/form/fields';
import { useLocation, useLocationChildren } from './queries';

const NONE = '__none';

export interface LocationSelectProps {
  site: string | undefined;
  value: string;
  onChange: (id: string) => void;
  label: string;
  /** Location excluded from the choices with its subtree (moving a node). */
  exclude?: string;
  className?: string;
}

/** Cascading selects browsing the location tree of a site, one level per select. */
export function LocationSelect({
  site,
  value,
  onChange,
  label,
  exclude,
  className,
}: LocationSelectProps) {
  const { t } = useTranslation();
  const current = useLocation(value || undefined);
  const [path, setPath] = useState<string[] | null>(value ? null : []);
  const resolved =
    path ??
    (current.data ? [...(current.data.ancestors ?? []).map((a) => a.id), current.data.id] : null);

  function choose(level: number, id: string) {
    const next = [...(resolved ?? []).slice(0, level), ...(id ? [id] : [])];
    setPath(next);
    onChange(next.at(-1) ?? '');
  }

  return (
    <fieldset className={cx('flex min-w-0 flex-col gap-2', className)} data-ui>
      <legend className="mb-1.5 font-medium text-secondary text-sm">{label}</legend>
      {!site && <p className="text-sm text-tertiary">{t('inventory.locations.chooseSite')}</p>}
      {site && resolved === null && <p className="text-sm text-tertiary">{t('common.loading')}</p>}
      {site && resolved && (
        <div className="flex flex-wrap items-end gap-3 [&>*]:w-full sm:[&>*]:w-48">
          {['root', ...resolved].map((parent, level) => (
            <Level
              key={parent}
              site={site}
              parent={parent}
              level={level}
              value={resolved[level] ?? ''}
              exclude={exclude}
              onChange={(id) => choose(level, id)}
            />
          ))}
        </div>
      )}
    </fieldset>
  );
}

interface LevelProps {
  site: string;
  parent: string;
  level: number;
  value: string;
  exclude?: string;
  onChange: (id: string) => void;
}

function Level({ site, parent, level, value, exclude, onChange }: LevelProps) {
  const { t } = useTranslation();
  const children = useLocationChildren(site, parent);
  const options = (children.data ?? []).filter((l) => l.id !== exclude);
  if (children.isSuccess && options.length === 0) return null;
  const none = level === 0 ? t('inventory.locations.none') : t('inventory.locations.here');
  return (
    <SelectField
      label={t('inventory.locations.level', { level: level + 1 })}
      options={[{ id: NONE, label: none }, ...options.map((l) => ({ id: l.id, label: l.name }))]}
      value={value || NONE}
      onChange={(id) => onChange(id === NONE ? '' : id)}
    />
  );
}

/** Breadcrumb of a location (root first), linking to the filtered inventory list. */
export function LocationBreadcrumb({ id }: { id: string | undefined }) {
  const { t } = useTranslation();
  const query = useLocation(id);
  if (!id) return <span className="text-tertiary">{t('inventory.locations.none')}</span>;
  if (!query.data) return <span className="text-tertiary">{t('common.loading')}</span>;
  const nodes = [...(query.data.ancestors ?? []), query.data];
  return (
    <nav aria-label={t('inventory.locations.breadcrumb')}>
      <ol className="flex flex-wrap items-center gap-1">
        {nodes.map((n, i) => (
          <li key={n.id} className="flex min-w-0 items-center gap-1">
            {i > 0 && (
              <ChevronRight className="size-4 shrink-0 text-fg-quaternary" aria-hidden="true" />
            )}
            <Link
              to="/app/inventory"
              search={{ location: n.id, site: query.data.site_id }}
              className="truncate font-medium text-brand-secondary hover:underline"
            >
              {n.name}
            </Link>
          </li>
        ))}
      </ol>
    </nav>
  );
}
