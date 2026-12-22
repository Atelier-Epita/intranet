/**
 * Planetary gear train of the pole orbit, in a 100 x 100 box: module 1.5, sun 24 teeth, six
 * planets of 18, fixed ring of 60. Planet centres sit 31.5 from the middle.
 */
function point(radius: number, turn: number): string {
  const angle = turn * 2 * Math.PI;
  return `${(radius * Math.sin(angle)).toFixed(2)} ${(-radius * Math.cos(angle)).toFixed(2)}`;
}

/** Closed outline with one tooth centred on each pitch, the first one pointing up. */
export function outline(teeth: number, root: number, tip: number): string {
  const profile = [
    [root, -0.32],
    [tip, -0.17],
    [tip, 0.17],
    [root, 0.32],
  ] as const;
  const points = Array.from({ length: teeth }, (_, i) =>
    profile.map(([radius, offset]) => point(radius, (i + offset) / teeth)).join(' L'),
  );
  return `M${points.join(' L')}Z`;
}

const SUN = outline(24, 16.6, 19.2);
const PLANET = outline(18, 12.1, 14.7);
/** Outer disc with an inward-toothed opening. */
const RING = `M49.5 0A49.5 49.5 0 1 0 -49.5 0A49.5 49.5 0 1 0 49.5 0Z ${outline(60, 46.4, 43.8)}`;

function CentredGear({ name, d }: { name: string; d: string }) {
  return (
    <svg
      viewBox="-50 -50 100 100"
      className={`gear gear-${name}`}
      aria-hidden="true"
      focusable="false"
    >
      <path d={d} fillRule="evenodd" />
    </svg>
  );
}

export const RingGear = () => <CentredGear name="ring" d={RING} />;
export const SunGear = () => <CentredGear name="sun" d={SUN} />;

/** Half a pitch of phase puts a gap towards the sun and towards the ring on all six seats. */
export function PlanetGear() {
  return (
    <svg
      viewBox="-14.7 -14.7 29.4 29.4"
      className="gear gear-planet"
      aria-hidden="true"
      focusable="false"
    >
      <path d={PLANET} transform="rotate(10)" />
    </svg>
  );
}
