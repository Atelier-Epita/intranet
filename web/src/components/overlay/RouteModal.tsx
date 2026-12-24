import type { ReactNode } from 'react';
import { AppModal, type AppModalProps } from './AppModal';
import { useLast } from './useLast';
import { type RouteOverlay, type RouteOverlayOptions, useRouteOverlay } from './useRouteOverlay';

type Content = ReactNode | ((overlay: RouteOverlay) => ReactNode);

export type RouteModalProps = RouteOverlayOptions &
  Omit<AppModalProps, 'isOpen' | 'onClose' | 'children' | 'footer'> & {
    /** Overlay name in the URL (`?modal=<name>` / `?panel=<name>`). */
    name: string;
    /** Rendered only while open, so queries inside start when the overlay opens. */
    children: Content;
    footer?: Content;
  };

function render(content: Content, overlay: RouteOverlay) {
  return typeof content === 'function' ? content(overlay) : content;
}

/**
 * Modal whose open state lives in the URL: `?modal=<name>&id=<id>`, or `?panel=` for the details
 * a form can open over. Open it with `useRouteOverlay(name).open({ id })` or a `<Link search>`;
 * Back and Escape close it.
 */
export function RouteModal({
  name,
  param = 'modal',
  keys,
  idKey,
  children,
  footer,
  shareable = param === 'panel',
  ...props
}: RouteModalProps) {
  const overlay = useRouteOverlay(name, { param, keys, idKey });
  const content = useLast(
    overlay.isOpen
      ? { body: render(children, overlay), footer: footer ? render(footer, overlay) : undefined }
      : undefined,
  );
  return (
    <AppModal
      {...props}
      shareable={shareable}
      isOpen={overlay.isOpen}
      onClose={overlay.close}
      footer={content?.footer}
    >
      {content?.body}
    </AppModal>
  );
}
