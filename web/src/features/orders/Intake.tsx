import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { Button } from '@ui/base/buttons/button';
import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import { closeLink, downloadTemplate, getLink, importSheet, openLink } from '../../api/orders';
import { ProblemAlert } from '../../app/ProblemAlert';
import { CopyButton } from '../../components/CopyButton';
import { FileUpload } from '../../components/form/FileUpload';
import { toast } from '../../components/toast';
import { formatDate } from '../../lib/dates';
import { saveDownload } from '../../lib/download';
import { orderKeys } from './shared';

/** The two ways a client sends its list: a spreadsheet or a link. */
export function Intake({ id }: { id: string }) {
  return (
    <>
      <Spreadsheet id={id} />
      <ClientLink id={id} />
    </>
  );
}

function Spreadsheet({ id }: { id: string }) {
  const { t } = useTranslation();
  const client = useQueryClient();
  const [file, setFile] = useState<File | null>(null);
  const template = useMutation({
    mutationFn: () => downloadTemplate(id),
    onSuccess: saveDownload,
  });
  const check = useMutation({ mutationFn: (f: File) => importSheet(id, f, true) });
  const run = useMutation({
    mutationFn: (f: File) => importSheet(id, f, false),
    onSuccess: (report) => {
      if (!report.created) return;
      toast.success(t('orders.sheet.imported', { count: report.created }));
      setFile(null);
      check.reset();
      void client.invalidateQueries({ queryKey: orderKeys.all });
    },
  });
  const report = check.data;
  const failure = template.error ?? check.error ?? run.error;
  return (
    <section className="flex flex-col gap-3">
      <h3 className="font-semibold text-md text-primary">{t('orders.sheet.title')}</h3>
      <p className="text-sm text-tertiary">{t('orders.sheet.hint')}</p>
      <Button
        color="secondary"
        className="self-start"
        isLoading={template.isPending}
        onPress={() => template.mutate()}
      >
        {t('orders.sheet.download')}
      </Button>
      <FileUpload
        label={t('orders.sheet.upload')}
        value={file}
        onChange={(next) => {
          setFile(next);
          run.reset();
          if (next) check.mutate(next);
          else check.reset();
        }}
      />
      {failure ? <ProblemAlert error={failure} /> : null}
      {report && report.errors.length > 0 && (
        <ul role="alert" className="text-error-primary text-sm">
          {report.errors.map((e) => (
            <li key={`${e.row}-${e.column}`}>
              {t('orders.sheet.error', {
                row: e.row,
                column: e.column,
                message: t(`orders.sheet.errors.${e.message}`, t('orders.sheet.errors.invalid')),
              })}
            </li>
          ))}
        </ul>
      )}
      {file && report && !report.errors.length && report.items > 0 && (
        <Button className="self-start" isLoading={run.isPending} onPress={() => run.mutate(file)}>
          {t('orders.sheet.confirm', { count: report.items })}
        </Button>
      )}
    </section>
  );
}

function ClientLink({ id }: { id: string }) {
  const { t, i18n } = useTranslation();
  const client = useQueryClient();
  const key = orderKeys.sub(id, 'link');
  const query = useQuery({ queryKey: key, queryFn: ({ signal }) => getLink(id, signal) });
  const [url, setUrl] = useState('');
  const refresh = () => client.invalidateQueries({ queryKey: key });
  const create = useMutation({
    mutationFn: () => openLink(id),
    onSuccess: (state) => {
      // In the fragment, the token is never sent to a server.
      setUrl(`${window.location.origin}/commande#${state.token}`);
      void refresh();
    },
  });
  const close = useMutation({
    mutationFn: () => closeLink(id),
    onSuccess: () => {
      setUrl('');
      void refresh();
    },
  });
  const failure = query.error ?? create.error ?? close.error;
  return (
    <section className="flex flex-col gap-3">
      <h3 className="font-semibold text-md text-primary">{t('orders.link.title')}</h3>
      <p className="text-sm text-tertiary">{t('orders.link.hint')}</p>
      {failure ? <ProblemAlert error={failure} /> : null}
      {query.data?.link && (
        <p className="text-primary text-sm">
          {t('orders.link.open', { date: formatDate(query.data.link.expires_at, i18n.language) })}
        </p>
      )}
      {url && (
        <div className="flex flex-col gap-2 rounded-xl bg-secondary p-3">
          <p className="break-all text-primary text-sm">{url}</p>
          <p className="text-sm text-tertiary">{t('orders.link.once')}</p>
          <div>
            <CopyButton value={url} />
          </div>
        </div>
      )}
      <div className="flex flex-wrap gap-3">
        <Button color="secondary" isLoading={create.isPending} onPress={() => create.mutate()}>
          {t(query.data?.open ? 'orders.link.renew' : 'orders.link.create')}
        </Button>
        {query.data?.open && (
          <Button color="link-destructive" onPress={() => close.mutate()}>
            {t('orders.link.close')}
          </Button>
        )}
      </div>
    </section>
  );
}
