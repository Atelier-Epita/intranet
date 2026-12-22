import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { useEffect, useRef } from 'react';
import { updateMember } from '../api/members';
import type { Member, MemberPatch } from '../api/memberTypes';
import { usePrefs } from '../components/PrefsProvider';
import { memberKeys } from '../features/members/queries';
import { ownMemberQuery } from '../features/onboarding/queries';
import type { Prefs } from '../lib/cookies';
import { shouldRetry } from './queryClient';

type AccountPrefs = Pick<MemberPatch, 'locale' | 'theme'>;

const SYNCED = 'atelier.prefs.synced';

/** Values this browser and the account last agreed on; undefined for another user. */
function readSynced(userId: string): Partial<Prefs> | undefined {
  try {
    const { id, ...prefs } = JSON.parse(localStorage.getItem(SYNCED) ?? '{}');
    return id === userId ? prefs : undefined;
  } catch {
    return undefined;
  }
}

function writeSynced(userId: string, prefs: Partial<Prefs>) {
  try {
    const next = { ...readSynced(userId), ...prefs, id: userId };
    localStorage.setItem(SYNCED, JSON.stringify(next));
  } catch {
    // Storage blocked: the account simply wins at the next visit.
  }
}

/**
 * Preferences to use at the start of a visit. The account wins, except over a choice made in this
 * browser since they last agreed (public pages, failed save). An account without a theme was never
 * synced: it takes those of the browser, but keeps English, which is not the default language.
 */
export function reconcile(
  account: Pick<Member, 'locale' | 'theme'>,
  local: Prefs,
  synced: Partial<Prefs> | undefined,
): Prefs {
  const changed = (key: keyof Prefs) => synced?.[key] !== undefined && synced[key] !== local[key];
  const fresh = !account.theme && account.locale !== 'en';
  const known = account.locale === 'fr' || account.locale === 'en' ? account.locale : undefined;
  return {
    lang: changed('lang') || fresh || !known ? local.lang : known,
    theme: changed('theme') || !account.theme ? local.theme : account.theme,
  };
}

/** Keeps the language and theme in sync with the member's account; sizes stay on the device. */
export function useAccountPrefs(userId: string) {
  const { lang, theme, setLang, setTheme } = usePrefs();
  const client = useQueryClient();
  const { data } = useQuery(ownMemberQuery);
  const previous = useRef<Prefs>(undefined);
  const { mutate } = useMutation({
    // One at a time: the account ends on the last choice.
    scope: { id: 'account-prefs' },
    mutationFn: (patch: AccountPrefs) => updateMember(userId, patch),
    retry: shouldRetry,
    onSuccess: (saved, patch) => {
      writeSynced(userId, toPrefs(patch));
      client.setQueryData<Member>(memberKeys.me(), (old) => old && saved);
    },
    // The choice stays in the browser; it is sent again at the next visit.
    onError: (_, patch) => {
      const unknown = Object.fromEntries(Object.keys(patch).map((key) => [key, undefined]));
      client.setQueryData(ownMemberQuery.queryKey, (old) => old && { ...old, ...unknown });
    },
  });

  useEffect(() => {
    if (!data?.id) return;
    const before = previous.current;
    previous.current = { lang, theme };
    const target = before ? { lang, theme } : reconcile(data, { lang, theme }, readSynced(userId));
    // A new language applies after its texts are loaded: only look at what changed since.
    const langMoved = before?.lang !== lang;
    const themeMoved = before?.theme !== theme;
    if (!langMoved && !themeMoved) return;
    if (target.lang !== lang) setLang(target.lang);
    if (target.theme !== theme) setTheme(target.theme);

    const patch: AccountPrefs = {};
    const agreed: Partial<Prefs> = {};
    if (langMoved) {
      if (target.lang === data.locale) agreed.lang = target.lang;
      else patch.locale = target.lang;
    }
    if (themeMoved) {
      if (target.theme === data.theme) agreed.theme = target.theme;
      else patch.theme = target.theme;
    }
    writeSynced(userId, agreed);
    if (Object.keys(patch).length === 0) return;
    client.setQueryData(ownMemberQuery.queryKey, (old) => old && { ...old, ...patch });
    mutate(patch);
  }, [data, lang, theme, userId, setLang, setTheme, client, mutate]);
}

function toPrefs({ locale, theme }: AccountPrefs): Partial<Prefs> {
  return { ...(locale && { lang: locale }), ...(theme && { theme }) };
}
