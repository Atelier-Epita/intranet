import { ChevronDown } from '@untitledui/icons';
import { type ReactNode, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { useErrorMessage } from '../../components/form/errors';
import { StatusBadge } from '../../components/StatusBadge';

export interface FoldProps {
  title: string;
  hint?: string;
  /** Number of elements inside, shown on the title. */
  count?: number;
  /** Open at first, usually when something is filled in. */
  defaultOpen: boolean;
  /** Opens it, so that no error stays hidden. */
  hasErrors?: boolean;
  /** Validation code of the whole part. */
  error?: string;
  children: ReactNode;
}

/** Optional part of a form, folded until it is needed. */
export function Fold({
  title,
  hint,
  count = 0,
  defaultOpen,
  hasErrors,
  error,
  children,
}: FoldProps) {
  const [open, setOpen] = useState(defaultOpen);
  const message = useErrorMessage();
  const isOpen = open || Boolean(hasErrors || error);
  return (
    <details
      className="group border-secondary border-t pt-2"
      open={isOpen}
      onToggle={(e) => setOpen(e.currentTarget.open)}
      data-ui
    >
      <summary className="flex min-h-11 cursor-pointer list-none items-center gap-2 rounded-lg font-semibold text-md text-primary outline-focus-ring focus-visible:outline-2">
        <span className="min-w-0">{title}</span>
        {count > 0 && <StatusBadge dot={false}>{count}</StatusBadge>}
        <ChevronDown
          className="ml-auto size-5 shrink-0 text-fg-quaternary transition-transform group-open:rotate-180"
          aria-hidden="true"
        />
      </summary>
      {isOpen && (
        <div className="flex flex-col gap-4 pt-1 pb-2">
          {hint && <p className="text-sm text-tertiary">{hint}</p>}
          {error && (
            <p role="alert" className="text-error-primary text-sm">
              {message(error)}
            </p>
          )}
          {children}
        </div>
      )}
    </details>
  );
}

/** Read-only names of what comes from the parent categories. */
export function Inherited({ names }: { names: readonly string[] }) {
  const { t } = useTranslation();
  if (names.length === 0) return null;
  return (
    <div className="flex flex-wrap items-center gap-2 text-sm">
      <span className="text-tertiary">{t('sales.options.inherited')}</span>
      <ul className="contents">
        {names.map((name) => (
          <li key={name}>
            <StatusBadge dot={false}>{name}</StatusBadge>
          </li>
        ))}
      </ul>
    </div>
  );
}
