import { type ReactNode, useId } from 'react';
import { useTranslation } from 'react-i18next';

export interface FieldA11y {
  id: string;
  name: string;
  'aria-invalid': boolean | undefined;
  'aria-describedby': string | undefined;
}

export interface FieldProps {
  name: string;
  label: string;
  /** Validation code (client or server), translated through `validation.<code>`. */
  error?: string;
  hint?: ReactNode;
  required?: boolean;
  children: (a11y: FieldA11y) => ReactNode;
}

/**
 * Labelled form field for native inputs (`className="input"`), showing its hint and validation
 * error. Adapter for legacy forms; new forms use `TextInput`, `SelectField`… (components/form).
 */
export function Field({ name, label, error, hint, required, children }: FieldProps) {
  const { t } = useTranslation();
  const id = useId();
  const hintId = hint ? `${id}-hint` : undefined;
  const errorId = error ? `${id}-error` : undefined;
  const describedBy = [hintId, errorId].filter(Boolean).join(' ') || undefined;
  return (
    <div className="field" data-ui>
      <label htmlFor={id} className="font-medium text-secondary text-sm">
        {label}
        {required && (
          <span aria-hidden="true" className="text-brand-tertiary">
            {' '}
            *
          </span>
        )}
      </label>
      {hint && (
        <span id={hintId} className="text-sm text-tertiary">
          {hint}
        </span>
      )}
      {children({
        id,
        name,
        'aria-invalid': error ? true : undefined,
        'aria-describedby': describedBy,
      })}
      {error && (
        <span id={errorId} className="font-medium text-error-primary text-sm">
          {t(`validation.${error}`, { defaultValue: t('validation.invalid') })}
        </span>
      )}
    </div>
  );
}
