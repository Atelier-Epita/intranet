// Copied from Untitled UI React (MIT, (c) 2025 Untitled UI): https://github.com/untitleduico/react, see LICENSE.

import { cx } from '@ui/utils/cx';
import type { ReactNode, Ref } from 'react';
import type { TextProps as AriaTextProps } from 'react-aria-components';
import { Text as AriaText } from 'react-aria-components';

interface HintTextProps extends AriaTextProps {
  /** Indicates that the hint text is an error message. */
  isInvalid?: boolean;
  ref?: Ref<HTMLElement>;
  size?: 'sm' | 'md';
  children: ReactNode;
}

export const HintText = ({ isInvalid, className, size = 'md', ...props }: HintTextProps) => {
  return (
    <AriaText
      {...props}
      slot={isInvalid ? 'errorMessage' : 'description'}
      className={cx(
        'text-sm text-tertiary',

        // Size
        size === 'sm' && 'text-xs',
        'in-data-[input-size=sm]:text-xs',

        // Invalid state
        isInvalid && 'text-error-primary',
        'group-invalid:text-error-primary',

        className,
      )}
    />
  );
};

HintText.displayName = 'HintText';
