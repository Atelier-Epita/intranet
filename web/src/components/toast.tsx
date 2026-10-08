import { AlertCircle, CheckCircle, InfoCircle, XClose } from '@untitledui/icons';
import type { FC, SVGProps } from 'react';
import { useTranslation } from 'react-i18next';
import { Toaster as SonnerToaster, toast as sonner } from 'sonner';
import { usePrefsTheme } from './PrefsProvider';
import { cx } from './ui/utils/cx';

type Tone = 'success' | 'error' | 'info';

const ICONS: Record<Tone, FC<SVGProps<SVGSVGElement>>> = {
  success: CheckCircle,
  error: AlertCircle,
  info: InfoCircle,
};

const ICON_TONES: Record<Tone, string> = {
  success: 'text-fg-success-primary',
  error: 'text-fg-error-primary',
  info: 'text-fg-brand-primary',
};

interface ToastOptions {
  /** Secondary line under the title. */
  description?: string;
  /** Milliseconds before auto-dismiss (default 5 s; errors 8 s). */
  duration?: number;
}

function ToastCard({
  id,
  tone,
  title,
  description,
}: { id: string | number; tone: Tone; title: string } & ToastOptions) {
  const { t } = useTranslation();
  const Icon = ICONS[tone];
  return (
    <div
      className="flex w-[min(24rem,calc(100vw-2rem))] items-start gap-3 rounded-xl bg-primary p-4 shadow-lg ring-1 ring-secondary"
      data-ui
    >
      <Icon className={cx('mt-0.5 size-5 shrink-0', ICON_TONES[tone])} aria-hidden="true" />
      <div className="min-w-0 flex-1">
        <p className="font-semibold text-primary text-sm">{title}</p>
        {description && <p className="mt-1 text-sm text-tertiary">{description}</p>}
      </div>
      <button
        type="button"
        className="-m-1 inline-flex size-7 shrink-0 cursor-pointer items-center justify-center rounded-md text-fg-quaternary hover:bg-primary_hover"
        onClick={() => sonner.dismiss(id)}
      >
        <XClose className="size-4" aria-hidden="true" />
        <span className="sr-only">{t('ui.toast.dismiss')}</span>
      </button>
    </div>
  );
}

function show(tone: Tone, title: string, options: ToastOptions = {}) {
  return sonner.custom((id) => <ToastCard id={id} tone={tone} title={title} {...options} />, {
    duration: options.duration ?? (tone === 'error' ? 8000 : 5000),
  });
}

/**
 * Transient feedback after an action ("Saved", "Deleted"…). Announced politely to screen
 * readers; never use it for information the user must act on (use an alert in the page).
 */
export const toast = {
  success: (title: string, options?: ToastOptions) => show('success', title, options),
  error: (title: string, options?: ToastOptions) => show('error', title, options),
  info: (title: string, options?: ToastOptions) => show('info', title, options),
  dismiss: (id?: string | number) => sonner.dismiss(id),
};

/** Toast viewport; mounted once by the app shell. */
export function Toaster() {
  const theme = usePrefsTheme();
  const { t } = useTranslation();
  return (
    <SonnerToaster
      theme={theme}
      position="bottom-right"
      containerAriaLabel={t('ui.toast.region')}
      toastOptions={{ unstyled: true }}
    />
  );
}
