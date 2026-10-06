import { type ReactNode, useId, useState } from 'react';
import { useTranslation } from 'react-i18next';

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

/** Button asking for an inline confirmation before running a destructive action. */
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
  const [typed, setTyped] = useState('');
  const [pending, setPending] = useState(false);
  const id = useId();
  const cls = danger ? 'button button-danger' : 'button';

  if (!open) {
    return (
      <button type="button" className={cls} disabled={disabled} onClick={() => setOpen(true)}>
        {label}
      </button>
    );
  }

  async function confirm() {
    setPending(true);
    try {
      await onConfirm();
      setOpen(false);
      setTyped('');
    } catch {
      // The caller displays the error; keep the confirmation open to allow a retry.
    } finally {
      setPending(false);
    }
  }

  const blocked = confirmText !== undefined && typed !== confirmText;
  return (
    <fieldset aria-labelledby={`${id}-msg`} className="confirm">
      <div id={`${id}-msg`}>{message}</div>
      {confirmText !== undefined && (
        <div className="field">
          <label htmlFor={`${id}-input`}>{t('confirm.typeToConfirm', { text: confirmText })}</label>
          <input
            id={`${id}-input`}
            className="input"
            autoComplete="off"
            value={typed}
            onChange={(e) => setTyped(e.target.value)}
          />
        </div>
      )}
      <div className="actions">
        <button type="button" className={cls} disabled={blocked || pending} onClick={confirm}>
          {t('confirm.confirm', { action: label })}
        </button>
        <button type="button" className="button" onClick={() => setOpen(false)}>
          {t('confirm.cancel')}
        </button>
      </div>
    </fieldset>
  );
}
