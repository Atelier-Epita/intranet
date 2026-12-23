import { useMutation } from '@tanstack/react-query';
import { File04, Image01 } from '@untitledui/icons';
import { useTranslation } from 'react-i18next';
import { fileUrl } from '../../api/files';
import type { PersonalizationFile } from '../../api/personalizationTypes';
import { useProblemMessage } from '../../app/ProblemAlert';
import { FileImage } from '../../components/PhotoGallery';
import { useObjectUrl } from '../../lib/useObjectUrl';
import { type FileValue, isImage } from './personalization';

const THUMB = 'size-14 shrink-0';

/** Small picture of a file, stored or just picked. */
export function FileThumb({ file }: { file: FileValue }) {
  const local = useObjectUrl(file.file);
  if (!file.file) return <FileImage fileId={file.id} alt={file.name} className={THUMB} />;
  return (
    <img
      src={local}
      alt={file.name}
      className={`${THUMB} rounded-lg bg-secondary object-cover ring-1 ring-secondary`}
    />
  );
}

/** Name of a stored file, which opens it. */
export function FileLink({ file }: { file: PersonalizationFile }) {
  const { t } = useTranslation();
  const problem = useProblemMessage();
  const open = useMutation({
    mutationFn: () => fileUrl(file.id),
    onSuccess: ({ url }) => {
      window.open(url, '_blank', 'noopener');
    },
  });
  const Icon = isImage(file) ? Image01 : File04;
  return (
    <span className="inline-flex max-w-full flex-col">
      <button
        type="button"
        className="inline-flex max-w-full cursor-pointer items-center gap-1 rounded text-left text-brand-secondary outline-focus-ring hover:underline focus-visible:outline-2"
        title={t('sales.lines.openFile')}
        onClick={() => open.mutate()}
      >
        <Icon className="size-3.5 shrink-0" aria-hidden="true" />
        <span className="truncate">{file.name}</span>
      </button>
      {open.isError && (
        <span role="alert" className="text-error-primary">
          {problem(open.error)}
        </span>
      )}
    </span>
  );
}
