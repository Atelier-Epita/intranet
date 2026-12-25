import { Button } from '@ui/base/buttons/button';
import { RadioButton, RadioGroup } from '@ui/base/radio-buttons/radio-buttons';
import { UserPlus01 } from '@untitledui/icons';
import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import { listPersons } from '../../api/borrowing';
import type { BorrowerInput, Person } from '../../api/borrowingTypes';
import { listMembers } from '../../api/members';
import type { Member } from '../../api/memberTypes';
import { useSession } from '../../app/SessionContext';
import { ActionBar } from '../../components/ActionBar';
import { AsyncPicker } from '../../components/form/AsyncPicker';
import { Permissions } from '../../lib/permissions';
import { ExternalPersonForm } from './ExternalPersonForm';

/** Chosen borrower with its display name. */
export type Borrower = BorrowerInput & { display_name: string };

type Choice = 'me' | 'member' | 'external';

const memberName = (m: Member) => m.display_name || `${m.first_name} ${m.last_name}`;

/** Borrower choice: myself, another member (search) or an external person (search or new). */
export function BorrowerStep({ onChoose }: { onChoose: (b: Borrower) => void }) {
  const { t } = useTranslation();
  const { me, can } = useSession();
  const choices: Choice[] = [
    'me',
    ...(can(Permissions.membersRead) ? (['member'] as const) : []),
    ...(can(Permissions.personManage) ? (['external'] as const) : []),
  ];
  const [choice, setChoice] = useState<Choice>('me');
  const [creating, setCreating] = useState(false);

  return (
    <div className="flex flex-col gap-5" data-ui>
      <RadioGroup
        aria-label={t('borrowing.borrower.who')}
        value={choice}
        onChange={(v) => setChoice(v as Choice)}
        size="md"
      >
        <p className="text-primary text-sm font-semibold">{t('borrowing.borrower.who')}</p>
        {choices.map((c) => (
          <RadioButton
            key={c}
            value={c}
            label={t(`borrowing.borrower.choices.${c}`)}
            // Phones: one large card per choice.
            className="max-sm:selected:bg-brand-primary max-sm:ring-secondary max-sm:selected:ring-2 max-sm:selected:ring-brand max-sm:rounded-xl max-sm:p-4 max-sm:ring-1"
          />
        ))}
      </RadioGroup>
      {choice === 'me' && (
        <ActionBar row={(action) => <>{action}</>}>
          <Button
            size="lg"
            className="max-w-full whitespace-normal max-sm:w-full sm:self-start"
            onPress={() =>
              onChoose({ kind: 'member', member_id: me.id, display_name: me.display_name })
            }
          >
            {t('borrowing.borrower.chooseMe', { name: me.display_name })}
          </Button>
        </ActionBar>
      )}
      {choice === 'member' && (
        <AsyncPicker<Member>
          label={t('borrowing.borrower.searchMember')}
          placeholder={t('members.searchPlaceholder')}
          value=""
          onChange={(id, m) =>
            m && onChoose({ kind: 'member', member_id: id, display_name: memberName(m) })
          }
          search={(q, signal) => listMembers({ q, limit: 10 }, signal).then((p) => p.items)}
          queryKey={['members', 'list', 'borrower']}
          getId={(m) => m.id}
          getLabel={memberName}
        />
      )}
      {choice === 'external' && (
        <>
          <AsyncPicker<Person>
            label={t('borrowing.borrower.searchPerson')}
            placeholder={t('borrowing.borrower.searchPersonPlaceholder')}
            minChars={3}
            value=""
            onChange={(id, p) =>
              p && onChoose({ kind: 'external', person_id: id, display_name: p.display_name })
            }
            search={(q, signal) =>
              listPersons({ q, status: 'active', limit: 10 }, signal).then((p) => p.items)
            }
            queryKey={['borrowing', 'persons', 'search']}
            getId={(p) => p.id}
            getLabel={(p) => p.display_name}
          />
          {creating ? (
            <section
              aria-label={t('borrowing.person.new')}
              className="bg-secondary ring-secondary rounded-xl p-3 ring-1 sm:p-4"
            >
              <ExternalPersonForm
                onCreated={(p) =>
                  onChoose({ kind: 'external', person_id: p.id, display_name: p.display_name })
                }
              />
            </section>
          ) : (
            <Button
              color="secondary"
              size="md"
              iconLeading={UserPlus01}
              className="max-sm:w-full sm:self-start"
              onPress={() => setCreating(true)}
            >
              {t('borrowing.person.new')}
            </Button>
          )}
        </>
      )}
    </div>
  );
}
