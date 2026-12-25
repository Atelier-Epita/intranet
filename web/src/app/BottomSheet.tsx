import { XClose } from '@untitledui/icons';
import type { ReactNode } from 'react';
import { Button, Dialog, Heading, Modal, ModalOverlay } from 'react-aria-components';
import { useTranslation } from 'react-i18next';
import { SwipeHandle } from '../components/overlay/SwipeHandle';
import { useSwipeDown } from '../lib/useSwipeDown';

/** Panel rising from the bottom of the screen, within reach of the thumb. */
export function BottomSheet({
  title,
  closeLabel,
  isOpen,
  onOpenChange,
  children,
}: {
  title: string;
  closeLabel?: string;
  isOpen: boolean;
  onOpenChange: (open: boolean) => void;
  children: ReactNode;
}) {
  const { t } = useTranslation();
  const swipe = useSwipeDown<HTMLDivElement>(() => onOpenChange(false));
  return (
    <ModalOverlay
      isOpen={isOpen}
      onOpenChange={onOpenChange}
      isDismissable
      className="entering:fade-in exiting:fade-out entering:animate-in exiting:animate-out fixed inset-0 z-50 flex items-end bg-black/40 lg:hidden"
    >
      <Modal
        ref={swipe}
        className="entering:slide-in-from-bottom exiting:slide-out-to-bottom entering:animate-in exiting:animate-out bg-primary max-h-[90dvh] w-full overflow-y-auto rounded-t-2xl"
      >
        <Dialog
          aria-label={title}
          className="px-4 pb-[max(1rem,env(safe-area-inset-bottom))] outline-hidden"
        >
          <SwipeHandle />
          <div data-swipe-handle className="mb-2 flex items-center justify-between gap-3" data-ui>
            <Heading slot="title" className="text-primary text-lg font-bold">
              {title}
            </Heading>
            <Button
              slot="close"
              className="text-primary hover:bg-primary_hover -mr-2 inline-flex size-11 cursor-pointer items-center justify-center"
            >
              <XClose className="size-5" aria-hidden="true" />
              <span className="sr-only">{closeLabel ?? t('ui.modal.close')}</span>
            </Button>
          </div>
          {children}
        </Dialog>
      </Modal>
    </ModalOverlay>
  );
}
