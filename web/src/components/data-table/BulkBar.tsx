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
      className="flex flex-wrap items-center gap-3 border-secondary border-b bg-brand-primary px-4 py-2.5"
    >
      <p className="font-semibold text-primary text-sm" aria-live="polite">
        {t('ui.table.selected', { count })}
      </p>
      <div className="flex flex-wrap items-center gap-2">{children}</div>
      <Button color="link-gray" size="sm" className="ml-auto" onPress={onClear}>
        {t('ui.table.clearSelection')}
      </Button>
    </section>
  );
}
