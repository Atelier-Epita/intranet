import { ProblemAlert } from '../../app/ProblemAlert';

/** Problems of the actions of a panel, one alert per failed action. */
export function MutationErrors({ of }: { of: { isError: boolean; error: unknown }[] }) {
  // biome-ignore lint/suspicious/noArrayIndexKey: the actions of a panel never change
  return of.map((action, i) => action.isError && <ProblemAlert key={i} error={action.error} />);
}
