import { cx } from '@ui/utils/cx';
import { AlertTriangle, CheckCircle, InfoCircle } from '@untitledui/icons';
import type { ReactNode } from 'react';

export type NoticeTone = 'info' | 'warning' | 'success';

const TONES: Record<NoticeTone, { box: string; icon: typeof InfoCircle; fg: string }> = {
  info: { box: 'bg-secondary text-secondary', icon: InfoCircle, fg: 'text-fg-brand-primary' },
  warning: {
    box: 'bg-warning-primary text-warning-primary',
    icon: AlertTriangle,
    fg: 'text-fg-warning-primary',
  },
  success: {
    box: 'bg-success-primary text-success-primary',
    icon: CheckCircle,
    fg: 'text-fg-success-primary',
  },
};

export interface NoticeProps {
  tone?: NoticeTone;
  /** `status` for feedback announced politely, `note` for static information. */
  role?: 'status' | 'note' | 'alert';
  children: ReactNode;
  className?: string;
}

/** Inline information block (info / warning / success) inside pages, modals and panels. */
export function Notice({ tone = 'info', role, children, className }: NoticeProps) {
  const { box, icon: Icon, fg } = TONES[tone];
  return (
    <div
      role={role}
      className={cx('ring-secondary flex gap-3 rounded-xl p-3 text-sm ring-1', box, className)}
      data-ui
    >
      <Icon className={cx('mt-0.5 size-5 shrink-0', fg)} aria-hidden="true" />
      <div className="min-w-0 flex-1 [&>*+*]:mt-1">{children}</div>
    </div>
  );
}
