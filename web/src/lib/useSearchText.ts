import { useState } from 'react';
import { useDebouncedValue } from './useDebouncedValue';

const MIN_LENGTH = 2;

/** Search box of a list: `q` follows the typed text, debounced, from two characters on. */
export function useSearchText() {
  const [text, setText] = useState('');
  const debounced = useDebouncedValue(text.trim());
  const ready = Math.min(text.trim().length, debounced.length) >= MIN_LENGTH;
  return { text, setText, q: ready ? debounced : '' };
}
