import { useMutation, useQueryClient } from '@tanstack/react-query';
import { Link, useNavigate } from '@tanstack/react-router';
import { type FormEvent, useEffect, useId, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { createSheet } from '../../api/borrowing';
import { getItem } from '../../api/inventory';
import { ProblemAlert } from '../../app/ProblemAlert';
import { clearBorrowingContext, setBorrowingContext } from '../../lib/borrowingContext';
import { useSites } from '../members/queries';
import { ProjectPicker } from '../projects/ProjectPicker';
import { BorrowerStep } from './BorrowerStep';
import { clearDraft, type Step, useDraft } from './draftStore';
import { ItemPicker } from './ItemPicker';
import { borrowingKeys, localToIso, pickedOf } from './queries';
import { useAddedItem } from './useAddedItem';

const STEPS: Step[] = ['borrower', 'items', 'due'];

/**
 * Phone-first creation of a borrowing sheet: borrower, items (search or QR scan), due date.
 * The draft is then completed on the sheet page (checkout photos, signature).
 */
export function SheetCreatePage({ added, onAdded }: { added?: string; onAdded?: () => void }) {
  const { t } = useTranslation();
  const client = useQueryClient();
  const navigate = useNavigate();
  const id = useId();
  const [draft, setDraft] = useDraft();
  const [addError, setAddError] = useState<unknown>(null);

  useEffect(() => {
    setBorrowingContext('/app/borrowing/new');
  }, []);

  // A label scanned with the phone camera app came back here through /q/<code>.
  useAddedItem(
    added,
    (itemId) =>
      getItem(itemId).then(
        (item) =>
          setDraft((d) =>
            d.items.some((i) => i.id === item.id)
              ? d
              : { ...d, step: 'items', items: [...d.items, pickedOf(item)] },
          ),
        (err: unknown) => setAddError(err),
      ),
    onAdded,
  );

  const sites = [...new Set(draft.items.map((i) => i.site_id).filter(Boolean))] as string[];
  const allSites = useSites();
  // Without items yet (photos detected later on the draft), the site is chosen explicitly.
  const site = sites[0] ?? draft.site ?? '';
  const create = useMutation({
    mutationFn: () => {
      const { borrower } = draft;
      return createSheet({
        site_id: site,
        project_id: draft.project.trim() || undefined,
        borrower: {
          kind: borrower?.kind ?? 'member',
          member_id: borrower?.member_id,
          person_id: borrower?.person_id,
          display_name: borrower?.kind === 'member' ? borrower.display_name : undefined,
        },
        item_ids: draft.items.map((i) => i.id),
        due_at: localToIso(draft.due) ?? '',
        purpose: draft.purpose.trim() || undefined,
      });
    },
    onSuccess: (sheet) => {
      clearDraft();
      clearBorrowingContext();
      void client.invalidateQueries({ queryKey: borrowingKeys.lists() });
      void navigate({ to: '/app/borrowing/$sheetId', params: { sheetId: sheet.id } });
    },
  });

  const go = (step: Step) => setDraft((d) => ({ ...d, step }));
  const dueIso = localToIso(draft.due);
  const dueInvalid = !dueIso || new Date(dueIso).getTime() <= Date.now();
  function onSubmit(e: FormEvent) {
    e.preventDefault();
    if (!dueInvalid && site && sites.length <= 1 && draft.borrower) create.mutate();
  }

  return (
    <section aria-labelledby="sheet-create-title">
      <div className="page-header">
        <h1 id="sheet-create-title">{t('borrowing.create.title')}</h1>
        <Link to="/app/borrowing">{t('borrowing.backToList')}</Link>
      </div>
      <ol className="stepper" aria-label={t('borrowing.create.steps')}>
        {STEPS.map((s, i) => (
          <li key={s} aria-current={draft.step === s ? 'step' : undefined}>
            {i + 1}. {t(`borrowing.create.step.${s}`)}
          </li>
        ))}
      </ol>
      {addError ? <ProblemAlert error={addError} /> : null}
      {draft.borrower && draft.step !== 'borrower' && (
        <p>
          {t('borrowing.create.borrowerIs', { name: draft.borrower.display_name })}{' '}
          <button type="button" className="button button-small" onClick={() => go('borrower')}>
            {t('common.edit')}
          </button>
        </p>
      )}
      {draft.step === 'borrower' && (
        <BorrowerStep
          onChoose={(borrower) => setDraft((d) => ({ ...d, borrower, step: 'items' }))}
        />
      )}
      {draft.step === 'items' && (
        <>
          <ItemPicker
            items={draft.items}
            site={sites[0]}
            onChange={(items) => setDraft((d) => ({ ...d, items }))}
          />
          <p className="muted hint">{t('borrowing.create.photoLater')}</p>
          {draft.items.length === 0 && (
            <div className="field">
              <label htmlFor={`${id}-site`}>{t('borrowing.create.site')}</label>
              <select
                id={`${id}-site`}
                className="input"
                value={draft.site ?? ''}
                onChange={(e) => setDraft((d) => ({ ...d, site: e.target.value || undefined }))}
              >
                <option value="">{t('borrowing.create.chooseSite')}</option>
                {allSites.data?.map((s) => (
                  <option key={s.id} value={s.id}>
                    {s.name}
                  </option>
                ))}
              </select>
              <span className="muted hint">{t('borrowing.create.noItemsHint')}</span>
            </div>
          )}
          {sites.length > 1 && <p className="alert">{t('borrowing.create.multiSite')}</p>}
          <button
            type="button"
            className="button button-primary"
            disabled={!site || sites.length > 1}
            onClick={() => go('due')}
          >
            {t('borrowing.create.next')}
          </button>
        </>
      )}
      {draft.step === 'due' && (
        <form noValidate onSubmit={onSubmit}>
          <p>{t('borrowing.create.summary', { count: draft.items.length, site })}</p>
          <div className="field">
            <label htmlFor={`${id}-due`}>{t('borrowing.fields.due')}</label>
            <input
              id={`${id}-due`}
              type="datetime-local"
              className="input"
              required
              value={draft.due}
              aria-invalid={dueInvalid || undefined}
              aria-describedby={`${id}-due-hint`}
              onChange={(e) => setDraft((d) => ({ ...d, due: e.target.value }))}
            />
            <span id={`${id}-due-hint`} className={dueInvalid ? 'field-error' : 'muted hint'}>
              {t('borrowing.create.dueHint')}
            </span>
          </div>
          <div className="field">
            <label htmlFor={`${id}-purpose`}>{t('borrowing.fields.purpose')}</label>
            <textarea
              id={`${id}-purpose`}
              className="input"
              maxLength={500}
              value={draft.purpose}
              onChange={(e) => setDraft((d) => ({ ...d, purpose: e.target.value }))}
            />
          </div>
          <div className="field">
            <label htmlFor={`${id}-project`}>{t('borrowing.fields.project')}</label>
            <ProjectPicker
              id={`${id}-project`}
              value={draft.project}
              site={site || undefined}
              onChange={(project) => setDraft((d) => ({ ...d, project }))}
            />
          </div>
          {create.isError && <ProblemAlert error={create.error} />}
          <div className="actions">
            <button type="button" className="button" onClick={() => go('items')}>
              {t('borrowing.create.back')}
            </button>
            <button
              type="submit"
              className="button button-primary"
              disabled={create.isPending || dueInvalid}
            >
              {t('borrowing.create.submit')}
            </button>
          </div>
        </form>
      )}
      <p>
        <button
          type="button"
          className="button button-small"
          onClick={() => {
            clearDraft();
            clearBorrowingContext();
            void navigate({ to: '/app/borrowing' });
          }}
        >
          {t('borrowing.create.abandon')}
        </button>
      </p>
    </section>
  );
}
