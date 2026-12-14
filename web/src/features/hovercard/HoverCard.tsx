import { useQuery } from '@tanstack/react-query';
import { Link } from '@tanstack/react-router';
import { cx } from '@ui/utils/cx';
import type { ReactNode } from 'react';
import { Focusable, OverlayArrow, Tooltip, TooltipTrigger } from 'react-aria-components';
import { useTranslation } from 'react-i18next';
import { StatusBadge } from '../../components/StatusBadge';
import { HOVER_REGISTRY } from './registry';
import type { HoverKind } from './types';

/** Delay before the card opens (ms): long enough to ignore a pointer merely passing by. */
const OPEN_DELAY = 500;

/** Summary of a resource (shared cache between the card and the names resolved by links). */
export function useHoverSummary(kind: HoverKind, id: string, enabled = true) {
  const { t, i18n } = useTranslation();
  const lang = i18n.language;
  return useQuery({
    queryKey: ['hovercard', kind, id, lang],
    queryFn: ({ signal }) =>
      HOVER_REGISTRY[kind].load(id, signal, {
        t: t as unknown as (key: string, o?: Record<string, unknown>) => string,
        lang,
      }),
    enabled: enabled && Boolean(id),
    staleTime: 60_000,
    retry: false,
  });
}

function Card({ kind, id }: { kind: HoverKind; id: string }) {
  const { t } = useTranslation();
  const query = useHoverSummary(kind, id);
  const s = query.data;
  return (
    <div className="flex w-64 flex-col gap-1.5 text-sm">
      <span className="font-medium text-quaternary text-xs uppercase tracking-wide">
        {t(`hovercard.kinds.${kind}`)}
      </span>
      {query.isError && <span className="text-tertiary">{t('hovercard.unavailable')}</span>}
      {query.isPending && (
        <span className="h-4 w-40 animate-pulse rounded bg-secondary" aria-hidden="true" />
      )}
      {s && (
        <>
          <div className="flex items-start justify-between gap-2">
            <span className="min-w-0 break-words font-semibold text-primary">{s.title}</span>
            {s.status && <StatusBadge tone={s.status.tone}>{s.status.label}</StatusBadge>}
          </div>
          {s.subtitle && <span className="break-words text-tertiary text-xs">{s.subtitle}</span>}
          {s.facts && s.facts.length > 0 && (
            <dl className="m-0 grid grid-cols-[auto_1fr] gap-x-3 gap-y-0.5 text-xs">
              {s.facts.map(([label, value]) => (
                <div key={label} className="contents">
                  <dt className="text-tertiary">{label}</dt>
                  <dd className="m-0 min-w-0 break-words text-secondary">{value}</dd>
                </div>
              ))}
            </dl>
          )}
        </>
      )}
    </div>
  );
}

export interface ResourceHoverProps {
  kind: HoverKind;
  id: string;
  /** A single focusable or hoverable element (link, button, badge…). */
  children: ReactNode;
  isDisabled?: boolean;
}

/**
 * Wraps any element so that hovering or focusing it shows a short card describing the
 * resource. Nothing is fetched (nor the resource's API module loaded) until the card opens.
 */
export function ResourceHover({ kind, id, children, isDisabled }: ResourceHoverProps) {
  if (!id) return <>{children}</>;
  return (
    <TooltipTrigger delay={OPEN_DELAY} closeDelay={100} isDisabled={isDisabled}>
      <Focusable>{children as never}</Focusable>
      <Tooltip
        offset={6}
        placement="bottom start"
        className={({ isEntering, isExiting }) =>
          cx(
            'z-50 rounded-xl bg-primary p-3 shadow-lg ring-1 ring-secondary',
            isEntering && 'fade-in animate-in',
            isExiting && 'fade-out animate-out',
          )
        }
      >
        <OverlayArrow />
        <Card kind={kind} id={id} />
      </Tooltip>
    </TooltipTrigger>
  );
}

export interface ResourceLinkProps {
  kind: HoverKind;
  id: string;
  /** Text of the link; omitted, the resource name is fetched and shown. */
  children?: ReactNode;
  className?: string;
}

/** Link opening a resource (slide-out or modal of its list page) with its hovercard. */
export function ResourceLink({ kind, id, children, className }: ResourceLinkProps) {
  const name = useHoverSummary(kind, id, children === undefined);
  if (!id) return <>{children}</>;
  const { to, search } = HOVER_REGISTRY[kind].target(id);
  return (
    <ResourceHover kind={kind} id={id}>
      <Link
        to={to as never}
        search={search as never}
        className={cx('text-brand-secondary hover:underline', className)}
      >
        {children ?? name.data?.title ?? <span className="font-mono text-xs">{id}</span>}
      </Link>
    </ResourceHover>
  );
}
