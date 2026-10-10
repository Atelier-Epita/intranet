import { useEffect, useState } from 'react';
import { type AddressSuggestion, completeAddress } from '../../api/addressCompletion';

/** Searches only active edits; changing text, blurring or hiding the page cancels retries. */
export function useAddressSuggestions(value: string, active: boolean): AddressSuggestion[] {
  const [visible, setVisible] = useState(true);
  const [result, setResult] = useState<{ value: string; items: AddressSuggestion[] }>();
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
      void completeAddress(value, controller.signal).then((items) => {
        if (!controller.signal.aborted) setResult({ value, items });
      });
    }, 400);
    return () => {
      clearTimeout(timer);
      controller.abort();
    };
  }, [value, active, visible]);
  return active && visible && result?.value === value ? result.items : [];
}
