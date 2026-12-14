import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import { formatMoney } from '../../../lib/money';
import { compactEuro, monthLabel, niceTicks } from './scale';

export interface MonthPoint {
  month: string;
  in_cents: number;
  out_cents: number;
}

/** Series colours: blue / orange stay distinguishable under colour-vision deficiency. */
export const INCOME = 'var(--color-blue-600)';
export const OUTGO = 'var(--color-orange-500)';

const W = 640;
const H = 260;
const PAD = { top: 20, right: 8, bottom: 28, left: 48 };

/** Legend swatch + label. */
export function Legend({ items }: { items: { color: string; label: string }[] }) {
  return (
    <ul className="flex flex-wrap gap-x-4 gap-y-1 text-sm text-tertiary">
      {items.map((i) => (
        <li key={i.label} className="flex items-center gap-1.5">
          <span
            aria-hidden="true"
            className="size-2.5 rounded-sm"
            style={{ background: i.color }}
          />
          {i.label}
        </li>
      ))}
    </ul>
  );
}

/** Grouped bars of money received and paid per month, with hover tooltip and a table fallback. */
export function CashflowChart({ points }: { points: MonthPoint[] }) {
  const { t, i18n } = useTranslation();
  const [active, setActive] = useState<number | null>(null);
  const money = (c: number) => formatMoney(c, i18n.language);
  const max = Math.max(1, ...points.flatMap((p) => [p.in_cents, p.out_cents]));
  const ticks = niceTicks(max);
  const top = ticks[ticks.length - 1] || 1;
  const innerW = W - PAD.left - PAD.right;
  const innerH = H - PAD.top - PAD.bottom;
  const slot = innerW / points.length;
  const bar = Math.min(18, slot / 2 - 3);
  const y = (v: number) => PAD.top + innerH - (v / top) * innerH;
  const hovered = active === null ? null : points[active];

  return (
    <div className="flex flex-col gap-4">
      <Legend
        items={[
          { color: INCOME, label: t('finance.dashboard.charts.income') },
          { color: OUTGO, label: t('finance.dashboard.charts.outgo') },
        ]}
      />
      <div className="relative">
        <svg
          viewBox={`0 0 ${W} ${H}`}
          className="h-auto w-full"
          role="img"
          aria-label={t('finance.dashboard.charts.cashflow')}
        >
          {ticks.map((v) => (
            <g key={v}>
              <line
                x1={PAD.left}
                x2={W - PAD.right}
                y1={y(v)}
                y2={y(v)}
                stroke="var(--color-border-secondary)"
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
          {points.map((p, i) => {
            const cx = PAD.left + slot * i + slot / 2;
            return (
              <g key={p.month}>
                {active === i && (
                  <rect
                    x={cx - slot / 2}
                    y={PAD.top}
                    width={slot}
                    height={innerH}
                    fill="var(--color-bg-secondary)"
                  />
                )}
                <Bar x={cx - bar - 1} w={bar} y={y(p.in_cents)} base={y(0)} fill={INCOME} />
                <Bar x={cx + 1} w={bar} y={y(p.out_cents)} base={y(0)} fill={OUTGO} />
                <text
                  x={cx}
                  y={H - 8}
                  textAnchor="middle"
                  fontSize={11}
                  fill="var(--color-text-tertiary)"
                >
                  {monthLabel(p.month, i18n.language)}
                </text>
                {/* biome-ignore lint/a11y/noStaticElementInteractions: hover-only helper; the sr-only table carries the data */}
                <rect
                  x={cx - slot / 2}
                  y={PAD.top}
                  width={slot}
                  height={innerH + PAD.bottom}
                  fill="transparent"
                  onMouseEnter={() => setActive(i)}
                  onMouseLeave={() => setActive(null)}
                />
              </g>
            );
          })}
        </svg>
        {hovered && active !== null && (
          <div
            className="pointer-events-none absolute top-5 z-10 w-44 -translate-x-1/2 rounded-lg bg-primary p-3 text-sm shadow-lg ring-1 ring-secondary"
            style={{
              left: `${Math.min(80, Math.max(20, ((PAD.left + slot * active + slot / 2) / W) * 100))}%`,
            }}
          >
            <p className="font-semibold text-primary">
              {monthLabel(hovered.month, i18n.language, true)}
            </p>
            <p className="mt-1 text-tertiary tabular-nums">
              {t('finance.dashboard.charts.income')}: {money(hovered.in_cents)}
            </p>
            <p className="text-tertiary tabular-nums">
              {t('finance.dashboard.charts.outgo')}: {money(hovered.out_cents)}
            </p>
          </div>
        )}
      </div>
      <table className="sr-only">
        <caption>{t('finance.dashboard.charts.cashflow')}</caption>
        <thead>
          <tr>
            <th>{t('finance.fields.date')}</th>
            <th>{t('finance.dashboard.charts.income')}</th>
            <th>{t('finance.dashboard.charts.outgo')}</th>
          </tr>
        </thead>
        <tbody>
          {points.map((p) => (
            <tr key={p.month}>
              <td>{monthLabel(p.month, i18n.language, true)}</td>
              <td>{money(p.in_cents)}</td>
              <td>{money(p.out_cents)}</td>
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  );
}

/** Bar anchored to the baseline with a rounded top end. */
function Bar({
  x,
  w,
  y,
  base,
  fill,
}: {
  x: number;
  w: number;
  y: number;
  base: number;
  fill: string;
}) {
  const h = base - y;
  if (h <= 0) return null;
  const r = Math.min(4, w / 2, h);
  return (
    <path
      d={`M${x},${base} V${y + r} Q${x},${y} ${x + r},${y} H${x + w - r} Q${x + w},${y} ${x + w},${y + r} V${base} Z`}
      fill={fill}
    />
  );
}
