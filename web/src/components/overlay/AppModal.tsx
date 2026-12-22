import { Dialog, Modal, ModalOverlay } from '@ui/application/modals/modal';
import { CloseButton } from '@ui/base/buttons/close-button';
import { cx } from '@ui/utils/cx';
import type { ReactNode } from 'react';
import { Heading as AriaHeading } from 'react-aria-components';
import { useTranslation } from 'react-i18next';

export type ModalSize = 'sm' | 'md' | 'lg' | 'xl';

const SIZES: Record<ModalSize, string> = {
  sm: 'sm:max-w-md',
  md: 'sm:max-w-xl',
  lg: 'sm:max-w-4xl',
  xl: 'sm:max-w-6xl',
};

type Content = ReactNode | ((close: () => void) => ReactNode);

export interface ModalShellProps {
  /** Default true, for overlays rendered only while open. */
  isOpen?: boolean;
  /** Escape, close button, backdrop click or the `close` of the content. */
  onClose: () => void;
  size?: ModalSize;
  /** Keeps the same height whatever the content (details with tabs, multi-step forms). */
  tall?: boolean;
  /** Clicking the backdrop closes the modal (default true). */
  isDismissable?: boolean;
  children: Content;
}

export interface ModalFrameProps {
  /** Visible title, also the accessible name of the dialog. */
  title: ReactNode;
  description?: ReactNode;
  /** Action buttons, right-aligned (stacked full-width on phones). */
  footer?: ReactNode;
  /** Changing it scrolls the body back to the top (steps of a form). */
  bodyKey?: string;
  bodyClassName?: string;
  children: ReactNode;
}

export interface AppModalProps
  extends ModalShellProps,
    Omit<ModalFrameProps, 'footer' | 'children'> {
  footer?: Content;
}

const render = (content: Content | undefined, close: () => void) =>
  typeof content === 'function' ? content(close) : content;

/**
 * Centred window of every overlay of the app (details, forms, confirmations): focus trap, Escape closes,
 * focus restored to the trigger, whole screen on phones. Holds one `ModalFrame`; a flow made of
 * several screens swaps frames inside a single shell, so the window never closes in between.
 */
export function ModalShell({
  isOpen = true,
  onClose,
  size = 'md',
  tall,
  isDismissable = true,
  children,
}: ModalShellProps) {
  return (
    <ModalOverlay
      isOpen={isOpen}
      onOpenChange={(open) => !open && onClose()}
      isDismissable={isDismissable}
      className="app-overlay max-sm:items-stretch max-sm:px-0 max-sm:[--modal-pb:0px] max-sm:[--modal-pt:0px] [.app-overlay~&]:bg-overlay/40 [.app-overlay~&]:backdrop-blur-none"
    >
      <Modal
        className={cx(
          'max-sm:h-dvh max-sm:max-h-dvh max-sm:rounded-none',
          tall && 'sm:h-[min(46rem,100dvh)]',
          SIZES[size],
        )}
      >
        <Dialog className="h-full max-sm:max-h-dvh">
          {({ close }) => render(children, close)}
        </Dialog>
      </Modal>
    </ModalOverlay>
  );
}

/** Header, scrolling body and footer of a `ModalShell`. */
export function ModalFrame({
  title,
  description,
  footer,
  bodyKey,
  bodyClassName,
  children,
}: ModalFrameProps) {
  const { t } = useTranslation();
  return (
    <div className="flex h-full max-h-[inherit] flex-col" data-ui>
      <header className="flex items-start gap-4 px-4 pt-5 pb-4 sm:px-6 sm:pt-6">
        <div className="min-w-0 flex-1">
          <AriaHeading slot="title" className="font-semibold text-lg text-primary">
            {title}
          </AriaHeading>
          {description && <div className="mt-1 text-sm text-tertiary">{description}</div>}
        </div>
        <CloseButton size="md" label={t('ui.modal.close')} className="-mt-2 -mr-2" />
      </header>
      <div
        key={bodyKey}
        className={cx(
          'min-h-0 flex-1 overflow-y-auto px-4 pb-5 text-secondary sm:px-6',
          bodyClassName,
        )}
      >
        {children}
      </div>
      {footer && (
        <footer className="flex flex-col-reverse gap-3 border-secondary border-t px-4 py-4 sm:flex-row sm:justify-end sm:px-6">
          {footer}
        </footer>
      )}
    </div>
  );
}

/** The overlay of the app: a `ModalShell` holding one `ModalFrame`. */
export function AppModal({
  isOpen,
  onClose,
  size,
  tall,
  isDismissable,
  footer,
  children,
  ...frame
}: AppModalProps) {
  return (
    <ModalShell
      isOpen={isOpen}
      onClose={onClose}
      size={size}
      tall={tall}
      isDismissable={isDismissable}
    >
      {(close) => (
        <ModalFrame {...frame} footer={render(footer, close)}>
          {render(children, close)}
        </ModalFrame>
      )}
    </ModalShell>
  );
}
