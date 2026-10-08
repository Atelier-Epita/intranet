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
      className="relative flex flex-col gap-5 border-secondary border-l-2 pl-5"
      data-ui
    >
      {entries.map((e) => (
        <li key={e.key} className="relative min-w-0">
          <span
            aria-hidden="true"
            className="absolute top-1.5 -left-[1.6rem] size-2.5 rounded-full bg-brand-solid ring-4 ring-bg-primary"
          />
          <time dateTime={e.at} className="block text-tertiary text-xs">
            {e.date}
          </time>
          <div className="font-medium text-primary text-sm">{e.title}</div>
          {e.body && (
            <div className="mt-2 flex flex-col gap-2 text-secondary text-sm">{e.body}</div>
          )}
        </li>
      ))}
    </ol>
  );
}
