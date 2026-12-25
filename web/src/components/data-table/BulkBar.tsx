import { Button } from '@ui/base/buttons/button';
import type { ReactNode } from 'react';
import { useTranslation } from 'react-i18next';

/** Selection summary and bulk actions shown above a table while rows are selected. */
export function BulkBar({
  count,
  onClear,
  children,
}: {
  count: number;
  onClear: () => void;
  children?: ReactNode;
}) {
  const { t } = useTranslation();
  return (
    <section
      aria-label={t('ui.table.selected', { count })}
      className="border-secondary bg-brand-primary flex flex-wrap items-center gap-3 border-b px-4 py-2.5"
    >
      <p className="text-primary text-sm font-semibold" aria-live="polite">
        {t('ui.table.selected', { count })}
      </p>
      <div className="flex flex-wrap items-center gap-2">{children}</div>
      <Button color="link-gray" size="sm" className="ml-auto" onPress={onClear}>
        {t('ui.table.clearSelection')}
      </Button>
    </section>
  );
}
