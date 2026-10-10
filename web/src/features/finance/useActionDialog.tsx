import { Button } from '@ui/base/buttons/button';
import { type ReactNode, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { ProblemAlert } from '../../app/ProblemAlert';
import { AppModal } from '../../components/overlay/AppModal';
import { toast } from '../../components/toast';
import { SensitiveNotice } from './ui';

export interface ActionOptions {
  title: string;
  description?: ReactNode;
  confirmLabel: string;
  destructive?: boolean;
  /** Shows the step-up notice (passkey validation may be requested). */
  sensitive?: boolean;
  /** Toast shown on success. */
  success?: string;
  run: () => Promise<unknown>;
  onDone?: () => void;
}

/**
 * Confirmation dialog running an API action: unlike `useConfirm` it stays open on failure and
 * shows the problem (including the passkey step-up offer of sensitive actions).
 */
export function useActionDialog() {
  const { t } = useTranslation();
  const [action, setAction] = useState<ActionOptions | null>(null);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState<unknown>(null);

  function ask(options: ActionOptions) {
    setError(null);
    setAction(options);
  }

  async function run() {
    if (!action) return;
    setBusy(true);
    setError(null);
    try {
      await action.run();
      if (action.success) toast.success(action.success);
      setAction(null);
      action.onDone?.();
    } catch (err) {
      setError(err);
    } finally {
      setBusy(false);
    }
  }

  const element = (
    <AppModal
      isOpen={action !== null}
      onOpenChange={(open) => !open && !busy && setAction(null)}
      title={action?.title ?? ''}
      size="sm"
      footer={(close) => (
        <>
          <Button color="secondary" size="md" onPress={close} isDisabled={busy}>
            {t('ui.form.cancel')}
          </Button>
          <Button
            size="md"
            color={action?.destructive ? 'primary-destructive' : 'primary'}
            isLoading={busy}
            showTextWhileLoading
            onPress={run}
          >
            {action?.confirmLabel}
          </Button>
        </>
      )}
    >
      <div className="flex flex-col gap-4">
        {action?.description && <div className="text-sm text-tertiary">{action.description}</div>}
        {action?.sensitive && <SensitiveNotice />}
        {error ? <ProblemAlert error={error} /> : null}
      </div>
    </AppModal>
  );

  return { ask, element };
}
