import { useTranslation } from 'react-i18next';
import type { Grant } from '../../api/authzTypes';
import { projectGrantResource } from '../../api/projects';
import type { Project } from '../../api/projectTypes';
import { QueryState } from '../../app/QueryState';
import { groupByService, usePermissionCatalogue } from '../authz/queries';

export interface ProjectPermissionsProps {
  project: Pick<Project, 'id' | 'site_id'>;
  /** Permission names currently granted on the project. */
  value: string[];
  onChange: (names: string[]) => void;
  legend: string;
  disabled?: boolean;
}

/** Grants of a list of permission names on every resource of a project. */
export function projectGrants(project: Pick<Project, 'id' | 'site_id'>, names: string[]): Grant[] {
  const resource = projectGrantResource(project);
  return names.map((permission) => ({ permission, resource }));
}

/** Permission names of grants (any resource of the project). */
export function grantNames(grants: Grant[] | undefined): string[] {
  return [...new Set((grants ?? []).map((g) => g.permission))];
}

/** Checkboxes of the project-scoped permissions of the catalogue, grouped by service. */
export function ProjectPermissions({
  project,
  value,
  onChange,
  legend,
  disabled,
}: ProjectPermissionsProps) {
  const { t } = useTranslation();
  const catalogue = usePermissionCatalogue();
  const set = new Set(value);
  const toggle = (name: string) =>
    onChange(set.has(name) ? value.filter((v) => v !== name) : [...value, name]);
  return (
    <fieldset>
      <legend>{legend}</legend>
      <p className="muted hint">
        <code>{projectGrantResource(project)}</code>
      </p>
      <QueryState query={catalogue}>
        {(perms) =>
          groupByService(perms.filter((p) => p.scope === 'project')).map(([service, list]) => (
            <fieldset key={service} className="checks">
              <legend>{t(`grants.services.${service}`, { defaultValue: service })}</legend>
              {list.map((p) => (
                <label key={p.name}>
                  <input
                    type="checkbox"
                    checked={set.has(p.name)}
                    disabled={disabled}
                    onChange={() => toggle(p.name)}
                  />{' '}
                  <code>{p.name}</code>
                </label>
              ))}
            </fieldset>
          ))
        }
      </QueryState>
    </fieldset>
  );
}
