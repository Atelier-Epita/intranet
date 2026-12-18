import type { Dispatch, FormEvent, SetStateAction } from 'react';
import { useTranslation } from 'react-i18next';
import { TextAreaField, TextInput } from '../../components/form/fields';
import { Notice } from '../../components/Notice';
import { ProjectField } from '../common/ProjectField';
import { SiteField } from '../common/SiteField';
import { DueChips } from './DueChips';
import type { Draft } from './draftStore';
import { ItemPicker } from './ItemPicker';

interface StepProps {
  draft: Draft;
  setDraft: Dispatch<SetStateAction<Draft>>;
}

/** Items step: live scan or search; without items, the site of the future draft. */
export function CreateItemsStep({ draft, setDraft, sites }: StepProps & { sites: string[] }) {
  const { t } = useTranslation();
  return (
    <div className="flex flex-col gap-4">
      {draft.items.length === 0 && (
        <SiteField
          defaultToMember
          label={t('borrowing.create.site')}
          className="sm:max-w-xs"
          value={draft.site ?? ''}
          onChange={(site) => setDraft((d) => ({ ...d, site: site || undefined }))}
        />
      )}
      <ItemPicker
        items={draft.items}
        site={sites[0] || draft.site}
        onChange={(items) => setDraft((d) => ({ ...d, items }))}
      />
      <p className="text-sm text-tertiary">{t('borrowing.create.photoLater')}</p>
      {draft.items.length === 0 && (
        <p className="text-sm text-tertiary">{t('borrowing.create.noItemsHint')}</p>
      )}
      {sites.length > 1 && (
        <Notice tone="warning" role="alert">
          {t('borrowing.create.multiSite')}
        </Notice>
      )}
    </div>
  );
}

/** Due date step: return date, purpose and project, then creation. */
export function CreateDueStep({
  formId,
  draft,
  setDraft,
  site,
  dueInvalid,
  onSubmit,
}: StepProps & { formId: string; site: string; dueInvalid: boolean; onSubmit: () => void }) {
  const { t } = useTranslation();
  function submit(e: FormEvent) {
    e.preventDefault();
    onSubmit();
  }
  return (
    <form id={formId} noValidate onSubmit={submit} className="flex flex-col gap-4">
      <p className="font-medium text-primary">
        {t('borrowing.create.summary', { count: draft.items.length, site })}
      </p>
      <DueChips value={draft.due} onChange={(due) => setDraft((d) => ({ ...d, due }))} />
      <TextInput
        label={t('borrowing.fields.due')}
        type="datetime-local"
        isRequired
        value={draft.due}
        error={dueInvalid ? 'future' : undefined}
        hint={t('borrowing.create.dueHint')}
        onChange={(due) => setDraft((d) => ({ ...d, due }))}
      />
      <TextAreaField
        label={t('borrowing.fields.purpose')}
        maxLength={500}
        rows={3}
        value={draft.purpose}
        onChange={(purpose) => setDraft((d) => ({ ...d, purpose }))}
      />
      <ProjectField
        label={t('borrowing.fields.project')}
        value={draft.project}
        site={site || undefined}
        onChange={(project) => setDraft((d) => ({ ...d, project }))}
      />
    </form>
  );
}
