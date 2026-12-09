import { useMutation } from '@tanstack/react-query';
import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import { createItemGroup, printOrderLabels } from '../../api/salesProduction';
import { FormModal } from '../../components/form/FormModal';
import { SelectField, TextInput } from '../../components/form/fields';
import { toast } from '../../components/toast';
import { LABEL_FORMATS } from './productionUi';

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
  const [error, setError] = useState('');
  const create = useMutation({
    mutationFn: () => createItemGroup(order, name.trim(), itemIds),
    onSuccess: () => {
      toast.success(t('sales.production.grouped'));
      onDone();
      onClose();
    },
  });
  return (
    <FormModal
      isOpen
      onOpenChange={(o) => !o && onClose()}
      title={t('sales.production.group')}
      description={t('sales.production.groupHint', { count: itemIds.length })}
      submitLabel={t('sales.production.group')}
      isSubmitting={create.isPending}
      error={create.error}
      onSubmit={() => {
        if (!name.trim()) return setError(t('sales.production.nameRequired'));
        setError('');
        create.mutate();
      }}
    >
      <TextInput
        label={t('sales.production.groupName')}
        value={name}
        onChange={setName}
        error={error || undefined}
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
  const print = useMutation({
    mutationFn: () => printOrderLabels(order, { item_ids: itemIds, template, copies: count }),
    onSuccess: () => {
      toast.success(t('sales.production.printQueued'));
      onDone();
      onClose();
    },
  });
  return (
    <FormModal
      isOpen
      onOpenChange={(o) => !o && onClose()}
      title={t('sales.production.print')}
      description={t(
        itemIds.length ? 'sales.production.printSelected' : 'sales.production.printDefault',
        {
          count: itemIds.length,
        },
      )}
      submitLabel={t('sales.production.print')}
      isSubmitting={print.isPending}
      error={print.error}
      onSubmit={() => print.mutate()}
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
