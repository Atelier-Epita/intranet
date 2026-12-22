import { Dialog, Modal, ModalOverlay } from '@ui/application/slideout-menus/slideout-menu';
import { CloseButton } from '@ui/base/buttons/close-button';
import { cx } from '@ui/utils/cx';
import type { ReactNode } from 'react';
import { Heading as AriaHeading } from 'react-aria-components';
import { useTranslation } from 'react-i18next';

export type SlideoutSize = 'sm' | 'md' | 'lg';

const SIZES: Record<SlideoutSize, string> = {
  sm: 'sm:max-w-md',
  md: 'sm:max-w-xl',
  lg: 'sm:max-w-3xl',
};

export interface AppSlideoutProps {
  /** Default true, for overlays rendered only while open. */
  isOpen?: boolean;
  /** Escape, close button, backdrop click or the `close` of the footer. */
  onClose: () => void;
  title: ReactNode;
  description?: ReactNode;
  size?: SlideoutSize;
  footer?: ReactNode | ((close: () => void) => ReactNode);
  isDismissable?: boolean;
  bodyClassName?: string;
  children: ReactNode | ((close: () => void) => ReactNode);
}

/**
 * Slide-out panel from the right (Untitled UI on React Aria) for details and long forms.
 * Takes the whole screen on phones.
 */
export function AppSlideout({
  isOpen = true,
  onClose,
  title,
  description,
  size = 'md',
  footer,
  isDismissable = true,
  bodyClassName,
  children,
}: AppSlideoutProps) {
  const { t } = useTranslation();
  return (
    <ModalOverlay
      isOpen={isOpen}
      onOpenChange={(open) => !open && onClose()}
      isDismissable={isDismissable}
      className="z-50 max-sm:pl-0"
    >
      <Modal className={cx('max-w-full', SIZES[size])}>
        <Dialog className="gap-0" aria-label={undefined}>
          {({ close }) => (
            <div className="flex size-full flex-col" data-ui>
              <header className="flex w-full items-start gap-4 border-secondary border-b px-4 py-4 sm:px-6">
                <div className="min-w-0 flex-1">
                  <AriaHeading slot="title" className="font-semibold text-lg text-primary">
                    {title}
                  </AriaHeading>
                  {description && <p className="mt-1 text-sm text-tertiary">{description}</p>}
                </div>
                <CloseButton size="md" label={t('ui.modal.close')} className="-mt-1 -mr-2" />
              </header>
              <div
                className={cx(
                  'min-h-0 w-full flex-1 overflow-y-auto px-4 py-5 text-secondary sm:px-6',
                  bodyClassName,
                )}
              >
                {typeof children === 'function' ? children(close) : children}
              </div>
              {footer && (
                <footer className="flex w-full flex-col-reverse gap-3 border-secondary border-t px-4 py-4 sm:flex-row sm:justify-end sm:px-6">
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
