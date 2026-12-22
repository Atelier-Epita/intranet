import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { Link } from '@tanstack/react-router';
import { Button } from '@ui/base/buttons/button';
import { ShoppingBag01 } from '@untitledui/icons';
import { useTranslation } from 'react-i18next';
import { updateItem } from '../../api/inventory';
import type { Item } from '../../api/inventoryTypes';
import { listMemberTrainings } from '../../api/members';
import { ProblemAlert } from '../../app/ProblemAlert';
import { useSession } from '../../app/SessionContext';
import { Columns } from '../../components/Columns';
import { DetailList, type DetailRow } from '../../components/DetailList';
import { Notice } from '../../components/Notice';
import { PhotoGallery } from '../../components/PhotoGallery';
import { PhotoUpload } from '../../components/PhotoUpload';
import { StatusBadge } from '../../components/StatusBadge';
import { formatDate, formatDateTime } from '../../lib/dates';
import { Permissions } from '../../lib/permissions';
import { ResourceLink } from '../hovercard/HoverCard';
import { useTrainingTypes } from '../members/queries';
import { LocationBreadcrumb } from './LocationSelect';
import { formatQuantity, inventoryKeys, itemArn, itemParents } from './queries';

const MAX_PHOTOS = 20;

/** Overview tab: properties, location, custody, trainings and photos. */
export function ItemOverview({ item }: { item: Item }) {
  const { t, i18n } = useTranslation();
  const { can } = useSession();
  const lang = i18n.language;
  const unit = t(`inventory.units.${item.unit ?? 'piece'}`);
  const p = item.purchase;
  const rows: DetailRow[] = [
    [t('inventory.fields.category'), item.category],
    [t('inventory.fields.brand'), item.brand],
    [t('inventory.fields.model'), item.model],
    [t('inventory.fields.serial'), item.serial],
    [t('inventory.fields.site'), item.site_id],
    [t('inventory.fields.location'), <LocationBreadcrumb key="loc" id={item.location_id} />],
    [
      t('inventory.fields.project'),
      item.project_id ? (
        <ResourceLink key="project" kind="project" id={item.project_id} />
      ) : undefined,
    ],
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
  if (p?.price !== undefined || p?.date || p?.supplier) {
    rows.push([
      t('inventory.fields.purchase'),
      [p.supplier, p.price !== undefined ? `${p.price} €` : '', formatDate(p.date, lang)]
        .filter(Boolean)
        .join(' · '),
    ]);
  }
  for (const [key, value] of Object.entries(item.custom_fields ?? {})) rows.push([key, value]);

  return (
    <Columns side={<ItemPhotos item={item} />}>
      {item.description && <p className="whitespace-pre-line text-secondary">{item.description}</p>}
      {item.custody?.sheet_id && (
        <Notice tone="warning" role="status">
          {t('inventory.custody', { date: formatDateTime(item.custody.since, lang) })}{' '}
          <Link
            to="/app/borrowing"
            search={{ panel: 'sheet', id: item.custody.sheet_id }}
            className="font-semibold underline"
          >
            {t('inventory.custodyLink')}
          </Link>
        </Notice>
      )}
      {item.status === 'available' &&
        !item.custody?.sheet_id &&
        can(Permissions.borrowingCreate) && (
          <Button
            size="lg"
            iconLeading={ShoppingBag01}
            className="max-sm:w-full sm:self-start"
            href={`/app/borrowing?modal=sheet-new&add=${encodeURIComponent(item.id)}`}
          >
            {t('inventory.borrow')}
          </Button>
        )}
      <DetailList rows={rows} />
      <RequiredTrainings ids={item.required_training_type_ids ?? []} />
    </Columns>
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
    <section aria-labelledby="item-trainings" className="flex flex-col gap-3">
      <h3 id="item-trainings" className="font-semibold text-md text-primary">
        {t('inventory.trainings.title')}
      </h3>
      <ul className="flex flex-col gap-2">
        {ids.map((id) => (
          <li key={id} className="flex flex-wrap items-center gap-2 text-sm">
            <span className="min-w-0">{name(id)}</span>
            {mine.isSuccess && (
              <StatusBadge tone={active.has(id) ? 'success' : 'error'}>
                {active.has(id) ? t('inventory.trainings.ok') : t('inventory.trainings.missing')}
              </StatusBadge>
            )}
          </li>
        ))}
      </ul>
      {missing.length > 0 && (
        <Notice tone="warning" role="note">
          {t('inventory.trainings.warning')}
        </Notice>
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
    <section aria-labelledby="item-photos" className="flex flex-col gap-3">
      <h3 id="item-photos" className="font-semibold text-md text-primary">
        {t('inventory.photos.title')}
      </h3>
      <PhotoGallery
        fileIds={photos}
        alt={t('inventory.photos.alt', { name: item.name })}
        onRemove={
          editable ? (id) => mutation.mutate((list) => list.filter((x) => x !== id)) : undefined
        }
      />
      {editable && (
        <PhotoUpload
          label={t('inventory.photos.add')}
          owner={itemArn(item)}
          parents={itemParents(item)}
          purpose="photo"
          disabled={mutation.isPending || photos.length >= MAX_PHOTOS}
          onUploaded={(file) => mutation.mutate((list) => [...list, file.id])}
        />
      )}
      {mutation.isError && <ProblemAlert error={mutation.error} />}
    </section>
  );
}
