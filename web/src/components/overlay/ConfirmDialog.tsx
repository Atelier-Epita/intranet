import { Button } from '@ui/base/buttons/button';
import { Input } from '@ui/base/input/input';
import { createContext, type ReactNode, useCallback, useContext, useRef, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { AppModal } from './AppModal';

export interface ConfirmOptions {
  title: ReactNode;
  description?: ReactNode;
  /** Label of the confirm button (default "Confirmer"). */
  confirmLabel?: string;
  /** Red confirm button for irreversible actions. */
  destructive?: boolean;
  /** The user must type this text to enable the confirm button (dangerous actions). */
  typeToConfirm?: string;
}

interface ConfirmDialogProps extends ConfirmOptions {
  isOpen: boolean;
  onCancel: () => void;
  /** May be async: the button shows a spinner until it settles. */
  onConfirm: () => unknown;
  /** Error message shown in the dialog (e.g. after a failed attempt). */
  error?: string;
}

/** Confirmation dialog (cancel / confirm), optionally guarded by a typed confirmation text. */
export function ConfirmDialog({
  isOpen,
  onCancel,
  onConfirm,
  title,
  description,
  confirmLabel,
  destructive,
  typeToConfirm,
  error,
}: ConfirmDialogProps) {
  const { t } = useTranslation();
  const [typed, setTyped] = useState('');
  const [busy, setBusy] = useState(false);
  const blocked = typeToConfirm !== undefined && typed !== typeToConfirm;

  async function confirm() {
    setBusy(true);
    try {
      await onConfirm();
    } finally {
      setBusy(false);
      setTyped('');
    }
  }

  return (
    <AppModal
      isOpen={isOpen}
      onOpenChange={(open) => {
        if (!open) {
          setTyped('');
          onCancel();
        }
      }}
      title={title}
      description={description}
      size="sm"
      footer={
        <>
          <Button color="secondary" size="md" onPress={onCancel} isDisabled={busy}>
            {t('ui.confirm.cancel')}
          </Button>
          <Button
            color={destructive ? 'primary-destructive' : 'primary'}
            size="md"
            onPress={confirm}
            isDisabled={blocked}
            isLoading={busy}
          >
            {confirmLabel ?? t('ui.confirm.confirm')}
          </Button>
        </>
      }
    >
      {error && (
        <p role="alert" className="mb-3 text-error-primary text-sm">
          {error}
        </p>
      )}
      {typeToConfirm !== undefined && (
        <Input
          label={t('confirm.typeToConfirm', { text: typeToConfirm })}
          value={typed}
          onChange={setTyped}
          autoComplete="off"
        />
      )}
    </AppModal>
  );
}

type Confirm = (options: ConfirmOptions) => Promise<boolean>;

const ConfirmContext = createContext<Confirm | null>(null);

/** Provides `useConfirm()`; mounted once by the app shell (and by `renderApp` in tests). */
export function ConfirmProvider({ children }: { children: ReactNode }) {
  const [options, setOptions] = useState<ConfirmOptions | null>(null);
  const resolver = useRef<((ok: boolean) => void) | null>(null);

  const confirm = useCallback<Confirm>((next) => {
    resolver.current?.(false);
    setOptions(next);
    return new Promise<boolean>((resolve) => {
      resolver.current = resolve;
    });
  }, []);

  const settle = (ok: boolean) => {
    resolver.current?.(ok);
    resolver.current = null;
    setOptions(null);
  };

  return (
    <ConfirmContext.Provider value={confirm}>
      {children}
      <ConfirmDialog
        title=""
        {...options}
        isOpen={options !== null}
        onCancel={() => settle(false)}
        onConfirm={() => settle(true)}
      />
    </ConfirmContext.Provider>
  );
}

/**
 * Imperative confirmation: `if (await confirm({ title, destructive: true })) remove();`.
 * Resolves `false` when cancelled, dismissed or replaced by another confirmation.
 */
export function useConfirm(): Confirm {
  const confirm = useContext(ConfirmContext);
  if (!confirm) throw new Error('useConfirm must be used inside ConfirmProvider');
  return confirm;
}
