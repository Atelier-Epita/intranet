import { useMutation } from '@tanstack/react-query';
import { Button } from '@ui/base/buttons/button';
import { File04 } from '@untitledui/icons';
import { fileUrl } from '../api/files';
import { ProblemAlert } from '../app/ProblemAlert';

/** Opens a stored file through a short-lived presigned URL. */
export function FileButton({ id, label }: { id: string; label: string }) {
  const open = useMutation({
    mutationFn: () => fileUrl(id),
    onSuccess: ({ url }) => {
      window.open(url, '_blank', 'noopener');
    },
  });
  return (
    <span className="flex flex-col gap-2">
      <Button
        color="secondary"
        size="sm"
        iconLeading={File04}
        isLoading={open.isPending}
        showTextWhileLoading
        onPress={() => open.mutate()}
      >
        {label}
      </Button>
      {open.isError && <ProblemAlert error={open.error} />}
    </span>
  );
}
