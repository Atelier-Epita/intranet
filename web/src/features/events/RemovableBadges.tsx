import { BadgeWithButton } from '@ui/base/badges/badges';
import type { ReactNode } from 'react';

export interface RemovableBadgesProps {
  /** Chosen values. */
  values: string[];
  onChange: (values: string[]) => void;
  /** Accessible name of the list. */
  label?: string;
  color?: 'gray' | 'blue';
  removeLabel: (value: string) => string;
  children: (value: string) => ReactNode;
}

/** Chosen values as badges with a remove button. */
export function RemovableBadges({
  values,
  onChange,
  label,
  color = 'gray',
  removeLabel,
  children,
}: RemovableBadgesProps) {
  return (
    <ul aria-label={label} className="flex flex-wrap gap-2">
      {values.map((value) => (
        <li key={value}>
          <BadgeWithButton
            color={color}
            size="md"
            buttonLabel={removeLabel(value)}
            onButtonClick={() => onChange(values.filter((x) => x !== value))}
          >
            {children(value)}
          </BadgeWithButton>
        </li>
      ))}
    </ul>
  );
}
