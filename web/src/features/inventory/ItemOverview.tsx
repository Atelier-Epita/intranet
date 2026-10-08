import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { Link } from '@tanstack/react-router';
import type { ReactNode } from 'react';
import { useTranslation } from 'react-i18next';
import { updateItem } from '../../api/inventory';
import type { Item } from '../../api/inventoryTypes';
import { listMemberTrainings } from '../../api/members';
import { ProblemAlert } from '../../app/ProblemAlert';
import { useSession } from '../../app/SessionContext';
import { PhotoGallery } from '../../components/PhotoGallery';
import { PhotoUpload } from '../../components/PhotoUpload';
import { formatDate, formatDateTime } from '../../lib/dates';
import { Permissions } from '../../lib/permissions';
import { useTrainingTypes } from '../members/queries';
import { ItemActions } from './ItemActions';
import { LabelSection } from './LabelSection';
import { LocationBreadcrumb } from './LocationSelect';
import { formatQuantity, inventoryKeys, itemArn, itemParents } from './queries';

/** Overview tab: properties, location, trainings, photos, actions and label. */
export function ItemOverview({ item }: { item: Item }) {
  const { t, i18n } = useTranslation();
  const lang = i18n.language;
  const unit = t(`inventory.units.${item.unit ?? 'piece'}`);
  const rows: [string, ReactNode][] = [
    [t('inventory.fields.category'), item.category],
    [t('inventory.fields.brand'), item.brand],
    [t('inventory.fields.model'), item.model],
    [t('inventory.fields.serial'), item.serial],
    [t('inventory.fields.site'), item.site_id],
    [t('inventory.fields.location'), <LocationBreadcrumb key="loc" id={item.location_id} />],
    [t('inventory.fields.project'), item.project_id],
    [t('inventory.fields.tags'), item.tags?.join(', ')],
    [t('inventory.fields.useCount'), item.use_count ? String(item.use_count) : undefined],
  ];
  if (item.kind === 'consumable') {
    rows.push(
      [t('inventory.fields.quantity'), formatQuantity(item.quantity, unit, lang)],
      [
        t('inventory.fields.threshold'),
        item.low_stock_threshold !== undefined
          ? formatQuantity(item.low_stock_threshold, unit, lang)
          : undefined,
      ],
      [
        t('inventory.fields.unitCost'),
        item.unit_cost !== undefined ? `${item.unit_cost} €` : undefined,
      ],
    );
  }
  if (item.purchase?.price !== undefined || item.purchase?.date || item.purchase?.supplier) {
    const p = item.purchase;
    rows.push([
      t('inventory.fields.purchase'),
      [p.supplier, p.price !== undefined ? `${p.price} €` : '', formatDate(p.date, lang)]
        .filter(Boolean)
        .join(' · '),
    ]);
  }
  for (const [key, value] of Object.entries(item.custom_fields ?? {})) rows.push([key, value]);

  return (
    <>
      {item.description && <p>{item.description}</p>}
      {item.custody?.sheet_id && (
        <p className="warning" role="status">
          {t('inventory.custody', { date: formatDateTime(item.custody.since, lang) })}{' '}
          <Link to="/app/borrowing/$sheetId" params={{ sheetId: item.custody.sheet_id }}>
            {t('inventory.custodyLink')}
          </Link>
        </p>
      )}
      <dl className="dl">
        {rows
          .filter(([, v]) => v !== undefined && v !== '' && v !== null)
          .map(([k, v]) => (
            <div key={k} className="dl-row">
              <dt>{k}</dt>
              <dd>{v}</dd>
            </div>
          ))}
      </dl>
      <RequiredTrainings ids={item.required_training_type_ids ?? []} />
      <ItemPhotos item={item} />
      <ItemActions item={item} />
      <LabelSection item={item} />
    </>
  );
}

/** Required trainings with an indicative warning for the ones the user lacks. */
function RequiredTrainings({ ids }: { ids: string[] }) {
  const { t } = useTranslation();
  const { me } = useSession();
  const types = useTrainingTypes();
  const mine = useQuery({
    queryKey: ['members', 'detail', me.id, 'trainings', 'all'],
    queryFn: ({ signal }) => listMemberTrainings(me.id, { limit: 200 }, signal),
    enabled: ids.length > 0,
    retry: false,
  });
  if (ids.length === 0) return null;
  const active = new Set(
    (mine.data?.items ?? []).filter((v) => v.active).map((v) => v.training_id),
  );
  const name = (id: string) => types.data?.find((ty) => ty.id === id)?.name ?? id;
  const missing = mine.isSuccess ? ids.filter((id) => !active.has(id)) : [];
  return (
    <section className="section" aria-labelledby="item-trainings">
      <h2 id="item-trainings">{t('inventory.trainings.title')}</h2>
      <ul>
        {ids.map((id) => (
          <li key={id}>
            {name(id)}{' '}
            {mine.isSuccess && (
              <span className={active.has(id) ? 'badge badge-accent' : 'badge badge-danger'}>
                {active.has(id) ? t('inventory.trainings.ok') : t('inventory.trainings.missing')}
              </span>
            )}
          </li>
        ))}
      </ul>
      {missing.length > 0 && (
        <p className="warning" role="note">
          {t('inventory.trainings.warning')}
        </p>
      )}
    </section>
  );
}

function ItemPhotos({ item }: { item: Item }) {
  const { t } = useTranslation();
  const { can } = useSession();
  const client = useQueryClient();
  const editable = can(Permissions.inventoryUpdate) && !item.deleted_at;
  // Serial scope: each change applies to the latest version (several photos at once).
  const mutation = useMutation({
    scope: { id: `item-photos-${item.id}` },
    mutationFn: (change: (photos: string[]) => string[]) => {
      const current = client.getQueryData<Item>(inventoryKeys.item(item.id)) ?? item;
      return updateItem(item.id, {
        photos: change(current.photos ?? []),
        version: current.version,
      });
    },
    onSuccess: (next) => client.setQueryData(inventoryKeys.item(item.id), next),
  });
  const photos = item.photos ?? [];
  return (
    <section className="section" aria-labelledby="item-photos">
      <h2 id="item-photos">{t('inventory.photos.title')}</h2>
      <PhotoGallery
        fileIds={photos}
        alt={t('inventory.photos.alt', { name: item.name })}
        onRemove={
          editable ? (id) => mutation.mutate((list) => list.filter((p) => p !== id)) : undefined
        }
      />
      {editable && (
        <PhotoUpload
          label={t('inventory.photos.add')}
          owner={itemArn(item)}
          parents={itemParents(item)}
          purpose="photo"
          disabled={mutation.isPending || photos.length >= 20}
          onUploaded={(file) => mutation.mutate((list) => [...list, file.id])}
        />
      )}
      {mutation.isError && <ProblemAlert error={mutation.error} />}
    </section>
  );
}
