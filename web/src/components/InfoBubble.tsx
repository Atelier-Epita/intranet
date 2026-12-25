import { ChevronDown, InfoCircle } from '@untitledui/icons';
import type { ReactNode } from 'react';

/** Disclosure documenting a format (e.g. CSV import); keyboard and screen reader friendly. */
export function InfoBubble({ label, children }: { label: string; children: ReactNode }) {
  return (
    <details
      className="group bg-primary ring-secondary open:bg-secondary mb-4 rounded-xl text-sm ring-1"
      data-ui
    >
      <summary className="text-secondary flex min-h-11 cursor-pointer list-none items-center gap-2 px-4 py-2 font-semibold">
        <InfoCircle className="text-fg-brand-primary size-5 shrink-0" aria-hidden="true" />
        <span className="flex-1">{label}</span>
        <ChevronDown
          className="text-fg-quaternary size-4 shrink-0 transition-transform group-open:rotate-180"
          aria-hidden="true"
        />
      </summary>
      <div className="legacy-flow text-tertiary px-4 pb-4">{children}</div>
    </details>
  );
}
