import { useQuery } from '@tanstack/react-query';
import { useRouterState } from '@tanstack/react-router';
import { Button } from '@ui/base/buttons/button';
import { type ReactNode, useCallback, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { PageHeader } from '../../components/PageHeader';
import { GateFrame } from '../onboarding/GateFrame';
import { DISCORD_CALLBACK } from '../onboarding/OnboardingGate';
import { myDocumentsQuery } from './queries';
import { SignDocument } from './SignDocument';

/**
 * Last step before the private app: the member signs the blocking documents (charter, rules),
 * when they arrive and again after a change that needs it. Checked once per visit, so publishing
 * a version never interrupts ongoing work. When signing is down the member may go on and is asked
 * again at the next visit.
 */
export function DocumentsGate({ children }: { children: ReactNode }) {
  const { t } = useTranslation();
  const pathname = useRouterState({ select: (s) => s.location.pathname });
  const { data } = useQuery(myDocumentsQuery);
  const [skipped, setSkipped] = useState(false);
  const [failed, setFailed] = useState(false);
  const onFailure = useCallback(() => setFailed(true), []);
  const missing = data?.items.filter((d) => d.blocking && d.state !== 'signed') ?? [];
  const [doc] = missing;
  if (!doc || skipped || pathname === DISCORD_CALLBACK) return children;
  return (
    <GateFrame>
      <section
        aria-labelledby="documents-gate-title"
        className="mx-auto flex max-w-3xl flex-col gap-6"
        data-ui
      >
        <PageHeader
          titleId="documents-gate-title"
          title={doc.title}
          description={t('documents.gate.lead', { count: missing.length })}
        />
        <SignDocument key={doc.id} doc={doc} onFailure={onFailure} />
        {failed && (
          <div className="flex flex-wrap items-center gap-3">
            <p className="text-tertiary text-sm">{t('documents.gate.unavailable')}</p>
            <Button size="sm" color="secondary" onPress={() => setSkipped(true)}>
              {t('documents.gate.skip')}
            </Button>
          </div>
        )}
      </section>
    </GateFrame>
  );
}
