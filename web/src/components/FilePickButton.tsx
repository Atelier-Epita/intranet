import { styles } from '@ui/base/buttons/button';
import { cx } from '@ui/utils/cx';
import type { FC } from 'react';
import { useId } from 'react';

export interface FilePickButtonProps {
  /** Visible label, also the accessible name of the file input. */
  label: string;
  onFiles: (files: File[]) => void;
  accept?: string;
  /** Opens the camera on phones. */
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
  return (
    <span className={cx('relative inline-flex min-w-0', className)}>
      <input
        id={id}
        type="file"
        accept={accept}
        capture={capture}
        multiple={multiple}
        disabled={disabled}
        className="peer sr-only"
        onChange={(e) => {
          onFiles([...(e.target.files ?? [])]);
          e.target.value = '';
        }}
      />
      <label
        htmlFor={id}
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
