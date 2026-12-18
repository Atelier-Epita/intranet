import { useMutation, useQueryClient } from '@tanstack/react-query';
import { Button } from '@ui/base/buttons/button';
import { type FormEvent, useEffect, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { cancelSheet } from '../../api/borrowing';
import type { Sheet } from '../../api/borrowingTypes';
import { getItem } from '../../api/inventory';
import { ProblemAlert } from '../../app/ProblemAlert';
import { TextInput } from '../../components/form/fields';
import { useConfirm } from '../../components/overlay/ConfirmDialog';
import { toast } from '../../components/toast';
import { clearBorrowingContext, setBorrowingContext } from '../../lib/borrowingContext';
import { CheckoutPhotos, useCheckoutFlow } from './CheckoutPhotos';
import { DueChips } from './DueChips';
import { ItemPicker } from './ItemPicker';
import { PanelSection } from './PanelSection';
import { borrowingKeys, isoToLocal, localToIso, type PickedItem, sheetHref } from './queries';
import { SignSubmit } from './SignSubmit';
import { useAddedItem } from './useAddedItem';
import { useSheetPatch } from './useSheetPatch';

export interface DraftSectionProps {
  sheet: Sheet;
  added?: string;
  onAdded?: () => void;
}

/** Draft completion: items, due date, checkout photos, signature, submission and cancel. */
export function DraftSection({ sheet, added, onAdded }: DraftSectionProps) {
  const { t } = useTranslation();
  const client = useQueryClient();
  const confirm = useConfirm();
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
    setBorrowingContext(sheetHref(sheet.id));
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
      <PanelSection title={t('borrowing.draft.items')}>
        <ItemPicker
          items={items}
          onChange={setItems}
          site={sheet.site_id}
          onPhoto={flow.capture}
          disabled={patch.isPending}
        />
        {items.length === 0 && (
          <p
            className={missing ? 'text-error-primary text-sm' : 'text-sm text-tertiary'}
            role={missing ? 'alert' : undefined}
          >
            {t('borrowing.draft.itemsRequired')}
          </p>
        )}
        {addError ? <ProblemAlert error={addError} /> : null}
        {patch.isError && <ProblemAlert error={patch.error} />}
      </PanelSection>
      <DueForm sheet={sheet} />
      <CheckoutPhotos sheet={sheet} flow={flow} />
      <SignSubmit sheet={sheet} onItemsRequired={() => setItemsMissing(true)} />
      <div className="flex flex-col gap-3 border-secondary border-t pt-5">
        <Button
          size="md"
          color="secondary-destructive"
          className="self-start"
          isLoading={cancel.isPending}
          onPress={async () => {
            const ok = await confirm({
              title: t('borrowing.cancel'),
              description: t('borrowing.cancelConfirm'),
              confirmLabel: t('borrowing.cancel'),
              destructive: true,
            });
            if (ok) cancel.mutate();
          }}
        >
          {t('borrowing.cancel')}
        </Button>
        {cancel.isError && <ProblemAlert error={cancel.error} />}
      </div>
    </>
  );
}

function DueForm({ sheet }: { sheet: Sheet }) {
  const { t } = useTranslation();
  const patch = useSheetPatch(sheet);
  const [due, setDue] = useState(isoToLocal(sheet.due_at));
  const [purpose, setPurpose] = useState(sheet.purpose ?? '');
  const iso = localToIso(due);
  function onSubmit(e: FormEvent) {
    e.preventDefault();
    if (iso) {
      patch.mutate(() => ({ due_at: iso, purpose }), {
        onSuccess: () => toast.success(t('common.saved')),
      });
    }
  }
  return (
    <PanelSection title={t('borrowing.draft.due')}>
      <form onSubmit={onSubmit} className="flex flex-col gap-4">
        <DueChips value={due} onChange={setDue} />
        <div className="grid gap-4 sm:grid-cols-2">
          <TextInput
            label={t('borrowing.fields.due')}
            type="datetime-local"
            isRequired
            value={due}
            error={iso ? undefined : 'datetime'}
            onChange={setDue}
          />
          <TextInput
            label={t('borrowing.fields.purpose')}
            maxLength={500}
            value={purpose}
            onChange={setPurpose}
          />
        </div>
        <Button
          type="submit"
          size="md"
          color="secondary"
          className="self-start"
          isDisabled={!iso}
          isLoading={patch.isPending}
        >
          {t('common.save')}
        </Button>
        {patch.isError && <ProblemAlert error={patch.error} />}
      </form>
    </PanelSection>
  );
}
