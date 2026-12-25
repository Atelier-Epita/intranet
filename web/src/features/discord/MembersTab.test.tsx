import { screen } from '@testing-library/react';
import { expect, it } from 'vitest';
import { mockApi, page } from '../../test/app';
import { renderWithRouter } from '../../test/router';
import { MembersTab } from './MembersTab';

it('lists the members of a server without calling Discord for their pictures', async () => {
  mockApi({
    'GET /v1/discord/guilds/g1/members': page([
      {
        user_id: 'u1',
        username: 'ada',
        display_name: 'Ada Lovelace',
        avatar_url: 'https://cdn.discordapp.com/avatars/u1/a.png',
        role_ids: [],
        bot: false,
        linked: true,
      },
    ]),
    'GET /v1/discord/guilds/g1/roles': page([]),
  });
  const { container } = renderWithRouter(<MembersTab guildId="g1" />);
  expect(await screen.findByText('Ada Lovelace')).toBeInTheDocument();
  expect(screen.getByText('AL')).toBeInTheDocument();
  expect(container.querySelector('img')).toBeNull();
});
