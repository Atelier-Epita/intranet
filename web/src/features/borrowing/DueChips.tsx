import { cx } from '@ui/utils/cx';
import { useTranslation } from 'react-i18next';
import { isoToLocal } from './queries';

/** Hour of the day the quick return dates fall on (closing time). */
const RETURN_HOUR = 18;

export type DueChoice = 'tonight' | 'tomorrow' | 'days3' | 'week';

/** Quick return dates (`datetime-local` values) from now; "tonight" only before closing. */
export function dueChoices(now = new Date()): { key: DueChoice; value: string }[] {
  const at = (days: number) => {
    const d = new Date(now);
    d.setDate(d.getDate() + days);
    d.setHours(RETURN_HOUR, 0, 0, 0);
    return isoToLocal(d.toISOString());
  };
  const out: { key: DueChoice; value: string }[] = [];
  if (now.getHours() < RETURN_HOUR - 1) out.push({ key: 'tonight', value: at(0) });
  out.push(
    { key: 'tomorrow', value: at(1) },
    { key: 'days3', value: at(3) },
    { key: 'week', value: at(7) },
  );
  return out;
}

/** One-tap return dates above the date field (phone friendly). */
export function DueChips({ value, onChange }: { value: string; onChange: (due: string) => void }) {
  const { t } = useTranslation();
  return (
    <fieldset className="flex flex-wrap gap-2" data-ui>
      <legend className="sr-only">{t('borrowing.due.quick')}</legend>
      {dueChoices().map((c) => (
        <button
          key={c.key}
          type="button"
          aria-pressed={c.value === value}
          onClick={() => onChange(c.value)}
          className={cx(
            'outline-focus-ring ring-primary min-h-11 cursor-pointer rounded-full px-4 py-2 text-sm font-semibold ring-1 ring-inset focus-visible:outline-2 focus-visible:outline-offset-2',
            c.value === value
              ? 'bg-brand-solid text-white ring-transparent'
              : 'bg-primary text-secondary hover:bg-primary_hover',
          )}
        >
          {t(`borrowing.due.${c.key}`)}
        </button>
      ))}
    </fieldset>
  );
}
