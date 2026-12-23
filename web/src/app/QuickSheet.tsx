import { Link, useRouterState } from '@tanstack/react-router';
import { cx } from '@ui/utils/cx';
import { useTranslation } from 'react-i18next';
import { visibleQuickActions } from '../features/dashboard/QuickActions';
import { Permissions } from '../lib/permissions';
import { BottomSheet } from './BottomSheet';
import { QrReader } from './QrReader';

/**
 * Sheet of the QR button of the phone layout: the reader first, running as soon as it opens, then
 * the shortcuts to create something.
 */
export function QuickSheet({
  can,
  isOpen,
  onOpenChange,
}: {
  can: (permission?: string) => boolean;
  isOpen: boolean;
  onOpenChange: (open: boolean) => void;
}) {
  const { t } = useTranslation();
  const path = useRouterState({ select: (s) => s.location.pathname });
  const canScan = can(Permissions.inventoryRead) || can(Permissions.projectItemRead);
  const actions = visibleQuickActions(can);
  const close = () => onOpenChange(false);

  return (
    <BottomSheet
      title={t(canScan ? 'ui.scan.title' : 'ui.mobile.title')}
      isOpen={isOpen}
      onOpenChange={onOpenChange}
    >
      {canScan && <QrReader onDone={close} />}
      {actions.length > 0 && (
        <section
          aria-label={t('ui.mobile.create')}
          className={cx(canScan && 'mt-5 border-secondary border-t pt-4')}
        >
          {canScan && (
            <h3 className="mb-3 font-semibold text-primary text-sm">{t('ui.mobile.create')}</h3>
          )}
          <ul className="grid grid-cols-2 gap-2">
            {actions.map(({ key, icon: Icon, link }) => (
              <li key={key}>
                <Link
                  {...link}
                  onClick={close}
                  className={cx(
                    'flex h-full min-h-14 items-center gap-3 rounded-xl p-3 font-semibold text-sm outline-focus-ring ring-1 ring-primary ring-inset focus-visible:outline-2',
                    // The creation matching the current module stands out.
                    link.to && path.startsWith(link.to.split('/').slice(0, 3).join('/'))
                      ? 'bg-brand-500 text-black'
                      : 'bg-primary text-primary active:bg-primary_hover',
                  )}
                >
                  <Icon className="size-6 shrink-0" />
                  <span className="min-w-0 break-words">{t(`dashboard.quick.${key}`)}</span>
                </Link>
              </li>
            ))}
          </ul>
        </section>
      )}
    </BottomSheet>
  );
}
