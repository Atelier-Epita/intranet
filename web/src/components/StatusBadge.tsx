import { Badge, BadgeWithDot } from '@ui/base/badges/badges';
import type { ReactNode } from 'react';

export type StatusTone = 'gray' | 'brand' | 'success' | 'warning' | 'error' | 'blue';

export interface StatusBadgeProps {
  tone?: StatusTone;
  /** Leading coloured dot (statuses); off for neutral tags. */
  dot?: boolean;
  size?: 'sm' | 'md';
  children: ReactNode;
  className?: string;
}

/** Rounded status pill (Untitled badge): "Validé", "En retard", tags… */
export function StatusBadge({
  tone = 'gray',
  dot = true,
  size = 'sm',
  children,
  className,
}: StatusBadgeProps) {
  const Component = dot ? BadgeWithDot : Badge;
  return (
    <Component type="pill-color" color={tone} size={size} className={className}>
      {children}
    </Component>
  );
}
