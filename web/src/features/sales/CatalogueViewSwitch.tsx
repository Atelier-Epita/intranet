import { cx } from '@ui/utils/cx';
import { useTranslation } from 'react-i18next';
import { useSearchParam } from '../../lib/useSearchParam';

const VIEWS = ['tree', 'table'] as const;

/** Tree or table of the catalogue, kept in the URL (`?view=table`). */
export function CatalogueViewSwitch() {
  const { t } = useTranslation();
  const [view, setView] = useSearchParam('view');
  const current = view === 'table' ? 'table' : 'tree';
  return (
    <fieldset className="flex rounded-lg p-0.5 ring-1 ring-primary ring-inset" data-ui>
      <legend className="sr-only">{t('sales.catalogue.view')}</legend>
      {VIEWS.map((v) => (
        <button
          key={v}
          type="button"
          aria-pressed={current === v}
          onClick={() => current !== v && setView(v === 'table' ? v : undefined)}
          className={cx(
            'touch-target relative min-h-9 cursor-pointer rounded-md px-3 font-semibold text-sm outline-focus-ring focus-visible:outline-2',
            current === v
              ? 'bg-brand-solid text-black shadow-xs'
              : 'text-quaternary hover:text-secondary',
          )}
        >
          {t(`sales.catalogue.${v}`)}
        </button>
      ))}
    </fieldset>
  );
}
