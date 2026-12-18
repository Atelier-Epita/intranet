import type { i18n } from 'i18next';

type MetaKey = 'home' | 'events' | 'legal' | 'privacy' | 'login' | 'signed';

/** Builds a route `head` returning the translated title (and description) of a page. */
export function pageHead(key: MetaKey, withDescription = false) {
  return ({ match }: { match: { context: { i18n: i18n } } }) => {
    const t = match.context.i18n.t;
    const meta: Array<{ title: string } | { name: string; content: string }> = [
      { title: t(`${key}.metaTitle`) },
    ];
    if (withDescription) meta.push({ name: 'description', content: t('home.metaDescription') });
    return { meta };
  };
}
