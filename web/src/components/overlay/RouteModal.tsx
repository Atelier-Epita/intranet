import type { ReactNode } from 'react';
import { AppModal, type AppModalProps } from './AppModal';
import { AppSlideout, type AppSlideoutProps } from './AppSlideout';
import { type RouteOverlay, type RouteOverlayOptions, useRouteOverlay } from './useRouteOverlay';

type Content = ReactNode | ((overlay: RouteOverlay) => ReactNode);

interface RouteOverlayProps extends Pick<RouteOverlayOptions, 'keys' | 'idKey'> {
  /** Overlay name in the URL (`?modal=<name>` / `?panel=<name>`). */
  name: string;
  /** Rendered only while open, so queries inside start when the overlay opens. */
  children: Content;
}

function render(content: Content, overlay: RouteOverlay) {
  return typeof content === 'function' ? content(overlay) : content;
}

export type RouteModalProps = RouteOverlayProps &
  Omit<AppModalProps, 'isOpen' | 'onOpenChange' | 'children' | 'footer'> & {
    footer?: Content;
  };

/**
 * Modal whose open state lives in the URL: `?modal=<name>&id=<id>`. Open it with
 * `useRouteOverlay(name).open({ id })` or a `<Link search>`; Back and Escape close it.
 */
export function RouteModal({ name, keys, idKey, children, footer, ...props }: RouteModalProps) {
  const overlay = useRouteOverlay(name, { param: 'modal', keys, idKey });
  return (
    <AppModal
      {...props}
      isOpen={overlay.isOpen}
      onOpenChange={overlay.onOpenChange}
      footer={footer ? render(footer, overlay) : undefined}
    >
      {overlay.isOpen ? render(children, overlay) : null}
    </AppModal>
  );
}

export type RouteSlideoutProps = RouteOverlayProps &
  Omit<AppSlideoutProps, 'isOpen' | 'onOpenChange' | 'children' | 'footer'> & {
    footer?: Content;
  };

/** Slide-out panel whose open state lives in the URL: `?panel=<name>&id=<id>`. */
export function RouteSlideout({
  name,
  keys,
  idKey,
  children,
  footer,
  ...props
}: RouteSlideoutProps) {
  const overlay = useRouteOverlay(name, { param: 'panel', keys, idKey });
  return (
    <AppSlideout
      {...props}
      isOpen={overlay.isOpen}
      onOpenChange={overlay.onOpenChange}
      footer={footer ? render(footer, overlay) : undefined}
    >
      {overlay.isOpen ? render(children, overlay) : null}
    </AppSlideout>
  );
}
