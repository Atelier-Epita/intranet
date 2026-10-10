import { useMutation, useQueryClient } from '@tanstack/react-query';
import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import { createLocation, moveLocation, updateLocation } from '../../api/inventoryOps';
import type { Location } from '../../api/inventoryTypes';
import { FormModal } from '../../components/form/FormModal';
import { SelectField, TextInput } from '../../components/form/fields';
import { toast } from '../../components/toast';
import { LocationSelect } from './LocationSelect';
import { inventoryKeys, useLocationTypes } from './queries';

export interface LocationFormModalProps {
  site: string;
  /** Parent of a new node ('' for a root node). */
  parent?: Location;
  /** Existing node to rename / retype. */
  location?: Location;
  onClose: () => void;
}

/** Creates a node under `parent` (or at the root) or edits `location`. */
export function LocationFormModal({ site, parent, location, onClose }: LocationFormModalProps) {
  const { t } = useTranslation();
  const client = useQueryClient();
  const types = useLocationTypes(site);
  const [name, setName] = useState(location?.name ?? '');
  const [type, setType] = useState(location?.type ?? '');
  const [description, setDescription] = useState(location?.description ?? '');
  const [nameError, setNameError] = useState<string>();
  const chosenType = type || types.data?.[0]?.key || '';
  const mutation = useMutation({
    mutationFn: () =>
      location
        ? updateLocation(location.id, { name: name.trim(), type: chosenType, description })
        : createLocation({
            site_id: site,
            parent_id: parent?.id,
            type: chosenType,
            name: name.trim(),
            description: description.trim() || undefined,
          }),
    onSuccess: () => {
      void client.invalidateQueries({ queryKey: inventoryKeys.locations() });
      toast.success(location ? t('common.saved') : t('inventory.locations.created'));
      onClose();
    },
  });

  function submit() {
    let code: string | undefined;
    if (!name.trim()) code = 'required';
    else if (name.includes('/')) code = 'no_slash';
    setNameError(code);
    if (!code && chosenType) mutation.mutate();
  }

  let title = t('inventory.locations.addRoot');
  if (location) title = t('inventory.locations.editTitle');
  else if (parent) title = t('inventory.locations.addIn', { name: parent.name });
  return (
    <FormModal
      isOpen
      onOpenChange={(open) => !open && onClose()}
      title={title}
      onSubmit={submit}
      isSubmitting={mutation.isPending}
      error={mutation.error}
      submitLabel={location ? t('common.save') : t('inventory.locations.add')}
    >
      <TextInput
        label={t('inventory.locations.name')}
        isRequired
        maxLength={100}
        value={name}
        error={nameError === 'required' ? 'required' : undefined}
        onChange={setName}
      />
      {nameError === 'no_slash' && (
        <p role="alert" className="-mt-2 text-error-primary text-sm">
          {t('inventory.locations.noSlash')}
        </p>
      )}
      <SelectField
        label={t('inventory.locations.type')}
        isRequired
        options={(types.data ?? []).map((ty) => ({ id: ty.key, label: ty.name }))}
        value={chosenType}
        onChange={setType}
      />
      <TextInput
        label={t('inventory.fields.description')}
        value={description}
        onChange={setDescription}
      />
    </FormModal>
  );
}

/** Re-parents a node with its subtree (empty parent = root). */
export function LocationMoveModal({ node, onClose }: { node: Location; onClose: () => void }) {
  const { t } = useTranslation();
  const client = useQueryClient();
  const [target, setTarget] = useState('');
  const mutation = useMutation({
    mutationFn: () => moveLocation(node.id, target),
    onSuccess: () => {
      void client.invalidateQueries({ queryKey: inventoryKeys.locations() });
      toast.success(t('inventory.locations.moved', { name: node.name }));
      onClose();
    },
  });
  return (
    <FormModal
      isOpen
      onOpenChange={(open) => !open && onClose()}
      title={t('inventory.locations.moveTitle', { name: node.name })}
      onSubmit={() => mutation.mutate()}
      isSubmitting={mutation.isPending}
      error={mutation.error}
      submitLabel={t('inventory.locations.moveApply')}
    >
      <LocationSelect
        site={node.site_id}
        value=""
        exclude={node.id}
        label={t('inventory.locations.newParent')}
        onChange={setTarget}
      />
    </FormModal>
  );
}
