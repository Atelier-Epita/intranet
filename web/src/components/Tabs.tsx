import { type KeyboardEvent, useId, useRef } from 'react';
import { STRIP_FADE, useTabStrip } from './useTabStrip';

export interface TabItem<K extends string> {
  key: K;
  label: string;
}

export interface TabsProps<K extends string> {
  label: string;
  tabs: readonly TabItem<K>[];
  value: K;
  onChange: (key: K) => void;
  /** Id prefix of the panels; the active panel must use `tabPanelProps`. */
  idPrefix?: string;
}

/** Accessible tab list (arrow keys, Home, End) controlling a single panel. */
export function Tabs<K extends string>({ label, tabs, value, onChange, idPrefix }: TabsProps<K>) {
  const generated = useId();
  const prefix = idPrefix ?? generated;
  const strip = useTabStrip<HTMLDivElement>(value);
  const refs = useRef<Record<string, HTMLButtonElement | null>>({});

  function onKeyDown(e: KeyboardEvent<HTMLDivElement>) {
    const index = tabs.findIndex((tab) => tab.key === value);
    const last = tabs.length - 1;
    const target = {
      ArrowRight: index === last ? 0 : index + 1,
      ArrowLeft: index === 0 ? last : index - 1,
      Home: 0,
      End: last,
    }[e.key];
    const tab = target === undefined ? undefined : tabs[target];
    if (!tab) return;
    e.preventDefault();
    onChange(tab.key);
    refs.current[tab.key]?.focus();
  }

  return (
    <div
      ref={strip}
      role="tablist"
      aria-label={label}
      className={`scrollbar-hide mb-4 flex gap-1 overflow-x-auto border-secondary border-b ${STRIP_FADE}`}
      onKeyDown={onKeyDown}
      data-ui
    >
      {tabs.map((tab) => (
        <button
          key={tab.key}
          ref={(el) => {
            refs.current[tab.key] = el;
          }}
          type="button"
          role="tab"
          id={`${prefix}-tab-${tab.key}`}
          aria-controls={`${prefix}-panel`}
          aria-selected={tab.key === value}
          tabIndex={tab.key === value ? 0 : -1}
          onClick={() => onChange(tab.key)}
          className="-mb-px min-h-11 shrink-0 cursor-pointer whitespace-nowrap border-transparent border-b-2 px-3 py-2 font-semibold text-quaternary text-sm outline-focus-ring hover:text-secondary focus-visible:outline-2 focus-visible:-outline-offset-2 aria-selected:border-brand-500 aria-selected:text-primary"
        >
          {tab.label}
        </button>
      ))}
    </div>
  );
}

/** Props of the panel controlled by `Tabs`. */
export function tabPanelProps(prefix: string, active: string) {
  return {
    role: 'tabpanel',
    id: `${prefix}-panel`,
    'aria-labelledby': `${prefix}-tab-${active}`,
    tabIndex: 0,
  } as const;
}
