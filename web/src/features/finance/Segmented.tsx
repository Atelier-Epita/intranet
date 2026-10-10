import { cx } from '@ui/utils/cx';

export interface SegmentedProps<K extends string> {
  legend: string;
  options: readonly { key: K; label: string }[];
  value: K;
  onChange: (key: K) => void;
}

/** Segmented switch (scope of a list: mine, to approve, all). */
export function Segmented<K extends string>({
  legend,
  options,
  value,
  onChange,
}: SegmentedProps<K>) {
  return (
    <fieldset
      className="flex max-w-full flex-wrap rounded-lg p-0.5 ring-1 ring-primary ring-inset"
      data-ui
    >
      <legend className="sr-only">{legend}</legend>
      {options.map((o) => (
        <button
          key={o.key}
          type="button"
          aria-pressed={value === o.key}
          onClick={() => onChange(o.key)}
          className={cx(
            'min-h-9 cursor-pointer rounded-md px-3 font-semibold text-sm outline-focus-ring focus-visible:outline-2',
            value === o.key
              ? 'bg-brand-solid text-black shadow-xs'
              : 'text-quaternary hover:text-secondary',
          )}
        >
          {o.label}
        </button>
      ))}
    </fieldset>
  );
}
