import type { StatusTone } from '../../components/StatusBadge';

/** Resource kinds a hovercard can describe. */
export const HOVER_KINDS = [
  'member',
  'project',
  'item',
  'location',
  'event',
  'sheet',
  'customer',
  'supplier',
  'quote',
  'invoice',
  'purchase',
  'expense',
  'order',
  'product',
  'device',
] as const;
export type HoverKind = (typeof HOVER_KINDS)[number];

/** Short, display-ready description of a resource (a handful of facts at most). */
export interface HoverSummary {
  title: string;
  subtitle?: string;
  status?: { label: string; tone: StatusTone };
  /** Label / value pairs, three at most. */
  facts?: [label: string, value: string][];
}

/** Display helpers handed to the summarizers. */
export interface HoverContext {
  t: (key: string, options?: Record<string, unknown>) => string;
  lang: string;
}

/** Router target of a resource (the list page opens its slide-out or modal from the search). */
export interface HoverTarget {
  to: string;
  search: Record<string, string>;
}

export interface HoverDef {
  /** Fetches the resource and reduces it to its summary. */
  load: (id: string, signal: AbortSignal, ctx: HoverContext) => Promise<HoverSummary>;
  target: (id: string) => HoverTarget;
}
