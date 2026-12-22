import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import { formatMoney } from '../../../lib/money';
import { AxisText, GridLines } from './Axis';
import { monthLabel, niceTicks } from './scale';

export interface MonthPoint {
  month: string;
  in_cents: number;
  out_cents: number;
}

/** Series colours: blue / orange stay distinguishable under colour-vision deficiency. */
const INCOME = 'var(--color-blue-600)';
const OUTGO = 'var(--color-orange-500)';

const W = 640;
const H = 260;
const PAD = { top: 20, right: 8, bottom: 28, left: 48 };

/** Legend swatch + label. */
function Legend({ items }: { items: { color: string; label: string }[] }) {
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

/** Grouped bars of money received and paid per month, with a hover tooltip and the data in a table. */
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
          <GridLines ticks={ticks} y={y} left={PAD.left} right={W - PAD.right} />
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
                <AxisText x={cx} y={H - 8}>
                  {monthLabel(p.month, i18n.language)}
                </AxisText>
                {/* biome-ignore lint/a11y/noStaticElementInteractions: hover-only helper; the table below carries the data */}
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
      <details className="text-sm">
        <summary className="flex min-h-11 w-fit cursor-pointer items-center rounded-md font-semibold text-brand-secondary underline-offset-4 outline-focus-ring hover:underline focus-visible:outline-2">
          {t('finance.dashboard.charts.showData')}
        </summary>
        <table className="w-full text-tertiary tabular-nums">
          <caption className="sr-only">{t('finance.dashboard.charts.cashflow')}</caption>
          <thead>
            <tr className="border-secondary border-b text-secondary">
              <th scope="col" className="py-2 text-left font-semibold">
                {t('finance.dashboard.charts.month')}
              </th>
              <th scope="col" className="py-2 text-right font-semibold">
                {t('finance.dashboard.charts.income')}
              </th>
              <th scope="col" className="py-2 text-right font-semibold">
                {t('finance.dashboard.charts.outgo')}
              </th>
            </tr>
          </thead>
          <tbody>
            {points.map((p) => (
              <tr key={p.month} className="border-secondary border-b last:border-0">
                <th scope="row" className="py-2 text-left font-medium text-primary">
                  {monthLabel(p.month, i18n.language, true)}
                </th>
                <td className="py-2 text-right">{money(p.in_cents)}</td>
                <td className="py-2 text-right">{money(p.out_cents)}</td>
              </tr>
            ))}
          </tbody>
        </table>
      </details>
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
