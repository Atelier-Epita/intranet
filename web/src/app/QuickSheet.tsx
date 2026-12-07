import { Link, useNavigate, useRouterState } from '@tanstack/react-router';
import { Button } from '@ui/base/buttons/button';
import { cx } from '@ui/utils/cx';
import { type FormEvent, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { QrScanner } from '../components/QrScanner';
import { visibleQuickActions } from '../features/dashboard/QuickActions';
import { codeFromQr } from '../lib/camera';
import { Permissions } from '../lib/permissions';
import { BottomSheet } from './BottomSheet';

/**
 * Thumb-reach hub of the phone layout: create something, or open an item from its label. The
 * scanner sits at the bottom, closest to the thumb.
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
  const navigate = useNavigate();
  const path = useRouterState({ select: (s) => s.location.pathname });
  const [code, setCode] = useState('');
  const [invalid, setInvalid] = useState(false);

  function openItem(value: string) {
    onOpenChange(false);
    setCode('');
    void navigate({ href: `/app/q/${encodeURIComponent(value)}` });
  }

  function submit(event: FormEvent) {
    event.preventDefault();
    const value = codeFromQr(code);
    setInvalid(!value);
    if (value) openItem(value);
  }

  return (
    <BottomSheet title={t('ui.mobile.title')} isOpen={isOpen} onOpenChange={onOpenChange}>
      <ul className="grid grid-cols-2 gap-2">
        {visibleQuickActions(can).map(({ key, icon: Icon, link }) => (
          <li key={key}>
            <Link
              {...link}
              onClick={() => onOpenChange(false)}
              className={cx(
                'flex h-full min-h-20 flex-col justify-between gap-2 rounded-xl p-3 font-semibold text-sm outline-focus-ring ring-1 ring-primary ring-inset focus-visible:outline-2',
                // The creation matching the current module stands out.
                link.to && path.startsWith(link.to.split('/').slice(0, 3).join('/'))
                  ? 'bg-brand-500 text-black'
                  : 'bg-primary text-primary active:bg-primary_hover',
              )}
            >
              <Icon className="size-6" />
              {t(`dashboard.quick.${key}`)}
            </Link>
          </li>
        ))}
      </ul>

      {can(Permissions.inventoryRead) && (
        <section aria-labelledby="quick-scan" className="mt-4 border-secondary border-t pt-4">
          <h3 id="quick-scan" className="mb-3 font-semibold text-primary text-sm">
            {t('ui.mobile.scanTitle')}
          </h3>
          <QrScanner onCode={openItem} unsupportedHint={t('ui.mobile.noLiveScan')} />
          <form onSubmit={submit} className="mt-3 flex gap-2">
            <input
              value={code}
              onChange={(e) => setCode(e.target.value)}
              aria-label={t('ui.mobile.code')}
              aria-invalid={invalid}
              placeholder={t('ui.mobile.code')}
              autoCapitalize="characters"
              autoComplete="off"
              className="min-h-11 min-w-0 flex-1 rounded-lg bg-primary px-3 text-md text-primary outline-focus-ring ring-1 ring-primary ring-inset focus-visible:outline-2"
            />
            <Button type="submit" size="md" color="secondary">
              {t('ui.mobile.open')}
            </Button>
          </form>
          {invalid && (
            <p role="alert" className="mt-1 text-error-primary text-sm">
              {t('ui.mobile.codeError')}
            </p>
          )}
        </section>
      )}
    </BottomSheet>
  );
}
