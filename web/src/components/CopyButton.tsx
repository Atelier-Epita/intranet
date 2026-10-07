import { useState } from 'react';
import { useTranslation } from 'react-i18next';

/** Copies `value` to the clipboard and announces the result. */
export function CopyButton({ value, label }: { value: string; label?: string }) {
  const { t } = useTranslation();
  const [state, setState] = useState<'idle' | 'copied' | 'failed'>('idle');

  async function copy() {
    try {
      await navigator.clipboard.writeText(value);
      setState('copied');
    } catch {
      setState('failed');
    }
  }

  return (
    <>
      <button type="button" className="button" onClick={copy}>
        {label ?? t('copy.copy')}
      </button>
      <span role="status" className="muted">
        {state === 'copied' && t('copy.copied')}
        {state === 'failed' && t('copy.failed')}
      </span>
    </>
  );
}
