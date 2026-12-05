import type { ReactNode } from 'react';
import type { Pole } from './poles';

const LAYERS = [
  [146, 172, 68],
  [146, 160, 68],
  [154, 148, 52],
  [154, 136, 52],
  [164, 124, 32],
  [164, 112, 32],
] as const;

/** Embroidered motif, shared by the pattern, the stitches and the needle's course. */
const STAR =
  'M180 54L195.3 93L237.1 95.5L204.7 122L215.3 162.5L180 140L144.7 162.5L155.3 122L122.9 95.5L164.7 93Z';

function Wheel({ x }: { x: number }) {
  return (
    <>
      <circle cx={x} cy="140" r="46" />
      <path className="scene-spin" d={`M${x - 46} 140h92M${x} 94v92m-33-79 66 66m0-66-66 66`} />
    </>
  );
}

/** One working gesture per pole; classes starting with `scene-` are animated in sheet.css. */
const SCENES: Record<Pole, ReactNode> = {
  tech: (
    <>
      <path d="M110 24h140v176H110z" />
      {[40, 92, 144].map((y, i) => (
        <g key={y}>
          <path d={`M122 ${y}h116v40H122zM168 ${y + 20}h56`} />
          <circle
            className="scene-accent scene-blink"
            style={{ animationDelay: `${i * 0.4}s` }}
            cx="142"
            cy={y + 20}
            r="6"
          />
        </g>
      ))}
    </>
  ),
  bike: (
    <>
      <Wheel x={96} />
      <Wheel x={264} />
      <path d="M96 140l56-84h84l-60 84H96m56-84 24 84m60-84 28 84M138 56h30m52-18h18l-2 18" />
      <path className="scene-spin" d="M154 140h44m-50 0h8m40 0h8" />
      <circle className="scene-accent" cx="176" cy="140" r="12" />
      <path className="scene-road" d="M20 194h320" />
    </>
  ),
  textile: (
    <>
      <circle cx="180" cy="114" r="94" />
      <circle cx="180" cy="114" r="84" />
      <path d="M168 20V8h24v12m-34-6h10m24 0h14m0-6v12" />
      <path className="scene-pattern" d={STAR} />
      <mask id="stitched" maskUnits="userSpaceOnUse" x="0" y="0" width="360" height="220">
        <path className="scene-reveal" d={STAR} pathLength="1" />
      </mask>
      <path className="scene-stitch" d={STAR} mask="url(#stitched)" />
      <g className="scene-needle" style={{ offsetPath: `path('${STAR}')` }}>
        <path className="scene-thread" d="M22-38c14-22 44-8 34 16s4 40 22 30" />
        <path d="M0 0 26-45m-7 12 3-5" />
      </g>
    </>
  ),
  mechanics: (
    <>
      <path
        className="scene-wrench"
        d="M128 95h36l15 25-15 25h-36l4 19c28 12 56-4 64-30h74a14 14 0 0 0 0-28h-74c-8-26-36-42-64-30Z"
      />
      <g className="scene-bolt">
        <path className="scene-accent" d="M178 120l-14 24.25h-28L122 120l14-24.25h28Z" />
        <circle cx="150" cy="120" r="10" />
      </g>
      <path d="M92 86a68 68 0 0 1 40-36m-12-2 12 2-6 11" />
    </>
  ),
  printing_3d: (
    <>
      <path d="M70 200V30h220v170M70 200h220M110 184h140" />
      <g className="scene-print">
        {LAYERS.map(([x, y, width]) => (
          <rect key={y} className="scene-accent" x={x} y={y} width={width} height="12" />
        ))}
      </g>
      <g className="scene-rise">
        <path d="M70 152h220" />
        <path className="scene-head" d="M164 140h32v22h-10l-6 10-6-10h-10z" />
      </g>
    </>
  ),
  communication: (
    <>
      <path d="M80 90h44l80-40v120l-80-40H80zM94 130v56h34l-10-56" />
      <path className="scene-accent" d="M124 90v40l30 15V75z" />
      {['M226 88q16 22 0 44', 'M252 72q28 38 0 76', 'M278 56q40 54 0 108'].map((d, i) => (
        <path
          key={d}
          className="scene-wave"
          style={{ animationDelay: `${i * 0.35 - 1.6}s` }}
          d={d}
        />
      ))}
    </>
  ),
};

/** Large drawing of a pole at work. */
export function PoleScene({ pole, label }: { pole: Pole; label: string }) {
  return (
    <svg viewBox="0 0 360 220" role="img" aria-label={label} className="pole-scene">
      {SCENES[pole]}
    </svg>
  );
}
