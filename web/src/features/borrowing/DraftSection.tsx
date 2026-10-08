import { useMutation, useQueryClient } from '@tanstack/react-query';
import { type FormEvent, useEffect, useId, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { cancelSheet } from '../../api/borrowing';
import type { Sheet } from '../../api/borrowingTypes';
import { getItem } from '../../api/inventory';
import { ProblemAlert } from '../../app/ProblemAlert';
import { ConfirmAction } from '../../components/ConfirmAction';
import { clearBorrowingContext, setBorrowingContext } from '../../lib/borrowingContext';
import { CheckoutPhotos, useCheckoutFlow } from './CheckoutPhotos';
import { ItemPicker } from './ItemPicker';
import { borrowingKeys, isoToLocal, localToIso, type PickedItem } from './queries';
import { SignSubmit } from './SignSubmit';
import { useAddedItem } from './useAddedItem';
import { useSheetPatch } from './useSheetPatch';

export interface DraftSectionProps {
  sheet: Sheet;
  added?: string;
  onAdded?: () => void;
}

/** Draft completion: items, due date, checkout photos, signature and submission. */
export function DraftSection({ sheet, added, onAdded }: DraftSectionProps) {
  const { t } = useTranslation();
  const client = useQueryClient();
  const patch = useSheetPatch(sheet);
  const flow = useCheckoutFlow(sheet);
  const [addError, setAddError] = useState<unknown>(null);
  const [itemsMissing, setItemsMissing] = useState(false);
  const cancel = useMutation({
    mutationFn: () => cancelSheet(sheet.id),
    onSuccess: (next) => {
      clearBorrowingContext();
      client.setQueryData(borrowingKeys.sheet(sheet.id), next);
      void client.invalidateQueries({ queryKey: borrowingKeys.lists() });
    },
  });

  useEffect(() => {
    setBorrowingContext(`/app/borrowing/${sheet.id}`);
  }, [sheet.id]);

  useAddedItem(
    added,
    (itemId) =>
      getItem(itemId).then(
        (item) =>
          patch.mutate((cur) => ({
            item_ids: [...new Set([...cur.lines.map((l) => l.item_id), item.id])],
          })),
        (err: unknown) => setAddError(err),
      ),
    onAdded,
  );

  const items: PickedItem[] = sheet.lines.map((l) => ({
    id: l.item_id,
    name: l.name,
    short_code: l.short_code,
    site_id: sheet.site_id,
  }));
  const setItems = (next: PickedItem[]) => {
    setItemsMissing(false);
    patch.mutate(() => ({ item_ids: next.map((i) => i.id) }));
  };
  const missing = itemsMissing && items.length === 0;

  return (
    <>
      <section className="section" aria-labelledby="draft-items">
        <h2 id="draft-items">{t('borrowing.draft.items')}</h2>
        <ItemPicker
          items={items}
          onChange={setItems}
          site={sheet.site_id}
          onPhoto={flow.capture}
          disabled={patch.isPending}
        />
        {items.length === 0 && (
          <p
            className={missing ? 'field-error' : 'muted hint'}
            role={missing ? 'alert' : undefined}
          >
            {t('borrowing.draft.itemsRequired')}
          </p>
        )}
        {addError ? <ProblemAlert error={addError} /> : null}
        {patch.isError && <ProblemAlert error={patch.error} />}
      </section>
      <DueForm sheet={sheet} />
      <CheckoutPhotos sheet={sheet} flow={flow} />
      <SignSubmit sheet={sheet} onItemsRequired={() => setItemsMissing(true)} />
      <div className="section">
        <ConfirmAction
          danger
          label={t('borrowing.cancel')}
          message={t('borrowing.cancelConfirm')}
          onConfirm={() => cancel.mutateAsync()}
        />
        {cancel.isError && <ProblemAlert error={cancel.error} />}
      </div>
    </>
  );
}

function DueForm({ sheet }: { sheet: Sheet }) {
  const { t } = useTranslation();
  const id = useId();
  const patch = useSheetPatch(sheet);
  const [due, setDue] = useState(isoToLocal(sheet.due_at));
  const [purpose, setPurpose] = useState(sheet.purpose ?? '');
  const iso = localToIso(due);
  function onSubmit(e: FormEvent) {
    e.preventDefault();
    if (iso) patch.mutate(() => ({ due_at: iso, purpose }));
  }
  return (
    <form className="section" onSubmit={onSubmit} aria-labelledby={`${id}-title`}>
      <h2 id={`${id}-title`}>{t('borrowing.draft.due')}</h2>
      <div className="form-grid">
        <div className="field">
          <label htmlFor={`${id}-due`}>{t('borrowing.fields.due')}</label>
          <input
            id={`${id}-due`}
            type="datetime-local"
            className="input"
            required
            value={due}
            onChange={(e) => setDue(e.target.value)}
          />
        </div>
        <div className="field">
          <label htmlFor={`${id}-purpose`}>{t('borrowing.fields.purpose')}</label>
          <input
            id={`${id}-purpose`}
            className="input"
            maxLength={500}
            value={purpose}
            onChange={(e) => setPurpose(e.target.value)}
          />
        </div>
      </div>
      <button type="submit" className="button" disabled={patch.isPending || !iso}>
        {t('common.save')}
      </button>
      {patch.isSuccess && (
        <p role="status" className="success">
          {t('common.saved')}
        </p>
      )}
      {patch.isError && <ProblemAlert error={patch.error} />}
    </form>
  );
}
