import { useMutation } from '@tanstack/react-query';
import { Button } from '@ui/base/buttons/button';
import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import { updateItem } from '../../../api/projectProduction';
import type { ProductionItem } from '../../../api/projectProductionTypes';
import { TextAreaField } from '../../../components/form/fields';
import { ActionRow, PanelSection } from '../../../components/PanelSection';
import { ProductionProblem } from './productionUi';

interface Props {
  item: ProductionItem;
  canEdit: boolean;
  onChanged: () => Promise<unknown>;
}

/** Free notes of an item. */
export function ItemNotes({ item, canEdit, onChanged }: Props) {
  const { t } = useTranslation();
  // Text being typed; undefined when not editing.
  const [draft, setDraft] = useState<string>();
  const save = useMutation({
    mutationFn: (notes: string) => updateItem(item.id, { notes }),
    onSuccess: async () => {
      await onChanged();
      setDraft(undefined);
    },
  });
  if (!canEdit && !item.notes) return null;
  return (
    <PanelSection
      title={t('projects.production.notes')}
      actions={
        canEdit &&
        draft === undefined && (
          <Button color="secondary" size="sm" onPress={() => setDraft(item.notes ?? '')}>
            {t(item.notes ? 'projects.production.editNotes' : 'projects.production.addNotes')}
          </Button>
        )
      }
    >
      {draft === undefined ? (
        item.notes && <p className="whitespace-pre-line break-words text-sm">{item.notes}</p>
      ) : (
        <>
          <TextAreaField
            label={t('projects.production.notes')}
            value={draft}
            onChange={setDraft}
            maxLength={2000}
            rows={4}
          />
          {save.isError && <ProductionProblem error={save.error} />}
          <ActionRow>
            <Button size="sm" isLoading={save.isPending} onPress={() => save.mutate(draft.trim())}>
              {t('common.save')}
            </Button>
            <Button color="secondary" size="sm" onPress={() => setDraft(undefined)}>
              {t('ui.form.cancel')}
            </Button>
          </ActionRow>
        </>
      )}
    </PanelSection>
  );
}
