import type { ReactNode } from 'react';
import { useTranslation } from 'react-i18next';
import type { Personalization } from '../../api/personalizationTypes';
import { FileImage } from '../../components/PhotoGallery';
import { TreeView } from '../../components/tree/TreeView';
import { FileLink } from './FileValueView';
import { depthFirst, type TreeLine } from './lineOrder';
import { isImage } from './personalization';

/** Most thumbnails of a document: the other pictures are links. */
const MAX_THUMBS = 6;

/** Saved line, ready to be shown. */
export interface ViewLine extends TreeLine {
  description: string;
  details?: string;
  /** Short facts under the name. */
  notes?: readonly (string | false | undefined)[];
  quantity: string;
  /** Price of one unit. */
  price: string;
  net: string;
  personalization?: readonly Personalization[];
  /** Badge, button… of the line. */
  extra?: ReactNode;
}

/** Places of the thumbnails: each picture once, a few in all. */
export function thumbPlaces(
  lines: readonly Pick<ViewLine, 'key' | 'personalization'>[],
): ReadonlySet<string> {
  const files = new Set<string>();
  const places = new Set<string>();
  for (const line of lines) {
    for (const file of (line.personalization ?? []).flatMap((p) => p.files ?? [])) {
      if (!isImage(file) || files.has(file.id) || files.size >= MAX_THUMBS) continue;
      files.add(file.id);
      places.add(`${line.key} ${file.id}`);
    }
  }
  return places;
}

/** Read-only lines of an order or a document, each with its options and personalisation. */
export function LinesView({ label, lines }: { label: string; lines: readonly ViewLine[] }) {
  const { t } = useTranslation();
  const ordered = depthFirst(lines);
  const keys = new Set(ordered.map((l) => l.key));
  const thumbs = thumbPlaces(ordered);
  return (
    <TreeView<ViewLine>
      label={label}
      nodes={ordered.map((l) => ({
        id: l.key,
        parentId: l.parent && keys.has(l.parent) ? l.parent : null,
        label: l.description,
        data: l,
      }))}
      renderRow={({ data: l }) => (
        <span className="flex min-w-0 flex-1 flex-wrap items-start gap-x-4 gap-y-1 py-1.5 text-sm">
          <span className="flex min-w-0 flex-1 basis-48 flex-col gap-1">
            <span className="break-words font-medium text-primary">{l.description}</span>
            {[l.details, ...(l.notes ?? [])].filter(Boolean).map((note) => (
              <span key={String(note)} className="text-tertiary text-xs">
                {note}
              </span>
            ))}
            {l.personalization?.map((p) => (
              <PersonalizationView key={p.key} line={l.key} value={p} thumbs={thumbs} />
            ))}
            {l.extra}
          </span>
          <span className="ml-auto flex shrink-0 flex-col items-end tabular-nums">
            <span className="font-medium text-primary">{l.net}</span>
            <span className="text-tertiary text-xs">
              {t('sales.lines.quantityPrice', { quantity: l.quantity, price: l.price })}
            </span>
          </span>
        </span>
      )}
    />
  );
}

function PersonalizationView({
  line,
  value,
  thumbs,
}: {
  line: string;
  value: Personalization;
  thumbs: ReadonlySet<string>;
}) {
  const files = value.files ?? [];
  const shown = files.filter((f) => thumbs.has(`${line} ${f.id}`));
  return (
    <span className="flex flex-col gap-1 text-xs">
      <span className="flex flex-wrap gap-x-1.5 text-tertiary">
        <span>{value.label} :</span>
        {value.text && (
          <span className="whitespace-pre-line break-words text-primary">{value.text}</span>
        )}
        {files.map((f) => (
          <FileLink key={f.id} file={f} />
        ))}
      </span>
      {shown.length > 0 && (
        <span className="flex flex-wrap gap-2">
          {shown.map((f) => (
            <FileImage key={f.id} fileId={f.id} alt={f.name} className="size-14" />
          ))}
        </span>
      )}
    </span>
  );
}
