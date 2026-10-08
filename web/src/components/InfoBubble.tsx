import { ChevronDown, InfoCircle } from '@untitledui/icons';
import type { ReactNode } from 'react';

/** Disclosure documenting a format (e.g. CSV import); keyboard and screen reader friendly. */
export function InfoBubble({ label, children }: { label: string; children: ReactNode }) {
  return (
    <details
      className="group mb-4 rounded-xl bg-primary text-sm ring-1 ring-secondary open:bg-secondary"
      data-ui
    >
      <summary className="flex min-h-11 cursor-pointer list-none items-center gap-2 px-4 py-2 font-semibold text-secondary">
        <InfoCircle className="size-5 shrink-0 text-fg-brand-primary" aria-hidden="true" />
        <span className="flex-1">{label}</span>
        <ChevronDown
          className="size-4 shrink-0 text-fg-quaternary transition-transform group-open:rotate-180"
          aria-hidden="true"
        />
      </summary>
      <div className="legacy-flow px-4 pb-4 text-tertiary">{children}</div>
    </details>
  );
}
