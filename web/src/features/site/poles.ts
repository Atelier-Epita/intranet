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
