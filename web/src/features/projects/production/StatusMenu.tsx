import { Dropdown } from '@ui/base/dropdown/dropdown';
import { cx } from '@ui/utils/cx';
import { CheckCircle, ChevronDown } from '@untitledui/icons';
import { Button as AriaButton } from 'react-aria-components';
import { useTranslation } from 'react-i18next';
import { type ProductionItem, WAITING_REASONS } from '../../../api/projectProductionTypes';
import { StatusBadge } from '../../../components/StatusBadge';
import { ITEM_TONES, isLive, itemTitle, optionProgress, type StatusChoice } from './items';
import { useProductionDialog, useProductionState } from './ProductionContext';
import { ItemStatusBadge, useStatusLabel } from './productionUi';

interface Entry {
  id: string;
  label: string;
  choice?: StatusChoice;
}

/** Statuses offered for an item; "with a note" opens the form. */
function useEntries(item: ProductionItem): Entry[] {
  const { t } = useTranslation();
  const options = optionProgress(item);
  const open = options.done < options.total;
  const plain = (['todo', 'in_progress', 'done'] as const).map((status) => ({
    id: status,
    label: t(`projects.production.statuses.${status}`),
    choice: { status, include_options: false },
  }));
  return [
    ...plain,
    ...(open
      ? [
          {
            id: 'done-all',
            label: t('projects.production.doneWithOptions'),
            choice: { status: 'done' as const, include_options: true },
          },
        ]
      : []),
    ...WAITING_REASONS.filter((r) => r !== 'other').map((reason) => ({
      id: `waiting-${reason}`,
      label: t(`projects.production.waitingFor.${reason}`),
      choice: { status: 'waiting' as const, waiting_reason: reason, include_options: false },
    })),
    { id: 'other', label: t('projects.production.waitingOther') },
  ];
}

/** Status of an item: a menu to change it, and one press to finish it. A badge without the right. */
export function StatusControl({ item, canChange }: { item: ProductionItem; canChange: boolean }) {
  const { t } = useTranslation();
  const label = useStatusLabel();
  const { pending, setStatus } = useProductionState();
  const dialog = useProductionDialog('production-status');
  const entries = useEntries(item);
  const asked = pending.get(item.id);
  const status = asked ?? item.status;
  if (!canChange || !isLive(item) || !item.capabilities.update_task) {
    return <ItemStatusBadge item={item} />;
  }
  const name = itemTitle(item);
  const apply = (choice: StatusChoice) =>
    void setStatus({ project: item.project_id, input: { item_ids: [item.id], ...choice } });

  return (
    <span
      className="flex max-w-full flex-wrap items-center gap-x-1"
      aria-busy={asked !== undefined}
    >
      <Dropdown.Root>
        <AriaButton
          aria-label={t('projects.production.statusOf', { name, status: label(status) })}
          className="touch-target relative flex min-h-8 cursor-pointer items-center gap-1 rounded-full pr-1 outline-focus-ring hover:bg-secondary focus-visible:outline-2"
        >
          <StatusBadge
            tone={ITEM_TONES[status]}
            className={cx(asked !== undefined && 'animate-pulse')}
          >
            {label(status, asked ? undefined : item.waiting_reason)}
          </StatusBadge>
          <ChevronDown className="size-4 text-fg-quaternary" aria-hidden="true" />
        </AriaButton>
        <Dropdown.Popover
          className="w-max min-w-56 max-w-[calc(100vw-2rem)]"
          placement="bottom end"
        >
          <Dropdown.Menu
            aria-label={t('projects.production.changeStatus')}
            disabledKeys={item.status === 'waiting' ? [] : [item.status]}
            onAction={(key) => {
              const entry = entries.find((e) => e.id === key);
              if (entry?.choice) apply(entry.choice);
              else dialog.open({ on: `item:${item.id}` });
            }}
          >
            {entries.map((e) => (
              <Dropdown.Item key={e.id} id={e.id} label={e.label} textValue={e.label} />
            ))}
          </Dropdown.Menu>
        </Dropdown.Popover>
      </Dropdown.Root>
      <AriaButton
        aria-label={t('projects.production.finish', { name })}
        isDisabled={status === 'done'}
        onPress={() => apply({ status: 'done', include_options: false })}
        className={cx(
          'touch-target relative flex size-9 shrink-0 items-center justify-center rounded-full outline-focus-ring focus-visible:outline-2',
          status === 'done'
            ? 'text-fg-success-primary'
            : 'cursor-pointer text-fg-quaternary hover:bg-success-primary hover:text-fg-success-primary',
        )}
      >
        <CheckCircle className="size-6" aria-hidden="true" />
      </AriaButton>
    </span>
  );
}
