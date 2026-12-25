import { cx } from '@ui/utils/cx';
import { useTranslation } from 'react-i18next';

export type Scope = 'mine' | 'queue' | 'all';

export interface ScopeSwitchProps {
  kind: 'purchase' | 'expense';
  scopes: readonly Scope[];
  value: Scope;
  onChange: (scope: Scope) => void;
}

/** Scope of a list (mine, to approve, all); hidden when there is no choice. */
export function ScopeSwitch({ kind, scopes, value, onChange }: ScopeSwitchProps) {
  const { t } = useTranslation();
  if (scopes.length < 2) return null;
  return (
    <fieldset
      className="ring-primary flex max-w-full flex-wrap rounded-lg p-0.5 ring-1 ring-inset"
      data-ui
    >
      <legend className="sr-only">{t('finance.purchases.scope')}</legend>
      {scopes.map((scope) => (
        <button
          key={scope}
          type="button"
          aria-pressed={value === scope}
          onClick={() => onChange(scope)}
          className={cx(
            'touch-target outline-focus-ring relative min-h-9 cursor-pointer rounded-md px-3 text-sm font-semibold focus-visible:outline-2',
            value === scope
              ? 'bg-brand-solid text-black shadow-xs'
              : 'text-quaternary hover:text-secondary',
          )}
        >
          {t(`finance.${kind}s.scopes.${scope}`)}
        </button>
      ))}
    </fieldset>
  );
}
