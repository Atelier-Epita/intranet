import { useErrorMessage } from './errors';
import { CheckboxField } from './fields';

export interface CheckboxGroupProps {
  legend: string;
  options: readonly { id: string; label: string }[];
  value: readonly string[];
  onChange: (value: string[]) => void;
  /** Validation code of the whole group. */
  error?: string;
}

/** Multiple choice as a wrapping grid of checkboxes (poles, sites, types…). */
export function CheckboxGroup({ legend, options, value, onChange, error }: CheckboxGroupProps) {
  const message = useErrorMessage()(error);
  const toggle = (id: string, on: boolean) =>
    onChange(on ? [...value, id] : value.filter((v) => v !== id));
  return (
    <fieldset className="@container flex min-w-0 flex-col gap-2" data-ui>
      <legend className="text-secondary mb-2 text-sm font-medium">{legend}</legend>
      <div className="grid grid-cols-1 gap-x-4 gap-y-2 @2xs:grid-cols-2 @lg:grid-cols-3">
        {options.map((o) => (
          <CheckboxField
            key={o.id}
            label={o.label}
            checked={value.includes(o.id)}
            onChange={(on) => toggle(o.id, on)}
          />
        ))}
      </div>
      {message && (
        <p role="alert" className="text-error-primary text-sm">
          {message}
        </p>
      )}
    </fieldset>
  );
}
