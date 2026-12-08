import { cx } from '@ui/utils/cx';
import { Check, ChevronRight } from '@untitledui/icons';
import { useTranslation } from 'react-i18next';
import type { Garment, Marking } from '../../api/orderTypes';
import { StatusBadge } from '../../components/StatusBadge';

/** The size as on the neck label: what is looked for on the shelf. */
export function SizeTag({ size }: { size: string }) {
  const { t } = useTranslation();
  return (
    <span className="flex size-12 shrink-0 items-center justify-center rounded-lg bg-secondary font-bold text-lg text-primary ring-1 ring-secondary ring-inset">
      <span className="sr-only">{t('orders.garments.size')} </span>
      {size}
    </span>
  );
}

export const needsFile = (m: Marking) => Boolean(m.text) && !m.file_id && m.status !== 'done';

/** One garment on a line: size, who it is for, its texts and its markings. */
export function GarmentRow({ garment, onOpen }: { garment: Garment; onOpen: () => void }) {
  const { t } = useTranslation();
  const texts = garment.markings.flatMap((m) => (m.text ? [m.text] : []));
  return (
    <button
      type="button"
      onClick={onOpen}
      className="flex w-full cursor-pointer items-center gap-3 p-3 text-left outline-focus-ring hover:bg-primary_hover focus-visible:outline-2 focus-visible:-outline-offset-2"
    >
      <SizeTag size={garment.size} />
      <span className="flex min-w-0 flex-1 flex-col gap-1 lg:flex-row lg:items-center lg:gap-4">
        <span className="min-w-0 lg:w-64 lg:shrink-0">
          <span className="block truncate font-semibold text-md text-primary">
            {garment.recipient}
          </span>
          <span className="block truncate text-sm text-tertiary">
            {[garment.article, garment.color].filter(Boolean).join(' ')}, {garment.project_name}
          </span>
        </span>
        <span className="min-w-0 flex-1 truncate text-md text-primary">
          {texts.map((v) => `« ${v} »`).join(', ')}
        </span>
        <span className="flex flex-wrap items-center gap-1.5">
          {garment.markings.map((m) => (
            <span
              key={m.id}
              className={cx(
                'flex items-center gap-1 rounded-full px-2 py-0.5 text-sm ring-1 ring-inset',
                m.status === 'done'
                  ? 'text-success-primary ring-success_subtle'
                  : m.status === 'failed'
                    ? 'text-error-primary ring-error_subtle'
                    : 'text-secondary ring-secondary',
              )}
            >
              {m.status === 'done' && <Check className="size-3.5" aria-hidden="true" />}
              {m.operation.label}
              {m.status !== 'todo' && m.status !== 'claimed' && (
                <span className="sr-only"> ({t(`orders.taskStatuses.${m.status}`)})</span>
              )}
            </span>
          ))}
          {garment.markings.some(needsFile) && (
            <StatusBadge tone="warning">{t('orders.garments.toPrepare')}</StatusBadge>
          )}
        </span>
      </span>
      <ChevronRight className="size-5 shrink-0 text-fg-quaternary" aria-hidden="true" />
    </button>
  );
}
