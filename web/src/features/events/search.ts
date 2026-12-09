/** Planning search values, kept apart so the route file does not pull the page code in. */

/** Modal names of the planning (`?modal=<name>`). */
export const EVENT_MODALS = ['event', 'event-new', 'event-edit', 'calendar-feed'] as const;
export type EventModalName = (typeof EVENT_MODALS)[number];

/** Planning (calendar) views. */
export const VIEWS = ['month', 'week', 'day', 'list'] as const;
export type PlanningView = (typeof VIEWS)[number];
