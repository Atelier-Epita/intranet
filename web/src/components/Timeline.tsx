import type { ReactNode } from 'react';

export interface TimelineEntry {
  key: string;
  /** ISO instant. */
  at: string;
  /** Formatted date shown above the title. */
  date: string;
  title: ReactNode;
  body?: ReactNode;
}

/** Vertical history (oldest or newest first, as given) with a dot per entry. */
export function Timeline({ entries, label }: { entries: TimelineEntry[]; label?: string }) {
  return (
    <ol
      aria-label={label}
      className="border-secondary relative flex flex-col gap-5 border-l-2 pl-5"
      data-ui
    >
      {entries.map((e) => (
        <li key={e.key} className="relative min-w-0">
          <span
            aria-hidden="true"
            className="bg-brand-solid ring-bg-primary absolute top-1.5 -left-[1.6rem] size-2.5 rounded-full ring-4"
          />
          <time dateTime={e.at} className="text-tertiary block text-xs">
            {e.date}
          </time>
          <div className="text-primary text-sm font-medium">{e.title}</div>
          {e.body && (
            <div className="text-secondary mt-2 flex flex-col gap-2 text-sm">{e.body}</div>
          )}
        </li>
      ))}
    </ol>
  );
}
