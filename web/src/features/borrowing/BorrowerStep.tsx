import { useQuery } from '@tanstack/react-query';
import { useId, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { listPersons } from '../../api/borrowing';
import type { BorrowerInput } from '../../api/borrowingTypes';
import { listMembers } from '../../api/members';
import { useSession } from '../../app/SessionContext';
import { NarrowSearch } from '../../components/NarrowSearch';
import { Permissions } from '../../lib/permissions';
import { useDebouncedValue } from '../../lib/useDebouncedValue';
import { ExternalPersonForm } from './ExternalPersonForm';

/** Chosen borrower with its display name. */
export type Borrower = BorrowerInput & { display_name: string };

type Choice = 'me' | 'member' | 'external';

/** Borrower choice: myself, another member (search) or an external person. */
export function BorrowerStep({ onChoose }: { onChoose: (b: Borrower) => void }) {
  const { t } = useTranslation();
  const { me, can } = useSession();
  const id = useId();
  const choices: Choice[] = [
    'me',
    ...(can(Permissions.membersRead) ? (['member'] as const) : []),
    ...(can(Permissions.personManage) ? (['external'] as const) : []),
  ];
  const [choice, setChoice] = useState<Choice>('me');

  return (
    <div>
      <fieldset>
        <legend>{t('borrowing.borrower.who')}</legend>
        {choices.map((c) => (
          <label key={c} className="choice">
            <input
              type="radio"
              name={`${id}-who`}
              checked={choice === c}
              onChange={() => setChoice(c)}
            />{' '}
            {t(`borrowing.borrower.choices.${c}`)}
          </label>
        ))}
      </fieldset>
      {choice === 'me' && (
        <button
          type="button"
          className="button button-primary"
          onClick={() =>
            onChoose({ kind: 'member', member_id: me.id, display_name: me.display_name })
          }
        >
          {t('borrowing.borrower.chooseMe', { name: me.display_name })}
        </button>
      )}
      {choice === 'member' && <MemberSearch onChoose={onChoose} />}
      {choice === 'external' && (
        <>
          <PersonSearch onChoose={onChoose} />
          <details className="filters-more">
            <summary>{t('borrowing.person.new')}</summary>
            <ExternalPersonForm
              onCreated={(p) =>
                onChoose({ kind: 'external', person_id: p.id, display_name: p.display_name })
              }
            />
          </details>
        </>
      )}
    </div>
  );
}

function MemberSearch({ onChoose }: { onChoose: (b: Borrower) => void }) {
  const { t } = useTranslation();
  const [search, setSearch] = useState('');
  const q = useDebouncedValue(search.trim(), 300);
  const query = useQuery({
    queryKey: ['members', 'list', 'borrower', q],
    queryFn: ({ signal }) => listMembers({ q, limit: 10 }, signal),
    enabled: q.length >= 2,
  });
  const results = q.length >= 2 ? (query.data?.items ?? []) : [];
  return (
    <div>
      <NarrowSearch
        value={search}
        onChange={setSearch}
        label={t('borrowing.borrower.searchMember')}
        placeholder={t('members.searchPlaceholder')}
        count={q.length >= 2 ? results.length : undefined}
      />
      <ul className="list-plain">
        {results.map((m) => {
          const name = m.display_name || `${m.first_name} ${m.last_name}`;
          return (
            <li key={m.id}>
              <span>{name}</span>
              <button
                type="button"
                className="button button-small"
                onClick={() => onChoose({ kind: 'member', member_id: m.id, display_name: name })}
              >
                {t('borrowing.borrower.choose')}
              </button>
            </li>
          );
        })}
      </ul>
    </div>
  );
}

function PersonSearch({ onChoose }: { onChoose: (b: Borrower) => void }) {
  const { t } = useTranslation();
  const [search, setSearch] = useState('');
  const q = useDebouncedValue(search.trim(), 300);
  const query = useQuery({
    queryKey: ['borrowing', 'persons', 'search', q],
    queryFn: ({ signal }) => listPersons({ q, status: 'active', limit: 10 }, signal),
    enabled: q.length >= 3,
  });
  const results = q.length >= 3 ? (query.data?.items ?? []) : [];
  return (
    <div>
      <NarrowSearch
        value={search}
        onChange={setSearch}
        label={t('borrowing.borrower.searchPerson')}
        placeholder={t('borrowing.borrower.searchPersonPlaceholder')}
        count={q.length >= 3 ? results.length : undefined}
      />
      <ul className="list-plain">
        {results.map((p) => (
          <li key={p.id}>
            <span>{p.display_name}</span>
            <button
              type="button"
              className="button button-small"
              onClick={() =>
                onChoose({ kind: 'external', person_id: p.id, display_name: p.display_name })
              }
            >
              {t('borrowing.borrower.choose')}
            </button>
          </li>
        ))}
      </ul>
    </div>
  );
}
