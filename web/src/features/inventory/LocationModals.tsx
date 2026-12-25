import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import { createLocation, moveLocation, updateLocation } from '../../api/inventoryOps';
import type { Location } from '../../api/inventoryTypes';
import { FormModal } from '../../components/form/FormModal';
import { SelectField, TextInput } from '../../components/form/fields';
import { useFormSave } from '../../components/form/useFormSave';
import { LocationSelect } from './LocationSelect';
import { inventoryKeys, useLocationTypes } from './queries';

interface LocationFormModalProps {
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
  const types = useLocationTypes(site);
  const [name, setName] = useState(location?.name ?? '');
  const [type, setType] = useState(location?.type ?? '');
  const [description, setDescription] = useState(location?.description ?? '');
  const chosenType = type || types.data?.[0]?.key || '';
  const { errors, modal } = useFormSave({
    validate: () => {
      let code = name.includes('/') ? 'no_slash' : undefined;
      if (!name.trim()) code = 'required';
      const input = { name: name.trim(), type: chosenType, description };
      return { input: chosenType ? input : undefined, errors: { name: code } };
    },
    save: (input) =>
      location
        ? updateLocation(location.id, input)
        : createLocation({
            ...input,
            site_id: site,
            parent_id: parent?.id,
            description: description.trim() || undefined,
          }),
    invalidate: [inventoryKeys.locations()],
    success: location ? undefined : t('inventory.locations.created'),
    onSaved: onClose,
  });

  let title = t('inventory.locations.addRoot');
  if (location) title = t('inventory.locations.editTitle');
  else if (parent) title = t('inventory.locations.addIn', { name: parent.name });
  return (
    <FormModal
      {...modal}
      onClose={onClose}
      title={title}
      submitLabel={location ? t('common.save') : t('inventory.locations.add')}
    >
      <TextInput
        label={t('inventory.locations.name')}
        isRequired
        maxLength={100}
        value={name}
        error={errors.name === 'no_slash' ? undefined : errors.name}
        onChange={setName}
      />
      {errors.name === 'no_slash' && (
        <p role="alert" className="text-error-primary -mt-2 text-sm">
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
  const [target, setTarget] = useState('');
  const { modal } = useFormSave({
    validate: () => ({ input: target }),
    save: (parentId) => moveLocation(node.id, parentId),
    invalidate: [inventoryKeys.locations()],
    success: t('inventory.locations.moved', { name: node.name }),
    onSaved: onClose,
  });
  return (
    <FormModal
      {...modal}
      onClose={onClose}
      title={t('inventory.locations.moveTitle', { name: node.name })}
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
