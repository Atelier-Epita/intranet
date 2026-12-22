import { cx } from '@ui/utils/cx';
import { Check } from '@untitledui/icons';
import { useEffect, useRef } from 'react';
import { useTranslation } from 'react-i18next';

interface StepperProps<K extends string> {
  steps: readonly K[];
  current: K;
  label: string;
  labelOf: (step: K) => string;
  /** Steps rendered as buttons (none by default). */
  reachable?: (step: K) => boolean;
  onSelect?: (step: K) => void;
  /** Takes the focus when it appears, for a flow continuing on another screen. */
  focusOnMount?: boolean;
}

/**
 * Progress of a multi-step flow: numbered steps, compact "step n of N" on phones. It takes the
 * focus when the step changes, so that screen readers announce where the user is.
 */
export function Stepper<K extends string>({
  steps,
  current,
  label,
  labelOf,
  reachable,
  onSelect,
  focusOnMount = false,
}: StepperProps<K>) {
  const { t } = useTranslation();
  const ref = useRef<HTMLElement>(null);
  const shown = useRef<K | undefined>(focusOnMount ? undefined : current);
  const index = steps.indexOf(current);

  useEffect(() => {
    if (shown.current !== current) ref.current?.focus({ preventScroll: true });
    shown.current = current;
  }, [current]);

  return (
    <nav
      ref={ref}
      tabIndex={-1}
      aria-label={`${label}, ${labelOf(current)}`}
      className="outline-hidden"
      data-ui
    >
      <p className="mb-1 @md:hidden font-medium text-sm text-tertiary">
        {t('borrowing.create.stepOf', { n: index + 1, total: steps.length })} ·{' '}
        <span className="text-primary">{labelOf(current)}</span>
      </p>
      <ol className="flex gap-2">
        {steps.map((step, i) => {
          const active = i === index;
          const content = (
            <StepMark n={i + 1} label={labelOf(step)} done={i < index} active={active} />
          );
          return (
            <li key={step} aria-current={active ? 'step' : undefined} className="min-w-0 flex-1">
              {!active && onSelect && reachable?.(step) ? (
                <button
                  type="button"
                  onClick={() => onSelect(step)}
                  className="touch-target relative block w-full cursor-pointer rounded-sm py-1.5 text-left outline-focus-ring hover:text-primary focus-visible:outline-2"
                >
                  {content}
                </button>
              ) : (
                <div className="py-1.5">{content}</div>
              )}
            </li>
          );
        })}
      </ol>
    </nav>
  );
}

interface StepMarkProps {
  n: number;
  label: string;
  done: boolean;
  active: boolean;
}

function StepMark({ n, label, done, active }: StepMarkProps) {
  return (
    <span className="flex min-w-0 flex-col gap-2">
      <span
        aria-hidden="true"
        className={cx('h-1.5 rounded-full', done || active ? 'bg-brand-solid' : 'bg-quaternary')}
      />
      <span
        className={cx(
          '@max-md:sr-only flex min-w-0 items-center gap-1.5 text-sm',
          active ? 'font-semibold text-primary' : 'text-tertiary',
        )}
      >
        {done ? (
          <Check className="size-4 shrink-0 text-fg-brand-primary" aria-hidden="true" />
        ) : (
          <span className="shrink-0">{n}.</span>
        )}
        <span className="truncate">{label}</span>
      </span>
    </span>
  );
}
