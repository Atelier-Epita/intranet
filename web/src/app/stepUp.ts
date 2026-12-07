import { createContext, useCallback, useContext } from 'react';
import { ApiError } from '../api/client';

/** Asks for a second factor; resolves true once the session is stepped up, false if dismissed. */
export type StepUp = () => Promise<boolean>;

/** Provided by `StepUpProvider` (app shell, `renderApp` in tests). */
export const StepUpContext = createContext<StepUp | null>(null);

/** True when the API refuses an action until the user confirms a second factor. */
export function isStepUpRequired(err: unknown): boolean {
  return err instanceof ApiError && err.code === 'step_up_required';
}

/** Opens the step-up dialog; concurrent callers share the same dialog and outcome. */
export function useStepUp(): StepUp {
  const stepUp = useContext(StepUpContext);
  if (!stepUp) throw new Error('useStepUp must be used inside StepUpProvider');
  return stepUp;
}

/**
 * Wraps an API call needing a recent second factor: on `step_up_required` it opens the step-up
 * dialog and calls again once confirmed; when dismissed, the original error propagates.
 */
export function useStepUpRetry(): <T>(call: () => Promise<T>) => Promise<T> {
  const stepUp = useStepUp();
  return useCallback(
    async <T>(call: () => Promise<T>) => {
      try {
        return await call();
      } catch (err) {
        if (!isStepUpRequired(err) || !(await stepUp())) throw err;
        return call();
      }
    },
    [stepUp],
  );
}
