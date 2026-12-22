import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import { deviceArn } from '../../api/devices';
import type { Device } from '../../api/deviceTypes';
import { useSession } from '../../app/SessionContext';
import { Permissions } from '../../lib/permissions';
import { OwnerFiles } from '../common/OwnerFiles';
import { ProjectPicker } from '../projects/ProjectPicker';

const ACCEPT = ['.svg', '.pdf', '.dst', '.exp', '.pes', '.jef', '.png', '.jpg', '.jpeg', '.webp'];

/** Designs of a machine or a project (files with the purpose `design`). */
function DesignFiles(props: { owner: string; writable: boolean; title: string }) {
  const { owner, writable, title } = props;
  return (
    <section aria-label={title} className="flex flex-col gap-3">
      <h4 className="font-semibold text-primary text-sm">{title}</h4>
      <OwnerFiles
        owner={owner}
        purpose="design"
        accept={ACCEPT}
        writable={writable}
        label={title}
        texts="devices.library"
        nameClassName="block max-w-[max(11rem,30cqi)] truncate"
      />
    </section>
  );
}

/** Design library of a cutter or embroidery machine, plus the designs of a chosen project. */
export function LibraryTab({ device }: { device: Device }) {
  const { t } = useTranslation();
  const { can } = useSession();
  const [projectId, setProjectId] = useState('');
  const writable = can(Permissions.deviceFileManage) || can(Permissions.devicesUpdate);
  return (
    <section aria-labelledby="library-title" className="flex flex-col gap-6">
      <h3 id="library-title" className="font-semibold text-md text-primary">
        {t('devices.library.title')}
      </h3>
      <DesignFiles
        owner={deviceArn(device)}
        writable={writable}
        title={t('devices.library.device')}
      />
      <ProjectPicker
        label={t('devices.library.project')}
        value={projectId}
        site={device.site_id}
        onChange={setProjectId}
      />
      {projectId && (
        <DesignFiles
          key={projectId}
          owner={`atl:projects:${device.site_id}:project/${projectId}`}
          writable
          title={t('devices.library.projectFiles')}
        />
      )}
    </section>
  );
}
