import { Button } from '@ui/base/buttons/button';
import { cx } from '@ui/utils/cx';
import { ArrowDown, ArrowUp, DotsGrid, Plus, XClose } from '@untitledui/icons';
import { useId } from 'react';
import {
  Button as AriaButton,
  DropIndicator,
  GridList,
  GridListItem,
  useDragAndDrop,
} from 'react-aria-components';
import { useTranslation } from 'react-i18next';
import type { ProjectModule } from '../../api/projectTypes';
import { moveAt } from './modules';

export interface ModulesFieldProps {
  value: readonly ProjectModule[];
  onChange: (modules: ProjectModule[]) => void;
  /** Modules that may be shown. */
  available: readonly ProjectModule[];
  hint?: string;
}

/** Modules of a project in their order: drag them, or use the arrows; the others can be added. */
export function ModulesField({ value, onChange, available, hint }: ModulesFieldProps) {
  const { t } = useTranslation();
  const labelId = useId();
  const name = (m: ProjectModule) => t(`projects.tabs.${m}`);
  const { dragAndDropHooks } = useDragAndDrop({
    getItems: (keys) => [...keys].map((key) => ({ 'text/plain': name(key as ProjectModule) })),
    onReorder: ({ keys, target }) => {
      const moved = value.filter((m) => keys.has(m));
      const rest = value.filter((m) => !keys.has(m));
      const at = rest.indexOf(target.key as ProjectModule);
      if (at < 0) return;
      onChange(rest.toSpliced(target.dropPosition === 'before' ? at : at + 1, 0, ...moved));
    },
    renderDropIndicator: (target) => (
      <DropIndicator
        target={target}
        className={({ isDropTarget }) =>
          cx('-my-px h-0.5 rounded-full', isDropTarget && 'bg-current text-primary')
        }
      />
    ),
  });
  const others = available.filter((m) => !value.includes(m));
  return (
    <div className="relative flex flex-col gap-2">
      <p id={labelId} className="font-medium text-secondary text-sm">
        {t('projects.modules.title')}
      </p>
      <GridList
        aria-labelledby={labelId}
        dragAndDropHooks={dragAndDropHooks}
        renderEmptyState={() => (
          <p className="p-3 text-sm text-tertiary">{t('projects.modules.none')}</p>
        )}
        className="flex flex-col gap-0.5 rounded-xl p-1.5 outline-focus-ring ring-1 ring-secondary"
      >
        {value.map((m, i) => (
          <GridListItem
            key={m}
            id={m}
            textValue={name(m)}
            className="flex min-h-11 items-center gap-2 rounded-lg px-1.5 text-primary text-sm dragging:opacity-50 outline-focus-ring hover:bg-secondary focus-visible:outline-2"
          >
            <AriaButton
              slot="drag"
              className="touch-target relative flex size-8 cursor-grab items-center justify-center rounded-md text-fg-quaternary outline-focus-ring focus-visible:outline-2"
            >
              <DotsGrid className="size-4" aria-hidden="true" />
            </AriaButton>
            <span className="min-w-0 flex-1 truncate font-medium">{name(m)}</span>
            <Button
              color="tertiary"
              size="xs"
              iconLeading={ArrowUp}
              aria-label={t('projects.modules.up', { name: name(m) })}
              isDisabled={i === 0}
              onPress={() => onChange(moveAt(value, i, i - 1))}
            />
            <Button
              color="tertiary"
              size="xs"
              iconLeading={ArrowDown}
              aria-label={t('projects.modules.down', { name: name(m) })}
              isDisabled={i === value.length - 1}
              onPress={() => onChange(moveAt(value, i, i + 1))}
            />
            <Button
              color="tertiary"
              size="xs"
              iconLeading={XClose}
              aria-label={t('projects.modules.remove', { name: name(m) })}
              onPress={() => onChange(value.filter((x) => x !== m))}
            />
          </GridListItem>
        ))}
      </GridList>
      {others.length > 0 && (
        <fieldset className="flex flex-wrap items-center gap-2">
          <legend className="sr-only">{t('projects.modules.add')}</legend>
          {others.map((m) => (
            <Button
              key={m}
              color="secondary"
              size="sm"
              iconLeading={Plus}
              aria-label={t('projects.modules.addOne', { name: name(m) })}
              onPress={() => onChange([...value, m])}
            >
              {name(m)}
            </Button>
          ))}
        </fieldset>
      )}
      <p className="text-sm text-tertiary">{hint ?? t('projects.modules.hint')}</p>
    </div>
  );
}
