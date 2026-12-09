import { Button } from '@ui/base/buttons/button';
import { Inbox01, Users01 } from '@untitledui/icons';
import type { ReactNode } from 'react';
import { Card } from '../../components/Card';
import { EmptyState } from '../../components/EmptyState';
import { Notice } from '../../components/Notice';
import { usePrefs } from '../../components/PrefsProvider';
import { Skeleton } from '../../components/Skeleton';
import { StatCard } from '../../components/StatCard';
import { StatusBadge, type StatusTone } from '../../components/StatusBadge';

const BUTTON_COLORS = [
  'primary',
  'secondary',
  'tertiary',
  'link-color',
  'primary-destructive',
  'secondary-destructive',
] as const;

const TONES: StatusTone[] = ['gray', 'brand', 'success', 'warning', 'error', 'blue'];

const SWATCHES = [
  ['paper', 'bg-paper'],
  ['paper-soft', 'bg-paper-soft'],
  ['paper-line', 'bg-paper-line'],
  ['ink', 'bg-ink'],
  ['ink-muted', 'bg-ink-muted'],
  ['brand', 'bg-brand-solid'],
] as const;

function Section({ title, children }: { title: string; children: ReactNode }) {
  return (
    <section className="flex flex-col gap-4">
      <h2 className="font-semibold text-ink text-lg">{title}</h2>
      {children}
    </section>
  );
}

/** Living reference of the building blocks, in the current theme and language (development only). */
export function KitPage() {
  const { theme, setTheme, lang, setLang } = usePrefs();
  return (
    <div className="paper min-h-dvh text-ink">
      <main className="mx-auto flex max-w-5xl flex-col gap-10 px-4 py-10">
        <header className="flex flex-wrap items-center justify-between gap-3">
          <h1 className="font-semibold text-2xl">UI kit</h1>
          <div className="flex gap-2">
            <Button
              color="secondary"
              size="sm"
              onClick={() => setTheme(theme === 'dark' ? 'light' : 'dark')}
            >
              Theme: {theme}
            </Button>
            <Button
              color="secondary"
              size="sm"
              onClick={() => setLang(lang === 'fr' ? 'en' : 'fr')}
            >
              Language: {lang}
            </Button>
          </div>
        </header>

        <Section title="Colours">
          <ul className="grid grid-cols-2 gap-3 sm:grid-cols-3 md:grid-cols-6">
            {SWATCHES.map(([name, cls]) => (
              <li key={name} className="flex flex-col gap-1 text-sm">
                <span className={`h-12 rounded-lg ring-1 ring-paper-line ${cls}`} />
                {name}
              </li>
            ))}
          </ul>
        </Section>

        <Section title="Buttons">
          <div className="flex flex-wrap items-center gap-3">
            {BUTTON_COLORS.map((color) => (
              <Button key={color} color={color} size="md">
                {color}
              </Button>
            ))}
            <Button isDisabled>disabled</Button>
            <Button isLoading>loading</Button>
          </div>
        </Section>

        <Section title="Status badges">
          <div className="flex flex-wrap gap-2">
            {TONES.map((tone) => (
              <StatusBadge key={tone} tone={tone} dot>
                {tone}
              </StatusBadge>
            ))}
          </div>
        </Section>

        <Section title="Notices">
          <div className="flex flex-col gap-3">
            <Notice tone="info">Information shown inside a page, a modal or a panel.</Notice>
            <Notice tone="warning" role="alert">
              Something needs attention before you continue.
            </Notice>
            <Notice tone="success" role="status">
              The change was saved.
            </Notice>
          </div>
        </Section>

        <Section title="Cards and statistics">
          <div className="grid gap-4 sm:grid-cols-3">
            <StatCard
              label="Members"
              value="128"
              detail="+4 this month"
              icon={Users01}
              tone="brand"
            />
            <StatCard label="Open orders" value="12" tone="warning" />
            <StatCard label="Late loans" value="0" tone="success" />
          </div>
          <Card title="Card title" description="A short description of what the card holds.">
            <p className="text-sm">Card body.</p>
          </Card>
        </Section>

        <Section title="Empty and loading states">
          <div className="grid gap-4 sm:grid-cols-2">
            <EmptyState
              icon={Inbox01}
              title="Nothing here yet"
              description="Create the first item to see it listed."
              action={<Button size="sm">Create item</Button>}
            />
            <Skeleton lines={4} />
          </div>
        </Section>
      </main>
    </div>
  );
}
