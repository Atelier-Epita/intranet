import { useEffect, useState } from 'react';
import {
  type AddressHints,
  type AddressSuggestion,
  completeAddress,
  normalizeAddressHints,
} from '../../api/addressCompletion';

/** Searches only active edits; changing text, blurring or hiding the page cancels retries. */
export function useAddressSuggestions(
  value: string,
  active: boolean,
  hints?: AddressHints,
): AddressSuggestion[] {
  const { postalCode, city } = normalizeAddressHints(hints);
  const key = JSON.stringify([value, postalCode, city]);
  const [visible, setVisible] = useState(true);
  const [result, setResult] = useState<{ key: string; items: AddressSuggestion[] }>();
  useEffect(() => {
    const update = () => setVisible(document.visibilityState !== 'hidden');
    update();
    document.addEventListener('visibilitychange', update);
    return () => document.removeEventListener('visibilitychange', update);
  }, []);
  useEffect(() => {
    if (!active || !visible || value.trim().length < 3) return;
    const controller = new AbortController();
    const timer = setTimeout(() => {
      void completeAddress(value, controller.signal, { postalCode, city }).then((items) => {
        if (!controller.signal.aborted) setResult({ key, items });
      });
    }, 400);
    return () => {
      clearTimeout(timer);
      controller.abort();
    };
  }, [value, active, visible, postalCode, city, key]);
  return active && visible && result?.key === key ? result.items : [];
}
