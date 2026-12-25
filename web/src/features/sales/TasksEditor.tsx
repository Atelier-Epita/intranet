import { useTranslation } from 'react-i18next';
import { TASK_MODES, type TaskMode } from '../../api/salesTypes';
import type { FieldErrors } from '../../components/form/errors';
import { SelectField, TextAreaField, TextInput } from '../../components/form/fields';
import type { TaskValues } from './optionForm';
import { AddButton, RemoveButton, rowEditor } from './rows';

/** Rows of production task templates; error keys are `tasks[i].name`. */
export function TasksEditor({
  tasks,
  onChange,
  errors,
}: {
  tasks: TaskValues[];
  onChange: (tasks: TaskValues[]) => void;
  errors: FieldErrors;
}) {
  const { t } = useTranslation();
  const rows = rowEditor(tasks, onChange);
  return (
    <>
      {tasks.map((task, i) => {
        const at = `tasks[${i}].`;
        const n = i + 1;
        return (
          // biome-ignore lint/suspicious/noArrayIndexKey: rows have no identity before saving
          <div key={i} className="bg-secondary flex flex-col gap-3 rounded-lg p-3">
            <div className="flex flex-wrap items-end gap-3">
              <TextInput
                className="min-w-48 flex-[2]"
                label={t('sales.products.taskName', { n })}
                value={task.name}
                maxLength={200}
                error={errors[`${at}name`]}
                onChange={(name) => rows.update(i, { name })}
              />
              <SelectField
                className="min-w-40 flex-1"
                label={t('sales.products.taskMode')}
                value={task.mode}
                onChange={(mode) => rows.update(i, { mode: mode as TaskMode })}
                options={TASK_MODES.map((m) => ({ id: m, label: t(`sales.taskModes.${m}`) }))}
              />
              <RemoveButton
                label={t('sales.products.removeTask', { n })}
                onPress={() => rows.remove(i)}
              />
            </div>
            <TextAreaField
              label={t('sales.products.taskDescription')}
              rows={2}
              value={task.description}
              onChange={(description) => rows.update(i, { description })}
            />
          </div>
        );
      })}
      <AddButton
        label={t('sales.products.addTask')}
        isDisabled={tasks.length >= 20}
        onPress={() => rows.add({ name: '', mode: 'per_order', description: '' })}
      />
    </>
  );
}
