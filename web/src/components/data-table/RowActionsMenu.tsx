import { Dropdown } from '@ui/base/dropdown/dropdown';
import type { FC } from 'react';
import { useTranslation } from 'react-i18next';

export interface RowAction {
  id: string;
  label: string;
  onAction: () => void;
  icon?: FC<{ className?: string }>;
  /** Red label (delete…); pair it with `useConfirm()`. */
  destructive?: boolean;
  isDisabled?: boolean;
}

/** "⋮" menu of a table row (or a card). Hidden when there is no action. */
export function RowActionsMenu({ actions, label }: { actions: RowAction[]; label?: string }) {
  const { t } = useTranslation();
  if (actions.length === 0) return null;
  return (
    <Dropdown.Root>
      <Dropdown.DotsButton
        aria-label={label ?? t('ui.table.rowActions')}
        className="inline-flex size-8 items-center justify-center"
      />
      <Dropdown.Popover className="w-max min-w-44" placement="bottom end">
        <Dropdown.Menu
          onAction={(key) => actions.find((a) => a.id === key)?.onAction()}
          disabledKeys={actions.filter((a) => a.isDisabled).map((a) => a.id)}
        >
          {actions.map((action) => (
            <Dropdown.Item
              key={action.id}
              id={action.id}
              icon={action.icon}
              label={action.destructive ? undefined : action.label}
              textValue={action.label}
            >
              {action.destructive ? (
                <span className="text-error-primary">{action.label}</span>
              ) : null}
            </Dropdown.Item>
          ))}
        </Dropdown.Menu>
      </Dropdown.Popover>
    </Dropdown.Root>
  );
}
