import { useState } from 'react';
import { Radio, RadioGroup } from 'react-aria-components';
import { useTranslation } from 'react-i18next';
import {
  type ItemStatusInput,
  type ProductionLine,
  WAITING_REASONS,
  type WaitingReason,
} from '../../../api/projectProductionTypes';
import { FormModal } from '../../../components/form/FormModal';
import { CheckboxField, SelectField, TextAreaField } from '../../../components/form/fields';
import { itemTitle, optionProgress, SETTABLE, type SettableStatus } from './items';
import { useProductionState } from './ProductionContext';
import type { DialogContext } from './ProductionDialogs';

interface Props extends DialogContext {
  project: string;
  lines: readonly ProductionLine[];
}

/** Status given to an item, a whole line or the selection, with what it waits for. */
export function StatusModal({ project, lines, target, item, onClose }: Props) {
  const { t } = useTranslation();
  const { selected, clear, setStatus, isSaving } = useProductionState();
  const items = item ? [item] : target.kind === 'selection' ? [...selected.values()] : [];
  const line = target.kind === 'line' ? lines.find((l) => l.line_id === target.id) : undefined;
  const holdsOptions = line
    ? lines.some((l) => l.parent_line_id === line.line_id && l.kind === 'option')
    : items.some((i) => i.kind === 'group' || optionProgress(i).total > 0);
  const [status, setChosen] = useState<SettableStatus>(line ? 'done' : 'waiting');
  const [reason, setReason] = useState<WaitingReason>(item?.waiting_reason ?? 'delivery');
  const [note, setNote] = useState(item?.waiting_note ?? '');
  const [withOptions, setWithOptions] = useState(false);
  if (!line && items.length === 0) return null;

  async function submit() {
    const input: ItemStatusInput = {
      ...(line ? { line_id: line.line_id } : { item_ids: items.map((i) => i.id) }),
      status,
      include_options: holdsOptions && withOptions,
      ...(status === 'waiting' && {
        waiting_reason: reason,
        waiting_note: note.trim() || undefined,
      }),
    };
    if (!(await setStatus({ project, input }))) return;
    if (target.kind === 'selection') clear();
    onClose();
  }

  let about = item ? `${itemTitle(item)} · ${item.code}` : undefined;
  if (line)
    about = t('projects.production.status.line', { name: line.name, count: line.counts.total });
  return (
    <FormModal
      onClose={onClose}
      title={t('projects.production.status.title')}
      description={about ?? t('projects.production.selected', { count: items.length })}
      submitLabel={t('projects.production.status.apply')}
      onSubmit={() => void submit()}
      isSubmitting={isSaving}
    >
      <RadioGroup
        aria-label={t('projects.production.status.title')}
        value={status}
        onChange={(value) => setChosen(value as SettableStatus)}
        className="grid grid-cols-2 gap-2 sm:grid-cols-4"
      >
        {SETTABLE.map((s) => (
          <Radio
            key={s}
            value={s}
            className="selected:bg-brand-primary selected:text-primary text-secondary ring-primary selected:ring-2 selected:ring-brand focus-visible:outline-focus-ring relative flex min-h-12 cursor-pointer items-center justify-center rounded-lg px-2 text-center text-sm font-semibold ring-1 ring-inset focus-visible:outline-2 focus-visible:outline-offset-2"
          >
            {t(`projects.production.statuses.${s}`)}
          </Radio>
        ))}
      </RadioGroup>
      {status === 'waiting' && (
        <>
          <SelectField
            label={t('projects.production.status.reason')}
            value={reason}
            onChange={(r) => setReason(r as WaitingReason)}
            options={WAITING_REASONS.map((r) => ({
              id: r,
              label: t(`projects.production.status.reasons.${r}`),
            }))}
          />
          <TextAreaField
            label={t('projects.production.status.note')}
            hint={t('projects.production.status.noteHint')}
            value={note}
            onChange={setNote}
            maxLength={500}
            rows={3}
          />
        </>
      )}
      {holdsOptions && (
        <CheckboxField
          label={t('projects.production.withOptions')}
          hint={t('projects.production.withOptionsHint')}
          checked={withOptions}
          onChange={setWithOptions}
        />
      )}
      {(line || items.length > 1) && status === 'todo' && (
        <p className="text-warning-primary text-sm">
          {t('projects.production.status.todoWarning')}
        </p>
      )}
    </FormModal>
  );
}
