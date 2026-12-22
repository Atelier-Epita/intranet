import { useTranslation } from 'react-i18next';
import { formatMoney } from '../../../lib/money';

export interface BarRow {
  key: string;
  label: string;
  cents: number;
  detail?: string;
  color?: string;
}

/** Labelled horizontal bars sharing one scale; the amounts are printed, so colour is decorative. */
export function HorizontalBars({ rows }: { rows: BarRow[] }) {
  const { i18n } = useTranslation();
  const max = Math.max(1, ...rows.map((r) => r.cents));
  return (
    <ul className="flex flex-col gap-3">
      {rows.map((r) => (
        <li key={r.key} className="flex flex-col gap-1">
          <div className="flex items-baseline justify-between gap-3 text-sm">
            <span className="min-w-0 truncate text-secondary">
              {r.label}
              {r.detail && <span className="text-tertiary"> · {r.detail}</span>}
            </span>
            <span className="shrink-0 font-medium text-primary tabular-nums">
              {formatMoney(r.cents, i18n.language)}
            </span>
          </div>
          <div className="h-2 w-full overflow-hidden rounded-full bg-quaternary" aria-hidden="true">
            <span
              className="block h-full rounded-full"
              style={{
                width: `${(r.cents / max) * 100}%`,
                background: r.color ?? 'var(--color-blue-600)',
              }}
            />
          </div>
        </li>
      ))}
    </ul>
  );
}
