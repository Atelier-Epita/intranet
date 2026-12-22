import { useQueryClient } from '@tanstack/react-query';
import { useNavigate } from '@tanstack/react-router';
import { useEffect, useRef } from 'react';
import { useTranslation } from 'react-i18next';
import { completeLink } from '../../api/discord';
import { useProblemMessage } from '../../app/ProblemAlert';
import { toast } from '../../components/toast';
import { searchText } from '../../lib/searchText';
import { discordKeys } from './queries';

export interface LinkCallbackSearch {
  code?: string;
  state?: string;
  error?: string;
}

/** Parses the query Discord redirects with; anything else is dropped. */
export function parseLinkCallbackSearch(search: Record<string, unknown>): LinkCallbackSearch {
  return {
    code: searchText(search.code),
    state: searchText(search.state),
    error: searchText(search.error),
  };
}

/**
 * Discord OAuth2 redirect target: hands `code` + `state` to the API (which checks the state
 * belongs to the caller), then returns to the profile with a toast.
 */
export function LinkCallbackPage({ search }: { search: LinkCallbackSearch }) {
  const { t } = useTranslation();
  const navigate = useNavigate();
  const client = useQueryClient();
  const message = useProblemMessage();
  const started = useRef(false);

  useEffect(() => {
    // The code is single use: never post it twice (Strict Mode runs effects twice).
    if (started.current) return;
    started.current = true;
    // Replacing the entry also drops the code from the history.
    const back = () => navigate({ to: '/app/profile', search: {}, replace: true });
    const { code, state, error } = search;
    if (error || !code || !state) {
      toast.error(
        error === 'access_denied' ? t('discord.link.cancelled') : t('discord.link.failed'),
      );
      void back();
      return;
    }
    completeLink(code, state).then(
      async (link) => {
        client.setQueryData(discordKeys.link, link);
        toast.success(t('discord.link.done', { name: link.username ?? '' }));
        await back();
      },
      async (err: unknown) => {
        toast.error(t('discord.link.failed'), { description: message(err) });
        await back();
      },
    );
  }, [search, navigate, client, message, t]);

  return (
    <p role="status" className="mx-auto w-full max-w-7xl px-4 py-12 text-tertiary">
      {t('discord.link.completing')}
    </p>
  );
}
