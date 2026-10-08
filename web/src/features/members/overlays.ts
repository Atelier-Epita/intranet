import { useRouteOverlay } from '../../components/overlay/useRouteOverlay';

export const MEMBER_TABS = ['profile', 'history', 'mandates', 'trainings', 'memberships'] as const;
export type MemberTab = (typeof MEMBER_TABS)[number];

/** Modal names of the members page (`?modal=<name>`). */
export const MEMBER_MODALS = [
  'member-new',
  'member-import',
  'member-edit',
  'member-mandate',
  'member-training',
] as const;
export type MemberModal = (typeof MEMBER_MODALS)[number];

/** Search parameters of the members page (list filters live in the page state). */
export interface MembersSearch {
  /** Member slide-out with its `id` and active `tab`. */
  panel?: 'member';
  id?: string;
  tab?: MemberTab;
  modal?: MemberModal;
  /** Member of the `member-edit` modal. */
  member?: string;
  /** Item of a sub-form modal (`new` to create one). */
  sub?: string;
}

/** Member slide-out: `?panel=member&id=<member>&tab=<tab>`. */
export function useMemberPanel() {
  return useRouteOverlay('member', { param: 'panel', keys: ['tab'] });
}

/** Edition modal: `?modal=member-edit&member=<id>` (over the list or the slide-out). */
export function useMemberEditModal() {
  return useRouteOverlay('member-edit', { idKey: 'member' });
}

/** Sub-form modal of the slide-out; `sub` keeps the `id` of the slide-out on close. */
export function useMemberSubForm(name: 'member-mandate' | 'member-training') {
  return useRouteOverlay(name, { idKey: 'sub' });
}

/** Parses the search parameters of the members route. */
export function parseMembersSearch(search: Record<string, unknown>): MembersSearch {
  const str = (v: unknown) => (typeof v === 'string' && v ? v : undefined);
  return {
    panel: search.panel === 'member' ? 'member' : undefined,
    id: str(search.id),
    tab: MEMBER_TABS.find((tab) => tab === search.tab),
    modal: MEMBER_MODALS.find((m) => m === search.modal),
    member: str(search.member),
    sub: str(search.sub),
  };
}
