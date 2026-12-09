/** Profile search values, kept apart so the route file does not pull the page code in. */

export const PROFILE_TABS = ['profile', 'security', 'notifications'] as const;
export type ProfileTab = (typeof PROFILE_TABS)[number];

/** Search parameters of the profile page. */
export function parseProfileSearch(search: Record<string, unknown>): {
  tab?: ProfileTab;
  modal?: string;
} {
  return {
    tab: PROFILE_TABS.find((t) => t === search.tab),
    modal: typeof search.modal === 'string' && search.modal ? search.modal : undefined,
  };
}
