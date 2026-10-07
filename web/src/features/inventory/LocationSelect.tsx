import { Link } from '@tanstack/react-router';
import { useId, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { useLocation, useLocationChildren } from './queries';

export interface LocationSelectProps {
  site: string | undefined;
  value: string;
  onChange: (id: string) => void;
  label: string;
  /** Location excluded from the choices with its subtree (moving a node). */
  exclude?: string;
}

/** Cascading selects browsing the location tree of a site, one level per select. */
export function LocationSelect({ site, value, onChange, label, exclude }: LocationSelectProps) {
  const { t } = useTranslation();
  const current = useLocation(value || undefined);
  const [path, setPath] = useState<string[] | null>(value ? null : []);
  const resolved =
    path ??
    (current.data ? [...(current.data.ancestors ?? []).map((a) => a.id), current.data.id] : null);

  if (!site) return <p className="muted hint">{t('inventory.locations.chooseSite')}</p>;
  if (resolved === null) return <p className="muted hint">{t('common.loading')}</p>;

  function choose(level: number, id: string) {
    const next = [...(resolved ?? []).slice(0, level), ...(id ? [id] : [])];
    setPath(next);
    onChange(next.at(-1) ?? '');
  }

  const parents = ['root', ...resolved];
  return (
    <fieldset>
      <legend>{label}</legend>
      {parents.map((parent, level) => (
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
  const id = useId();
  const children = useLocationChildren(site, parent);
  const options = (children.data ?? []).filter((l) => l.id !== exclude);
  if (children.isSuccess && options.length === 0) return null;
  return (
    <div className="field">
      <label htmlFor={id} className={level === 0 ? undefined : 'visually-hidden'}>
        {t('inventory.locations.level', { level: level + 1 })}
      </label>
      <select id={id} className="input" value={value} onChange={(e) => onChange(e.target.value)}>
        <option value="">
          {level === 0 ? t('inventory.locations.none') : t('inventory.locations.here')}
        </option>
        {options.map((l) => (
          <option key={l.id} value={l.id}>
            {l.name}
          </option>
        ))}
      </select>
    </div>
  );
}

/** Breadcrumb of a location (root first), linking to the filtered inventory list. */
export function LocationBreadcrumb({ id }: { id: string | undefined }) {
  const { t } = useTranslation();
  const query = useLocation(id);
  if (!id) return <span className="muted">{t('inventory.locations.none')}</span>;
  if (!query.data) return <span className="muted">{t('common.loading')}</span>;
  const nodes = [...(query.data.ancestors ?? []), query.data];
  return (
    <nav aria-label={t('inventory.locations.breadcrumb')}>
      <ol className="breadcrumb">
        {nodes.map((n) => (
          <li key={n.id}>
            <Link to="/app/inventaire" search={{ location: n.id, site: query.data.site_id }}>
              {n.name}
            </Link>
          </li>
        ))}
      </ol>
    </nav>
  );
}
