import { Button } from '@ui/base/buttons/button';
import { cx } from '@ui/utils/cx';
import { useContext, useState } from 'react';
import { createPortal } from 'react-dom';
import { useTranslation } from 'react-i18next';
import { ActionBarSlot } from '../../../components/ActionBar';
import { type RowAction, RowActionsMenu } from '../../../components/data-table/RowActionsMenu';
import { CheckboxField } from '../../../components/form/fields';
import { usePhone } from '../../../lib/usePhone';
import { MAX_GROUP, optionProgress, type SettableStatus } from './items';
import {
  type ProductionRights,
  useProductionDialog,
  useProductionState,
} from './ProductionContext';

/** Actions on the picked items: under the tree, or under the thumb on phones. */
export function SelectionBar({ project, rights }: { project: string; rights: ProductionRights }) {
  const { t } = useTranslation();
  const slot = useContext(ActionBarSlot);
  const phone = usePhone();
  const { selected, clear, setStatus, isSaving } = useProductionState();
  const [withOptions, setWithOptions] = useState(false);
  const status = useProductionDialog('production-status');
  const print = useProductionDialog('production-print');
  const group = useProductionDialog('production-group');
  const designs = useProductionDialog('production-designs');
  const items = [...selected.values()];
  if (items.length === 0) return null;

  const holdsOptions = items.some((i) => i.kind === 'group' || optionProgress(i).total > 0);
  const units = items.filter((i) => i.kind === 'unit' && !i.parent_id);
  async function apply(next: SettableStatus) {
    const done = await setStatus({
      project,
      input: {
        item_ids: items.map((i) => i.id),
        status: next,
        include_options: holdsOptions && withOptions,
      },
    });
    if (done) clear();
  }

  const more: RowAction[] = [
    ...(rights.task
      ? [
          {
            id: 'todo',
            label: t('projects.production.backToTodo'),
            onAction: () => void apply('todo'),
          },
        ]
      : []),
    ...(rights.update && units.length > 1 && units.length === items.length
      ? [
          {
            id: 'group',
            label: t('projects.production.group.open'),
            isDisabled: units.length > MAX_GROUP,
            onAction: () => group.open(),
          },
        ]
      : []),
    {
      id: 'print',
      label: t('projects.production.labels.selection'),
      onAction: () => print.open(),
    },
    ...(rights.update
      ? [
          {
            id: 'designs',
            label: t('projects.production.designs.forSelection'),
            onAction: () => designs.open(),
          },
        ]
      : []),
  ];

  const bar = (
    <section
      aria-label={t('projects.production.selected', { count: items.length })}
      className={cx(
        'flex w-full flex-col gap-3',
        !(phone && slot) &&
          'sticky bottom-2 z-20 rounded-xl bg-primary p-3 shadow-lg ring-1 ring-primary',
      )}
      data-ui
    >
      <div className="flex flex-wrap items-center gap-x-4 gap-y-2">
        <p className="font-semibold text-primary text-sm" aria-live="polite">
          {t('projects.production.selected', { count: items.length })}
        </p>
        <Button color="link-gray" size="sm" onPress={clear}>
          {t('ui.table.clearSelection')}
        </Button>
        {rights.task && holdsOptions && (
          <CheckboxField
            label={t('projects.production.withOptions')}
            checked={withOptions}
            onChange={setWithOptions}
          />
        )}
        <span className="ml-auto">
          <RowActionsMenu actions={more} label={t('projects.production.moreActions')} />
        </span>
      </div>
      {rights.task && (
        <div className="flex items-center gap-2">
          <Button
            size="md"
            className="max-sm:min-h-12 max-sm:flex-1 max-[22.5rem]:px-2"
            isLoading={isSaving}
            showTextWhileLoading
            onPress={() => void apply('done')}
          >
            {t('projects.production.bulk.done')}
          </Button>
          <Button
            size="md"
            color="secondary"
            className="max-sm:min-h-12 max-sm:flex-1 max-[22.5rem]:px-2"
            isDisabled={isSaving}
            onPress={() => void apply('in_progress')}
          >
            {t('projects.production.bulk.start')}
          </Button>
          <Button
            size="md"
            color="secondary"
            className="max-sm:min-h-12 max-sm:flex-1 max-[22.5rem]:px-2"
            isDisabled={isSaving}
            onPress={() => status.open()}
          >
            {t('projects.production.bulk.wait')}
          </Button>
        </div>
      )}
    </section>
  );
  return phone && slot ? createPortal(bar, slot) : bar;
}
