import { styles } from '@ui/base/buttons/button';
import { cx } from '@ui/utils/cx';
import type { FC } from 'react';
import { useId, useState } from 'react';

export interface FilePickButtonProps {
  /** Visible label, also the accessible name of the file input. */
  label: string;
  onFiles: (files: File[]) => void;
  accept?: string;
  /** Opens the camera app of phones, when their browser follows it; else a file picker. */
  capture?: 'user' | 'environment';
  multiple?: boolean;
  disabled?: boolean;
  color?: 'primary' | 'secondary';
  icon?: FC<{ className?: string }>;
  className?: string;
}

/**
 * Native file input styled as an Untitled button (`<label>` + visually hidden input): works
 * everywhere, opens the camera on phones with `capture`, and stays reachable by keyboard.
 */
export function FilePickButton({
  label,
  onFiles,
  accept = 'image/*',
  capture,
  multiple,
  disabled,
  color = 'secondary',
  icon: Icon,
  className,
}: FilePickButtonProps) {
  const id = useId();
  // Some phones leave an input stuck once its picker was closed without a file: the next press
  // gets a new one.
  const [generation, setGeneration] = useState(0);
  const [asked, setAsked] = useState(false);
  const renew = () => {
    if (!asked) return;
    setAsked(false);
    setGeneration(generation + 1);
  };
  return (
    <span className={cx('relative inline-flex min-w-0', className)}>
      <input
        key={generation}
        id={id}
        type="file"
        accept={accept}
        capture={capture}
        multiple={multiple}
        disabled={disabled}
        className="peer sr-only"
        onClick={() => setAsked(true)}
        onChange={(e) => {
          setAsked(false);
          onFiles([...(e.target.files ?? [])]);
          e.target.value = '';
        }}
      />
      <label
        htmlFor={id}
        onPointerDown={renew}
        className={cx(
          styles.common.root,
          styles.sizes.sm.root,
          styles.colors[color].root,
          'max-w-full peer-focus-visible:outline-2 peer-focus-visible:outline-offset-2',
          disabled && 'pointer-events-none opacity-50',
        )}
      >
        {Icon && <Icon data-icon="leading" className={styles.common.icon} />}
        <span className="truncate px-0.5">{label}</span>
      </label>
    </span>
  );
}
