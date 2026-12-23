import { Button } from '@ui/base/buttons/button';
import { type FormEvent, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { addItemTask } from '../../../api/projectProduction';
import type { ProductionItem } from '../../../api/projectProductionTypes';
import { useSession } from '../../../app/SessionContext';
import { TextAreaField, TextInput } from '../../../components/form/fields';
import { useFormSave } from '../../../components/form/useFormSave';
import { ActionRow, PanelSection } from '../../../components/PanelSection';
import { Permissions as P } from '../../../lib/permissions';
import { MemberPicker } from '../../devices/pickers';
import { ProductionProblem } from './productionUi';
import { TaskList } from './TaskList';

interface Props {
  item: ProductionItem;
  canChange: boolean;
  onChanged: () => Promise<unknown>;
}

/** Tasks of an item, and how to add one. */
export function ItemTasks({ item, canChange, onChanged }: Props) {
  const { t } = useTranslation();
  const [adding, setAdding] = useState(false);
  return (
    <PanelSection
      title={t('projects.production.tasks')}
      actions={
        canChange &&
        !adding && (
          <Button color="secondary" size="sm" onPress={() => setAdding(true)}>
            {t('projects.production.addTask.open')}
          </Button>
        )
      }
    >
      {item.tasks.length === 0 && !adding && (
        <p className="text-sm text-tertiary">{t('projects.production.noTasks')}</p>
      )}
      <TaskList
        tasks={item.tasks}
        canChange={canChange}
        cascade={item.kind === 'group'}
        onChanged={onChanged}
      />
      {adding && canChange && (
        <AddTask item={item} onChanged={onChanged} onClose={() => setAdding(false)} />
      )}
    </PanelSection>
  );
}

function AddTask({ item, onChanged, onClose }: Omit<Props, 'canChange'> & { onClose: () => void }) {
  const { t } = useTranslation();
  const { can } = useSession();
  const [name, setName] = useState('');
  const [text, setText] = useState('');
  const [assignee, setAssignee] = useState('');
  const form = useFormSave({
    validate: () => ({
      input: {
        name: name.trim(),
        text: text.trim() || undefined,
        assignee_id: assignee || undefined,
      },
      errors: { name: name.trim() ? undefined : 'required' },
    }),
    save: (input) => addItemTask(item.id, input),
    success: null,
    onSaved: () => {
      onClose();
      void onChanged();
    },
  });
  function submit(e: FormEvent) {
    e.preventDefault();
    form.modal.onSubmit();
  }
  return (
    <form
      noValidate
      onSubmit={submit}
      className="flex flex-col gap-3 rounded-lg border border-secondary p-3"
    >
      <TextInput
        label={t('projects.production.addTask.name')}
        value={name}
        onChange={setName}
        error={form.errors.name}
        isRequired
        autoFocus
        maxLength={120}
      />
      <TextAreaField
        label={t('projects.production.addTask.text')}
        value={text}
        onChange={setText}
        rows={2}
      />
      {can(P.membersRead) && (
        <MemberPicker
          label={t('projects.production.addTask.assignee')}
          value={assignee}
          onChange={setAssignee}
        />
      )}
      {form.modal.error ? <ProductionProblem error={form.modal.error} /> : null}
      <ActionRow>
        <Button type="submit" size="sm" isLoading={form.modal.isSubmitting}>
          {t('projects.production.addTask.save')}
        </Button>
        <Button color="secondary" size="sm" onPress={onClose}>
          {t('ui.form.cancel')}
        </Button>
      </ActionRow>
    </form>
  );
}
