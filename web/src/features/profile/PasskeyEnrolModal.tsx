import { useMutation } from '@tanstack/react-query';
import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import { beginPasskey, finishPasskey } from '../../api/authz';
import { useStepUpRetry } from '../../app/stepUp';
import { mergeFieldErrors } from '../../components/form/errors';
import { FormModal } from '../../components/form/FormModal';
import { TextInput } from '../../components/form/fields';
import { Notice } from '../../components/Notice';
import { createPasskey, FACTOR_NAME_MAX_LENGTH, passkeyFailure } from '../../lib/mfa';

export interface EnrolModalProps {
  onAdded: () => void;
  onClose: () => void;
}

/**
 * Names a new passkey, lets the browser create it, then registers it on the server (a further
 * factor first asks for a step-up).
 */
export function PasskeyEnrolModal({ onAdded, onClose }: EnrolModalProps) {
  const { t } = useTranslation();
  const retry = useStepUpRetry();
  const [name, setName] = useState('');
  const [errors, setErrors] = useState<Record<string, string>>({});
  const mutation = useMutation({
    mutationFn: (label: string) =>
      retry(async () => {
        const { challenge_id, options } = await beginPasskey(label);
        return finishPasskey(challenge_id, await createPasskey(options));
      }),
    onSuccess: onAdded,
  });
  const failure = passkeyFailure(mutation.error);
  const fieldErrors = mergeFieldErrors(errors, mutation.error);

  function submit() {
    const found: Record<string, string> = name.trim() ? {} : { name: 'required' };
    setErrors(found);
    if (!found.name) mutation.mutate(name.trim());
  }

  return (
    <FormModal
      isOpen
      onOpenChange={(open) => !open && onClose()}
      title={t('profile.mfa.passkey.title')}
      description={t('profile.mfa.passkey.lead')}
      onSubmit={submit}
      isSubmitting={mutation.isPending}
      error={failure ? undefined : mutation.error}
      submitLabel={t('profile.mfa.passkey.submit')}
    >
      <TextInput
        label={t('profile.mfa.name')}
        placeholder={t('profile.mfa.passkey.placeholder')}
        value={name}
        onChange={setName}
        maxLength={FACTOR_NAME_MAX_LENGTH}
        error={fieldErrors.name}
        isRequired
      />
      {failure && (
        <Notice tone="warning" role="alert">
          {t(`passkey.${failure}`)}
        </Notice>
      )}
    </FormModal>
  );
}
