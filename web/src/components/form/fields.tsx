import { Checkbox } from '@ui/base/checkbox/checkbox';
import { Input, type InputProps } from '@ui/base/input/input';
import { Select } from '@ui/base/select/select';
import { TextArea } from '@ui/base/textarea/textarea';
import { Toggle } from '@ui/base/toggle/toggle';
import type { ComponentProps, ReactNode } from 'react';
import { useTranslation } from 'react-i18next';
import { useErrorMessage } from './errors';

/** Props shared by the form fields: a validation code replaces the hint when set. */
interface FieldBase {
  label: string;
  name?: string;
  /** Validation code (client or server), translated through `validation.<code>`. */
  error?: string;
  hint?: ReactNode;
  isRequired?: boolean;
  isDisabled?: boolean;
  className?: string;
}

export interface TextInputProps
  extends FieldBase,
    Pick<
      InputProps,
      | 'type'
      | 'placeholder'
      | 'autoComplete'
      | 'inputMode'
      | 'icon'
      | 'maxLength'
      | 'autoFocus'
      | 'onKeyDown'
    > {
  value: string;
  onChange: (value: string) => void;
}

/** Text input (Untitled UI): label, hint, translated error, `aria-invalid` wiring. */
export function TextInput({ error, hint, onChange, ...props }: TextInputProps) {
  const message = useErrorMessage()(error);
  return (
    <Input
      {...props}
      validationBehavior="aria"
      isInvalid={Boolean(error)}
      hint={message ?? hint}
      onChange={onChange}
    />
  );
}

export interface TextAreaFieldProps extends FieldBase {
  value: string;
  onChange: (value: string) => void;
  placeholder?: string;
  rows?: number;
  maxLength?: number;
}

/** Multi-line text field. */
export function TextAreaField({ error, hint, ...props }: TextAreaFieldProps) {
  const message = useErrorMessage()(error);
  return (
    <TextArea
      {...props}
      validationBehavior="aria"
      isInvalid={Boolean(error)}
      hint={message ?? hint}
    />
  );
}

export interface SelectOption {
  id: string;
  label: string;
  supportingText?: string;
  isDisabled?: boolean;
}

export interface SelectFieldProps extends FieldBase {
  options: readonly SelectOption[];
  /** Selected option id ('' when none). */
  value: string;
  onChange: (value: string) => void;
  placeholder?: string;
}

/** Single choice list (Untitled select on React Aria: keyboard, typeahead, screen readers). */
export function SelectField({
  options,
  value,
  onChange,
  error,
  hint,
  placeholder,
  ...props
}: SelectFieldProps) {
  const { t } = useTranslation();
  const message = useErrorMessage()(error);
  return (
    <Select
      {...props}
      items={[...options]}
      validationBehavior="aria"
      isInvalid={Boolean(error)}
      hint={message ?? (typeof hint === 'string' ? hint : undefined)}
      placeholder={placeholder ?? t('ui.form.choose')}
      selectedKey={value || null}
      onSelectionChange={(key) => onChange(key === null ? '' : String(key))}
    >
      {(item) => (
        <Select.Item id={item.id} supportingText={item.supportingText} isDisabled={item.isDisabled}>
          {item.label}
        </Select.Item>
      )}
    </Select>
  );
}

export interface CheckboxFieldProps extends Omit<FieldBase, 'isRequired'> {
  checked: boolean;
  onChange: (checked: boolean) => void;
}

/** Checkbox with label and optional hint / error. */
export function CheckboxField({
  label,
  checked,
  onChange,
  error,
  hint,
  ...props
}: CheckboxFieldProps) {
  const message = useErrorMessage()(error);
  return (
    <Checkbox
      {...props}
      label={label}
      hint={message ?? hint}
      isInvalid={Boolean(error)}
      isSelected={checked}
      onChange={onChange}
    />
  );
}

export interface ToggleFieldProps
  extends Omit<FieldBase, 'isRequired' | 'error'>,
    Pick<ComponentProps<typeof Toggle>, 'size'> {
  checked: boolean;
  onChange: (checked: boolean) => void;
}

/** On / off switch (`role="switch"`). */
export function ToggleField({ checked, onChange, hint, ...props }: ToggleFieldProps) {
  return <Toggle {...props} hint={hint} isSelected={checked} onChange={onChange} />;
}
