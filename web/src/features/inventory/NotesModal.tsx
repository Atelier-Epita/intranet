import type { QueryKey } from '@tanstack/react-query';
import { useState } from 'react';
import { FormModal } from '../../components/form/FormModal';
import { TextAreaField } from '../../components/form/fields';
import { useFormSave } from '../../components/form/useFormSave';

interface NotesModalProps {
  /** Title and submit button. */
  title: string;
  description: string;
  /** Label of the notes field. */
  label: string;
  save: (notes: string) => Promise<unknown>;
  invalidate: QueryKey;
  success: string;
  onClose: () => void;
}

/** Optional notes closing an issue or a maintenance task. */
export function NotesModal(props: NotesModalProps) {
  const { title, description, label, save, invalidate, success, onClose } = props;
  const [notes, setNotes] = useState('');
  const { modal } = useFormSave({
    validate: () => ({ input: notes.trim() }),
    save,
    invalidate: [invalidate],
    success,
    onSaved: onClose,
  });
  return (
    <FormModal
      {...modal}
      onClose={onClose}
      title={title}
      description={description}
      submitLabel={title}
      size="sm"
    >
      <TextAreaField label={label} maxLength={4000} rows={4} value={notes} onChange={setNotes} />
    </FormModal>
  );
}
