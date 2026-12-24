import { Button } from '@ui/base/buttons/button';
import { type FormEvent, type ReactNode, useId } from 'react';
import { useTranslation } from 'react-i18next';
import { ApiError } from '../../api/client';
import { ProblemAlert } from '../../app/ProblemAlert';
import { AppModal, type ModalSize } from '../overlay/AppModal';

export interface FormModalProps {
  /** Default true, for forms rendered only while open. */
  isOpen?: boolean;
  onClose: () => void;
  title: ReactNode;
  description?: ReactNode;
  /** Called on submit (Enter or the submit button); validate, then run the mutation. */
  onSubmit: () => void;
  isSubmitting?: boolean;
  /** Share button in the header: the form of an existing record, named by the URL. */
  shareable?: boolean;
  /**
   * Mutation error. Validation problems carrying `fields` are expected to be shown on the
   * fields (see `mergeFieldErrors`); any other problem is shown above the buttons.
   */
  error?: unknown;
  submitLabel?: string;
  /** Red submit button (destructive form). */
  destructive?: boolean;
  /** Other buttons, before the submit button. */
  actions?: ReactNode;
  size?: ModalSize;
  children: ReactNode;
}

/** True when the error is a field validation problem (displayed next to the fields). */
function isFieldProblem(error: unknown): boolean {
  return error instanceof ApiError && Boolean(error.problem.fields);
}

/**
 * Create / edit form in a modal: `<form noValidate>` wrapping the fields, a
 * sticky footer with cancel + submit, pending state and non-field API errors. Backdrop clicks,
 * Escape and the close button dismiss the form.
 */
export function FormModal({
  isOpen,
  onClose,
  title,
  description,
  shareable,
  onSubmit,
  isSubmitting,
  error,
  submitLabel,
  destructive,
  size = 'md',
  actions,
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
      {actions}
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

  return (
    <AppModal
      isOpen={isOpen}
      onClose={onClose}
      title={title}
      description={description}
      shareable={shareable}
      size={size}
      footer={footer}
    >
      <form id={formId} noValidate onSubmit={submit} className="flex flex-col gap-4">
        {children}
        {error && !isFieldProblem(error) ? <ProblemAlert error={error} /> : null}
        {error && isFieldProblem(error) ? (
          <p role="alert" className="text-error-primary text-sm">
            {t('ui.form.fixErrors')}
          </p>
        ) : null}
      </form>
    </AppModal>
  );
}
