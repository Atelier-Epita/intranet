import type { ReactNode } from 'react';

/** Label and value side by side in a `<dl>` divided by rules. */
export function DetailRow({ label, children }: { label: ReactNode; children: ReactNode }) {
  return (
    <div className="grid gap-1 py-3 @md:grid-cols-[11rem_minmax(0,1fr)] @md:gap-4">
      <dt className="text-tertiary text-sm font-medium">{label}</dt>
      <dd className="text-primary max-sm:text-md min-w-0 text-sm break-words">{children}</dd>
    </div>
  );
}
