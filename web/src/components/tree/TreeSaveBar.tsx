import { Button } from '@ui/base/buttons/button';
import { useTranslation } from 'react-i18next';
import { ProblemAlert } from '../../app/ProblemAlert';
import type { TreeMoves } from './useTreeMoves';

/** Bar shown at the bottom of the screen while moves are pending; put it right after the tree. */
export function TreeSaveBar<T>({ moves }: { moves: TreeMoves<T> }) {
  const { t } = useTranslation();
  const count = moves.changes.length;
  return (
    <>
      <p role="status" className="sr-only">
        {count > 0 ? t('ui.tree.changes', { count }) : ''}
      </p>
      {count > 0 && (
        <section
          aria-label={t('ui.tree.pending')}
          className="sticky bottom-4 z-20 mt-4 flex flex-col gap-3 rounded-xl bg-primary p-3 shadow-lg ring-1 ring-primary max-lg:bottom-28 sm:px-4"
          data-ui
        >
          {moves.error ? <ProblemAlert error={moves.error} /> : null}
          <div className="flex flex-wrap items-center justify-end gap-3">
            <p className="mr-auto font-medium text-primary text-sm" aria-hidden="true">
              {t('ui.tree.changes', { count })}
            </p>
            <Button
              color="secondary"
              size="md"
              isDisabled={moves.isSaving}
              onPress={() => moves.cancel()}
            >
              {t('ui.form.cancel')}
            </Button>
            <Button
              size="md"
              isLoading={moves.isSaving}
              showTextWhileLoading
              onPress={() => moves.save()}
            >
              {moves.isSaving ? t('ui.form.saving') : t('ui.form.save')}
            </Button>
          </div>
        </section>
      )}
    </>
  );
}
