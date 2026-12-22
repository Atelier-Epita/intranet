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
  lg: 'sm:max-w-3xl',
  xl: 'sm:max-w-5xl',
};

export interface AppModalProps {
  /** Default true, for overlays rendered only while open. */
  isOpen?: boolean;
  /** Escape, close button, backdrop click or the `close` of the footer. */
  onClose: () => void;
  /** Visible title, also the accessible name of the dialog. */
  title: ReactNode;
  description?: ReactNode;
  size?: ModalSize;
  /** Action buttons, right-aligned (stacked full-width on phones). */
  footer?: ReactNode | ((close: () => void) => ReactNode);
  /** Clicking the backdrop closes the modal (default true). */
  isDismissable?: boolean;
  bodyClassName?: string;
  children: ReactNode | ((close: () => void) => ReactNode);
}

/**
 * Centered modal (Untitled UI on React Aria): focus trap, Escape closes, focus restored to the
 * trigger. Full-screen sheet on phones; the body scrolls while header and footer stay visible.
 */
export function AppModal({
  isOpen = true,
  onClose,
  title,
  description,
  size = 'md',
  footer,
  isDismissable = true,
  bodyClassName,
  children,
}: AppModalProps) {
  const { t } = useTranslation();
  return (
    <ModalOverlay
      isOpen={isOpen}
      onOpenChange={(open) => !open && onClose()}
      isDismissable={isDismissable}
      className="max-sm:items-stretch max-sm:px-0 max-sm:[--modal-pb:0px] max-sm:[--modal-pt:0px]"
    >
      <Modal className={cx('max-sm:h-dvh max-sm:max-h-dvh max-sm:rounded-none', SIZES[size])}>
        <Dialog className="h-full max-sm:max-h-dvh">
          {({ close }) => (
            <div className="flex h-full max-h-[inherit] flex-col" data-ui>
              <header className="flex items-start gap-4 px-4 pt-5 pb-4 sm:px-6 sm:pt-6">
                <div className="min-w-0 flex-1">
                  <AriaHeading slot="title" className="font-semibold text-lg text-primary">
                    {title}
                  </AriaHeading>
                  {description && <p className="mt-1 text-sm text-tertiary">{description}</p>}
                </div>
                <CloseButton size="md" label={t('ui.modal.close')} className="-mt-2 -mr-2" />
              </header>
              <div
                className={cx(
                  'min-h-0 flex-1 overflow-y-auto px-4 pb-5 text-secondary sm:px-6',
                  bodyClassName,
                )}
              >
                {typeof children === 'function' ? children(close) : children}
              </div>
              {footer && (
                <footer className="flex flex-col-reverse gap-3 border-secondary border-t px-4 py-4 sm:flex-row sm:justify-end sm:px-6">
                  {typeof footer === 'function' ? footer(close) : footer}
                </footer>
              )}
            </div>
          )}
        </Dialog>
      </Modal>
    </ModalOverlay>
  );
}
