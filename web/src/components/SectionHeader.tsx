import { Button } from '@ui/base/buttons/button';
import { Plus } from '@untitledui/icons';
import type { ReactNode } from 'react';

export interface SectionHeaderProps {
  title: string;
  titleId: string;
  /** Label of the add button; hidden when undefined. */
  addLabel?: string;
  onAdd?: () => void;
  children?: ReactNode;
}

/** Heading of a tab section with an optional "add" button. */
export function SectionHeader({ title, titleId, addLabel, onAdd, children }: SectionHeaderProps) {
  return (
    <div className="mb-3 flex flex-wrap items-center justify-between gap-3">
      <h3 id={titleId} className="font-semibold text-md text-primary">
        {title}
      </h3>
      {children}
      {addLabel && (
        <Button color="secondary" size="sm" iconLeading={Plus} onPress={onAdd}>
          {addLabel}
        </Button>
      )}
    </div>
  );
}
