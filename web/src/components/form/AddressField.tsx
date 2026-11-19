import { Button } from '@ui/base/buttons/button';
import { ComboBox } from '@ui/base/select/combobox';
import { SelectItem } from '@ui/base/select/select-item';
import { MarkerPin01 } from '@untitledui/icons';
import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import {
  type AddressHints,
  type AddressSuggestion,
  normalizeAddressHints,
} from '../../api/addressCompletion';
import { useErrorMessage } from './errors';
import { TextAreaField, type TextInputProps } from './fields';
import { useAddressSuggestions } from './useAddressSuggestions';

interface AddressFieldProps extends Omit<TextInputProps, 'onChange' | 'type' | 'icon'> {
  onChange: (value: string) => void;
  /** Structured forms can fill postal code and city instead of using the full label. */
  onSelect?: (suggestion: AddressSuggestion) => void;
  /** Postal code and city from the surrounding structured form. */
  addressHints?: AddressHints;
  /** Keep international addresses editable, but suggest only for France. */
  suggestionsEnabled?: boolean;
  multiline?: boolean;
}

/** Optional French address suggestions; custom text is always accepted and errors stay silent. */
export function AddressField({
  value,
  onChange,
  onSelect,
  addressHints,
  suggestionsEnabled = true,
  multiline,
  error,
  hint,
  ...props
}: AddressFieldProps) {
  const { t } = useTranslation();
  const [focused, setFocused] = useState(false);
  const [edited, setEdited] = useState(false);
  const locality = JSON.stringify(normalizeAddressHints(addressHints));
  const [settledLocality, setSettledLocality] = useState(locality);
  const found = useAddressSuggestions(
    value,
    focused && (edited || locality !== settledLocality) && suggestionsEnabled && !props.isDisabled,
    addressHints,
  );
  const message = useErrorMessage()(error);
  const change = (text: string) => {
    if (text === value) return;
    setEdited(true);
    onChange(text);
  };
  const select = (suggestion: AddressSuggestion) => {
    setEdited(false);
    setSettledLocality(
      onSelect && addressHints ? JSON.stringify(normalizeAddressHints(suggestion)) : locality,
    );
    if (onSelect) onSelect(suggestion);
    else onChange(suggestion.label);
  };

  if (multiline)
    return (
      <fieldset
        aria-label={props.label}
        className={`m-0 min-w-0 border-0 p-0 ${props.className ?? ''}`}
        onFocus={() => setFocused(true)}
        onBlur={(event) => {
          if (!event.currentTarget.contains(event.relatedTarget as Node | null)) setFocused(false);
        }}
        onKeyDown={(event) => {
          if (event.key === 'Escape' && found.length) {
            event.stopPropagation();
            setEdited(false);
            setSettledLocality(locality);
          }
        }}
      >
        <TextAreaField
          {...props}
          className={undefined}
          value={value}
          onChange={change}
          rows={2}
          error={error}
          hint={hint}
        />
        {found.length > 0 && (
          <fieldset
            aria-label={t('ui.address.suggestions')}
            className="m-0 mt-2 flex min-w-0 flex-col items-start gap-1 rounded-lg border-0 bg-primary p-2 ring-1 ring-secondary"
          >
            <p className="px-2 text-tertiary text-xs">{t('ui.address.source')}</p>
            {found.map((suggestion) => (
              <Button
                key={suggestion.label}
                color="tertiary"
                size="sm"
                className="max-w-full whitespace-normal text-left"
                onPress={() => select(suggestion)}
              >
                {suggestion.label}
              </Button>
            ))}
          </fieldset>
        )}
      </fieldset>
    );

  return (
    <ComboBox
      {...props}
      icon={MarkerPin01}
      shortcut={false}
      placeholder={props.placeholder ?? ''}
      inputValue={value}
      onInputChange={change}
      onFocusChange={setFocused}
      selectedKey={null}
      onSelectionChange={(key) => {
        const item = found.find((suggestion) => suggestion.label === key);
        if (item) select(item);
      }}
      items={found.map((suggestion) => ({ id: suggestion.label, label: suggestion.label }))}
      allowsCustomValue
      menuTrigger="focus"
      inputProps={{ maxLength: props.maxLength, autoComplete: 'off' }}
      isInvalid={Boolean(error)}
      validationBehavior="aria"
      hint={
        message ??
        (found.length ? t('ui.address.source') : typeof hint === 'string' ? hint : undefined)
      }
    >
      {(item) => (
        <SelectItem
          id={item.id}
          label={item.label}
          className="[&_[slot=label]]:whitespace-normal"
        />
      )}
    </ComboBox>
  );
}
