import { useEffect, useId, useRef, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { useDebouncedValue } from '../../lib/useDebouncedValue';

/** Debounced search field of a list; reports the trimmed query (undefined when empty). */
export function SearchInput({
  label,
  onSearch,
}: {
  label?: string;
  onSearch: (q: string | undefined) => void;
}) {
  const { t } = useTranslation();
  const id = useId();
  const [text, setText] = useState('');
  const q = useDebouncedValue(text.trim(), 300);
  const report = useRef(onSearch);
  report.current = onSearch;
  const first = useRef(true);
  useEffect(() => {
    if (first.current) {
      first.current = false;
      return;
    }
    report.current(q || undefined);
  }, [q]);
  return (
    <div className="field">
      <label htmlFor={id}>{label ?? t('finance.search')}</label>
      <input
        id={id}
        type="search"
        className="input"
        maxLength={100}
        value={text}
        onChange={(e) => setText(e.target.value)}
      />
    </div>
  );
}
