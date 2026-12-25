import type { ReactNode } from 'react';

/** Titled block of a sheet, separated from the previous one by a rule. */
export function PanelSection({ title, children }: { title: string; children: ReactNode }) {
  return (
    <section className="border-secondary flex flex-col gap-3 border-t pt-5" aria-label={title}>
      <h3 className="text-md text-primary font-semibold">{title}</h3>
      {children}
    </section>
  );
}
