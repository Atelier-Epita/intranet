import { useMutation, useQueryClient } from '@tanstack/react-query';
import { type FormEvent, useId, useRef, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { uploadFile } from '../../api/files';
import { reportIssue, updateIssue } from '../../api/inventoryOps';
import type { Issue, Item } from '../../api/inventoryTypes';
import { ProblemAlert } from '../../app/ProblemAlert';
import styles from '../../components/Camera.module.css';
import { CameraCapture } from '../../components/CameraCapture';
import { useObjectUrl } from '../../lib/useObjectUrl';
import { inventoryKeys, itemParents } from './queries';

const MAX_PHOTOS = 20;

/** Owner ARN of an issue's photos. */
export function issueArn(issue: Pick<Issue, 'id' | 'site_id'>): string {
  return `atl:inventory:${issue.site_id}:issue/${issue.id}`;
}

/**
 * Reports an issue: the issue is created first, then each photo is uploaded with the issue
 * as owner and attached with a patch.
 */
export async function submitIssue(
  item: Item,
  input: { title: string; description?: string },
  photos: File[],
): Promise<Issue> {
  const issue = await reportIssue({ item_id: item.id, ...input });
  if (photos.length === 0) return issue;
  const ids: string[] = [];
  for (const photo of photos) {
    const stored = await uploadFile(photo, {
      owner: issueArn(issue),
      parents: itemParents(item),
      purpose: 'issue',
    });
    ids.push(stored.id);
  }
  return updateIssue(issue.id, { photos: ids });
}

/** Issue report form; photos are kept locally until the issue exists. */
export function IssueReportForm({ item }: { item: Item }) {
  const { t } = useTranslation();
  const client = useQueryClient();
  const id = useId();
  const [title, setTitle] = useState('');
  const [description, setDescription] = useState('');
  const [pending, setPending] = useState<{ key: number; file: File }[]>([]);
  const nextKey = useRef(0);
  const photos = pending.map((p) => p.file);
  const setPhotos = (files: File[]) => setPending(pending.filter((p) => files.includes(p.file)));
  const mutation = useMutation({
    mutationFn: () =>
      submitIssue(item, { title: title.trim(), description: description || undefined }, photos),
    onSuccess: () => {
      setTitle('');
      setDescription('');
      setPhotos([]);
    },
    // The issue may exist even when a photo upload failed: always refresh the list.
    onSettled: () => client.invalidateQueries({ queryKey: inventoryKeys.sub(item.id, 'issues') }),
  });
  function onSubmit(e: FormEvent) {
    e.preventDefault();
    if (title.trim()) mutation.mutate();
  }
  return (
    <details className="filters-more">
      <summary>{t('inventory.issues.report')}</summary>
      <form onSubmit={onSubmit} aria-label={t('inventory.issues.report')}>
        <div className="field">
          <label htmlFor={`${id}-title`}>{t('inventory.issues.issueTitle')}</label>
          <input
            id={`${id}-title`}
            className="input"
            required
            maxLength={200}
            value={title}
            onChange={(e) => setTitle(e.target.value)}
          />
        </div>
        <div className="field">
          <label htmlFor={`${id}-desc`}>{t('inventory.fields.description')}</label>
          <textarea
            id={`${id}-desc`}
            className="input"
            maxLength={4000}
            value={description}
            onChange={(e) => setDescription(e.target.value)}
          />
        </div>
        {photos.length === 0 ? (
          <p className="muted">{t('photos.none')}</p>
        ) : (
          <ul className="list-plain">
            {pending.map(({ key, file: photo }, i) => (
              <PendingPhoto
                key={key}
                photo={photo}
                alt={t('photos.alt', { label: t('inventory.issues.photoAlt'), index: i + 1 })}
                onRemove={() => setPhotos(photos.filter((p) => p !== photo))}
              />
            ))}
          </ul>
        )}
        <CameraCapture
          label={t('inventory.issues.addPhoto')}
          multiple
          disabled={photos.length >= MAX_PHOTOS || mutation.isPending}
          onCapture={(file) =>
            setPending((list) => [...list, { key: nextKey.current++, file }].slice(0, MAX_PHOTOS))
          }
        />
        <button type="submit" className="button button-primary" disabled={mutation.isPending}>
          {t('inventory.issues.submit')}
        </button>
        {mutation.isPending && photos.length > 0 && <p role="status">{t('photos.uploading')}</p>}
        {mutation.isError && <ProblemAlert error={mutation.error} />}
      </form>
    </details>
  );
}

function PendingPhoto(props: { photo: File; alt: string; onRemove: () => void }) {
  const { t } = useTranslation();
  const url = useObjectUrl(props.photo);
  return (
    <li>
      {url && <img className={styles.thumb} src={url} alt={props.alt} />}
      <button type="button" className="button button-small" onClick={props.onRemove}>
        {t('photos.removeOne', { label: props.alt })}
      </button>
    </li>
  );
}
