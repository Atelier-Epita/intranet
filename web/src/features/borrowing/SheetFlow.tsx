import { Button } from '@ui/base/buttons/button';
import { ArrowLeft, ArrowRight, PenTool01 } from '@untitledui/icons';
import { type ReactNode, useEffect, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { submitSheet } from '../../api/borrowing';
import type { Sheet } from '../../api/borrowingTypes';
import { getItem } from '../../api/inventory';
import { ProblemAlert } from '../../app/ProblemAlert';
import { ModalFrame } from '../../components/overlay/AppModal';
import { toast } from '../../components/toast';
import { clearBorrowingContext, setBorrowingContext } from '../../lib/borrowingContext';
import { serverFieldErrors } from '../../lib/forms';
import { CheckoutPhotos, useCheckoutFlow } from './CheckoutPhotos';
import { DueFields, FLOW_STEPS, type FlowStep, FlowStepper } from './FlowParts';
import { ItemPicker } from './ItemPicker';
import { isFuture, isoToLocal, localToIso, sheetHref } from './queries';
import { SheetStatusBadge } from './SheetStatusBadge';
import { SigningSection } from './SigningSection';
import { SignStep } from './SignStep';
import { useAddedItem } from './useAddedItem';
import { useCancelSheet, useSheetAction } from './useSheetAction';
import { useSheetPatch } from './useSheetPatch';

interface SheetFlowProps {
  sheet: Sheet;
  /** Follows the creation steps: same title, starts at the photos. */
  continued?: boolean;
  added?: string;
  onAdded: () => void;
  /** Called before the user withdraws the signature request. */
  onWithdraw: () => void;
}

/** Return date and purpose being edited; saved when the step is left. */
function useDueEdit(sheet: Sheet) {
  const patch = useSheetPatch(sheet);
  const [due, setDue] = useState(isoToLocal(sheet.due_at));
  const [purpose, setPurpose] = useState(sheet.purpose ?? '');
  const invalid = !isFuture(due);
  const changed = due !== isoToLocal(sheet.due_at) || purpose !== (sheet.purpose ?? '');
  /** Saves the changes, if any, then runs `next`; an invalid change keeps the step open. */
  function leave(next: () => void) {
    if (!changed) return next();
    if (!invalid) patch.mutate(() => ({ due_at: localToIso(due), purpose }), { onSuccess: next });
  }
  return {
    patch,
    invalid,
    leave,
    fields: { due, purpose, invalid, onDue: setDue, onPurpose: setPurpose },
  };
}

/** Steps left on a saved sheet: items and return date can be changed, then photos and signature. */
export function SheetFlow({
  sheet,
  continued = false,
  added,
  onAdded,
  onWithdraw,
}: SheetFlowProps) {
  const { t } = useTranslation();
  const count = sheet.lines.length;
  const [step, setStep] = useState<FlowStep>(continued || count > 0 ? 'photos' : 'items');
  const [itemsMissing, setItemsMissing] = useState(false);
  const [addError, setAddError] = useState<unknown>(null);
  const patch = useSheetPatch(sheet);
  const photos = useCheckoutFlow(sheet);
  const dueEdit = useDueEdit(sheet);
  const cancel = useCancelSheet(sheet, clearBorrowingContext);
  const submit = useSheetAction(
    sheet,
    () => submitSheet(sheet.id),
    () => toast.success(t('borrowing.sign.sent')),
  );
  const signing = sheet.status === 'awaiting_signature';
  const current = signing ? 'sign' : step;

  useEffect(() => {
    if (!signing) setBorrowingContext(sheetHref(sheet.id));
  }, [sheet.id, signing]);

  useAddedItem(
    signing ? undefined : added,
    (itemId) =>
      getItem(itemId).then(
        (item) => {
          setStep('items');
          patch.mutate((cur) => ({
            item_ids: [...new Set([...cur.lines.map((l) => l.item_id), item.id])],
          }));
        },
        (err: unknown) => {
          setStep('items');
          setAddError(err);
        },
      ),
    onAdded,
  );

  const go = (next: FlowStep) => dueEdit.leave(() => setStep(next));
  const move = (by: 1 | -1) => go(FLOW_STEPS[FLOW_STEPS.indexOf(step) + by] ?? step);
  function requireItems() {
    setItemsMissing(true);
    setStep('items');
  }
  function sign() {
    if (count === 0) return requireItems();
    submit.mutate(undefined, {
      onError: (err) => serverFieldErrors(err).item_ids && requireItems(),
    });
  }

  let body: ReactNode;
  if (signing) {
    body = (
      <SigningSection
        sheet={sheet}
        onWithdraw={() => {
          onWithdraw();
          setStep('items');
        }}
      />
    );
  } else if (step === 'items') {
    body = (
      <>
        {itemsMissing && count === 0 && (
          <p className="text-error-primary text-sm" role="alert">
            {t('borrowing.draft.itemsRequired')}
          </p>
        )}
        <ItemPicker
          items={sheet.lines.map((l) => ({
            id: l.item_id,
            name: l.name,
            short_code: l.short_code,
            site_id: sheet.site_id,
          }))}
          onChange={(next) => patch.mutate(() => ({ item_ids: next.map((i) => i.id) }))}
          site={sheet.site_id}
          onPhoto={photos.capture}
          disabled={patch.isPending}
        />
        {addError ? <ProblemAlert error={addError} /> : null}
        {patch.isError && <ProblemAlert error={patch.error} />}
      </>
    );
  } else if (step === 'due') {
    body = (
      <>
        <DueFields {...dueEdit.fields} />
        {dueEdit.patch.isError && <ProblemAlert error={dueEdit.patch.error} />}
      </>
    );
  } else if (step === 'photos') {
    body = <CheckoutPhotos sheet={sheet} flow={photos} />;
  } else {
    body = <SignStep sheet={sheet} error={submit.error} />;
  }

  return (
    <ModalFrame
      bodyKey={current}
      title={
        continued
          ? t('borrowing.create.title')
          : t('borrowing.sheet.title', { name: sheet.borrower.display_name })
      }
      // In a flow just started, the steps already tell the status; a badge would shift them.
      description={continued ? undefined : <SheetStatusBadge sheet={sheet} />}
      footer={
        signing ? undefined : (
          <>
            {step !== 'items' && (
              <Button color="secondary" size="lg" iconLeading={ArrowLeft} onPress={() => move(-1)}>
                {t('borrowing.create.back')}
              </Button>
            )}
            {step === 'sign' ? (
              <Button
                key="sign"
                size="lg"
                iconLeading={PenTool01}
                isLoading={submit.isPending}
                showTextWhileLoading
                onPress={sign}
              >
                {t('borrowing.sign.submit')}
              </Button>
            ) : (
              <Button
                key="next"
                size="lg"
                iconTrailing={ArrowRight}
                isDisabled={step === 'due' && dueEdit.invalid}
                isLoading={dueEdit.patch.isPending}
                onPress={() => move(1)}
              >
                {t('borrowing.create.next')}
              </Button>
            )}
          </>
        )
      }
    >
      <div className="flex flex-col gap-5">
        <FlowStepper
          current={current}
          reachable={(s) => !signing && s !== 'borrower'}
          onSelect={go}
          focusOnMount={continued}
        />
        {current !== 'sign' && (
          <p className="rounded-xl bg-secondary px-3 py-2 text-sm">
            {t('borrowing.create.borrowerIs', { name: sheet.borrower.display_name })}
          </p>
        )}
        {body}
        {!signing && (
          <Button
            color="link-destructive"
            size="sm"
            className="self-start"
            isLoading={cancel.isPending}
            onPress={cancel.ask}
          >
            {t('borrowing.cancel')}
          </Button>
        )}
        {cancel.isError && <ProblemAlert error={cancel.error} />}
      </div>
    </ModalFrame>
  );
}
