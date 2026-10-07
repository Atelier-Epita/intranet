import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { type FormEvent, useEffect, useRef, useState } from 'react';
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
  if (query.isPending) return <p role="status">{t('common.loading')}</p>;
  if (query.isError) return <ProblemAlert error={query.error} />;
  const identity = query.data;
  return (
    <div>
      <dl className="dl">
        <div className="dl-row">
          <dt>{t('borrowing.person.fields.first_name')}</dt>
          <dd>{identity.first_name}</dd>
        </div>
        <div className="dl-row">
          <dt>{t('borrowing.person.fields.last_name')}</dt>
          <dd>{identity.last_name}</dd>
        </div>
        <div className="dl-row">
          <dt>{t('borrowing.person.fields.birth_date')}</dt>
          <dd>{formatDate(identity.birth_date, i18n.language)}</dd>
        </div>
        {identity.email && (
          <div className="dl-row">
            <dt>{t('borrowing.person.fields.email')}</dt>
            <dd>{identity.email}</dd>
          </div>
        )}
        {identity.phone && (
          <div className="dl-row">
            <dt>{t('borrowing.person.fields.phone')}</dt>
            <dd>{identity.phone}</dd>
          </div>
        )}
      </dl>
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
    <div>
      {url ? (
        <img className="id-photo" src={url} alt={t('borrowing.person.photoAlt')} onLoad={revoke} />
      ) : (
        <button type="button" className="button" disabled={loading} onClick={show}>
          {t('borrowing.identity.showPhoto')}
        </button>
      )}
      {error ? <ProblemAlert error={error} /> : null}
    </div>
  );
}

function IdentityEdit(props: { person: Person; identity: Identity; onSaved: () => void }) {
  const { person, identity, onSaved } = props;
  const { t } = useTranslation();
  const client = useQueryClient();
  const [email, setEmail] = useState(identity.email ?? '');
  const [phone, setPhone] = useState(identity.phone ?? '');
  const refresh = (next: Person) => {
    client.setQueryData(borrowingKeys.person(person.id), next);
    onSaved();
  };
  const save = useMutation({
    mutationFn: () => updatePerson(person.id, { email, phone }),
    onSuccess: refresh,
  });
  const photo = useMutation({
    mutationFn: (f: File) => replacePersonPhoto(person.id, f),
    onSuccess: refresh,
  });

  function onSubmit(e: FormEvent) {
    e.preventDefault();
    save.mutate();
  }

  return (
    <details className="filters-more">
      <summary>{t('borrowing.identity.edit')}</summary>
      <form className="toolbar" onSubmit={onSubmit}>
        <div className="field">
          <label htmlFor={`${person.id}-email`}>{t('borrowing.person.fields.email')}</label>
          <input
            id={`${person.id}-email`}
            type="email"
            className="input"
            autoComplete="off"
            value={email}
            onChange={(e) => setEmail(e.target.value)}
          />
        </div>
        <div className="field">
          <label htmlFor={`${person.id}-phone`}>{t('borrowing.person.fields.phone')}</label>
          <input
            id={`${person.id}-phone`}
            type="tel"
            className="input"
            autoComplete="off"
            value={phone}
            onChange={(e) => setPhone(e.target.value)}
          />
        </div>
        <button type="submit" className="button" disabled={save.isPending}>
          {t('common.save')}
        </button>
      </form>
      {save.isError && <ProblemAlert error={save.error} />}
      <CameraCapture
        label={t('borrowing.identity.replacePhoto')}
        onCapture={(f) => photo.mutate(f)}
      />
      {photo.isSuccess && (
        <p role="status" className="success">
          {t('borrowing.identity.photoReplaced')}
        </p>
      )}
      {photo.isError && <ProblemAlert error={photo.error} />}
    </details>
  );
}
