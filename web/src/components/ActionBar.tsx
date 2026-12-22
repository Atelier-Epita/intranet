import { Button } from '@ui/base/buttons/button';
import { DotsHorizontal } from '@untitledui/icons';
import {
  Children,
  createContext,
  isValidElement,
  type ReactElement,
  type ReactNode,
  useContext,
  useState,
} from 'react';
import { createPortal } from 'react-dom';
import { useTranslation } from 'react-i18next';
import { BottomSheet } from '../app/BottomSheet';
import { usePhone } from '../lib/usePhone';
import { ActionRow } from './PanelSection';

/** Bottom edge of the current window, where phones show its actions (set by `ModalFrame`). */
export const ActionBarSlot = createContext<HTMLElement | null>(null);

/** Marks an action that shows its own progress or error: the list stays open after a press. */
export function KeepOpen({ children }: { children: ReactNode }) {
  return <div data-keep-open>{children}</div>;
}

function colorOf(node: ReactNode): string | undefined {
  if (!isValidElement<{ color?: string }>(node)) return undefined;
  if (node.type === KeepOpen) return 'secondary';
  return node.type === Button ? (node.props.color ?? 'primary') : undefined;
}

/** The action shown outside the list: the primary one, else the first plain button. */
function mainAction(actions: ReactNode[]): ReactNode {
  return (
    actions.find((a) => colorOf(a) === 'primary') ??
    actions.find((a) => colorOf(a) === 'secondary') ??
    actions[0]
  );
}

export interface ActionBarProps {
  /** One element per action (`Button`, or a component rendering one); falsy ones are skipped. */
  children: ReactNode;
  /** Actions kept in a menu on larger screens; on phones they end the list. */
  more?: ReactNode;
  /** Replaces the wrapping row used on larger screens. */
  row?: (actions: ReactNode) => ReactElement;
}

/**
 * Actions of a window. Larger screens show them in a row, in place. Phones pin a single line to
 * the bottom of the window: the main action, then "More" opening the others as a list.
 */
export function ActionBar({ children, more, row }: ActionBarProps) {
  const { t } = useTranslation();
  const slot = useContext(ActionBarSlot);
  const phone = usePhone();
  const [open, setOpen] = useState(false);

  if (!phone || !slot) return row ? row(children) : <ActionRow>{children}</ActionRow>;

  const actions = Children.toArray(children);
  const main = mainAction(actions);
  const others = [...actions.filter((a) => a !== main), ...Children.toArray(more)];
  if (!main && others.length === 0) return null;
  return createPortal(
    <>
      {main && <div className="action-main">{main}</div>}
      {others.length > 0 && (
        <Button
          color="secondary"
          size="md"
          iconLeading={DotsHorizontal}
          className={main ? 'h-auto min-h-12 shrink-0' : 'h-auto min-h-12 flex-1'}
          aria-haspopup="dialog"
          onPress={() => setOpen(true)}
        >
          {t('ui.actions.more')}
        </Button>
      )}
      <BottomSheet title={t('ui.actions.title')} isOpen={open} onOpenChange={setOpen}>
        <div
          className="action-list modal-scale"
          // Capture: the buttons stop the click. The timer lets the action run before the list closes.
          onClickCapture={(e) => {
            const target = e.target as HTMLElement;
            if (target.closest('button, a') && !target.closest('[data-keep-open]')) {
              setTimeout(() => setOpen(false));
            }
          }}
          data-ui
        >
          {others}
        </div>
      </BottomSheet>
    </>,
    slot,
  );
}
