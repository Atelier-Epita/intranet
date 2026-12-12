import { useTranslation } from 'react-i18next';
import { formatMoney } from '../../../lib/money';
import type { MonthPoint } from './CashflowChart';
import { compactEuro, monthLabel, niceTicks } from './scale';

const W = 640;
const H = 200;
const PAD = { top: 12, right: 12, bottom: 28, left: 48 };

/** Cumulative net cash (received − paid) over the period, as a single line. */
export function NetChart({ points }: { points: MonthPoint[] }) {
  const { t, i18n } = useTranslation();
  let run = 0;
  const series = points.map((p) => {
    run += p.in_cents - p.out_cents;
    return { month: p.month, value: run };
  });
  const lo = Math.min(0, ...series.map((s) => s.value));
  const hi = Math.max(0, ...series.map((s) => s.value));
  const span = Math.max(1, hi - lo);
  const innerW = W - PAD.left - PAD.right;
  const innerH = H - PAD.top - PAD.bottom;
  const x = (i: number) =>
    PAD.left + (series.length === 1 ? innerW / 2 : (innerW * i) / (series.length - 1));
  const y = (v: number) => PAD.top + innerH - ((v - lo) / span) * innerH;
  const ticks = [lo, ...niceTicks(hi, 3).filter((v) => v > 0)].filter(
    (v, i, a) => a.indexOf(v) === i,
  );
  const last = series[series.length - 1];
  const path = series.map((s, i) => `${i ? 'L' : 'M'}${x(i)},${y(s.value)}`).join(' ');
  return (
    <figure className="flex flex-col gap-2">
      <svg
        viewBox={`0 0 ${W} ${H}`}
        className="h-auto w-full"
        role="img"
        aria-label={t('finance.dashboard.charts.net')}
      >
        {[...new Set([...ticks, 0])].map((v) => (
          <g key={v}>
            <line
              x1={PAD.left}
              x2={W - PAD.right}
              y1={y(v)}
              y2={y(v)}
              stroke={v === 0 ? 'var(--color-border-primary)' : 'var(--color-border-secondary)'}
              strokeWidth={1}
            />
            <text
              x={PAD.left - 6}
              y={y(v)}
              textAnchor="end"
              dominantBaseline="middle"
              fontSize={11}
              fill="var(--color-text-tertiary)"
            >
              {compactEuro(v, i18n.language)}
            </text>
          </g>
        ))}
        {series.map((s, i) =>
          i % Math.ceil(series.length / 8) === 0 ? (
            <text
              key={s.month}
              x={x(i)}
              y={H - 8}
              textAnchor="middle"
              fontSize={11}
              fill="var(--color-text-tertiary)"
            >
              {monthLabel(s.month, i18n.language)}
            </text>
          ) : null,
        )}
        <path
          d={path}
          fill="none"
          stroke="var(--color-blue-600)"
          strokeWidth={2}
          strokeLinejoin="round"
          strokeLinecap="round"
        />
        {series.map((s, i) => (
          <circle
            key={s.month}
            cx={x(i)}
            cy={y(s.value)}
            r={i === series.length - 1 ? 4 : 2.5}
            fill="var(--color-blue-600)"
            stroke="var(--color-bg-primary)"
            strokeWidth={2}
          >
            <title>{`${monthLabel(s.month, i18n.language, true)}: ${formatMoney(s.value, i18n.language)}`}</title>
          </circle>
        ))}
      </svg>
      <figcaption className="text-sm text-tertiary tabular-nums">
        {t('finance.dashboard.charts.netNow', {
          amount: formatMoney(last?.value ?? 0, i18n.language),
        })}
      </figcaption>
    </figure>
  );
}
