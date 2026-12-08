import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { Button } from '@ui/base/buttons/button';
import { FileTrigger } from 'react-aria-components';
import { useTranslation } from 'react-i18next';
import { fileUrl, uploadFile } from '../../api/files';
import { setTaskFile } from '../../api/orders';
import type { Task } from '../../api/orderTypes';
import { getProject, projectArn } from '../../api/projects';
import { ProblemAlert } from '../../app/ProblemAlert';
import { StatusBadge } from '../../components/StatusBadge';
import { toast } from '../../components/toast';
import { projectKeys } from '../projects/queries';
import { orderKeys } from './shared';

/** Opens a stored file, for download or preview. */
export async function openFile(fileId: string) {
  const { url } = await fileUrl(fileId, 'original');
  window.open(url, '_blank', 'noopener');
}

/**
 * The machine file of one personalised garment: whoever digitises the text attaches it, whoever
 * runs the machine downloads it.
 */
export function TaskFile({ projectId, task }: { projectId: string; task: Task }) {
  const { t } = useTranslation();
  const client = useQueryClient();
  const project = useQuery({
    queryKey: projectKeys.detail(projectId),
    queryFn: ({ signal }) => getProject(projectId, signal),
  });
  const attach = useMutation({
    mutationFn: async (file: File) => {
      if (!project.data) return;
      const owner = projectArn(project.data);
      const stored = await uploadFile(file, { owner, purpose: 'document' });
      await setTaskFile(projectId, task.id, stored.id);
    },
    onSuccess: () => {
      toast.success(t('orders.files.attached'));
      void client.invalidateQueries({ queryKey: orderKeys.all });
    },
  });
  const show = useMutation({ mutationFn: openFile });
  const { file_id: fileId } = task;
  const failure = attach.error ?? show.error ?? project.error;

  return (
    <div className="flex flex-col gap-2 pt-2">
      <div className="flex flex-wrap items-center gap-3">
        {fileId ? (
          <Button size="sm" color="secondary" onPress={() => show.mutate(fileId)}>
            {t('orders.files.download')}
          </Button>
        ) : (
          <StatusBadge tone="warning">{t('orders.files.toPrepare')}</StatusBadge>
        )}
        <FileTrigger
          onSelect={(files) => {
            const file = files?.[0];
            if (file) attach.mutate(file);
          }}
        >
          <Button
            size="sm"
            color={fileId ? 'link-gray' : 'secondary'}
            isLoading={attach.isPending}
            isDisabled={!project.data}
          >
            {t(fileId ? 'orders.files.replace' : 'orders.files.attach')}
          </Button>
        </FileTrigger>
      </div>
      {failure ? <ProblemAlert error={failure} /> : null}
    </div>
  );
}
