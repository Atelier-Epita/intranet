// Copied from Untitled UI React (MIT, (c) 2025 Untitled UI): https://github.com/untitleduico/react, see LICENSE.

import { cx } from '@ui/utils/cx';
import type { RefAttributes } from 'react';
import type {
  DialogProps as AriaDialogProps,
  ModalOverlayProps as AriaModalOverlayProps,
} from 'react-aria-components';
import {
  Dialog as AriaDialog,
  Modal as AriaModal,
  ModalOverlay as AriaModalOverlay,
} from 'react-aria-components';

interface ModalOverlayProps extends AriaModalOverlayProps, RefAttributes<HTMLDivElement> {}

export const ModalOverlay = (props: ModalOverlayProps) => {
  return (
    <AriaModalOverlay
      {...props}
      className={(state) =>
        cx(
          'fixed inset-0 flex min-h-dvh w-full items-center justify-end bg-overlay/70 pl-6 outline-hidden ease-linear md:pl-10',
          state.isEntering && 'duration-300 animate-in fade-in',
          state.isExiting && 'duration-500 animate-out fade-out',
          typeof props.className === 'function' ? props.className(state) : props.className,
        )
      }
    />
  );
};
ModalOverlay.displayName = 'ModalOverlay';

interface ModalProps extends AriaModalOverlayProps, RefAttributes<HTMLDivElement> {}

export const Modal = (props: ModalProps) => (
  <AriaModal
    {...props}
    className={(state) =>
      cx(
        'inset-y-0 right-0 h-full w-full max-w-100 shadow-xl transition',
        state.isEntering && 'duration-300 animate-in slide-in-from-right',
        state.isExiting && 'duration-500 animate-out slide-out-to-right',
        typeof props.className === 'function' ? props.className(state) : props.className,
      )
    }
  />
);
Modal.displayName = 'Modal';

interface DialogProps extends AriaDialogProps, RefAttributes<HTMLElement> {}

export const Dialog = (props: DialogProps) => (
  <AriaDialog
    role="dialog"
    aria-label="Slideout menu"
    {...props}
    className={cx(
      'relative flex size-full flex-col items-start gap-6 overflow-y-auto bg-primary ring-1 ring-secondary_alt outline-hidden',
      props.className,
    )}
  />
);
Dialog.displayName = 'Dialog';
