import type { SVGProps } from 'react';
import { useTranslation } from 'react-i18next';
import { compactEuro } from './scale';

/** Small text of a chart axis. */
export function AxisText(props: SVGProps<SVGTextElement>) {
  return <text textAnchor="middle" fontSize={11} fill="var(--color-text-tertiary)" {...props} />;
}

export interface GridLinesProps {
  ticks: readonly number[];
  /** Vertical position of an amount. */
  y: (cents: number) => number;
  left: number;
  right: number;
  /** Draws the zero line darker (charts going below zero). */
  strongZero?: boolean;
}

/** Horizontal grid lines labelled with their amount. */
export function GridLines({ ticks, y, left, right, strongZero }: GridLinesProps) {
  const { i18n } = useTranslation();
  return ticks.map((v) => (
    <g key={v}>
      <line
        x1={left}
        x2={right}
        y1={y(v)}
        y2={y(v)}
        stroke={`var(--color-border-${strongZero && v === 0 ? 'primary' : 'secondary'})`}
        strokeWidth={1}
      />
      <AxisText x={left - 6} y={y(v)} textAnchor="end" dominantBaseline="middle">
        {compactEuro(v, i18n.language)}
      </AxisText>
    </g>
  ));
}
