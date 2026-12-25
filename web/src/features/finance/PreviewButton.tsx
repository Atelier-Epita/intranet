import { useMutation } from '@tanstack/react-query';
import { Button } from '@ui/base/buttons/button';
import { Download01, Eye } from '@untitledui/icons';
import { useEffect, useState } from 'react';
import { useTranslation } from 'react-i18next';
import type { Download } from '../../api/client';
import { ProblemAlert } from '../../app/ProblemAlert';
import { AppModal } from '../../components/overlay/AppModal';
import { saveDownload } from '../../lib/download';

export interface PreviewButtonProps<I> {
  /** Validates the form; `undefined` keeps the preview closed. */
  prepare: () => I | undefined;
  fetch: (input: I) => Promise<Download>;
  size?: 'sm' | 'md';
  /** What the preview shows (default: the form, not saved). */
  lead?: string;
}

/** Shows a PDF made on request, such as the one of a form not saved yet. */
export function PreviewButton<I>({ prepare, fetch, size = 'md', lead }: PreviewButtonProps<I>) {
  const { t } = useTranslation();
  const [open, setOpen] = useState(false);
  const preview = useMutation({ mutationFn: fetch });
  return (
    <>
      <Button
        color="secondary"
        size={size}
        iconLeading={Eye}
        onPress={() => {
          const input = prepare();
          if (input === undefined) return;
          preview.mutate(input);
          setOpen(true);
        }}
      >
        {t('finance.preview.open')}
      </Button>
      {open && (
        <AppModal
          onClose={() => setOpen(false)}
          size="xl"
          title={t('finance.preview.title')}
          description={lead ?? t('finance.preview.lead')}
          footer={
            preview.data && (
              <Button
                color="secondary"
                size="md"
                iconLeading={Download01}
                onPress={() => saveDownload(preview.data)}
              >
                {t('finance.quotes.pdf')}
              </Button>
            )
          }
        >
          {preview.isError && <ProblemAlert error={preview.error} />}
          {preview.isPending && (
            <p role="status" className="text-tertiary py-10 text-center text-sm">
              {t('finance.preview.loading')}
            </p>
          )}
          {preview.data && <PdfFrame blob={preview.data.blob} title={t('finance.preview.title')} />}
        </AppModal>
      )}
    </>
  );
}

function PdfFrame({ blob, title }: { blob: Blob; title: string }) {
  const [url, setUrl] = useState<string>();
  useEffect(() => {
    const created = URL.createObjectURL(blob);
    setUrl(created);
    return () => URL.revokeObjectURL(created);
  }, [blob]);
  return (
    url && (
      <iframe
        title={title}
        src={url}
        className="ring-secondary h-[70dvh] w-full rounded-xl bg-white ring-1"
      />
    )
  );
}
