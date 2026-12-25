import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import { getItem, listItems } from '../../api/inventory';
import type { Item } from '../../api/inventoryTypes';
import type { DirectoryEntry } from '../../api/memberTypes';
import { ClearablePicker, type PickerProps } from '../../components/form/ClearablePicker';
import { FilterSelect } from '../common/FilterSelect';
import { useLocationChildren } from '../inventory/queries';
import { directoryPicker } from '../members/queries';

/** Inventory consumable of a site, searched as you type. */
export function ItemPicker({ site, ...props }: PickerProps<Item> & { site: string }) {
  const { t } = useTranslation();
  return (
    <ClearablePicker<Item>
      {...props}
      className="flex-1"
      placeholder={t('devices.pickers.item')}
      clearLabel={t('devices.pickers.clear')}
      resolve={getItem}
      resolveKey={['inventory', 'detail', props.value]}
      search={async (q, signal) =>
        (await listItems({ q, site, kind: 'consumable', sort: 'recent_usage', limit: 8 }, signal))
          .items
      }
      queryKey={['inventory', 'list', 'devices-picker', site]}
      getLabel={(i) => i.name}
      getDescription={(i) => i.short_code}
    />
  );
}

/** Member searched in the members directory (display names only). */
export function MemberPicker(props: PickerProps<DirectoryEntry>) {
  const { t } = useTranslation();
  return (
    <ClearablePicker<DirectoryEntry>
      {...directoryPicker(props.value)}
      {...props}
      placeholder={t('devices.pickers.member')}
      clearLabel={t('devices.pickers.clear')}
    />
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
      <legend className="text-secondary mb-1.5 text-sm font-medium">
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
  return (
    <FilterSelect
      label={t('devices.location.level', { level: level + 1 })}
      value={value}
      onChange={onChange}
      allLabel={level === 0 ? t('devices.location.none') : t('devices.location.here')}
      options={options.map((l) => ({ id: l.id, label: l.name }))}
    />
  );
}
