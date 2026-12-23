import { useMutation, useQuery } from '@tanstack/react-query';
import { useNavigate } from '@tanstack/react-router';
import { Button } from '@ui/base/buttons/button';
import { Image01, Printer, QrCode01 } from '@untitledui/icons';
import { type FormEvent, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { ApiError } from '../../../api/client';
import { getItemByCode, listItems } from '../../../api/projectProduction';
import type { ItemStatus } from '../../../api/projectProductionTypes';
import type { Project } from '../../../api/projectTypes';
import { QrReader } from '../../../app/QrReader';
import { QueryState } from '../../../app/QueryState';
import { EmptyState } from '../../../components/EmptyState';
import { NarrowSearch } from '../../../components/NarrowSearch';
import { AppModal } from '../../../components/overlay/AppModal';
import { toast } from '../../../components/toast';
import { useSearchText } from '../../../lib/useSearchText';
import { itemHref } from '../overlays';
import { leftoverCount } from './nodes';
import { ProductionActivity } from './ProductionActivity';
import { ProductionBanner } from './ProductionBanner';
import { rightsOf, useProductionDialog } from './ProductionContext';
import { ProductionSummary } from './ProductionSummary';
import { ProductionTree } from './ProductionTree';
import { productionKeys, useProduction } from './queries';
import { SelectionBar } from './SelectionBar';
import type { ItemSource } from './useProductionItems';

const CODE = /^p-?[a-z0-9]{8}$/i;

/** Completion dashboard of a project: progress, sold lines with their items, people and activity. */
export function ProductionTab({ project }: { project: Project }) {
  const { t } = useTranslation();
  const query = useProduction(project.id);
  if (query.error instanceof ApiError && [403, 404].includes(query.error.status)) {
    return <p className="text-sm text-tertiary">{t('projects.production.forbidden')}</p>;
  }
  return (
    <QueryState query={query} lines={8}>
      {(data) =>
        !data.order && data.progress.items === 0 ? (
          <EmptyState
            title={t('projects.production.noOrder.title')}
            description={t('projects.production.noOrder.body')}
          />
        ) : (
          <div className="relative flex flex-col gap-6">
            <ProductionBanner project={project.id} data={data} />
            <ProductionSummaryAndTree project={project.id} data={data} />
          </div>
        )
      }
    </QueryState>
  );
}

type Data = NonNullable<ReturnType<typeof useProduction>['data']>;

function ProductionSummaryAndTree({ project, data }: { project: string; data: Data }) {
  const { t } = useTranslation();
  const rights = rightsOf(data);
  const [status, setStatus] = useState<ItemStatus | ''>('');
  const { text, setText, q } = useSearchText();
  const print = useProductionDialog('production-print');
  const designs = useProductionDialog('production-designs');
  const groups = useQuery({
    queryKey: productionKeys.items(project, 'any-group'),
    queryFn: ({ signal }) => listItems(project, { kind: 'group', limit: 1 }, signal),
  });

  const results: ItemSource | undefined =
    status || q
      ? {
          key: `results:${status}:${q}`,
          // Without a status, the pieces holding what matches are found too.
          filters: { status: status || undefined, q: q || undefined, roots: !status || undefined },
        }
      : undefined;
  const lineIds = data.lines.map((l) => l.line_id);
  const leftovers = leftoverCount(data.lines, data.progress.items);
  const folders = results
    ? [{ source: results, name: t('projects.production.results') }]
    : [
        ...((groups.data?.items.length ?? 0) > 0
          ? [
              {
                source: { key: 'groups', filters: { kind: 'group' as const } },
                name: t('projects.production.groups'),
              },
            ]
          : []),
        ...(leftovers > 0
          ? [
              {
                source: { key: 'leftovers', filters: { roots: true }, without: lineIds },
                name: t('projects.production.leftovers'),
              },
            ]
          : []),
      ];

  return (
    <>
      <ProductionSummary data={data} status={status} onStatus={setStatus} />
      <section aria-label={t('projects.production.tree')} className="flex flex-col gap-3">
        <div className="flex flex-wrap items-end gap-3">
          <SearchField text={text} onText={setText} />
          <div className="flex flex-wrap gap-2">
            <ScanButton />
            <Button
              color="secondary"
              size="md"
              iconLeading={Printer}
              onPress={() => print.open({ on: 'all' })}
            >
              {t('projects.production.labels.open')}
            </Button>
            {rights.update && (
              <Button
                color="secondary"
                size="md"
                iconLeading={Image01}
                onPress={() => designs.open()}
              >
                {t('projects.production.designs.open')}
              </Button>
            )}
          </div>
        </div>
        <ProductionTree
          // Another list: what was open does not apply.
          key={results?.key ?? 'lines'}
          project={project}
          lines={results ? [] : data.lines}
          rights={rights}
          folders={folders}
        />
      </section>
      <ProductionActivity project={project} data={data} canChange={rights.task} />
      <SelectionBar project={project} rights={rights} />
    </>
  );
}

/** Search among the items; Enter on a full code opens what it labels. */
function SearchField({ text, onText }: { text: string; onText: (text: string) => void }) {
  const { t } = useTranslation();
  const navigate = useNavigate();
  const find = useMutation({
    mutationFn: () => getItemByCode(text.trim()),
    onSuccess: (item) => {
      onText('');
      void navigate({ href: itemHref(item) });
    },
    onError: () => toast.error(t('projects.production.unknownCode', { code: text.trim() })),
  });
  function submit(e: FormEvent) {
    e.preventDefault();
    if (CODE.test(text.trim())) find.mutate();
  }
  return (
    <form onSubmit={submit} className="min-w-0 flex-1 basis-60">
      <NarrowSearch
        label={t('projects.production.search')}
        placeholder={t('projects.production.searchHint')}
        value={text}
        onChange={onText}
      />
    </form>
  );
}

/** Reads the label of a piece without leaving the project (phones and laptops with a camera). */
function ScanButton() {
  const { t } = useTranslation();
  const [open, setOpen] = useState(false);
  return (
    <>
      <Button color="secondary" size="md" iconLeading={QrCode01} onPress={() => setOpen(true)}>
        {t('projects.production.scan')}
      </Button>
      <AppModal isOpen={open} onClose={() => setOpen(false)} size="sm" title={t('ui.scan.title')}>
        {open && <QrReader onDone={() => setOpen(false)} />}
      </AppModal>
    </>
  );
}
