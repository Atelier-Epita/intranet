import { useTranslation } from 'react-i18next';

/** Original axonometric study; deliberately illustrative rather than a machine specification. */
export function PrinterDrawing() {
  const { t } = useTranslation();
  return (
    <svg
      viewBox="0 0 620 500"
      role="img"
      aria-label={t('designs.bench.drawing')}
      className="bench-drawing"
    >
      <defs>
        <pattern id="bench-grid" width="24" height="24" patternUnits="userSpaceOnUse">
          <path
            d="M24 0H0V24"
            fill="none"
            stroke="currentColor"
            strokeWidth="0.45"
            opacity="0.15"
          />
        </pattern>
      </defs>
      <rect width="620" height="500" fill="url(#bench-grid)" />
      <g fill="none" stroke="currentColor" strokeWidth="1.5" strokeLinejoin="round">
        <path d="M143 369 350 450 518 345 314 267Z" fill="var(--d-machine)" />
        <path d="M143 369v17l207 83 168-106v-18M350 450v19" />
        <path d="M172 374V113l28-18v269M440 395V132l28-18v263" />
        <path d="M172 113 369 38 468 114 440 132 245 58 200 95M172 113l268 19M200 95l240 19M369 38v241M245 58v235" />
        <path d="m214 311 134 54 121-72-130-51Z" fill="var(--d-machine)" />
        <path d="M214 311v10l134 55 121-72v-11M348 365v11" />
        <path
          d="m188 169 267 20m-267-8 267 20M306 164l28-15 32 14v29l-29 17-31-13Z"
          fill="var(--d-machine)"
        />
        <path d="m337 209 1 41m-16-82 29 13m-29-3 29 13" />
        <path
          d="M124 399 330 481M110 388l28 22M318 470l26 22M534 131V362M524 126h20M524 367h20"
          strokeDasharray="4 5"
          opacity="0.5"
        />
        <path d="m75 80 10 0m-5-5v10m480 325h10m-5-5v10M77 430h10m-5-5v10" />
        <path d="m483 82 33-16 35 14-33 18Z" />
        <path d="M483 82v35l35 18 33-18V80M518 98v37" />
        <path d="M551 90h28V60" strokeDasharray="3 4" />
      </g>
      <g fill="var(--d-yellow)" stroke="var(--d-yellow)" strokeWidth="1.5" strokeLinejoin="round">
        <path d="m292 295 51 20 49-30v-51l-48-19-52 30Z" fillOpacity="0.15" />
        <path
          d="m292 245 51 20 49-31m-49 31v50m-51-58 51 20 49-31m-100 24 51 20 49-31m-100 24 51 20 49-31m-100 24 51 20 49-31"
          fill="none"
        />
        <path d="M390 231h99l24-23M217 315H99l-22-22" fill="none" />
        <circle cx="390" cy="231" r="3" />
        <circle cx="217" cy="315" r="3" />
      </g>
      <g fill="currentColor" fontFamily="monospace" fontSize="11">
        <text x="404" y="199">
          01 / {t('designs.bench.part')}
        </text>
        <text x="28" y="281">
          02 / {t('designs.bench.plate')}
        </text>
        <text x="31" y="460">
          X
        </text>
        <text x="575" y="460">
          Y
        </text>
        <text x="31" y="39">
          Z↑
        </text>
      </g>
    </svg>
  );
}
