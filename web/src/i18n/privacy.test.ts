import { describe, expect, it } from 'vitest';
import en from './locales/public.en.json';
import fr from './locales/public.fr.json';

describe.each([
  ['fr', fr.privacy, ['limitation', 'portabilité', '12 heures', '15 jours', '5 ans']],
  ['en', en.privacy, ['restrict', 'portability', '12 hours', '15 days', '5 years']],
])('privacy page (%s)', (_, privacy, words) => {
  it('names the recipients, the session cookie, the delays and the rights', () => {
    const text = JSON.stringify(privacy);
    for (const word of ['Google', 'Discord', 'IGN', 'Documenso', 'atl_session', 'CNIL', ...words]) {
      expect(text).toContain(word);
    }
  });
});
