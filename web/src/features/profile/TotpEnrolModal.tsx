import { useMutation } from '@tanstack/react-query';
import { Button } from '@ui/base/buttons/button';
import { Phone01 } from '@untitledui/icons';
import { useEffect, useRef, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { confirmTotp, enrolTotp } from '../../api/authz';
import type { TotpEnrolment } from '../../api/authzTypes';
import { useStepUpRetry } from '../../app/stepUp';
import { mergeFieldErrors } from '../../components/form/errors';
import { FormModal } from '../../components/form/FormModal';
import { TextInput } from '../../components/form/fields';
import { SecretReveal } from '../../components/SecretReveal';
import { problemCode } from '../../lib/forms';
import { FACTOR_NAME_MAX_LENGTH, isRejectedProof, OTP_INPUT_LENGTH, otpCode } from '../../lib/mfa';
import type { EnrolModalProps } from './PasskeyEnrolModal';

/** TOTP enrolment: names the factor, shows its secret for the authenticator app, checks a code. */
export function TotpEnrolModal({ onAdded, onClose }: EnrolModalProps) {
  const { t } = useTranslation();
  const retry = useStepUpRetry();
  const [name, setName] = useState('');
  const [code, setCode] = useState('');
  const [errors, setErrors] = useState<Record<string, string>>({});
  const enrol = useMutation({ mutationFn: (label: string) => retry(() => enrolTotp(label)) });
  const confirm = useMutation({
    mutationFn: (proof: { id: string; code: string }) =>
      retry(() => confirmTotp(proof.id, proof.code)),
    onSuccess: onAdded,
    // Pending factors expire: start again from the name.
    onError: (err) => {
      if (problemCode(err) === 'mfa_factor_not_found') enrol.reset();
    },
  });
  const enrolment = enrol.data;
  const rejected = isRejectedProof(confirm.error);
  const fieldErrors = mergeFieldErrors(errors, enrol.error);

  function submit() {
    if (!enrolment) {
      const found: Record<string, string> = name.trim() ? {} : { name: 'required' };
      setErrors(found);
      if (found.name) return;
      confirm.reset();
      setCode('');
      enrol.mutate(name.trim());
      return;
    }
    const otp = otpCode(code);
    setErrors(otp ? {} : { code: 'otp' });
    if (otp) confirm.mutate({ id: enrolment.id, code: otp });
  }

  return (
    <FormModal
      isOpen
      onOpenChange={(open) => !open && onClose()}
      title={t('profile.mfa.totp.title')}
      description={t('profile.mfa.totp.lead')}
      onSubmit={submit}
      isSubmitting={enrol.isPending || confirm.isPending}
      error={enrolment ? (rejected ? undefined : confirm.error) : (enrol.error ?? confirm.error)}
      submitLabel={enrolment ? t('profile.mfa.totp.submit') : t('profile.mfa.totp.next')}
    >
      {enrolment ? (
        <TotpSetup
          enrolment={enrolment}
          code={code}
          onCodeChange={setCode}
          error={errors.code ?? (rejected ? 'otp_invalid' : undefined)}
        />
      ) : (
        <TextInput
          label={t('profile.mfa.name')}
          placeholder={t('profile.mfa.totp.placeholder')}
          value={name}
          onChange={setName}
          maxLength={FACTOR_NAME_MAX_LENGTH}
          error={fieldErrors.name}
          isRequired
        />
      )}
    </FormModal>
  );
}

interface TotpSetupProps {
  enrolment: TotpEnrolment;
  code: string;
  onCodeChange: (code: string) => void;
  error?: string;
}

/** Second step: secret (spoiler), `otpauth://` link for phones and the first code. */
function TotpSetup({ enrolment, code, onCodeChange, error }: TotpSetupProps) {
  const { t } = useTranslation();
  const intro = useRef<HTMLParagraphElement>(null);
  // The step replaces the name field: move focus to its instructions.
  useEffect(() => intro.current?.focus(), []);
  return (
    <>
      <p ref={intro} tabIndex={-1} className="text-secondary text-sm outline-hidden">
        {t('profile.mfa.totp.setup')}
      </p>
      <SecretReveal label={t('profile.mfa.totp.secret')} value={enrolment.secret} />
      <div>
        <Button color="link-color" size="sm" iconLeading={Phone01} href={enrolment.otpauth_uri}>
          {t('profile.mfa.totp.open')}
        </Button>
      </div>
      <TextInput
        label={t('profile.mfa.totp.code')}
        value={code}
        onChange={onCodeChange}
        inputMode="numeric"
        autoComplete="one-time-code"
        maxLength={OTP_INPUT_LENGTH}
        error={error}
        isRequired
      />
    </>
  );
}
