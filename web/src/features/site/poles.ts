/** The association's six poles, in display order (names in `home.poles`, copy in `site.poles`). */
export const POLES = [
  'tech',
  'bike',
  'textile',
  'mechanics',
  'printing_3d',
  'communication',
] as const;
export type Pole = (typeof POLES)[number];

/** Node centres on the orbit, in percent of the ring, clockwise from the top. */
export const SEATS = [
  [50, 18.5],
  [77.28, 34.25],
  [77.28, 65.75],
  [50, 81.5],
  [22.72, 65.75],
  [22.72, 34.25],
] as const;
