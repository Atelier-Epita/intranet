import type { Pole } from './poles';

const DRAWINGS: Record<Pole, string[]> = {
  tech: [
    'M170 70h220v270H170zM190 92h180v54H190zm0 74h180v54H190zm0 74h180v54H190z',
    'M208 110h12m-12 74h12m-12 74h12m40-148h86m-86 74h86m-86 74h86M235 340v24h90v-24',
  ],
  bike: [
    'M224 260a70 70 0 1 0 0 1M484 260a70 70 0 1 0 0 1',
    'm154 260 92-145 64 145H154l73-108h133l54 108m-104 0 50-108-16-46m-4 0h40m-152 9h44',
    'M310 260h32m-52 0h20',
  ],
  textile: [
    'M212 102h128v36H212zm0 178h128v36H212zm16-142h96v142h-96z',
    'm228 150 96 32m-96-10 96 32m-96-10 96 32m-96-10 96 32m-96-10 96 24M352 302l64-184 7-7 2 10-64 184m54-170 6-14',
    'M280 316c0 54 78 54 78-8',
  ],
  mechanics: [
    'M170 110h220v72h-96v-24h-64v114h64v-28h96v68H170z',
    'M342 190v152m-20-152h40m-56 152h72m-66 22h60M182 110V90h196v20',
    'M314 208h54m-54 14h54m-54 14h54m-54 14h54m-54 14h54m-54 14h54',
  ],
  printing_3d: [
    'm174 136 130-65 116 59v180l-128 68-118-58Zm0 0 118 59 128-65M292 195v183',
    'm208 274 84 42 92-49-84-42Zm0 0v12l84 42 92-49v-12M304 71v130m-26-93v108h49v-60m-35 68v23',
    'm260 265 30 15 32-17v-25l-30-15-32 17Zm0-25 30 15 32-17m-32 17v25',
  ],
  communication: [
    'M200 130h70l134-58v214l-134-58h-70z',
    'M220 228v95h58l-16-95M190 150h-26v58h26m235-25h60m-54-70 45-24m-44 161 47 24',
    'M270 130v98m116-139v180',
  ],
};

/** Branded image placeholder; can be replaced with a photo through the PoleSections image map. */
export function PoleIllustration({
  pole,
  label,
  compact = false,
}: {
  pole: Pole;
  label: string;
  /** Crops the empty margins, for small or framed uses. */
  compact?: boolean;
}) {
  return (
    <svg
      viewBox={compact ? '70 40 430 340' : '0 0 560 420'}
      role="img"
      aria-label={label}
      className="pole-illustration"
    >
      <path
        d="M60 84h32m-16-16v32m390 210h32m-16-16v32M78 346h80m-80 8h50"
        className="pole-illustration-registration"
      />
      <circle cx="295" cy="211" r="118" className="pole-illustration-spot" />
      <g
        fill="none"
        stroke="currentColor"
        strokeWidth="4"
        strokeLinecap="round"
        strokeLinejoin="round"
      >
        {DRAWINGS[pole].map((path) => (
          <path key={path} d={path} />
        ))}
      </g>
    </svg>
  );
}
