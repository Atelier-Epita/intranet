import { useTranslation } from 'react-i18next';
import { PlanetGear } from './Gear';
import { PoleIllustration } from './PoleIllustration';
import type { Pole } from './poles';

/** Planet gear carrying the drawing and the name of its pole. */
export function PoleBubble({ pole }: { pole: Pole }) {
  const { t } = useTranslation();
  return (
    <span className="orbit-bubble">
      <PlanetGear />
      <span className="orbit-label">
        <span className="pole-icon block w-1/2" aria-hidden="true">
          <PoleIllustration pole={pole} />
        </span>
        <span>{t(`home.poles.${pole}.name`)}</span>
      </span>
    </span>
  );
}
