import { useId } from 'react';
import { useScrollAssembly } from './useScrollAssembly';

/** Decorative stool assembly driven only by the page scroll; no interactive controls. */
export function StoolPlan() {
  const id = useId();
  const ref = useScrollAssembly();
  return (
    <div ref={ref} className="scroll-stool" aria-hidden="true">
      <svg viewBox="0 0 640 480" className="stool-art" aria-hidden="true" focusable="false">
        <defs>
          <pattern id={`${id}-grid`} width="32" height="32" patternUnits="userSpaceOnUse">
            <path d="M32 0H0V32" fill="none" stroke="currentColor" strokeWidth="0.5" />
          </pattern>
        </defs>
        <rect width="640" height="480" fill={`url(#${id}-grid)`} className="stool-grid" />
        <g className="stool-guides" fill="none" stroke="currentColor" strokeDasharray="4 7">
          <path d="M150 100v330m320-330v330M90 252h450m-224-220v410M124 434h364M128 428v12m354-12v12" />
        </g>
        <g className="stool-part stool-legs">
          {[
            [284, 130],
            [429, 182],
            [191, 179],
            [333, 226],
          ].map(([x = 0, y = 0]) => (
            <g key={x} transform={`translate(${x} ${y})`}>
              <path d="m-12 0 12-6 12 6v153l-12 7-12-7Z" />
              <path d="m-12 0 12 6 12-6M0 6v154" />
            </g>
          ))}
        </g>
        <g className="stool-part stool-braces">
          <path d="m181 259 152 60v15l-152-60Zm153 62 102-55v15l-102 55Z" />
          <path d="m193 254 142 57 90-51" />
        </g>
        <g className="stool-part stool-seat">
          <path d="m150 172 135-76 183 74v18l-135 76-183-74Z" />
          <path d="m150 172 183 74 135-76M333 246v18" />
          <path d="m178 171 108-58 152 60-107 59Z" className="stool-seat-inset" />
        </g>
        <g className="stool-part stool-screws">
          {[
            [232, 150],
            [377, 180],
            [300, 127],
            [308, 197],
          ].map(([x = 0, y = 0]) => (
            <g key={x} transform={`translate(${x} ${y})`}>
              <path d="M0 0v-28m-4 12 8-4m-8 10 8-4m-8 10 8-4" />
              <ellipse cx="0" cy="-28" rx="7" ry="3" />
              <path d="m-3-29 6 2" />
            </g>
          ))}
        </g>
        <g fill="currentColor" fontFamily="monospace" fontSize="11">
          <text x="30" y="38">
            L’ATELIER / 001
          </text>
          <text x="45" y="449">
            X
          </text>
          <text x="574" y="449">
            Y
          </text>
          <text x="488" y="40">
            01:04
          </text>
        </g>
      </svg>
    </div>
  );
}
