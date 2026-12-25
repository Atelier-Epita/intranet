import { Button } from '@ui/base/buttons/button';
import { Check, Copy01 } from '@untitledui/icons';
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
      <Button
        color="secondary"
        size="sm"
        iconLeading={state === 'copied' ? Check : Copy01}
        onPress={copy}
      >
        {label ?? t('copy.copy')}
      </Button>
      <span role="status" className="text-tertiary ml-2 text-sm">
        {state === 'copied' && t('copy.copied')}
        {state === 'failed' && t('copy.failed')}
      </span>
    </>
  );
}
