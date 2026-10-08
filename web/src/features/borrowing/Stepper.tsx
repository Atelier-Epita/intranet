import { cx } from '@ui/utils/cx';
import { Check } from '@untitledui/icons';
import { useTranslation } from 'react-i18next';

/** Progress of a multi-step flow: numbered steps, compact "step n of N" on phones. */
export function Stepper<K extends string>({
  steps,
  current,
  label,
  labelOf,
}: {
  steps: readonly K[];
  current: K;
  label: string;
  labelOf: (step: K) => string;
}) {
  const { t } = useTranslation();
  const index = steps.indexOf(current);
  return (
    <nav aria-label={label} data-ui>
      <p className="mb-2 font-medium text-sm text-tertiary sm:hidden">
        {t('borrowing.create.stepOf', { n: index + 1, total: steps.length })} ·{' '}
        <span className="text-primary">{labelOf(current)}</span>
      </p>
      <ol className="flex gap-2">
        {steps.map((step, i) => {
          const done = i < index;
          const active = i === index;
          return (
            <li
              key={step}
              aria-current={active ? 'step' : undefined}
              className="flex min-w-0 flex-1 flex-col gap-2"
            >
              <span
                aria-hidden="true"
                className={cx(
                  'h-1.5 rounded-full',
                  done || active ? 'bg-brand-solid' : 'bg-quaternary',
                )}
              />
              <span
                className={cx(
                  'flex min-w-0 items-center gap-1.5 text-sm max-sm:sr-only',
                  active ? 'font-semibold text-primary' : 'text-tertiary',
                )}
              >
                {done ? (
                  <Check className="size-4 shrink-0 text-fg-brand-primary" aria-hidden="true" />
                ) : (
                  <span className="shrink-0">{i + 1}.</span>
                )}
                <span className="truncate">{labelOf(step)}</span>
              </span>
            </li>
          );
        })}
      </ol>
    </nav>
  );
}
