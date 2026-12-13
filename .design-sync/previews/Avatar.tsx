import { Avatar } from '@atelier/web';
import { User01 } from '@untitledui/icons';

const row = { display: 'flex', gap: 12, alignItems: 'center', flexWrap: 'wrap' } as const;

export const Sizes = () => (
  <div style={row}>
    <Avatar size="xs" initials="ML" />
    <Avatar size="sm" initials="ML" />
    <Avatar size="md" initials="ML" />
    <Avatar size="lg" initials="ML" />
    <Avatar size="xl" initials="ML" />
    <Avatar size="2xl" initials="ML" />
  </div>
);

export const Fallbacks = () => (
  <div style={row}>
    <Avatar size="lg" initials="CD" />
    <Avatar size="lg" placeholderIcon={User01} />
    <Avatar size="lg" initials="JP" rounded={false} />
    <Avatar size="lg" initials="SB" border />
  </div>
);

export const Indicators = () => (
  <div style={row}>
    <Avatar size="lg" initials="AM" status="online" />
    <Avatar size="lg" initials="LR" status="offline" />
    <Avatar size="lg" initials="NK" verified />
    <Avatar size="lg" initials="+" count={5} />
  </div>
);
