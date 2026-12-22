import type { ReactNode } from 'react';

/** Label and value side by side in a `<dl>` divided by rules. */
export function DetailRow({ label, children }: { label: ReactNode; children: ReactNode }) {
  return (
    <div className="grid @md:grid-cols-[11rem_minmax(0,1fr)] @md:gap-4 gap-1 py-3">
      <dt className="font-medium text-sm text-tertiary">{label}</dt>
      <dd className="min-w-0 break-words text-primary text-sm max-sm:text-md">{children}</dd>
    </div>
  );
}
