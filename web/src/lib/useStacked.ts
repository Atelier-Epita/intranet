import { useEffect, useState } from 'react';

/**
 * `isOpen` of a window shown over another one, true one render later. A link may open both at once
 * (`?panel=…&modal=…`), and React Aria hides the one below only when they come one after the other:
 * otherwise each hides the other, and none can be used. `level`: number of windows below.
 */
export function useStacked(isOpen: boolean, level = 1): boolean {
  const [step, setStep] = useState(0);
  useEffect(() => {
    if (!isOpen) setStep(0);
    else if (step < level) setStep(step + 1);
  }, [isOpen, step, level]);
  return isOpen && step >= level;
}
