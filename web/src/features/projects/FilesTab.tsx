import { useTranslation } from 'react-i18next';
import { projectArn } from '../../api/projects';
import type { Project } from '../../api/projectTypes';
import { OwnerFiles } from '../common/OwnerFiles';
import { capable } from './queries';

/** Files of a project (files service, owner = project ARN): list, download, upload, delete. */
export function FilesTab({ project }: { project: Project }) {
  const { t } = useTranslation();
  const label = t('projects.tabs.files');
  return (
    <section aria-labelledby="files-title" className="flex flex-col gap-4">
      <h3 id="files-title" className="font-semibold text-md text-primary">
        {label}
      </h3>
      <OwnerFiles
        owner={projectArn(project)}
        purpose="document"
        writable={capable(project, 'files_write')}
        label={label}
        texts="projects.files"
      />
    </section>
  );
}
