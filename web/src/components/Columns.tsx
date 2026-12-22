import type { ReactNode } from 'react';

/**
 * Main content and a narrower side column (files, history, actions), side by side as soon as
 * their container is wide enough. The container is measured, not the screen, because the same
 * details show in windows of different widths.
 */
export function Columns({ children, side }: { children: ReactNode; side: ReactNode }) {
  return (
    <div className="@container" data-ui>
      <div className="grid @2xl:grid-cols-[minmax(0,3fr)_minmax(0,2fr)] @2xl:gap-x-10 gap-y-6">
        <div className="flex min-w-0 flex-col gap-6">{children}</div>
        <div className="flex min-w-0 flex-col gap-6">{side}</div>
      </div>
    </div>
  );
}
