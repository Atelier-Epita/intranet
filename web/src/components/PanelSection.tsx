import type { ReactNode } from 'react';

/** Titled block of a slide-out or a detail page. */
export function PanelSection({
  title,
  actions,
  children,
  level: Heading = 'h3',
}: {
  title: string;
  actions?: ReactNode;
  children: ReactNode;
  level?: 'h2' | 'h3';
}) {
  return (
    <section className="flex flex-col gap-3" aria-label={title} data-ui>
      <div className="flex flex-wrap items-center justify-between gap-2">
        <Heading className="font-semibold text-md text-primary">{title}</Heading>
        {actions && <div className="flex flex-wrap gap-2">{actions}</div>}
      </div>
      {children}
    </section>
  );
}

/** Wrapping row of action buttons. */
export function ActionRow({ children }: { children: ReactNode }) {
  return <div className="flex flex-wrap items-start gap-2">{children}</div>;
}
