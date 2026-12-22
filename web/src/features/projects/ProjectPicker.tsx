import { useTranslation } from 'react-i18next';
import { getProject, listProjects } from '../../api/projects';
import type { Project } from '../../api/projectTypes';
import { ClearablePicker, type PickerProps } from '../../components/form/ClearablePicker';
import { projectKeys } from './queries';

export interface ProjectPickerProps extends PickerProps<Project> {
  /** Restricts the search to a site. */
  site?: string;
}

/** Project picker: browse initial suggestions or type to search by name or tag. */
export function ProjectPicker({ site, ...props }: ProjectPickerProps) {
  const { t } = useTranslation();
  return (
    <ClearablePicker<Project>
      {...props}
      aria-label={t('projects.picker.label')}
      resolve={getProject}
      resolveKey={projectKeys.detail(props.value)}
      search={async (q, signal) => (await listProjects({ q, site, limit: 10 }, signal)).items}
      queryKey={[...projectKeys.lists(), 'picker', site]}
      getLabel={(p) => p.name}
      getDescription={(p) => p.site_id}
      placeholder={t('projects.picker.placeholder')}
      clearLabel={t('projects.picker.clear')}
    />
  );
}
