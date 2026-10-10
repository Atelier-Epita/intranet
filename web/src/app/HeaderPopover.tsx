import type { ReactNode } from 'react';
import {
  Button as AriaButton,
  Dialog as AriaDialog,
  DialogTrigger as AriaDialogTrigger,
  Popover as AriaPopover,
} from 'react-aria-components';
import { cx } from '../components/ui/utils/cx';

interface HeaderPopoverProps {
  /** Trigger content (icon, avatar…); include an accessible name. */
  trigger: ReactNode;
  triggerClassName?: string;
  /** Accessible name of the panel. */
  label: string;
  isOpen?: boolean;
  onOpenChange?: (open: boolean) => void;
  /** Panel content; receives `close` to dismiss after an action. */
  children: (close: () => void) => ReactNode;
}

/**
 * Top bar popover (React Aria dialog): focus moves into the panel, Escape and outside clicks
 * close it, focus returns to the trigger. Never wider than the viewport.
 */
export function HeaderPopover({
  trigger,
  triggerClassName,
  label,
  isOpen,
  onOpenChange,
  children,
}: HeaderPopoverProps) {
  return (
    <AriaDialogTrigger isOpen={isOpen} onOpenChange={onOpenChange}>
      <AriaButton className={triggerClassName}>{trigger}</AriaButton>
      <AriaPopover
        placement="bottom end"
        offset={8}
        className={cx(
          'z-40 w-[min(22rem,calc(100vw-1rem))] overflow-hidden rounded-xl bg-primary shadow-lg ring-1 ring-secondary',
          'entering:fade-in entering:zoom-in-95 exiting:fade-out exiting:zoom-out-95 entering:animate-in exiting:animate-out',
        )}
      >
        <AriaDialog aria-label={label} className="max-h-[80dvh] overflow-y-auto outline-hidden">
          {({ close }) => children(close)}
        </AriaDialog>
      </AriaPopover>
    </AriaDialogTrigger>
  );
}
