import { useMutation, useQueryClient } from '@tanstack/react-query';
import { useNavigate } from '@tanstack/react-router';
import { Button } from '@ui/base/buttons/button';
import { ArrowLeft, ArrowRight } from '@untitledui/icons';
import { useEffect, useId, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { createSheet } from '../../api/borrowing';
import { getItem } from '../../api/inventory';
import { ProblemAlert } from '../../app/ProblemAlert';
import { AppModal } from '../../components/overlay/AppModal';
import { type RouteOverlay, useRouteOverlay } from '../../components/overlay/useRouteOverlay';
import { clearBorrowingContext, setBorrowingContext } from '../../lib/borrowingContext';
import { useSearchParam } from '../../lib/useSearchParam';
import { BorrowerStep } from './BorrowerStep';
import { CreateDueStep, CreateItemsStep } from './CreateSteps';
import { clearDraft, type Step, useDraft } from './draftStore';
import { BorrowingOverlays, borrowingKeys, CREATE_HREF, localToIso, pickedOf } from './queries';
import { Stepper } from './Stepper';
import { useAddedItem } from './useAddedItem';

const STEPS: Step[] = ['borrower', 'items', 'due'];

/**
 * Phone-first creation stepper (`?modal=sheet-new`, full screen on phones): borrower, items
 * (search or live QR scan), due date. The draft survives reloads and label scans; the sheet
 * is then completed in its slide-out (checkout photos, signature).
 */
export function SheetCreateModal() {
  const overlay = useRouteOverlay(BorrowingOverlays.create, { keys: ['add'] });
  return overlay.isOpen ? <CreateFlow overlay={overlay} /> : null;
}

function CreateFlow({ overlay }: { overlay: RouteOverlay }) {
  const { t } = useTranslation();
  const client = useQueryClient();
  const navigate = useNavigate();
  const formId = useId();
  const [draft, setDraft] = useDraft();
  const [added, setAdded] = useSearchParam('add');
  const [addError, setAddError] = useState<unknown>(null);

  useEffect(() => {
    setBorrowingContext(CREATE_HREF);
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
              : {
                  ...d,
                  step: d.borrower ? 'items' : 'borrower',
                  items: [...d.items, pickedOf(item)],
                },
          ),
        (err: unknown) => setAddError(err),
      ),
    () => setAdded(undefined),
  );

  const sites = [...new Set(draft.items.map((i) => i.site_id).filter(Boolean))] as string[];
  // Without items yet (photos detected later on the draft), the site is chosen explicitly.
  const site = sites[0] ?? draft.site ?? '';
  const dueIso = localToIso(draft.due);
  const dueInvalid = !dueIso || new Date(dueIso).getTime() <= Date.now();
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
        due_at: dueIso ?? '',
        purpose: draft.purpose.trim() || undefined,
      });
    },
    onSuccess: (sheet) => {
      clearDraft();
      clearBorrowingContext();
      void client.invalidateQueries({ queryKey: borrowingKeys.lists() });
      void navigate({
        to: '/app/borrowing',
        search: { panel: BorrowingOverlays.sheet, id: sheet.id },
        replace: true,
      });
    },
  });

  const go = (step: Step) => setDraft((d) => ({ ...d, step }));
  const canContinue = Boolean(site) && sites.length <= 1;
  function submit() {
    if (!dueInvalid && canContinue && draft.borrower) create.mutate();
  }

  return (
    <AppModal
      isOpen
      onOpenChange={overlay.onOpenChange}
      title={t('borrowing.create.title')}
      size="lg"
      footer={
        draft.step === 'borrower' ? undefined : (
          <>
            <Button
              color="secondary"
              size="lg"
              iconLeading={ArrowLeft}
              onPress={() => go(draft.step === 'due' ? 'items' : 'borrower')}
            >
              {t('borrowing.create.back')}
            </Button>
            {draft.step === 'items' ? (
              <Button
                key="next"
                size="lg"
                iconTrailing={ArrowRight}
                isDisabled={!canContinue}
                onPress={() => go('due')}
              >
                {t('borrowing.create.next')}
              </Button>
            ) : (
              <Button
                key="create"
                type="submit"
                form={formId}
                size="lg"
                isDisabled={dueInvalid}
                isLoading={create.isPending}
                showTextWhileLoading
              >
                {t('borrowing.create.submit')}
              </Button>
            )}
          </>
        )
      }
    >
      <div className="flex flex-col gap-5">
        <Stepper
          steps={STEPS}
          current={draft.step}
          label={t('borrowing.create.steps')}
          labelOf={(s) => t(`borrowing.create.step.${s}`)}
        />
        {addError ? <ProblemAlert error={addError} /> : null}
        {draft.borrower && draft.step !== 'borrower' && (
          <div className="flex flex-wrap items-center justify-between gap-2 rounded-xl bg-secondary px-3 py-2 text-sm">
            <span className="min-w-0">
              {t('borrowing.create.borrowerIs', { name: draft.borrower.display_name })}
            </span>
            <Button color="link-color" size="sm" onPress={() => go('borrower')}>
              {t('borrowing.create.changeBorrower')}
            </Button>
          </div>
        )}
        {draft.step === 'borrower' && (
          <BorrowerStep
            onChoose={(borrower) => setDraft((d) => ({ ...d, borrower, step: 'items' }))}
          />
        )}
        {draft.step === 'items' && (
          <CreateItemsStep draft={draft} setDraft={setDraft} sites={sites} />
        )}
        {draft.step === 'due' && (
          <CreateDueStep
            formId={formId}
            draft={draft}
            setDraft={setDraft}
            site={site}
            dueInvalid={dueInvalid}
            onSubmit={submit}
          />
        )}
        {create.isError && <ProblemAlert error={create.error} />}
        <Button
          color="link-destructive"
          size="sm"
          className="self-start"
          onPress={() => {
            clearDraft();
            clearBorrowingContext();
            overlay.close();
          }}
        >
          {t('borrowing.create.abandon')}
        </Button>
      </div>
    </AppModal>
  );
}
