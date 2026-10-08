import { Button } from '@ui/base/buttons/button';
import { Plus } from '@untitledui/icons';
import { type ReactNode, useState } from 'react';
import { useTranslation } from 'react-i18next';
import type { RowAction } from '../../components/data-table/DataTable';
import { mergeFieldErrors } from '../../components/form/errors';
import { FormModal } from '../../components/form/FormModal';
import { useConfirm } from '../../components/overlay/ConfirmDialog';
import { toast } from '../../components/toast';
import { type SubApi, useSubSave } from './useSubList';

export interface SubFormModalProps<V, I, T> {
  projectId: string;
  /** Sub-collection key (cache invalidation). */
  kind: string;
  api: SubApi<T, I>;
  /** Item being edited; undefined to create one. */
  itemId?: string;
  title: string;
  initial: V;
  /** Client validation: the input to send, or the field error codes. */
  validate: (values: V) => { input?: I; errors: Record<string, string> };
  onClose: () => void;
  children: (
    values: V,
    set: (patch: Partial<V>) => void,
    errors: Record<string, string>,
  ) => ReactNode;
}

/** Create / edit form of a project sub-collection item (need, product, cost) in a modal. */
export function SubFormModal<V, I, T>({
  projectId,
  kind,
  api,
  itemId,
  title,
  initial,
  validate,
  onClose,
  children,
}: SubFormModalProps<V, I, T>) {
  const { t } = useTranslation();
  const [values, setValues] = useState(initial);
  const [errors, setErrors] = useState<Record<string, string>>({});
  const save = useSubSave(projectId, kind, api);

  function submit() {
    const { input, errors: found } = validate(values);
    setErrors(found);
    if (!input) return;
    save.mutate(
      { id: itemId, input },
      {
        onSuccess: () => {
          toast.success(t('common.saved'));
          onClose();
        },
      },
    );
  }

  return (
    <FormModal
      isOpen
      onOpenChange={(open) => !open && onClose()}
      title={title}
      onSubmit={submit}
      isSubmitting={save.isPending}
      error={save.error}
    >
      {children(
        values,
        (patch) => setValues({ ...values, ...patch }),
        mergeFieldErrors(errors, save.error),
      )}
    </FormModal>
  );
}

export interface SectionHeaderProps {
  title: string;
  titleId: string;
  /** Label of the add button; hidden when undefined. */
  addLabel?: string;
  onAdd?: () => void;
  children?: ReactNode;
}

/** Heading of a tab section with an optional "add" button. */
export function SectionHeader({ title, titleId, addLabel, onAdd, children }: SectionHeaderProps) {
  return (
    <div className="mb-3 flex flex-wrap items-center justify-between gap-3">
      <h3 id={titleId} className="font-semibold text-md text-primary">
        {title}
      </h3>
      <div className="flex flex-wrap items-center gap-2">
        {children}
        {addLabel && onAdd && (
          <Button color="secondary" size="sm" iconLeading={Plus} onPress={onAdd}>
            {addLabel}
          </Button>
        )}
      </div>
    </div>
  );
}

/** "Edit" and confirmed "Remove" row actions of a sub-collection table. */
export function useEditRemoveActions() {
  const { t } = useTranslation();
  const confirm = useConfirm();
  return (name: string, onEdit: () => void, onRemove: () => void): RowAction[] => [
    { id: 'edit', label: t('common.edit'), onAction: onEdit },
    {
      id: 'remove',
      label: t('common.remove'),
      destructive: true,
      onAction: async () => {
        const ok = await confirm({
          title: t('projects.removeConfirm', { name }),
          confirmLabel: t('common.remove'),
          destructive: true,
        });
        if (ok) onRemove();
      },
    },
  ];
}
