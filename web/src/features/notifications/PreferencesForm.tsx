import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { Button } from '@ui/base/buttons/button';
import { Edit01, RefreshCcw01 } from '@untitledui/icons';
import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import { getPreferences, updatePreferences } from '../../api/notifications';
import { CHANNELS, type Channel, type Preferences } from '../../api/notificationTypes';
import { ProblemAlert } from '../../app/ProblemAlert';
import { QueryState } from '../../app/QueryState';
import { FormModal } from '../../components/form/FormModal';
import { CheckboxField } from '../../components/form/fields';
import { useConfirm } from '../../components/overlay/ConfirmDialog';
import { useRouteOverlay } from '../../components/overlay/useRouteOverlay';
import { StatusBadge } from '../../components/StatusBadge';
import { toast } from '../../components/toast';
import { notificationKeys, typeLabelKey } from './queries';

type Selection = Record<string, Channel[]>;

function selectionOf(prefs: Preferences): Selection {
  return Object.fromEntries(prefs.types.map((e) => [e.type, e.channels]));
}

/** Channels of each notification type, edited in a modal (types × channels matrix). */
export function PreferencesForm() {
  const query = useQuery({
    queryKey: notificationKeys.prefs,
    queryFn: ({ signal }) => getPreferences(signal),
  });
  return <QueryState query={query}>{(prefs) => <Summary prefs={prefs} />}</QueryState>;
}

function useSave() {
  const { t } = useTranslation();
  const client = useQueryClient();
  return useMutation({
    mutationFn: updatePreferences,
    onSuccess: (next) => {
      client.setQueryData(notificationKeys.prefs, next);
      toast.success(t('notifications.prefs.saved'));
    },
  });
}

function Summary({ prefs }: { prefs: Preferences }) {
  const { t } = useTranslation();
  const confirm = useConfirm();
  const edit = useRouteOverlay('notification-prefs');
  const reset = useSave();
  const label = (type: string) =>
    t(typeLabelKey(type) as 'notifications.label', { defaultValue: type });

  async function onReset() {
    const ok = await confirm({
      title: t('notifications.prefs.reset'),
      description: t('notifications.prefs.resetConfirm'),
      confirmLabel: t('notifications.prefs.reset'),
    });
    if (ok) {
      reset.mutate(
        Object.fromEntries(prefs.types.filter((p) => p.customised).map((p) => [p.type, null])),
      );
    }
  }

  return (
    <div className="flex flex-col gap-4">
      <ul className="divide-y divide-secondary rounded-xl ring-1 ring-secondary">
        {prefs.types.map((entry) => (
          <li key={entry.type} className="flex flex-wrap items-center gap-x-4 gap-y-2 px-4 py-3">
            <div className="min-w-0 flex-1 basis-48">
              <p className="font-medium text-primary text-sm">{label(entry.type)}</p>
              <p className="text-tertiary text-xs">
                {t(`notifications.categories.${entry.category}` as 'notifications.label', {
                  defaultValue: entry.category,
                })}
                {entry.opt_in ? ` · ${t('notifications.prefs.optIn')}` : ''}
                {entry.customised ? ` · ${t('notifications.prefs.customised')}` : ''}
              </p>
            </div>
            <span className="flex flex-wrap gap-1">
              {entry.channels.length === 0 ? (
                <StatusBadge dot={false}>{t('notifications.prefs.none')}</StatusBadge>
              ) : (
                entry.channels.map((c) => (
                  <StatusBadge key={c} tone="brand" dot={false}>
                    {t(`notifications.channels.${c}`)}
                  </StatusBadge>
                ))
              )}
            </span>
          </li>
        ))}
      </ul>
      {reset.isError && <ProblemAlert error={reset.error} />}
      <div className="flex flex-wrap gap-3">
        <Button size="sm" iconLeading={Edit01} onPress={() => edit.open()}>
          {t('notifications.prefs.edit')}
        </Button>
        {prefs.types.some((p) => p.customised) && (
          <Button
            size="sm"
            color="secondary"
            iconLeading={RefreshCcw01}
            onPress={onReset}
            isLoading={reset.isPending}
          >
            {t('notifications.prefs.reset')}
          </Button>
        )}
      </div>
      {edit.isOpen && <MatrixModal prefs={prefs} onClose={edit.close} />}
    </div>
  );
}

function MatrixModal({ prefs, onClose }: { prefs: Preferences; onClose: () => void }) {
  const { t } = useTranslation();
  const [selection, setSelection] = useState<Selection>(() => selectionOf(prefs));
  const save = useSave();

  function toggle(type: string, channel: Channel, on: boolean) {
    setSelection((s) => {
      const current = s[type] ?? [];
      const next = on ? [...current, channel] : current.filter((c) => c !== channel);
      return { ...s, [type]: CHANNELS.filter((c) => next.includes(c)) };
    });
  }

  return (
    <FormModal
      isOpen
      onOpenChange={(open) => !open && onClose()}
      title={t('notifications.prefs.edit')}
      description={t('notifications.prefs.lead')}
      size="lg"
      onSubmit={() => save.mutate(selection, { onSuccess: onClose })}
      isSubmitting={save.isPending}
      error={save.error}
      submitLabel={t('notifications.prefs.save')}
    >
      <div className="flex flex-col divide-y divide-secondary">
        {prefs.types.map((entry) => {
          const label = t(typeLabelKey(entry.type) as 'notifications.label', {
            defaultValue: entry.type,
          });
          return (
            <fieldset
              key={entry.type}
              className="flex flex-col gap-2 py-3 sm:flex-row sm:items-center"
            >
              <legend className="float-left mb-1 w-full font-medium text-primary text-sm sm:mb-0 sm:w-56 sm:shrink-0">
                {label}
              </legend>
              <div className="flex flex-wrap gap-x-5 gap-y-2">
                {CHANNELS.map((c) => (
                  <CheckboxField
                    key={c}
                    label={t(`notifications.channels.${c}`)}
                    checked={(selection[entry.type] ?? []).includes(c)}
                    onChange={(on) => toggle(entry.type, c, on)}
                  />
                ))}
              </div>
            </fieldset>
          );
        })}
      </div>
    </FormModal>
  );
}
