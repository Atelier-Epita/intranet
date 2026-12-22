import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { Button } from '@ui/base/buttons/button';
import { Edit01, Eye } from '@untitledui/icons';
import { useEffect, useRef, useState } from 'react';
import { useTranslation } from 'react-i18next';
import {
  getPersonIdentity,
  getPersonPhoto,
  replacePersonPhoto,
  updatePerson,
} from '../../api/borrowing';
import type { Identity, Person } from '../../api/borrowingTypes';
import { ProblemAlert } from '../../app/ProblemAlert';
import { CameraCapture } from '../../components/CameraCapture';
import { DetailList } from '../../components/DetailList';
import { FormModal } from '../../components/form/FormModal';
import { TextInput } from '../../components/form/fields';
import { Skeleton } from '../../components/Skeleton';
import { toast } from '../../components/toast';
import { formatDate } from '../../lib/dates';
import { borrowingKeys } from './queries';

/**
 * Decrypted identity of an external person (sensitive: step-up, audited). Rendered only
 * while the spoiler is open; nothing is kept in the query cache once it closes.
 */
export function IdentityPanel({ person }: { person: Person }) {
  const { t, i18n } = useTranslation();
  const query = useQuery({
    queryKey: ['borrowing', 'identity', person.id],
    queryFn: ({ signal }) => getPersonIdentity(person.id, signal),
    gcTime: 0,
    staleTime: 0,
    retry: false,
  });
  if (query.isPending) return <Skeleton lines={4} />;
  if (query.isError) return <ProblemAlert error={query.error} />;
  const identity = query.data;
  return (
    <div className="flex flex-col gap-4 py-2">
      <DetailList
        rows={[
          [t('borrowing.person.fields.first_name'), identity.first_name],
          [t('borrowing.person.fields.last_name'), identity.last_name],
          [t('borrowing.person.fields.birth_date'), formatDate(identity.birth_date, i18n.language)],
          [t('borrowing.person.fields.email'), identity.email],
          [t('borrowing.person.fields.phone'), identity.phone],
        ]}
      />
      {identity.has_photo && <IdPhoto personId={person.id} />}
      <IdentityEdit person={person} identity={identity} onSaved={() => query.refetch()} />
    </div>
  );
}

/** ID photo streamed on demand; the object URL is revoked as soon as the image is decoded. */
function IdPhoto({ personId }: { personId: string }) {
  const { t } = useTranslation();
  const [url, setUrl] = useState<string>();
  const [error, setError] = useState<unknown>(null);
  const [loading, setLoading] = useState(false);
  const current = useRef<string | undefined>(undefined);
  useEffect(
    () => () => {
      if (current.current) URL.revokeObjectURL(current.current);
    },
    [],
  );

  async function show() {
    setLoading(true);
    setError(null);
    try {
      const next = URL.createObjectURL(await getPersonPhoto(personId));
      current.current = next;
      setUrl(next);
    } catch (err) {
      setError(err);
    } finally {
      setLoading(false);
    }
  }

  function revoke() {
    if (current.current) URL.revokeObjectURL(current.current);
    current.current = undefined;
  }

  return (
    <div className="flex flex-col gap-2">
      {url ? (
        <img
          className="max-h-64 w-full max-w-sm rounded-xl object-contain ring-1 ring-secondary"
          src={url}
          alt={t('borrowing.person.photoAlt')}
          onLoad={revoke}
        />
      ) : (
        <Button
          size="sm"
          color="secondary"
          iconLeading={Eye}
          className="self-start"
          isLoading={loading}
          onPress={show}
        >
          {t('borrowing.identity.showPhoto')}
        </Button>
      )}
      {error ? <ProblemAlert error={error} /> : null}
    </div>
  );
}

function IdentityEdit(props: { person: Person; identity: Identity; onSaved: () => void }) {
  const { person, identity, onSaved } = props;
  const { t } = useTranslation();
  const client = useQueryClient();
  const [open, setOpen] = useState(false);
  const [email, setEmail] = useState(identity.email ?? '');
  const [phone, setPhone] = useState(identity.phone ?? '');
  const refresh = (next: Person) => {
    client.setQueryData(borrowingKeys.person(person.id), next);
    onSaved();
  };
  const save = useMutation({
    mutationFn: () => updatePerson(person.id, { email, phone }),
    onSuccess: (next) => {
      refresh(next);
      toast.success(t('common.saved'));
      setOpen(false);
    },
  });
  const photo = useMutation({
    mutationFn: (f: File) => replacePersonPhoto(person.id, f),
    onSuccess: (next) => {
      refresh(next);
      toast.success(t('borrowing.identity.photoReplaced'));
    },
  });

  return (
    <div className="flex flex-col gap-3 border-secondary border-t pt-3">
      <Button
        size="sm"
        color="secondary"
        iconLeading={Edit01}
        className="self-start"
        onPress={() => setOpen(true)}
      >
        {t('borrowing.identity.editContact')}
      </Button>
      <CameraCapture
        label={t('borrowing.identity.replacePhoto')}
        disabled={photo.isPending}
        onCapture={(f) => photo.mutate(f)}
      />
      {photo.isSuccess && (
        <p role="status" className="text-sm text-success-primary">
          {t('borrowing.identity.photoReplaced')}
        </p>
      )}
      {photo.isError && <ProblemAlert error={photo.error} />}
      <FormModal
        isOpen={open}
        onClose={() => setOpen(false)}
        title={t('borrowing.identity.editContact')}
        onSubmit={() => save.mutate()}
        isSubmitting={save.isPending}
        error={save.error}
        size="sm"
      >
        <TextInput
          label={t('borrowing.person.fields.email')}
          type="email"
          autoComplete="off"
          value={email}
          onChange={setEmail}
        />
        <TextInput
          label={t('borrowing.person.fields.phone')}
          type="tel"
          autoComplete="off"
          value={phone}
          onChange={setPhone}
        />
      </FormModal>
    </div>
  );
}
