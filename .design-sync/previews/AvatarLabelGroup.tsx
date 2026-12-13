import { AvatarLabelGroup } from '@atelier/web';

const col = { display: 'flex', flexDirection: 'column', gap: 16, width: 280 } as const;

export const Sizes = () => (
  <div style={col}>
    <AvatarLabelGroup size="sm" initials="CD" title="Camille Durand" subtitle="Comptabilité" />
    <AvatarLabelGroup size="md" initials="CD" title="Camille Durand" subtitle="camille.durand@atelier.fr" />
    <AvatarLabelGroup size="lg" initials="CD" title="Camille Durand" subtitle="Responsable finance" />
  </div>
);

export const WithStatus = () => (
  <div style={col}>
    <AvatarLabelGroup size="md" initials="JP" status="online" title="Julien Perrin" subtitle="En ligne" />
    <AvatarLabelGroup size="md" initials="SB" status="offline" title="Sophie Bernard" subtitle="Absente jusqu'au 15 janv." />
  </div>
);
