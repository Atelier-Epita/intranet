import { useQueryClient } from '@tanstack/react-query';
import { Trash01 } from '@untitledui/icons';
import { useRef, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { uploadFile } from '../../api/files';
import { reportIssue, updateIssue } from '../../api/inventoryOps';
import type { Issue, Item } from '../../api/inventoryTypes';
import { CameraCapture } from '../../components/CameraCapture';
import { FormModal } from '../../components/form/FormModal';
import { TextAreaField, TextInput } from '../../components/form/fields';
import { useFormSave } from '../../components/form/useFormSave';
import { useObjectUrl } from '../../lib/useObjectUrl';
import { inventoryKeys, itemParents } from './queries';

const MAX_PHOTOS = 20;

/** Owner ARN of an issue's photos. */
function issueArn(issue: Pick<Issue, 'id' | 'site_id'>): string {
  return `atl:inventory:${issue.site_id}:issue/${issue.id}`;
}

/**
 * Reports an issue: the issue is created first, then each photo is uploaded with the issue
 * as owner and attached with a patch.
 */
async function submitIssue(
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

/** Issue report modal; photos stay local (camera or files) until the issue exists. */
export function IssueReportModal({ item, onClose }: { item: Item; onClose: () => void }) {
  const { t } = useTranslation();
  const client = useQueryClient();
  const [title, setTitle] = useState('');
  const [description, setDescription] = useState('');
  const [pending, setPending] = useState<{ key: number; file: File }[]>([]);
  const nextKey = useRef(0);
  const photos = pending.map((p) => p.file);
  const { errors, modal } = useFormSave({
    validate: () => ({
      input: { title: title.trim(), description: description.trim() || undefined },
      errors: { title: title.trim() ? undefined : 'required' },
    }),
    // The issue may exist even when a photo upload failed: always refresh the list.
    save: (input) =>
      submitIssue(item, input, photos).finally(() =>
        client.invalidateQueries({ queryKey: inventoryKeys.sub(item.id, 'issues') }),
      ),
    success: t('inventory.issues.reported'),
    onSaved: onClose,
  });

  return (
    <FormModal
      {...modal}
      onClose={onClose}
      title={t('inventory.issues.report')}
      description={item.name}
      submitLabel={t('inventory.issues.submit')}
    >
      <TextInput
        label={t('inventory.issues.issueTitle')}
        isRequired
        maxLength={200}
        value={title}
        error={errors.title}
        onChange={setTitle}
      />
      <TextAreaField
        label={t('inventory.fields.description')}
        maxLength={4000}
        rows={3}
        value={description}
        onChange={setDescription}
      />
      {pending.length > 0 && (
        <ul className="grid grid-cols-[repeat(auto-fill,minmax(6.5rem,1fr))] gap-3">
          {pending.map(({ key, file }, i) => (
            <PendingPhoto
              key={key}
              photo={file}
              alt={t('photos.alt', { label: t('inventory.issues.photoAlt'), index: i + 1 })}
              onRemove={() => setPending((list) => list.filter((p) => p.key !== key))}
            />
          ))}
        </ul>
      )}
      <CameraCapture
        label={t('inventory.issues.addPhoto')}
        multiple
        disabled={photos.length >= MAX_PHOTOS || modal.isSubmitting}
        onCapture={(file) =>
          setPending((list) => [...list, { key: nextKey.current++, file }].slice(0, MAX_PHOTOS))
        }
      />
      {modal.isSubmitting && photos.length > 0 && (
        <p role="status" className="text-sm text-tertiary">
          {t('photos.uploading')}
        </p>
      )}
    </FormModal>
  );
}

function PendingPhoto(props: { photo: File; alt: string; onRemove: () => void }) {
  const { t } = useTranslation();
  const url = useObjectUrl(props.photo);
  const label = t('photos.removeOne', { label: props.alt });
  return (
    <li className="relative">
      {url && (
        <img
          className="block aspect-square w-full rounded-lg object-cover ring-1 ring-secondary"
          src={url}
          alt={props.alt}
        />
      )}
      <button
        type="button"
        className="touch-target absolute top-1.5 right-1.5 inline-flex size-8 cursor-pointer items-center justify-center rounded-full bg-primary/90 text-fg-secondary shadow-sm ring-1 ring-secondary hover:text-fg-error-primary"
        aria-label={label}
        title={label}
        onClick={props.onRemove}
      >
        <Trash01 className="size-4" aria-hidden="true" />
      </button>
    </li>
  );
}
