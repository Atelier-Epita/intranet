import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { Button } from '@ui/base/buttons/button';
import { type FormEvent, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { getMyLink } from '../../api/discord';
import { completeOnboarding } from '../../api/members';
import type { Member } from '../../api/memberTypes';
import { ProblemAlert } from '../../app/ProblemAlert';
import { Card } from '../../components/Card';
import { mergeFieldErrors } from '../../components/form/errors';
import { TextInput } from '../../components/form/fields';
import { PageHeader } from '../../components/PageHeader';
import { PhotoUpload } from '../../components/PhotoUpload';
import { Skeleton } from '../../components/Skeleton';
import { toast } from '../../components/toast';
import { LinkedAccountsCard } from '../discord/LinkedAccountsCard';
import { discordKeys, useDiscordConfig } from '../discord/queries';
import { MemberAvatar } from '../members/MemberAvatar';
import { validateMember, valuesOf } from '../members/memberForm';
import { memberKeys } from '../members/queries';
import { TwoFactorSection } from '../profile/TwoFactorSection';
import { onboardingKey } from './queries';

const FORM_ID = 'onboarding-form';

/**
 * Onboarding: Discord first (its redirect would lose a half-filled form), then the profile.
 * Discord is skipped when the integration is disabled or unavailable.
 */
export function OnboardingPage({ member }: { member: Member }) {
  const { t } = useTranslation();
  const config = useDiscordConfig();
  const link = useQuery({
    queryKey: discordKeys.link,
    queryFn: ({ signal }) => getMyLink(signal),
    enabled: config.data?.enabled === true,
  });
  let content = <OnboardingForm member={member} />;
  if (config.isLoading || link.isLoading) content = <Skeleton lines={6} />;
  else if (link.data?.linked === false) content = <LinkedAccountsCard />;
  return (
    <section
      aria-labelledby="onboarding-title"
      className="mx-auto flex w-full max-w-3xl flex-col gap-6"
      data-ui
    >
      <PageHeader titleId="onboarding-title" title={t('onboarding.title')} />
      <p className="text-tertiary">{t('onboarding.lead')}</p>
      {content}
    </section>
  );
}

function OnboardingForm({ member }: { member: Member }) {
  const { t } = useTranslation();
  const client = useQueryClient();
  const [values, setValues] = useState(() => valuesOf(member));
  const [avatarKey, setAvatarKey] = useState(member.avatar_key);
  const [errors, setErrors] = useState<Record<string, string>>({});
  const mutation = useMutation({
    mutationFn: () =>
      completeOnboarding({
        first_name: values.first_name.trim(),
        last_name: values.last_name.trim(),
        personal_email: values.personal_email.trim(),
        phone: values.phone.trim(),
        avatar_key: avatarKey,
      }),
    onSuccess: (m) => {
      toast.success(t('onboarding.done'));
      void client.invalidateQueries({ queryKey: memberKeys.all });
      client.setQueryData(onboardingKey, m);
    },
  });
  const fieldErrors = mergeFieldErrors(errors, mutation.error);

  function submit(e: FormEvent) {
    e.preventDefault();
    const found = validateMember(values, 'admin');
    for (const key of ['personal_email', 'phone'] as const) {
      if (!values[key].trim()) found[key] = 'required';
    }
    setErrors(found);
    if (Object.keys(found).length === 0) mutation.mutate();
  }

  const input = (
    key: 'first_name' | 'last_name' | 'personal_email' | 'phone',
    props: { type?: 'email' | 'tel'; autoComplete: string; maxLength?: number },
  ) => (
    <TextInput
      label={t(`members.fields.${key}`)}
      value={values[key]}
      onChange={(v) => setValues({ ...values, [key]: v })}
      error={fieldErrors[key]}
      isRequired
      {...props}
    />
  );

  // The optional sections stay outside the form: they open modals holding their own forms.
  return (
    <>
      <Card title={t('onboarding.identity')} description={t('onboarding.privacy')}>
        <form id={FORM_ID} onSubmit={submit} noValidate className="grid gap-4 sm:grid-cols-2">
          {input('first_name', { autoComplete: 'given-name', maxLength: 64 })}
          {input('last_name', { autoComplete: 'family-name', maxLength: 64 })}
          {input('personal_email', { type: 'email', autoComplete: 'email' })}
          {input('phone', { type: 'tel', autoComplete: 'tel', maxLength: 24 })}
        </form>
      </Card>
      <Card title={t('onboarding.photo')}>
        <div className="flex flex-wrap items-center gap-4">
          <MemberAvatar member={{ ...member, avatar_key: avatarKey }} />
          <div className="min-w-0 flex-1 basis-60">
            <PhotoUpload
              label={t('onboarding.photoPick')}
              owner={`atl:members:*:member/${member.id}`}
              purpose="avatar"
              onUploaded={(file) => setAvatarKey(file.id)}
            />
          </div>
        </div>
      </Card>
      <Card title={t('onboarding.mfa')}>
        <TwoFactorSection />
      </Card>
      {mutation.isError && <ProblemAlert error={mutation.error} />}
      <div className="flex justify-end">
        <Button
          type="submit"
          form={FORM_ID}
          size="lg"
          isLoading={mutation.isPending}
          showTextWhileLoading
        >
          {t('onboarding.submit')}
        </Button>
      </div>
    </>
  );
}
