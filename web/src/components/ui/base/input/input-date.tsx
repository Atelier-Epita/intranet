// Adapted from Untitled UI React (MIT, (c) 2025 Untitled UI): https://github.com/untitleduico/react, see LICENSE.

import { cx } from '@ui/utils/cx';
import { InfoCircle } from '@untitledui/icons';
import type { DateInputProps as AriaDateInputProps } from 'react-aria-components';
import {
  DateInput as AriaDateInput,
  DateSegment as AriaDateSegment,
  Group as AriaGroup,
} from 'react-aria-components';

interface InputDateBaseProps extends Omit<AriaDateInputProps, 'children' | 'className'> {
  /** Class name of the segment row. */
  className?: string;
}

/** Small date input of the calendar popovers. */
export const InputDateBase = ({ className, ...inputProps }: InputDateBaseProps) => (
  <AriaGroup
    className={({ isFocusWithin, isDisabled, isInvalid }) =>
      cx(
        'group/input relative flex w-full flex-row place-content-center place-items-center rounded-lg bg-primary shadow-xs ring-1 ring-primary transition-shadow duration-100 ease-linear ring-inset',

        isFocusWithin && !isDisabled && 'ring-2 ring-brand',

        // Disabled state styles
        isDisabled && 'cursor-not-allowed opacity-50 in-data-input-wrapper:opacity-100',
        'group-disabled:cursor-not-allowed group-disabled:opacity-50 in-data-input-wrapper:group-disabled:opacity-100',

        // Invalid state styles
        isInvalid && 'ring-error_subtle',
        'group-invalid:ring-error_subtle',

        // Invalid state with focus-within styles
        isInvalid && isFocusWithin && 'ring-2 ring-error',
        isFocusWithin && 'group-invalid:ring-2 group-invalid:ring-error',
      )
    }
  >
    <AriaDateInput {...inputProps} className={cx('flex w-full', 'px-3 py-2 text-sm', className)}>
      {(segment) => (
        <AriaDateSegment
          segment={segment}
          className={cx(
            'rounded px-0.5 text-primary tabular-nums caret-transparent focus:bg-brand-solid focus:font-medium focus:text-black focus:outline-hidden',
            // The placeholder segment.
            segment.isPlaceholder && 'text-placeholder uppercase',
            // The separator "/" segment.
            segment.type === 'literal' && 'text-fg-quaternary',
          )}
        />
      )}
    </AriaDateInput>

    <InfoCircle className="pointer-events-none absolute right-3 hidden size-4 stroke-[2.25px] text-fg-error-secondary group-invalid/input:block" />
  </AriaGroup>
);
