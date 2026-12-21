import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { Button } from '@ui/base/buttons/button';
import { Edit01 } from '@untitledui/icons';
import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import { getMember, requestOnboarding, setMemberStatus } from '../../api/members';
import type { Member } from '../../api/memberTypes';
import { ProblemAlert } from '../../app/ProblemAlert';
import { QueryState } from '../../app/QueryState';
import { useSession } from '../../app/SessionContext';
import { DetailList } from '../../components/DetailList';
import { SelectField } from '../../components/form/fields';
import { Spoiler } from '../../components/Spoiler';
import { toast } from '../../components/toast';
import { formatDate } from '../../lib/dates';
import { Permissions } from '../../lib/permissions';
import { DepartureActions } from './DepartureActions';
import { MemberAvatar } from './MemberAvatar';
import { useMemberEditModal } from './overlays';
import { memberKeys, siteNames, statusLabel, useSites, useStatuses } from './queries';

/** Profile tab: public fields, private fields on demand (may require step-up) and actions. */
export function ProfileTab({ member }: { member: Member }) {
  const { t } = useTranslation();
  const { me, can } = useSession();
  const sites = useSites();
  const edit = useMemberEditModal();
  const self = me.id === member.id;
  const canUpdate = can(Permissions.membersUpdate);
  const canPrivate = self || can(Permissions.membersReadPrivate);

  return (
    <div className="flex flex-col gap-6">
      <MemberAvatar member={member} />
      <DetailList
        items={[
          { label: t('members.fields.first_name'), value: member.first_name },
          { label: t('members.fields.last_name'), value: member.last_name },
          { label: t('members.fields.workspaceEmail'), value: member.workspace_email, wide: true },
          { label: t('members.fields.pronouns'), value: member.pronouns },
          {
            label: t('members.fields.poles'),
            value: (member.poles ?? []).map((p) => t(`members.poles.${p}`)).join(', '),
          },
          { label: t('members.fields.sites'), value: siteNames(sites.data, member.site_ids) },
        ]}
      />
      {(canUpdate || self) && !member.erased && (
        <div className="flex flex-wrap gap-2">
          <Button
            color="secondary"
            size="sm"
            iconLeading={Edit01}
            onPress={() => edit.open({ member: member.id })}
          >
            {t('members.edit.open')}
          </Button>
          {canUpdate && !member.deleted_at && <OnboardingButton member={member} />}
        </div>
      )}
      {canPrivate && (
        <section aria-labelledby="member-private-title" className="flex flex-col gap-2">
          <h3 id="member-private-title" className="font-semibold text-md text-primary">
            {t('members.private.title')}
          </h3>
          <Spoiler label={t('members.private.title')}>
            <PrivateFields memberId={member.id} />
          </Spoiler>
        </section>
      )}
      {canUpdate && !member.erased && <StatusForm key={member.status} member={member} />}
      <DepartureActions member={member} />
    </div>
  );
}

/** Private fields; fetched (and audited server side) only once revealed. */
function PrivateFields({ memberId }: { memberId: string }) {
  const { t, i18n } = useTranslation();
  const query = useQuery({
    queryKey: memberKeys.sub(memberId, 'private'),
    queryFn: ({ signal }) => getMember(memberId, true, signal),
  });
  return (
    <div className="font-sans">
      <QueryState query={query}>
        {(m) => (
          <DetailList
            items={[
              { label: t('members.fields.personal_email'), value: m.private?.personal_email },
              { label: t('members.fields.phone'), value: m.private?.phone },
              {
                label: t('members.fields.birth_date'),
                value: formatDate(m.private?.birth_date, i18n.language),
              },
            ]}
          />
        )}
      </QueryState>
    </div>
  );
}

/** Asks the member to fill the onboarding form again. */
function OnboardingButton({ member }: { member: Member }) {
  const { t } = useTranslation();
  const client = useQueryClient();
  const mutation = useMutation({
    mutationFn: () => requestOnboarding(member.id),
    onSuccess: (m) => {
      client.setQueryData(memberKeys.detail(member.id), m);
      toast.success(t('onboarding.requested'));
    },
  });
  return (
    <>
      <Button
        color="secondary"
        size="sm"
        isDisabled={member.onboarding_required}
        isLoading={mutation.isPending}
        onPress={() => mutation.mutate()}
      >
        {t(member.onboarding_required ? 'onboarding.pending' : 'onboarding.request')}
      </Button>
      {mutation.isError && <ProblemAlert error={mutation.error} />}
    </>
  );
}

function StatusForm({ member }: { member: Member }) {
  const { t, i18n } = useTranslation();
  const client = useQueryClient();
  const statuses = useStatuses();
  const [status, setStatus] = useState(member.status);
  const mutation = useMutation({
    mutationFn: () => setMemberStatus(member.id, status),
    onSuccess: (m) => {
      client.setQueryData(memberKeys.detail(member.id), m);
      void client.invalidateQueries({ queryKey: memberKeys.lists() });
      toast.success(t('members.statusChanged'));
    },
  });
  return (
    <section aria-labelledby="member-status-title" className="flex flex-col gap-3">
      <h3 id="member-status-title" className="font-semibold text-md text-primary">
        {t('members.changeStatus')}
      </h3>
      <div className="flex flex-wrap items-end gap-3">
        <SelectField
          className="w-full sm:w-64"
          label={t('members.fields.status')}
          value={status}
          onChange={setStatus}
          options={(statuses.data ?? []).map((s) => ({
            id: s.key,
            label: statusLabel(statuses.data, s.key, i18n.language),
          }))}
        />
        <Button
          color="secondary"
          onPress={() => mutation.mutate()}
          isLoading={mutation.isPending}
          isDisabled={status === member.status}
        >
          {t('members.applyStatus')}
        </Button>
      </div>
      {mutation.isError && <ProblemAlert error={mutation.error} />}
    </section>
  );
}
