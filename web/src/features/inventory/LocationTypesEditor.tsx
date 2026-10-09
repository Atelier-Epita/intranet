import { useMutation, useQueryClient } from '@tanstack/react-query';
import { Button } from '@ui/base/buttons/button';
import { Plus, Trash01 } from '@untitledui/icons';
import { type FormEvent, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { createLocationType, deleteLocationType, updateLocationType } from '../../api/inventoryOps';
import type { LocationType } from '../../api/inventoryTypes';
import { ProblemAlert, useProblemMessage } from '../../app/ProblemAlert';
import { QueryState } from '../../app/QueryState';
import { TextInput } from '../../components/form/fields';
import { useConfirm } from '../../components/overlay/ConfirmDialog';
import { toast } from '../../components/toast';
import { inventoryKeys, useLocationTypes } from './queries';

const KEY = /^[a-z][a-z0-9_]{0,31}$/;

/** Node types of a site (key immutable; rename, reorder, add, delete unused). */
export function LocationTypesEditor({ site }: { site: string }) {
  const { t } = useTranslation();
  const types = useLocationTypes(site);
  return (
    <section aria-labelledby="location-types" className="flex flex-col gap-3">
      <h3 id="location-types" className="font-semibold text-md text-primary">
        {t('inventory.locationTypes.title')}
      </h3>
      <QueryState query={types}>
        {(list) => (
          <ul className="flex flex-col gap-2">
            {list.map((ty) => (
              <TypeRow key={ty.id} type={ty} />
            ))}
          </ul>
        )}
      </QueryState>
      <TypeForm site={site} next={(types.data?.length ?? 0) * 10} />
    </section>
  );
}

function TypeRow({ type }: { type: LocationType }) {
  const { t } = useTranslation();
  const client = useQueryClient();
  const confirm = useConfirm();
  const problem = useProblemMessage();
  const [name, setName] = useState(type.name);
  const [order, setOrder] = useState(String(type.order));
  const refresh = () => client.invalidateQueries({ queryKey: inventoryKeys.types(type.site_id) });
  const save = useMutation({
    mutationFn: () =>
      updateLocationType(type.id, { key: type.key, name: name.trim(), order: Number(order) }),
    onSuccess: () => {
      toast.success(t('common.saved'));
      return refresh();
    },
  });
  const remove = useMutation({
    mutationFn: () => deleteLocationType(type.id),
    onSuccess: refresh,
    onError: (err) => toast.error(problem(err)),
  });
  return (
    <li className="rounded-xl bg-secondary p-3 ring-1 ring-secondary">
      <form
        className="flex flex-wrap items-end gap-3"
        aria-label={type.key}
        onSubmit={(e) => {
          e.preventDefault();
          if (name.trim()) save.mutate();
        }}
      >
        <code className="w-full font-semibold text-primary text-sm sm:w-auto sm:self-center">
          {type.key}
        </code>
        <TextInput
          label={t('inventory.locationTypes.name')}
          maxLength={64}
          className="min-w-0 flex-1 basis-40"
          value={name}
          onChange={setName}
        />
        <TextInput
          label={t('inventory.locationTypes.order')}
          type="number"
          inputMode="numeric"
          className="w-24"
          value={order}
          onChange={setOrder}
        />
        <div className="flex gap-2">
          <Button type="submit" size="md" color="secondary" isLoading={save.isPending}>
            {t('common.save')}
          </Button>
          <Button
            size="md"
            color="tertiary-destructive"
            iconLeading={Trash01}
            aria-label={`${t('common.delete')} ${type.name}`}
            onPress={async () => {
              const ok = await confirm({
                title: t('inventory.locationTypes.deleteConfirm', { name: type.name }),
                confirmLabel: t('common.delete'),
                destructive: true,
              });
              if (ok) remove.mutate();
            }}
          />
        </div>
      </form>
      {save.isError && (
        <div className="mt-3">
          <ProblemAlert error={save.error} />
        </div>
      )}
    </li>
  );
}

function TypeForm({ site, next }: { site: string; next: number }) {
  const { t } = useTranslation();
  const client = useQueryClient();
  const [key, setKey] = useState('');
  const [name, setName] = useState('');
  const mutation = useMutation({
    mutationFn: () => createLocationType(site, { key, name: name.trim(), order: next }),
    onSuccess: () => {
      setKey('');
      setName('');
      toast.success(t('inventory.locationTypes.created'));
      return client.invalidateQueries({ queryKey: inventoryKeys.types(site) });
    },
  });
  const badKey = key !== '' && !KEY.test(key);
  function onSubmit(e: FormEvent) {
    e.preventDefault();
    if (KEY.test(key) && name.trim()) mutation.mutate();
  }
  return (
    <form
      className="flex flex-wrap items-end gap-3"
      onSubmit={onSubmit}
      aria-label={t('inventory.locationTypes.add')}
    >
      <TextInput
        label={t('inventory.locationTypes.key')}
        isRequired
        className="min-w-0 flex-1 basis-40"
        value={key}
        error={badKey ? 'invalid' : undefined}
        hint={t('inventory.locationTypes.keyHint')}
        onChange={setKey}
      />
      <TextInput
        label={t('inventory.locationTypes.name')}
        isRequired
        maxLength={64}
        className="min-w-0 flex-1 basis-40"
        value={name}
        onChange={setName}
      />
      <Button type="submit" size="md" iconLeading={Plus} isLoading={mutation.isPending}>
        {t('inventory.locationTypes.add')}
      </Button>
      {mutation.isError && (
        <div className="w-full">
          <ProblemAlert error={mutation.error} />
        </div>
      )}
    </form>
  );
}
