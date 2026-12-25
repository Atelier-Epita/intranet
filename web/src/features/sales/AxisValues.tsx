import { Button } from '@ui/base/buttons/button';
import { X } from '@untitledui/icons';
import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import type { Attribute } from '../../api/salesTypes';
import { TextInput } from '../../components/form/fields';
import { checkAttribute } from './attributeValues';
import { MAX_AXIS_VALUES } from './variantForm';

/** Values of an axis for one article: those of the category, to remove or complete. */
export function AxisValues({
  axis,
  values,
  isOwn,
  onChange,
  onReset,
}: {
  axis: Attribute;
  values: readonly string[];
  /** The article no longer has the values of its category. */
  isOwn: boolean;
  onChange: (values: string[], removed?: string) => void;
  onReset: () => void;
}) {
  const { t } = useTranslation();
  const [text, setText] = useState('');
  const [error, setError] = useState<string>();

  function add() {
    const typed = text
      .split(/[,;\n]/)
      .map((x) => x.trim())
      .filter(Boolean);
    const code = typed
      .map((x) => checkAttribute({ ...axis, options: typed }, x))
      .find((x) => x !== undefined);
    const next = [...new Set([...values, ...typed])];
    if (typed.length === 0) return;
    if (code || next.length > MAX_AXIS_VALUES) {
      setError(code ?? 'count');
      return;
    }
    setText('');
    setError(undefined);
    onChange(next);
  }

  return (
    <fieldset className="m-0 flex min-w-0 flex-col gap-2 border-0 p-0">
      <legend className="text-secondary mb-2 flex items-center gap-3 text-sm font-medium">
        {axis.label}
        {isOwn && (
          <Button size="xs" color="link-color" onPress={onReset}>
            {t('sales.variants.resetValues')}
          </Button>
        )}
      </legend>
      <ul className="flex flex-wrap gap-1.5">
        {values.map((value) => (
          <li
            key={value}
            className="bg-secondary text-secondary ring-secondary inline-flex max-w-full items-center gap-1 rounded-full py-1 pr-1 pl-3 text-sm ring-1 ring-inset"
          >
            <span className="truncate">{value}</span>
            <button
              type="button"
              className="touch-target text-fg-quaternary outline-focus-ring hover:bg-primary_hover inline-flex size-6 cursor-pointer items-center justify-center rounded-full focus-visible:outline-2"
              aria-label={t('sales.variants.removeValue', { value })}
              onClick={() =>
                onChange(
                  values.filter((x) => x !== value),
                  value,
                )
              }
            >
              <X className="size-3.5" aria-hidden="true" />
            </button>
          </li>
        ))}
      </ul>
      <div className="flex items-end gap-2">
        <TextInput
          className="max-w-64 flex-1"
          label={t('sales.variants.addValue', { axis: axis.label })}
          placeholder={t('sales.variants.addValuePlaceholder')}
          maxLength={200}
          value={text}
          error={error}
          onChange={setText}
          onKeyDown={(e) => {
            // Adds the value instead of saving the article.
            if (e.key !== 'Enter') return;
            e.preventDefault();
            add();
          }}
        />
        <Button size="md" color="secondary" isDisabled={!text.trim()} onPress={add}>
          {t('sales.variants.add')}
        </Button>
      </div>
    </fieldset>
  );
}
