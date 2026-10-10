import { Checkbox } from '@ui/base/checkbox/checkbox';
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
    <fieldset className="flex min-w-0 flex-col gap-3">
      <legend className="mb-1 font-semibold text-primary text-sm">{legend}</legend>
      <p className="break-all text-tertiary text-xs">
        <code>{projectGrantResource(project)}</code>
      </p>
      <QueryState query={catalogue}>
        {(perms) =>
          groupByService(perms.filter((p) => p.scope === 'project')).map(([service, list]) => (
            <fieldset key={service} className="min-w-0 rounded-lg p-3 ring-1 ring-secondary">
              <legend className="px-1 font-medium text-secondary text-sm">
                {t(`grants.services.${service}`, { defaultValue: service })}
              </legend>
              <div className="flex flex-wrap gap-x-4 gap-y-2">
                {list.map((p) => (
                  <Checkbox
                    key={p.name}
                    label={<code className="text-xs">{p.name}</code>}
                    isSelected={set.has(p.name)}
                    isDisabled={disabled}
                    onChange={() => toggle(p.name)}
                  />
                ))}
              </div>
            </fieldset>
          ))
        }
      </QueryState>
    </fieldset>
  );
}
