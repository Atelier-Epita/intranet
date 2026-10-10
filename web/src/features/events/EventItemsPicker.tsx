import { BadgeWithButton } from '@ui/base/badges/badges';
import { useTranslation } from 'react-i18next';
import { listItems } from '../../api/inventory';
import type { Item } from '../../api/inventoryTypes';
import { useSession } from '../../app/SessionContext';
import { AsyncPicker } from '../../components/form/AsyncPicker';
import { Permissions } from '../../lib/permissions';
import { ItemName } from './labels';

const MAX_ITEMS = 50;

export interface EventItemsPickerProps {
  value: string[];
  onChange: (ids: string[]) => void;
  /** Restricts the search to the event site. */
  site?: string;
}

/** Inventory items (machines, rooms, tools) booked by an event. */
export function EventItemsPicker({ value, onChange, site }: EventItemsPickerProps) {
  const { t } = useTranslation();
  const { can } = useSession();
  const readable = can(Permissions.inventoryRead);
  const full = value.length >= MAX_ITEMS;

  return (
    <fieldset className="flex min-w-0 flex-col gap-3">
      <legend className="mb-2 font-medium text-secondary text-sm">
        {t('eventsApp.fields.items')}
      </legend>
      {readable && (
        <AsyncPicker<Item>
          // Remounted after each pick so the search field empties.
          key={value.length}
          label={t('eventsApp.items.search')}
          placeholder={t('eventsApp.items.searchPlaceholder')}
          value=""
          isDisabled={full}
          onChange={(id) => onChange([...new Set([...value, id])])}
          search={async (q, signal) =>
            (await listItems({ q, site, sort: 'recent_usage', limit: 10 }, signal)).items.filter(
              (item) => !value.includes(item.id),
            )
          }
          queryKey={['inventory', 'list', 'event-picker', site, value.join()]}
          getId={(item) => item.id}
          getLabel={(item) => item.name}
          getDescription={(item) => item.short_code}
        />
      )}
      {value.length === 0 ? (
        <p className="text-sm text-tertiary">{t('eventsApp.items.none')}</p>
      ) : (
        <ul aria-label={t('eventsApp.items.selected')} className="flex flex-wrap gap-2">
          {value.map((id) => (
            <li key={id}>
              <BadgeWithButton
                color="gray"
                size="md"
                buttonLabel={t('eventsApp.items.remove')}
                onButtonClick={() => onChange(value.filter((x) => x !== id))}
              >
                <ItemName id={id} />
              </BadgeWithButton>
            </li>
          ))}
        </ul>
      )}
    </fieldset>
  );
}
