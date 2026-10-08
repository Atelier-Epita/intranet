import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { type FormEvent, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { getPreferences, updatePreferences } from '../../api/notifications';
import { CHANNELS, type Channel, type Preferences } from '../../api/notificationTypes';
import { ProblemAlert } from '../../app/ProblemAlert';
import { QueryState } from '../../app/QueryState';
import styles from './Notifications.module.css';
import { notificationKeys, typeLabelKey } from './queries';

/** Preference matrix: notification types × channels. */
export function PreferencesForm() {
  const query = useQuery({
    queryKey: notificationKeys.prefs,
    queryFn: ({ signal }) => getPreferences(signal),
  });
  return <QueryState query={query}>{(prefs) => <Matrix prefs={prefs} />}</QueryState>;
}

type Selection = Record<string, Channel[]>;

function selectionOf(prefs: Preferences): Selection {
  return Object.fromEntries(prefs.types.map((e) => [e.type, e.channels]));
}

function Matrix({ prefs }: { prefs: Preferences }) {
  const { t } = useTranslation();
  const client = useQueryClient();
  const [selection, setSelection] = useState<Selection>(() => selectionOf(prefs));
  const [saved, setSaved] = useState(false);
  const save = useMutation({
    mutationFn: updatePreferences,
    onSuccess: (next) => {
      client.setQueryData(notificationKeys.prefs, next);
      setSelection(selectionOf(next));
      setSaved(true);
    },
  });

  function toggle(type: string, channel: Channel, on: boolean) {
    setSaved(false);
    setSelection((s) => {
      const current = s[type] ?? [];
      const next = on ? [...current, channel] : current.filter((c) => c !== channel);
      return { ...s, [type]: CHANNELS.filter((c) => next.includes(c)) };
    });
  }

  function onSubmit(e: FormEvent) {
    e.preventDefault();
    save.mutate(selection);
  }

  function onReset() {
    setSaved(false);
    save.mutate(
      Object.fromEntries(prefs.types.filter((p) => p.customised).map((p) => [p.type, null])),
    );
  }

  return (
    <form onSubmit={onSubmit}>
      <div className="table-wrap">
        <table className={`table ${styles.matrix}`}>
          <thead>
            <tr>
              <th scope="col">{t('notifications.prefs.type')}</th>
              {CHANNELS.map((c) => (
                <th key={c} scope="col">
                  {t(`notifications.channels.${c}`)}
                </th>
              ))}
            </tr>
          </thead>
          <tbody>
            {prefs.types.map((entry) => {
              const label = t(typeLabelKey(entry.type), { defaultValue: entry.type });
              return (
                <tr key={entry.type}>
                  <th scope="row">
                    {label}{' '}
                    <span className="muted">
                      (
                      {t(`notifications.categories.${entry.category}`, {
                        defaultValue: entry.category,
                      })}
                      {entry.opt_in ? `, ${t('notifications.prefs.optIn')}` : ''})
                    </span>
                  </th>
                  {CHANNELS.map((c) => (
                    <td key={c}>
                      <input
                        type="checkbox"
                        aria-label={`${label} — ${t(`notifications.channels.${c}`)}`}
                        checked={(selection[entry.type] ?? []).includes(c)}
                        onChange={(e) => toggle(entry.type, c, e.target.checked)}
                      />
                    </td>
                  ))}
                </tr>
              );
            })}
          </tbody>
        </table>
      </div>
      {save.error ? <ProblemAlert error={save.error} /> : null}
      {saved && (
        <p className="success" role="status">
          {t('notifications.prefs.saved')}
        </p>
      )}
      <div className="actions">
        <button type="submit" className="button button-primary" disabled={save.isPending}>
          {t('notifications.prefs.save')}
        </button>
        <button type="button" className="button" disabled={save.isPending} onClick={onReset}>
          {t('notifications.prefs.reset')}
        </button>
      </div>
    </form>
  );
}
