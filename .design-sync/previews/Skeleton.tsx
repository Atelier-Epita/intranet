import { Skeleton } from '@atelier/web';

export const Default = () => (
  <div style={{ width: 360 }}><Skeleton /></div>
);

export const Lines = () => (
  <div style={{ width: 360, display: 'flex', flexDirection: 'column', gap: 24 }}>
    <Skeleton lines={1} />
    <Skeleton lines={5} />
  </div>
);
