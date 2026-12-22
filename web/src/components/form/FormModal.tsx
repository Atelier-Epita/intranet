import { Button } from '@ui/base/buttons/button';
import { type FormEvent, type ReactNode, useId } from 'react';
import { useTranslation } from 'react-i18next';
import { ApiError } from '../../api/client';
import { ProblemAlert } from '../../app/ProblemAlert';
import { AppModal, type ModalSize } from '../overlay/AppModal';
import { AppSlideout } from '../overlay/AppSlideout';

export interface FormModalProps {
  /** Default true, for forms rendered only while open. */
  isOpen?: boolean;
  onClose: () => void;
  title: ReactNode;
  description?: ReactNode;
  /** Called on submit (Enter or the submit button); validate, then run the mutation. */
  onSubmit: () => void;
  isSubmitting?: boolean;
  /**
   * Mutation error. Validation problems carrying `fields` are expected to be shown on the
   * fields (see `mergeFieldErrors`); any other problem is shown above the buttons.
   */
  error?: unknown;
  submitLabel?: string;
  /** Red submit button (destructive form). */
  destructive?: boolean;
  size?: ModalSize;
  /** Render as a right slide-out panel instead of a centered modal (long forms). */
  variant?: 'modal' | 'slideout';
  children: ReactNode;
}

/** True when the error is a field validation problem (displayed next to the fields). */
function isFieldProblem(error: unknown): boolean {
  return error instanceof ApiError && Boolean(error.problem.fields);
}

/**
 * Create / edit form in a modal (or slide-out): `<form noValidate>` wrapping the fields, a
 * sticky footer with cancel + submit, pending state and non-field API errors. Backdrop clicks,
 * Escape and the close button dismiss the form.
 */
export function FormModal({
  isOpen,
  onClose,
  title,
  description,
  onSubmit,
  isSubmitting,
  error,
  submitLabel,
  destructive,
  size = 'md',
  variant = 'modal',
  children,
}: FormModalProps) {
  const { t } = useTranslation();
  const formId = useId();

  function submit(e: FormEvent) {
    e.preventDefault();
    if (!isSubmitting) onSubmit();
  }

  const footer = (close: () => void) => (
    <>
      <Button color="secondary" size="md" onPress={close} isDisabled={isSubmitting}>
        {t('ui.form.cancel')}
      </Button>
      <Button
        type="submit"
        form={formId}
        size="md"
        color={destructive ? 'primary-destructive' : 'primary'}
        isLoading={isSubmitting}
        showTextWhileLoading
      >
        {isSubmitting ? t('ui.form.saving') : (submitLabel ?? t('ui.form.save'))}
      </Button>
    </>
  );

  const body = (
    <form id={formId} noValidate onSubmit={submit} className="flex flex-col gap-4">
      {children}
      {error && !isFieldProblem(error) ? <ProblemAlert error={error} /> : null}
      {error && isFieldProblem(error) ? (
        <p role="alert" className="text-error-primary text-sm">
          {t('ui.form.fixErrors')}
        </p>
      ) : null}
    </form>
  );

  const common = { isOpen, onClose, title, description, footer };
  return variant === 'slideout' ? (
    <AppSlideout {...common} size={size === 'xl' ? 'lg' : size}>
      {body}
    </AppSlideout>
  ) : (
    <AppModal {...common} size={size}>
      {body}
    </AppModal>
  );
}
