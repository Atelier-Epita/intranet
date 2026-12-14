import { day, facts, money, statusOf } from './format';
import type { HoverContext, HoverDef, HoverKind } from './types';

const f = (ctx: HoverContext, key: string) => ctx.t(`hovercard.facts.${key}`);

/** Party (customer / supplier) definition. */
const party = (role: 'customers' | 'suppliers'): HoverDef => ({
  load: async (id, signal, ctx) => {
    const p = await (await import('../../api/finance')).getParty(role, id, signal);
    return {
      title: p.name,
      subtitle: p.account_code,
      facts: facts(
        [f(ctx, 'email'), p.emails?.[0]],
        [f(ctx, 'phone'), p.phone],
        [f(ctx, 'city'), p.address?.city],
      ),
    };
  },
  target: (id) => ({ to: `/app/finance/${role}`, search: { modal: 'party', id } }),
});

/** Money document (quote / invoice / purchase) definition. */
const doc = (kind: 'quote' | 'invoice'): HoverDef => ({
  load: async (id, signal, ctx) => {
    const api = await import('../../api/finance');
    const d = await (kind === 'quote' ? api.getQuote(id, signal) : api.getInvoice(id, signal));
    return {
      title: d.number ?? d.subject ?? ctx.t('hovercard.draft'),
      subtitle: d.number ? d.subject : undefined,
      status: statusOf(ctx, `finance.statuses.${kind}`, d.status),
      facts: facts(
        [f(ctx, 'total'), money(ctx, d.totals?.gross_cents)],
        [
          f(ctx, kind === 'quote' ? 'validUntil' : 'dueDate'),
          day(
            ctx,
            kind === 'quote'
              ? (d as { valid_until?: string }).valid_until
              : (d as { due_date?: string }).due_date,
          ),
        ],
      ),
    };
  },
  target: (id) => ({ to: `/app/finance/${kind}s`, search: { panel: kind, id } }),
});

/** Registry: one definition per resource kind, API modules loaded on first hover. */
export const HOVER_REGISTRY: Record<HoverKind, HoverDef> = {
  member: {
    load: async (id, signal, ctx) => {
      const m = await (await import('../../api/members')).getMember(id, false, signal);
      return {
        title: m.display_name,
        subtitle: m.workspace_email,
        facts: facts([f(ctx, 'poles'), m.poles.map((p) => ctx.t(`members.poles.${p}`)).join(', ')]),
      };
    },
    target: (id) => ({ to: '/app/members', search: { panel: 'member', id } }),
  },
  project: {
    load: async (id, signal, ctx) => {
      const p = await (await import('../../api/projects')).getProject(id, signal);
      return {
        title: p.name,
        status: statusOf(ctx, 'projects.statuses', p.status),
        facts: facts(
          [f(ctx, 'members'), String(p.member_ids.length)],
          [f(ctx, 'tags'), p.tags.slice(0, 3).join(', ')],
        ),
      };
    },
    target: (id) => ({ to: '/app/projects', search: { panel: 'project', id } }),
  },
  item: {
    load: async (id, signal, ctx) => {
      const i = await (await import('../../api/inventory')).getItem(id, signal);
      return {
        title: i.name,
        subtitle: i.short_code,
        status: statusOf(ctx, 'inventory.statuses', i.status),
        facts: facts(
          [f(ctx, 'kind'), ctx.t(`inventory.kinds.${i.kind}`)],
          [
            f(ctx, 'quantity'),
            i.quantity === undefined ? undefined : `${i.quantity} ${i.unit ?? ''}`.trim(),
          ],
          [f(ctx, 'brand'), [i.brand, i.model].filter(Boolean).join(' ')],
        ),
      };
    },
    target: (id) => ({ to: '/app/inventory', search: { panel: 'item', id } }),
  },
  location: {
    load: async (id, signal) => {
      const l = await (await import('../../api/inventoryOps')).getLocation(id, signal);
      return { title: l.name, subtitle: l.path, facts: undefined };
    },
    target: (id) => ({ to: '/app/inventory', search: { location: id } }),
  },
  event: {
    load: async (id, signal, ctx) => {
      const e = await (await import('../../api/events')).getEvent(id, signal);
      return {
        title: e.title,
        facts: facts([f(ctx, 'start'), day(ctx, e.starts_at)], [f(ctx, 'place'), e.location]),
      };
    },
    target: (id) => ({ to: '/app/events', search: { modal: 'event', id } }),
  },
  sheet: {
    load: async (id, signal, ctx) => {
      const s = await (await import('../../api/borrowing')).getSheet(id, signal);
      return {
        title: s.borrower.display_name,
        status: statusOf(ctx, 'borrowing.statuses', s.status),
        facts: facts(
          [f(ctx, 'items'), String(s.lines.length)],
          [f(ctx, 'dueDate'), day(ctx, s.due_at)],
          [f(ctx, 'purpose'), s.purpose],
        ),
      };
    },
    target: (id) => ({ to: '/app/borrowing', search: { panel: 'sheet', id } }),
  },
  customer: party('customers'),
  supplier: party('suppliers'),
  quote: doc('quote'),
  invoice: doc('invoice'),
  purchase: {
    load: async (id, signal, ctx) => {
      const p = await (await import('../../api/financeOps')).getPurchase(id, signal);
      return {
        title: p.title,
        status: statusOf(ctx, 'finance.statuses.purchase', p.status),
        facts: facts([f(ctx, 'total'), money(ctx, p.totals?.gross_cents)]),
      };
    },
    target: (id) => ({ to: '/app/finance/purchases', search: { panel: 'purchase', id } }),
  },
  expense: {
    load: async (id, signal, ctx) => {
      const e = await (await import('../../api/financeOps')).getExpense(id, signal);
      return {
        title: e.title,
        status: statusOf(ctx, 'finance.statuses.expense', e.status),
        facts: facts(
          [f(ctx, 'total'), money(ctx, e.amount_cents)],
          [f(ctx, 'date'), day(ctx, e.date)],
        ),
      };
    },
    target: (id) => ({ to: '/app/finance/expenses', search: { panel: 'expense', id } }),
  },
  order: {
    load: async (id, signal, ctx) => {
      const o = await (await import('../../api/sales')).getOrder(id, signal);
      return {
        title: o.number,
        subtitle: o.subject,
        status: statusOf(ctx, 'sales.orders.statuses', o.status),
        facts: facts(
          [f(ctx, 'total'), money(ctx, o.totals.gross_cents)],
          [f(ctx, 'delivery'), day(ctx, o.delivery_date)],
        ),
      };
    },
    target: (id) => ({ to: '/app/sales/orders', search: { panel: 'order', id } }),
  },
  product: {
    load: async (id, signal, ctx) => {
      const p = await (await import('../../api/sales')).getProduct(id, signal);
      return {
        title: p.name,
        subtitle: p.sku || undefined,
        facts: facts(
          [f(ctx, 'price'), money(ctx, p.price_cents)],
          [f(ctx, 'kind'), ctx.t(`sales.kinds.${p.kind}`)],
        ),
      };
    },
    target: (id) => ({ to: '/app/sales', search: { modal: 'product', id } }),
  },
  device: {
    load: async (id, signal, ctx) => {
      const d = await (await import('../../api/devices')).getDevice(id, signal);
      return {
        title: d.name,
        subtitle: d.model,
        status: statusOf(ctx, 'devices.statuses.device', d.status),
        facts: facts([f(ctx, 'seen'), day(ctx, d.last_seen_at)]),
      };
    },
    target: (id) => ({ to: '/app/devices', search: { panel: 'device', id } }),
  },
};
