import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import { createItemGroup, printOrderLabels } from '../../api/salesProduction';
import { FormModal } from '../../components/form/FormModal';
import { SelectField, TextInput } from '../../components/form/fields';
import { useFormSave } from '../../components/form/useFormSave';

const LABEL_FORMATS = ['mini', 'small', 'medium', 'large'] as const;

interface Props {
  order: string;
  itemIds: string[];
  onClose: () => void;
  onDone: () => void;
}

/** Name of a new group made of the selected items. */
export function GroupModal({ order, itemIds, onClose, onDone }: Props) {
  const { t } = useTranslation();
  const [name, setName] = useState('');
  const form = useFormSave({
    validate: () => ({
      input: name.trim(),
      errors: { name: name.trim() ? undefined : 'required' },
    }),
    save: (input) => createItemGroup(order, input, itemIds),
    success: t('sales.production.grouped'),
    onSaved: () => {
      onDone();
      onClose();
    },
  });
  return (
    <FormModal
      onClose={onClose}
      title={t('sales.production.group')}
      description={t('sales.production.groupHint', { count: itemIds.length })}
      submitLabel={t('sales.production.group')}
      {...form.modal}
    >
      <TextInput
        label={t('sales.production.groupName')}
        value={name}
        onChange={setName}
        error={form.errors.name}
        isRequired
        maxLength={120}
      />
    </FormModal>
  );
}

/** Label printing of the selected items, or of the groups and loose units when none is selected. */
export function PrintModal({ order, itemIds, onClose, onDone }: Props) {
  const { t } = useTranslation();
  const [template, setTemplate] = useState('medium');
  const [copies, setCopies] = useState('1');
  const count = Math.min(50, Math.max(1, Math.trunc(Number(copies)) || 1));
  const form = useFormSave({
    validate: () => ({ input: { item_ids: itemIds, template, copies: count } }),
    save: (input) => printOrderLabels(order, input),
    success: t('sales.production.printQueued'),
    onSaved: () => {
      onDone();
      onClose();
    },
  });
  return (
    <FormModal
      onClose={onClose}
      title={t('sales.production.print')}
      description={t(
        itemIds.length ? 'sales.production.printSelected' : 'sales.production.printDefault',
        { count: itemIds.length },
      )}
      submitLabel={t('sales.production.print')}
      {...form.modal}
    >
      <SelectField
        label={t('sales.production.format')}
        value={template}
        onChange={setTemplate}
        options={LABEL_FORMATS.map((f) => ({ id: f, label: t(`sales.production.formats.${f}`) }))}
      />
      <TextInput
        label={t('sales.production.copies')}
        type="number"
        value={copies}
        onChange={setCopies}
      />
    </FormModal>
  );
}
