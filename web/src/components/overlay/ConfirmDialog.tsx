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

type Confirm = (options: ConfirmOptions) => Promise<boolean>;

const ConfirmContext = createContext<Confirm | null>(null);

/** Provides `useConfirm()`; mounted once by the app shell (and by `renderApp` in tests). */
export function ConfirmProvider({ children }: { children: ReactNode }) {
  const { t } = useTranslation();
  const [options, setOptions] = useState<ConfirmOptions>();
  const [typed, setTyped] = useState('');
  const resolver = useRef<((ok: boolean) => void) | null>(null);

  const confirm = useCallback<Confirm>((next) => {
    resolver.current?.(false);
    setTyped('');
    setOptions(next);
    return new Promise<boolean>((resolve) => {
      resolver.current = resolve;
    });
  }, []);

  const settle = (ok: boolean) => {
    resolver.current?.(ok);
    resolver.current = null;
    setOptions(undefined);
  };

  const { typeToConfirm } = options ?? {};
  return (
    <ConfirmContext.Provider value={confirm}>
      {children}
      <AppModal
        isOpen={options !== undefined}
        onClose={() => settle(false)}
        title={options?.title}
        description={options?.description}
        size="sm"
        footer={
          <>
            <Button color="secondary" size="md" onPress={() => settle(false)}>
              {t('ui.confirm.cancel')}
            </Button>
            <Button
              color={options?.destructive ? 'primary-destructive' : 'primary'}
              size="md"
              onPress={() => settle(true)}
              isDisabled={typeToConfirm !== undefined && typed !== typeToConfirm}
            >
              {options?.confirmLabel ?? t('ui.confirm.confirm')}
            </Button>
          </>
        }
      >
        {typeToConfirm !== undefined && (
          <Input
            label={t('confirm.typeToConfirm', { text: typeToConfirm })}
            value={typed}
            onChange={setTyped}
            autoComplete="off"
          />
        )}
      </AppModal>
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

/**
 * Red confirmation of a deletion, or of another destructive action when `confirmLabel` is given:
 * `if (await confirmDelete(title, description)) remove.mutate(id);`.
 */
export function useConfirmDelete() {
  const { t } = useTranslation();
  const confirm = useConfirm();
  return (title: string, description?: ReactNode, confirmLabel = t('common.delete')) =>
    confirm({ title, description, confirmLabel, destructive: true });
}
