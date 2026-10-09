import type { ReactNode } from 'react';

/** Titled block of a slide-out, separated from the previous one by a rule. */
export function PanelSection({ title, children }: { title: string; children: ReactNode }) {
  return (
    <section className="flex flex-col gap-3 border-secondary border-t pt-5" aria-label={title}>
      <h3 className="font-semibold text-md text-primary">{title}</h3>
      {children}
    </section>
  );
}
