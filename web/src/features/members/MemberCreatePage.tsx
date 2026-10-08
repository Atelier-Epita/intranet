import { useMutation, useQueryClient } from '@tanstack/react-query';
import { Link } from '@tanstack/react-router';
import { type FormEvent, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { createMember, retryProvisioning } from '../../api/members';
import type { CreatedMember } from '../../api/memberTypes';
import { ProblemAlert } from '../../app/ProblemAlert';
import { SecretReveal } from '../../components/SecretReveal';
import { serverFieldErrors } from '../../lib/forms';
import { MemberFormFields } from './MemberFormFields';
import { EMPTY_MEMBER, toInput, validateMember } from './memberForm';
import { memberKeys } from './queries';

/** Member creation: provisions Workspace + Keycloak and shows the initial password once. */
export function MemberCreatePage() {
  const { t } = useTranslation();
  const client = useQueryClient();
  const [values, setValues] = useState(EMPTY_MEMBER);
  const [errors, setErrors] = useState<Record<string, string>>({});
  const [created, setCreated] = useState<CreatedMember | null>(null);

  const onCreated = (res: CreatedMember) => {
    setCreated(res);
    void client.invalidateQueries({ queryKey: memberKeys.lists() });
  };
  const create = useMutation({
    mutationFn: createMember,
    onSuccess: onCreated,
    onError: (err) => setErrors(serverFieldErrors(err)),
  });
  const retry = useMutation({ mutationFn: retryProvisioning, onSuccess: onCreated });

  function onSubmit(e: FormEvent) {
    e.preventDefault();
    const found = validateMember(values, 'create');
    setErrors(found);
    if (Object.keys(found).length === 0) create.mutate(toInput(values));
  }

  return (
    <section aria-labelledby="member-create-title">
      <div className="page-header">
        <h1 id="member-create-title">{t('members.createTitle')}</h1>
        <Link to="/app/members">{t('members.backToList')}</Link>
      </div>
      {created ? (
        <CreatedView
          created={created}
          retrying={retry.isPending}
          onRetry={(id) => retry.mutate(id)}
          retryError={retry.error}
          onAnother={() => {
            setCreated(null);
            setValues(EMPTY_MEMBER);
          }}
        />
      ) : (
        <form noValidate onSubmit={onSubmit}>
          <p className="muted">{t('members.createLead')}</p>
          <MemberFormFields
            mode="create"
            values={values}
            onChange={setValues}
            errors={errors}
            showPrivate
          />
          {create.isError && <ProblemAlert error={create.error} />}
          <button type="submit" className="button button-primary" disabled={create.isPending}>
            {create.isPending ? t('members.creating') : t('members.create')}
          </button>
        </form>
      )}
    </section>
  );
}

interface CreatedViewProps {
  created: CreatedMember;
  retrying: boolean;
  retryError: unknown;
  onRetry: (provisioningId: string) => void;
  onAnother: () => void;
}

function CreatedView({ created, retrying, retryError, onRetry, onAnother }: CreatedViewProps) {
  const { t } = useTranslation();
  const { member, provisioning, workspace_initial_password: password } = created;
  return (
    <div>
      {member ? (
        <div className="success" role="status">
          <p>{t('members.created', { email: member.workspace_email })}</p>
          <Link to="/app/members/$memberId" params={{ memberId: member.id }}>
            {t('members.openProfile')}
          </Link>
        </div>
      ) : (
        provisioning && (
          <div className="warning" role="status">
            <p>
              {provisioning.state === 'pending'
                ? t('members.provisioning.pending')
                : t('members.provisioning.failed', {
                    step: t(`members.provisioning.errors.${provisioning.error ?? 'store_failed'}`),
                  })}
            </p>
            <button
              type="button"
              className="button"
              disabled={retrying}
              onClick={() => onRetry(provisioning.id)}
            >
              {t('members.provisioning.retry')}
            </button>
          </div>
        )
      )}
      {retryError ? <ProblemAlert error={retryError} /> : null}
      {password && (
        <div className="section">
          <h2>{t('members.initialPassword')}</h2>
          <SecretReveal label={t('members.initialPassword')} value={password} />
        </div>
      )}
      <button type="button" className="button" onClick={onAnother}>
        {t('members.createAnother')}
      </button>
    </div>
  );
}
