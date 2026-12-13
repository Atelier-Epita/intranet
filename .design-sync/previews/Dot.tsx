import { Dot } from '@atelier/web';

const row = { display: 'flex', gap: 16, alignItems: 'center', flexWrap: 'wrap' } as const;

export const Sizes = () => (
  <div style={row}>
    <span style={{ color: 'var(--color-fg-success-primary, #17b26a)' }}><Dot size="sm" /></span>
    <span style={{ color: 'var(--color-fg-success-primary, #17b26a)' }}><Dot size="md" /></span>
  </div>
);

export const Tones = () => (
  <div style={row}>
    <span className="text-fg-success-primary"><Dot /> </span>
    <span className="text-fg-warning-primary"><Dot /> </span>
    <span className="text-fg-error-primary"><Dot /> </span>
    <span className="text-fg-brand-primary"><Dot /> </span>
    <span className="text-fg-quaternary"><Dot /> </span>
  </div>
);

export const InLabel = () => (
  <div style={row}>
    <span className="text-fg-success-primary" style={{ display: 'inline-flex', alignItems: 'center', gap: 6 }}>
      <Dot size="sm" /><span className="text-sm text-secondary">Serveur en ligne</span>
    </span>
    <span className="text-fg-error-primary" style={{ display: 'inline-flex', alignItems: 'center', gap: 6 }}>
      <Dot size="sm" /><span className="text-sm text-secondary">Hors ligne</span>
    </span>
  </div>
);
