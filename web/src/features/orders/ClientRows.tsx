import { cx } from '@ui/utils/cx';
import { ArrowDown, ArrowUp, Copy01, Trash01 } from '@untitledui/icons';
import { type CSSProperties, type KeyboardEvent, type ReactNode, useEffect, useRef } from 'react';
import { useTranslation } from 'react-i18next';
import { type Articles, operationOf, type Row, type Sort, textColumns } from './clientList';

const FIELD =
  'h-10 w-full min-w-0 rounded-md bg-primary px-2.5 text-md text-primary ring-1 ring-primary ring-inset outline-focus-ring focus-visible:outline-2 aria-invalid:ring-2 aria-invalid:ring-error md:h-9 md:text-sm';

const ICON =
  'flex size-9 cursor-pointer items-center justify-center rounded-md text-tertiary outline-focus-ring hover:bg-primary_hover hover:text-primary focus-visible:outline-2';

export interface ClientRowsProps {
  articles: Articles;
  rows: Row[];
  sort?: Sort;
  /** Line whose name takes the focus; a new object asks for it again. */
  focus?: { key: number };
  errorOf: (key: number, field: string) => string | undefined;
  onSort: (column: string) => void;
  onChange: (key: number, patch: Partial<Row>) => void;
  onNext: (index: number) => void;
  onDuplicate: (index: number) => void;
  onRemove: (key: number) => void;
}

/** The list being typed: one garment per line on wide screens, two short lines on phones. */
export function ClientRows(props: ClientRowsProps) {
  const { t } = useTranslation();
  const { articles, rows, sort, errorOf, onChange, focus } = props;
  const list = useRef<HTMLOListElement>(null);
  useEffect(() => {
    if (focus) list.current?.querySelector<HTMLInputElement>(`[data-row="${focus.key}"]`)?.focus();
  }, [focus]);
  const columns = textColumns(articles);
  const grid = {
    '--cols': `minmax(9rem,1.5fr) minmax(9rem,1.2fr) 5.5rem ${'minmax(10rem,2fr) '.repeat(columns.length)}4.5rem`,
  } as CSSProperties;
  const headers = [
    { id: 'recipient', label: t('orders.fields.recipient') },
    { id: 'article', label: t('orders.fields.article') },
    { id: 'size', label: t('orders.fields.size') },
    ...columns.map((c) => ({ id: c, label: c })),
  ];

  return (
    <div className="overflow-x-auto rounded-xl bg-primary ring-1 ring-secondary" style={grid}>
      <div className="flex flex-wrap gap-x-4 gap-y-1 border-secondary border-b px-3 py-2 md:grid md:grid-cols-(--cols) md:gap-2">
        {headers.map((h) => {
          const active = sort?.column === h.id;
          const Arrow = sort?.descending ? ArrowDown : ArrowUp;
          return (
            <button
              key={h.id}
              type="button"
              aria-pressed={active}
              title={t('orders.client.sortBy', { column: h.label })}
              onClick={() => props.onSort(h.id)}
              className={cx(
                'flex cursor-pointer items-center gap-1 rounded text-left font-semibold text-sm outline-focus-ring focus-visible:outline-2',
                active ? 'text-primary' : 'text-tertiary hover:text-primary',
              )}
            >
              <span className="truncate">{h.label}</span>
              {active && <Arrow className="size-4 shrink-0" aria-hidden="true" />}
            </button>
          );
        })}
      </div>
      <ol ref={list} className="divide-y divide-secondary">
        {rows.map((row, index) => {
          const number = index + 1;
          const article = articles.find((a) => a.id === row.article_id);
          const named = (label: string) => t('orders.client.cell', { label, number });
          const onEnter = (e: KeyboardEvent) => {
            if (e.key !== 'Enter') return;
            e.preventDefault();
            props.onNext(index);
          };
          const errors = (
            [
              ['recipient', t('orders.fields.recipient')],
              ['article_id', t('orders.fields.article')],
              ['size', t('orders.fields.size')],
              ['texts', columns.join(', ')],
            ] as const
          ).flatMap(([field, label]) => {
            // The API reports an empty size as a value not offered.
            const code =
              field === 'size' && !row.size && errorOf(row.key, field)
                ? 'required'
                : errorOf(row.key, field);
            return code ? [`${label} : ${t(`orders.sheet.errors.${code}`, code)}`] : [];
          });
          return (
            <li
              key={row.key}
              className="grid grid-cols-[1fr_5.5rem_auto] gap-2 px-3 py-2 md:grid-cols-(--cols) md:items-center md:py-1.5"
            >
              <input
                data-row={row.key}
                className={FIELD}
                aria-label={named(t('orders.fields.recipient'))}
                aria-invalid={Boolean(errorOf(row.key, 'recipient'))}
                placeholder={t('orders.fields.recipient')}
                value={row.recipient}
                onChange={(e) => onChange(row.key, { recipient: e.target.value })}
                onKeyDown={onEnter}
              />
              <select
                className={cx(
                  FIELD,
                  'order-4 col-span-3 md:order-none md:col-span-1',
                  // Phones have no room to repeat the only possible choice on every line.
                  articles.length === 1 && 'hidden md:block',
                )}
                aria-label={named(t('orders.fields.article'))}
                value={row.article_id}
                onChange={(e) =>
                  onChange(row.key, { article_id: e.target.value, size: '', texts: {} })
                }
              >
                {articles.map((a) => (
                  <option key={a.id} value={a.id}>
                    {[a.label, a.color].filter(Boolean).join(' ')}
                  </option>
                ))}
              </select>
              <select
                className={FIELD}
                aria-label={named(t('orders.fields.size'))}
                aria-invalid={Boolean(errorOf(row.key, 'size'))}
                value={row.size}
                onChange={(e) => onChange(row.key, { size: e.target.value })}
              >
                <option value="">{t('orders.fields.size')}</option>
                {article?.sizes.map((s) => (
                  <option key={s} value={s}>
                    {s}
                  </option>
                ))}
              </select>
              {columns.map((column) => {
                const op = operationOf(articles, row, column);
                // An article without this marking keeps the column aligned on wide screens.
                if (!op) return <span key={column} className="hidden md:block" />;
                return (
                  <input
                    key={column}
                    className={cx(FIELD, 'order-5 col-span-3 md:order-none md:col-span-1')}
                    aria-label={named(column)}
                    aria-invalid={Boolean(errorOf(row.key, 'texts'))}
                    placeholder={column}
                    maxLength={200}
                    value={row.texts[op.id] ?? ''}
                    onChange={(e) =>
                      onChange(row.key, { texts: { ...row.texts, [op.id]: e.target.value } })
                    }
                    onKeyDown={onEnter}
                  />
                );
              })}
              <div className="flex justify-end">
                <IconButton
                  label={t('orders.client.duplicate', { number })}
                  onClick={() => props.onDuplicate(index)}
                >
                  <Copy01 className="size-4" aria-hidden="true" />
                </IconButton>
                <IconButton
                  label={t('orders.client.removeRow', { number })}
                  onClick={() => props.onRemove(row.key)}
                >
                  <Trash01 className="size-4" aria-hidden="true" />
                </IconButton>
              </div>
              {errors.length > 0 && (
                <p className="order-6 col-span-full text-error-primary text-sm">
                  {errors.join('. ')}
                </p>
              )}
            </li>
          );
        })}
      </ol>
    </div>
  );
}

function IconButton({
  label,
  onClick,
  children,
}: {
  label: string;
  onClick: () => void;
  children: ReactNode;
}) {
  return (
    <button type="button" className={ICON} aria-label={label} title={label} onClick={onClick}>
      {children}
    </button>
  );
}
