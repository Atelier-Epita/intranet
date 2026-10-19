import { cx } from '@ui/utils/cx';
import type { ReactNode } from 'react';
import { BrandDecoration } from './brand/BrandDecoration';

export interface PageHeaderProps {
  title: ReactNode;
  description?: ReactNode;
  /** Primary actions (buttons), right-aligned; they wrap under the title on phones. */
  actions?: ReactNode;
  /** Content above the title (breadcrumb, back link). */
  eyebrow?: ReactNode;
  /** Id of the `<h1>` (for `aria-labelledby` of the page section). */
  titleId?: string;
  className?: string;
  /** Restrained brand linework in the page title area. */
  decorated?: boolean;
}

/** Page title block of module list pages: h1, lead text and actions. */
export function PageHeader({
  title,
  description,
  actions,
  eyebrow,
  titleId,
  className,
  decorated = false,
}: PageHeaderProps) {
  return (
    <header
      className={cx(
        'atelier-page-heading mb-6 flex flex-wrap items-end justify-between gap-x-4 gap-y-3',
        className,
      )}
      data-ui
    >
      {decorated && <BrandDecoration part="upper" size="sm" placement="right" />}
      <div className="relative z-10 min-w-0 flex-1 basis-64">
        {eyebrow && <div className="mb-2 text-sm text-tertiary">{eyebrow}</div>}
        <h1 id={titleId} className="font-bold text-display-xs text-ink tracking-[-0.02em]">
          {title}
        </h1>
        {description && <p className="mt-1 text-ink-muted text-md">{description}</p>}
      </div>
      {actions && <div className="relative z-10 flex flex-wrap items-center gap-3">{actions}</div>}
    </header>
  );
}
