import { useQuery } from '@tanstack/react-query';
import { ButtonUtility } from '@ui/base/buttons/button-utility';
import { XClose } from '@untitledui/icons';
import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import { getItem, listItems } from '../../api/inventory';
import type { Item } from '../../api/inventoryTypes';
import { listDirectory } from '../../api/members';
import type { DirectoryEntry } from '../../api/memberTypes';
import { AsyncPicker } from '../../components/form/AsyncPicker';
import { SelectField } from '../../components/form/fields';
import { useLocationChildren } from '../inventory/queries';
import { memberKeys } from '../members/queries';

interface PickerProps {
  label: string;
  /** Selected id ('' when none). */
  value: string;
  onChange: (id: string) => void;
  hint?: string;
  error?: string;
}

/** Clear button next to a picker. */
function Clear({ label, onPress }: { label: string; onPress: () => void }) {
  return (
    <ButtonUtility
      className="mb-1.5"
      color="tertiary"
      size="xs"
      icon={XClose}
      tooltip={label}
      aria-label={label}
      onPress={onPress}
    />
  );
}

/** Inventory consumable of a site, searched as you type. */
export function ItemPicker({
  label,
  value,
  onChange,
  hint,
  error,
  site,
}: PickerProps & { site: string }) {
  const { t } = useTranslation();
  const [picked, setPicked] = useState<Item | null>(null);
  const known = picked?.id === value ? picked : null;
  const resolved = useQuery({
    queryKey: ['inventory', 'detail', value],
    queryFn: ({ signal }) => getItem(value, signal),
    enabled: Boolean(value) && !known,
    retry: false,
    staleTime: 5 * 60_000,
  });
  return (
    <div className="flex min-w-0 flex-1 items-end gap-1">
      <AsyncPicker<Item>
        className="min-w-0 flex-1"
        label={label}
        hint={hint}
        error={error}
        placeholder={t('devices.pickers.item')}
        value={value}
        selectedLabel={value ? (known?.name ?? resolved.data?.name ?? value) : undefined}
        onChange={(id, item) => {
          if (item) setPicked(item);
          onChange(id);
        }}
        search={async (q, signal) =>
          (await listItems({ q, site, kind: 'consumable', sort: 'recent_usage', limit: 8 }, signal))
            .items
        }
        queryKey={['inventory', 'list', 'devices-picker', site]}
        getId={(i) => i.id}
        getLabel={(i) => i.name}
        getDescription={(i) => i.short_code}
      />
      {value && <Clear label={t('devices.pickers.clear')} onPress={() => onChange('')} />}
    </div>
  );
}

/** Member searched in the members directory (display names only). */
export function MemberPicker({ label, value, onChange }: PickerProps) {
  const { t } = useTranslation();
  const [picked, setPicked] = useState<DirectoryEntry | null>(null);
  const known = picked?.id === value ? picked : null;
  const resolved = useQuery({
    queryKey: [...memberKeys.lists(), 'directory', 'ids', value],
    queryFn: ({ signal }) => listDirectory({ ids: [value] }, signal),
    enabled: Boolean(value) && !known,
    staleTime: 5 * 60_000,
  });
  const name = known?.display_name ?? resolved.data?.items[0]?.display_name ?? value;
  return (
    <div className="flex min-w-0 items-end gap-1">
      <AsyncPicker<DirectoryEntry>
        className="min-w-0 flex-1"
        label={label}
        placeholder={t('devices.pickers.member')}
        value={value}
        selectedLabel={value ? name : undefined}
        onChange={(id, entry) => {
          if (entry) setPicked(entry);
          onChange(id);
        }}
        search={async (q, signal) => (await listDirectory({ q, limit: 10 }, signal)).items}
        queryKey={[...memberKeys.lists(), 'directory', 'picker']}
        getId={(m) => m.id}
        getLabel={(m) => m.display_name}
      />
      {value && <Clear label={t('devices.pickers.clear')} onPress={() => onChange('')} />}
    </div>
  );
}

/** Location of a site chosen level by level (one select per tree level). */
export function LocationField({
  site,
  value,
  onChange,
}: {
  site: string;
  value: string;
  onChange: (id: string) => void;
}) {
  const { t } = useTranslation();
  const [path, setPath] = useState<string[]>(value ? [value] : []);
  function choose(level: number, id: string) {
    const next = [...path.slice(0, level), ...(id ? [id] : [])];
    setPath(next);
    onChange(next.at(-1) ?? '');
  }
  return (
    <fieldset className="flex min-w-0 flex-col gap-3">
      <legend className="mb-1.5 font-medium text-secondary text-sm">
        {t('devices.fields.location')}
      </legend>
      {['root', ...path].map((parent, level) => (
        <LocationLevel
          key={parent}
          site={site}
          parent={parent}
          level={level}
          value={path[level] ?? ''}
          onChange={(id) => choose(level, id)}
        />
      ))}
    </fieldset>
  );
}

interface LevelProps {
  site: string;
  parent: string;
  level: number;
  value: string;
  onChange: (id: string) => void;
}

function LocationLevel({ site, parent, level, value, onChange }: LevelProps) {
  const { t } = useTranslation();
  const children = useLocationChildren(site, parent);
  const options = children.data ?? [];
  if (children.isSuccess && options.length === 0) return null;
  const none = '__none';
  return (
    <SelectField
      label={t('devices.location.level', { level: level + 1 })}
      value={value || none}
      onChange={(id) => onChange(id === none ? '' : id)}
      options={[
        { id: none, label: level === 0 ? t('devices.location.none') : t('devices.location.here') },
        ...options.map((l) => ({ id: l.id, label: l.name })),
      ]}
    />
  );
}
