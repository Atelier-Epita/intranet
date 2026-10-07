import { useMutation } from '@tanstack/react-query';
import { fileUrl } from '../../api/files';
import { ProblemAlert } from '../../app/ProblemAlert';

/** Opens a stored file through a short-lived presigned URL. */
export function FileLink({ id, label }: { id: string; label: string }) {
  const open = useMutation({
    mutationFn: () => fileUrl(id),
    onSuccess: ({ url }) => {
      window.open(url, '_blank', 'noopener');
    },
  });
  return (
    <>
      <button
        type="button"
        className="button button-small"
        disabled={open.isPending}
        onClick={() => open.mutate()}
      >
        {label}
      </button>
      {open.isError && <ProblemAlert error={open.error} />}
    </>
  );
}
