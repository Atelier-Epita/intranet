import type { ReactNode } from 'react';
import { useTranslation } from 'react-i18next';
import type { summarize } from './clientList';

/** Totals of the whole list, with the send button under them. */
export function ClientSummary({
  summary,
  locked,
  children,
}: {
  summary: ReturnType<typeof summarize>;
  /** Garments already in production, counted in the totals. */
  locked: number;
  children: ReactNode;
}) {
  const { t } = useTranslation();
  return (
    <aside
      aria-labelledby="order-summary"
      className="flex flex-col gap-4 rounded-xl bg-primary p-4 ring-1 ring-secondary lg:sticky lg:top-4 lg:max-h-[calc(100dvh-2rem)] lg:overflow-y-auto"
    >
      <h2 id="order-summary" className="font-semibold text-sm text-tertiary">
        {t('orders.client.summary')}
      </h2>
      <p className="font-bold text-display-xs text-primary tabular-nums">
        {t('orders.client.total', { count: summary.total })}
      </p>
      {summary.articles.map((a) => (
        <div key={a.id} className="border-secondary border-t pt-3">
          <p className="flex justify-between gap-3 font-semibold text-md text-primary">
            <span className="min-w-0 break-words">{a.label}</span>
            <span className="tabular-nums">{a.total}</span>
          </p>
          <dl className="mt-1.5 flex flex-wrap gap-1.5">
            {a.sizes.map((s) => (
              <div key={s.size} className="flex gap-1.5 rounded-md bg-secondary px-2 py-1 text-sm">
                <dt className="text-tertiary">{s.size}</dt>
                <dd className="font-semibold text-primary tabular-nums">{s.count}</dd>
              </div>
            ))}
          </dl>
        </div>
      ))}
      {(summary.texts > 0 || locked > 0 || summary.incomplete > 0) && (
        <ul className="border-secondary border-t pt-3 text-secondary text-sm">
          {summary.texts > 0 && <li>{t('orders.client.phrases', { count: summary.texts })}</li>}
          {locked > 0 && <li>{t('orders.client.inProduction', { count: locked })}</li>}
          {summary.incomplete > 0 && (
            <li className="font-semibold text-warning-primary">
              {t('orders.client.incomplete', { count: summary.incomplete })}
            </li>
          )}
        </ul>
      )}
      {children}
    </aside>
  );
}
