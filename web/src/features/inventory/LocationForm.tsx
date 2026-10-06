import { useMutation, useQueryClient } from '@tanstack/react-query';
import { type FormEvent, useId, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { createLocation, updateLocation } from '../../api/inventoryOps';
import type { Location } from '../../api/inventoryTypes';
import { ProblemAlert } from '../../app/ProblemAlert';
import { inventoryKeys, useLocationTypes } from './queries';

export interface LocationFormProps {
  site: string;
  /** Parent of a new node ('' for a root node). */
  parent: string;
  /** Existing node to rename / retype. */
  location?: Location;
  onDone?: () => void;
}

/** Creates a node under `parent` or edits `location` (name, type, description). */
export function LocationForm({ site, parent, location, onDone }: LocationFormProps) {
  const { t } = useTranslation();
  const client = useQueryClient();
  const types = useLocationTypes(site);
  const id = useId();
  const [name, setName] = useState(location?.name ?? '');
  const [type, setType] = useState(location?.type ?? '');
  const [description, setDescription] = useState(location?.description ?? '');
  const mutation = useMutation({
    mutationFn: (nodeType: string) =>
      location
        ? updateLocation(location.id, { name: name.trim(), type: nodeType, description })
        : createLocation({
            site_id: site,
            parent_id: parent || undefined,
            type: nodeType,
            name: name.trim(),
            description: description || undefined,
          }),
    onSuccess: () => {
      setName('');
      setDescription('');
      void client.invalidateQueries({ queryKey: inventoryKeys.locations() });
      onDone?.();
    },
  });
  const invalidName = name.includes('/');
  const chosenType = type || types.data?.[0]?.key || '';

  function onSubmit(e: FormEvent) {
    e.preventDefault();
    if (name.trim() && !invalidName && chosenType) mutation.mutate(chosenType);
  }

  return (
    <form className="toolbar" onSubmit={onSubmit}>
      <div className="field">
        <label htmlFor={`${id}-name`}>{t('inventory.locations.name')}</label>
        <input
          id={`${id}-name`}
          className="input"
          required
          maxLength={100}
          value={name}
          aria-invalid={invalidName || undefined}
          aria-describedby={invalidName ? `${id}-name-error` : undefined}
          onChange={(e) => setName(e.target.value)}
        />
        {invalidName && (
          <span id={`${id}-name-error`} className="field-error">
            {t('inventory.locations.noSlash')}
          </span>
        )}
      </div>
      <div className="field">
        <label htmlFor={`${id}-type`}>{t('inventory.locations.type')}</label>
        <select
          id={`${id}-type`}
          className="input"
          value={chosenType}
          onChange={(e) => setType(e.target.value)}
        >
          {types.data?.map((ty) => (
            <option key={ty.key} value={ty.key}>
              {ty.name}
            </option>
          ))}
        </select>
      </div>
      <div className="field">
        <label htmlFor={`${id}-desc`}>{t('inventory.fields.description')}</label>
        <input
          id={`${id}-desc`}
          className="input"
          value={description}
          onChange={(e) => setDescription(e.target.value)}
        />
      </div>
      <button type="submit" className="button" disabled={mutation.isPending}>
        {location ? t('common.save') : t('inventory.locations.add')}
      </button>
      {mutation.isError && <ProblemAlert error={mutation.error} />}
    </form>
  );
}
