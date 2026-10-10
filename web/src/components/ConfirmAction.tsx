import { Button } from '@ui/base/buttons/button';
import { type ReactNode, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { ConfirmDialog } from './overlay/ConfirmDialog';

export interface ConfirmActionProps {
  /** Label of the trigger and confirm buttons. */
  label: string;
  /** Explanation shown before confirming. */
  message: ReactNode;
  onConfirm: () => unknown;
  /** Strong confirmation: the user must type this exact text. */
  confirmText?: string;
  danger?: boolean;
  disabled?: boolean;
}

/**
 * Button opening a confirmation dialog before running a (destructive) action. The dialog
 * closes once `onConfirm` settles; on failure the caller shows the error in the page.
 * New code can also call `useConfirm()` directly.
 */
export function ConfirmAction({
  label,
  message,
  onConfirm,
  confirmText,
  danger,
  disabled,
}: ConfirmActionProps) {
  const { t } = useTranslation();
  const [open, setOpen] = useState(false);

  async function confirm() {
    try {
      await onConfirm();
    } catch {
      // The caller shows the error (with its actions, e.g. step-up) in the page.
    } finally {
      setOpen(false);
    }
  }

  return (
    <>
      <Button
        color={danger ? 'secondary-destructive' : 'secondary'}
        size="sm"
        isDisabled={disabled}
        onPress={() => setOpen(true)}
      >
        {label}
      </Button>
      <ConfirmDialog
        isOpen={open}
        onCancel={() => setOpen(false)}
        onConfirm={confirm}
        title={label}
        description={message}
        confirmLabel={t('confirm.confirm', { action: label })}
        destructive={danger}
        typeToConfirm={confirmText}
      />
    </>
  );
}
