export { POLES, type Pole } from '../../api/memberTypes';

/** Node centres on the orbit, in percent of the ring, clockwise from the top (`POLES` order). */
const SEATS = [
  [50, 18.5],
  [77.28, 34.25],
  [77.28, 65.75],
  [50, 81.5],
  [22.72, 65.75],
  [22.72, 34.25],
] as const;

/** Inline position of the pole at `index` on the orbit. */
export function seatStyle(index: number) {
  return { left: `${SEATS[index]?.[0]}%`, top: `${SEATS[index]?.[1]}%` };
}
