import { useTextDraft } from '../../lib/useUrlFilters';
import { TextInput, type TextInputProps } from './fields';

export interface TextFilterProps extends Pick<TextInputProps, 'label' | 'maxLength'> {
  value: string;
  onChange: (value: string) => void;
}

/** Text filter of a list, applied once typing stops. */
export function TextFilter({ value, onChange, ...props }: TextFilterProps) {
  const [text, setText] = useTextDraft(value, onChange);
  return <TextInput {...props} value={text} onChange={setText} />;
}
