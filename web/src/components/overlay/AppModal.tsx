import { Dialog, Modal, ModalOverlay } from '@ui/application/modals/modal';
import { CloseButton } from '@ui/base/buttons/close-button';
import { cx } from '@ui/utils/cx';
import { type CSSProperties, type ReactNode, useState } from 'react';
import { Heading as AriaHeading } from 'react-aria-components';
import { useTranslation } from 'react-i18next';
import { ShareButton } from '../../app/ShareButton';
import { useStoredWidth } from '../../lib/useStoredWidth';
import { useSwipeDown } from '../../lib/useSwipeDown';
import { ActionBarSlot } from '../ActionBar';
import { ResizeHandle } from '../ResizeHandle';
import { SwipeHandle } from './SwipeHandle';

export type ModalSize = 'sm' | 'md' | 'lg' | 'xl';

/** Widths by kind of content; the height always follows the content. */
const SIZES: Record<ModalSize, string> = {
  sm: 'sm:max-w-[31rem]',
  md: 'sm:max-w-[46rem]',
  lg: 'sm:max-w-[62rem]',
  xl: 'sm:max-w-[clamp(57rem,50vw,66rem)]',
};

/** Usual widths in rem of the windows that can be resized; the choice is kept per size. */
const RESIZABLE: Partial<Record<ModalSize, number>> = { md: 46, lg: 62, xl: 62 };
const MIN_WIDTH = 28;
const MAX_WIDTH = 120;

/** Share button of a header, drawn as the close button next to it. */
const SHARE =
  'touch-target relative flex size-10 cursor-pointer items-center justify-center rounded-lg text-fg-quaternary outline-focus-ring hover:bg-primary_hover hover:text-fg-quaternary_hover focus-visible:outline-2 focus-visible:outline-offset-2';

type Content = ReactNode | ((close: () => void) => ReactNode);

export interface ModalShellProps {
  /** Default true, for overlays rendered only while open. */
  isOpen?: boolean;
  /** Escape, close button, backdrop click or the `close` of the content. */
  onClose: () => void;
  size?: ModalSize;
  /** Phones: the whole screen height, for details, steps and long forms (default: `lg` and `xl`). */
  fill?: boolean;
  /** Clicking the backdrop closes the modal (default true). */
  isDismissable?: boolean;
  children: Content;
}

export interface ModalFrameProps {
  /** Visible title, also the accessible name of the dialog. */
  title: ReactNode;
  description?: ReactNode;
  /** Adds a share button to the header, for a window the URL opens again. */
  shareable?: boolean;
  /** Action buttons, main one last; right-aligned, a single full-width line on phones. */
  footer?: ReactNode;
  /** Changing it scrolls the body back to the top (steps of a form). */
  bodyKey?: string;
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
 * Centred window of every overlay of the app (details, forms, confirmations), as tall as its
 * content and drawn 10% larger than the pages (`modal-scale`); a sheet rising from the bottom on
 * phones, up to the top with `fill`. Focus trap; Escape or a swipe down closes, focus restored to the trigger. Holds one `ModalFrame`; a flow
 * made of several screens swaps frames inside a single shell, so the window never closes between.
 */
export function ModalShell({
  isOpen = true,
  onClose,
  size = 'md',
  fill = size === 'lg' || size === 'xl',
  isDismissable = true,
  children,
}: ModalShellProps) {
  const { t } = useTranslation();
  const swipe = useSwipeDown<HTMLDivElement>(onClose, isDismissable);
  const usual = RESIZABLE[size];
  const [stored, setWidth] = useStoredWidth(`window.${size}`);
  const width = usual && stored;
  return (
    <ModalOverlay
      isOpen={isOpen}
      onOpenChange={(open) => !open && onClose()}
      isDismissable={isDismissable}
      // Hung from the top: the header and the tabs stay put when the content changes height.
      className="app-overlay max-sm:h-(--visual-viewport-height) max-sm:min-h-0 max-sm:px-0 sm:items-start max-sm:[--modal-pb:0px] max-sm:[--modal-pt:0.5rem] sm:[--modal-pb:1rem] sm:[--modal-pt:clamp(1rem,8vh,7rem)] [.app-overlay~&]:bg-overlay/40 [.app-overlay~&]:backdrop-blur-none"
    >
      <Modal
        ref={swipe}
        className={cx(
          'modal-scale relative flex rounded-t-2xl max-sm:overflow-hidden max-sm:rounded-b-none',
          fill && 'max-sm:h-full',
          'max-sm:zoom-in-100 max-sm:zoom-out-100 max-sm:slide-in-from-bottom max-sm:slide-out-to-bottom',
          width ? 'sm:max-w-(--window-width)' : SIZES[size],
        )}
        style={width ? ({ '--window-width': `${width}rem` } as CSSProperties) : undefined}
      >
        <Dialog className="flex overflow-hidden rounded-[inherit] max-sm:h-full">
          {({ close }) => render(children, close)}
        </Dialog>
        {usual && (
          <ResizeHandle
            label={t('ui.modal.resize')}
            value={width ?? usual}
            min={MIN_WIDTH}
            max={MAX_WIDTH}
            onResize={setWidth}
            centred
            className="-right-3 max-sm:hidden"
          />
        )}
      </Modal>
    </ModalOverlay>
  );
}

/** Header, scrolling body and footer of a `ModalShell`; hosts the `ActionBar` of its content. */
export function ModalFrame(props: ModalFrameProps) {
  const { title, description, shareable, footer, bodyKey, children } = props;
  const { t } = useTranslation();
  const [slot, setSlot] = useState<HTMLElement | null>(null);
  return (
    <ActionBarSlot value={slot}>
      <div className="flex min-h-0 w-full flex-col" data-ui>
        <SwipeHandle />
        <header data-swipe-handle className="flex items-start gap-4 px-4 pt-3 pb-4 sm:px-6 sm:pt-6">
          <div className="min-w-0 flex-1">
            <AriaHeading slot="title" className="font-semibold text-lg text-primary">
              {title}
            </AriaHeading>
            {description && <div className="mt-1 text-sm text-tertiary">{description}</div>}
          </div>
          <div className="-mt-2 -mr-2 flex shrink-0 items-center">
            {shareable && <ShareButton label={t('share.window')} className={SHARE} />}
            <CloseButton size="md" label={t('ui.modal.close')} />
          </div>
        </header>
        <div
          key={bodyKey}
          className={cx(
            '@container min-h-0 flex-auto overflow-y-auto overscroll-contain px-4 pb-5 text-secondary sm:px-6',
          )}
        >
          {children}
        </div>
        {footer && (
          <footer className="action-line flex justify-end gap-3 border-secondary border-t px-4 pt-4 pb-[max(1rem,env(safe-area-inset-bottom))] empty:hidden sm:px-6">
            {footer}
          </footer>
        )}
        <div
          ref={setSlot}
          className="flex gap-3 border-secondary border-t px-4 pt-3 pb-[max(0.75rem,env(safe-area-inset-bottom))] empty:hidden sm:hidden"
        />
      </div>
    </ActionBarSlot>
  );
}

/** The overlay of the app: a `ModalShell` holding one `ModalFrame`. */
export function AppModal({
  isOpen,
  onClose,
  size,
  isDismissable,
  footer,
  children,
  ...frame
}: AppModalProps) {
  return (
    <ModalShell isOpen={isOpen} onClose={onClose} size={size} isDismissable={isDismissable}>
      {(close) => (
        <ModalFrame {...frame} footer={render(footer, close)}>
          {render(children, close)}
        </ModalFrame>
      )}
    </ModalShell>
  );
}
