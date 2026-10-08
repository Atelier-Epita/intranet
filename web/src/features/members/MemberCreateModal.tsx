import { useMutation, useQueryClient } from '@tanstack/react-query';
import { Button } from '@ui/base/buttons/button';
import { FeaturedIcon } from '@ui/foundations/featured-icon/featured-icon';
import { AlertTriangle, Clock } from '@untitledui/icons';
import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import { createMember, retryProvisioning } from '../../api/members';
import type { CreatedMember, Provisioning } from '../../api/memberTypes';
import { ProblemAlert } from '../../app/ProblemAlert';
import { mergeFieldErrors } from '../../components/form/errors';
import { FormModal } from '../../components/form/FormModal';
import { AppModal } from '../../components/overlay/AppModal';
import { SecretReveal } from '../../components/SecretReveal';
import { toast } from '../../components/toast';
import { MemberFormFields } from './MemberFormFields';
import { EMPTY_MEMBER, toInput, validateMember } from './memberForm';
import { memberKeys } from './queries';

export interface MemberCreateModalProps {
  onClose: () => void;
  /** Opens the created member (replaces the creation modal in the history). */
  onOpenMember: (id: string) => void;
}

/**
 * Member creation: provisions Workspace + Keycloak. The initial Workspace password is shown
 * once in a dedicated modal; a 202 (provisioning still running or failed) offers a retry.
 */
export function MemberCreateModal({ onClose, onOpenMember }: MemberCreateModalProps) {
  const { t } = useTranslation();
  const client = useQueryClient();
  const [values, setValues] = useState(EMPTY_MEMBER);
  const [errors, setErrors] = useState<Record<string, string>>({});
  const [created, setCreated] = useState<CreatedMember | null>(null);

  const onCreated = (res: CreatedMember) => {
    setCreated(res);
    void client.invalidateQueries({ queryKey: memberKeys.lists() });
    if (res.member) {
      toast.success(t('members.created', { email: res.member.workspace_email }));
      if (!res.workspace_initial_password) onOpenMember(res.member.id);
    }
  };
  const create = useMutation({ mutationFn: createMember, onSuccess: onCreated });
  const retry = useMutation({ mutationFn: retryProvisioning, onSuccess: onCreated });
  const fieldErrors = mergeFieldErrors(errors, create.error);

  function submit() {
    const found = validateMember(values, 'create');
    setErrors(found);
    if (Object.keys(found).length === 0) create.mutate(toInput(values));
  }

  if (created?.member && created.workspace_initial_password) {
    const id = created.member.id;
    return (
      <AppModal
        isOpen
        onOpenChange={(open) => !open && onOpenMember(id)}
        isDismissable={false}
        title={t('members.initialPassword')}
        description={t('members.created', { email: created.member.workspace_email })}
        footer={<Button onPress={() => onOpenMember(id)}>{t('members.passwordDone')}</Button>}
      >
        <SecretReveal
          label={t('members.initialPassword')}
          value={created.workspace_initial_password}
        />
      </AppModal>
    );
  }

  if (created?.provisioning) {
    return (
      <ProvisioningModal
        provisioning={created.provisioning}
        retrying={retry.isPending}
        retryError={retry.error}
        onRetry={() => created.provisioning && retry.mutate(created.provisioning.id)}
        onClose={onClose}
      />
    );
  }

  return (
    <FormModal
      isOpen
      onOpenChange={(open) => !open && onClose()}
      title={t('members.createTitle')}
      description={t('members.createLead')}
      size="lg"
      onSubmit={submit}
      isSubmitting={create.isPending}
      error={create.error}
      submitLabel={t('members.create')}
    >
      <MemberFormFields
        mode="create"
        values={values}
        onChange={setValues}
        errors={fieldErrors}
        showPrivate
      />
    </FormModal>
  );
}

interface ProvisioningModalProps {
  provisioning: Provisioning;
  retrying: boolean;
  retryError: unknown;
  onRetry: () => void;
  onClose: () => void;
}

/** 202 answer: accounts still being created, or a failed step to retry. */
function ProvisioningModal({
  provisioning,
  retrying,
  retryError,
  onRetry,
  onClose,
}: ProvisioningModalProps) {
  const { t } = useTranslation();
  const pending = provisioning.state === 'pending';
  return (
    <AppModal
      isOpen
      onOpenChange={(open) => !open && onClose()}
      title={t('members.provisioning.title')}
      size="sm"
      footer={
        <>
          <Button color="secondary" onPress={onClose}>
            {t('common.close')}
          </Button>
          <Button onPress={onRetry} isLoading={retrying}>
            {t('members.provisioning.retry')}
          </Button>
        </>
      }
    >
      <div className="flex flex-col items-center gap-3 text-center" role="status">
        <FeaturedIcon
          icon={pending ? Clock : AlertTriangle}
          color={pending ? 'brand' : 'warning'}
          theme="light"
          size="lg"
        />
        <p className="text-secondary text-sm">
          {pending
            ? t('members.provisioning.pending')
            : t('members.provisioning.failed', {
                step: t(`members.provisioning.errors.${provisioning.error ?? 'store_failed'}`),
              })}
        </p>
      </div>
      {retryError ? (
        <div className="mt-4">
          <ProblemAlert error={retryError} />
        </div>
      ) : null}
    </AppModal>
  );
}
