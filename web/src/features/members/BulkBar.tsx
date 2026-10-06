import { useMutation, useQueryClient } from '@tanstack/react-query';
import { type FormEvent, useId, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { bulkMembers } from '../../api/members';
import { type BulkInput, type BulkResult, POLES, type Pole } from '../../api/memberTypes';
import { ProblemAlert } from '../../app/ProblemAlert';
import { useSession } from '../../app/SessionContext';
import { Permissions } from '../../lib/permissions';
import { memberKeys, statusLabel, useSites, useStatuses } from './queries';

type Choice = 'status' | 'poles' | 'sites' | 'delete' | 'restore';

/** Applies one action to the selected members and reports per-member failures. */
export function BulkBar({ ids, onDone }: { ids: string[]; onDone: () => void }) {
  const { t, i18n } = useTranslation();
  const { can } = useSession();
  const client = useQueryClient();
  const statuses = useStatuses();
  const sites = useSites();
  const id = useId();
  const choices: Choice[] = [
    ...(can(Permissions.membersUpdate) ? (['status', 'poles', 'sites'] as const) : []),
    ...(can(Permissions.membersDelete) ? (['delete', 'restore'] as const) : []),
  ];
  const [choice, setChoice] = useState<Choice | undefined>(choices[0]);
  const [status, setStatus] = useState('');
  const [poles, setPoles] = useState<Pole[]>([]);
  const [siteIds, setSiteIds] = useState<string[]>([]);
  const [result, setResult] = useState<BulkResult | null>(null);

  const mutation = useMutation({
    mutationFn: (input: BulkInput) => bulkMembers(input),
    onSuccess: (res) => {
      setResult(res);
      void client.invalidateQueries({ queryKey: memberKeys.all });
      if (res.results.every((r) => r.ok)) onDone();
    },
  });

  if (!choice) return null;

  function onSubmit(e: FormEvent) {
    e.preventDefault();
    setResult(null);
    const input: BulkInput =
      choice === 'delete' || choice === 'restore'
        ? { ids, action: choice }
        : choice === 'status'
          ? { ids, action: 'update', status }
          : choice === 'poles'
            ? { ids, action: 'update', poles }
            : { ids, action: 'update', site_ids: siteIds };
    mutation.mutate(input);
  }

  const toggle = <T,>(list: T[], value: T) =>
    list.includes(value) ? list.filter((v) => v !== value) : [...list, value];
  const failures = result?.results.filter((r) => !r.ok) ?? [];

  return (
    <form className="toolbar" aria-label={t('members.bulk.label')} onSubmit={onSubmit}>
      <strong>{t('members.bulk.selected', { count: ids.length })}</strong>
      <div className="field">
        <label htmlFor={`${id}-action`}>{t('members.bulk.action')}</label>
        <select
          id={`${id}-action`}
          className="input"
          value={choice}
          onChange={(e) => setChoice(e.target.value as Choice)}
        >
          {choices.map((c) => (
            <option key={c} value={c}>
              {t(`members.bulk.actions.${c}`)}
            </option>
          ))}
        </select>
      </div>
      {choice === 'status' && (
        <div className="field">
          <label htmlFor={`${id}-status`}>{t('members.fields.status')}</label>
          <select
            id={`${id}-status`}
            className="input"
            required
            value={status}
            onChange={(e) => setStatus(e.target.value)}
          >
            <option value="">{t('members.bulk.choose')}</option>
            {statuses.data?.map((s) => (
              <option key={s.key} value={s.key}>
                {statusLabel(statuses.data, s.key, i18n.language)}
              </option>
            ))}
          </select>
        </div>
      )}
      {choice === 'poles' && (
        <fieldset className="checks">
          <legend>{t('members.fields.poles')}</legend>
          {POLES.map((p) => (
            <label key={p}>
              <input
                type="checkbox"
                checked={poles.includes(p)}
                onChange={() => setPoles(toggle(poles, p))}
              />
              {t(`members.poles.${p}`)}
            </label>
          ))}
        </fieldset>
      )}
      {choice === 'sites' && (
        <fieldset className="checks">
          <legend>{t('members.fields.sites')}</legend>
          {sites.data?.map((s) => (
            <label key={s.id}>
              <input
                type="checkbox"
                checked={siteIds.includes(s.id)}
                onChange={() => setSiteIds(toggle(siteIds, s.id))}
              />
              {s.name}
            </label>
          ))}
        </fieldset>
      )}
      {choice === 'delete' && <p className="warning">{t('members.bulk.deleteWarning')}</p>}
      <button type="submit" className="button button-primary" disabled={mutation.isPending}>
        {t('members.bulk.apply')}
      </button>
      {mutation.isError && <ProblemAlert error={mutation.error} />}
      {result && (
        <div role="status">
          <p>{t('members.bulk.done', { ok: result.results.length - failures.length })}</p>
          {failures.length > 0 && (
            <ul>
              {failures.map((f) => (
                <li key={f.id}>
                  {f.id} : {t(`problem.${f.error}`, { defaultValue: f.error ?? '' })}
                </li>
              ))}
            </ul>
          )}
        </div>
      )}
    </form>
  );
}
