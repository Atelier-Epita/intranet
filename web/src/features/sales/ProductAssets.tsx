import { useMutation, useQueryClient } from '@tanstack/react-query';
import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import { fileUrl, uploadFile } from '../../api/files';
import { createAsset, deleteAsset, listAssets, productArn, updateAsset } from '../../api/sales';
import {
  ASSET_ROLES,
  ASSET_SCOPES,
  type Asset,
  type AssetInput,
  type AssetRole,
  type AssetScope,
  type Attribute,
  type Product,
} from '../../api/salesTypes';
import { ProblemAlert } from '../../app/ProblemAlert';
import { useSession } from '../../app/SessionContext';
import { DataTable, type RowAction } from '../../components/data-table/DataTable';
import { EmptyState } from '../../components/EmptyState';
import { FileUpload } from '../../components/form/FileUpload';
import { FormModal } from '../../components/form/FormModal';
import { SelectField, TextAreaField, TextInput } from '../../components/form/fields';
import { bindFields, useFormValues } from '../../components/form/formValues';
import { useFormSave } from '../../components/form/useFormSave';
import { useConfirmDelete } from '../../components/overlay/ConfirmDialog';
import { toast } from '../../components/toast';
import { Permissions as P } from '../../lib/permissions';
import { usePagedList } from '../../lib/usePagedList';
import { salesKeys } from './access';

/** Accepted upload extensions (files service formats useful for products). */
const ACCEPT = [
  '.pdf',
  '.svg',
  '.png',
  '.jpg',
  '.jpeg',
  '.webp',
  '.txt',
  '.dst',
  '.pes',
  '.jef',
  '.exp',
  '.stl',
  '.obj',
  '.3mf',
  '.step',
  '.stp',
];

/** Files attached to a product (designs, quote texts, references): upload, open, edit, delete. */
export function ProductAssets({
  product,
  schema = [],
}: {
  product: Product;
  /** Names the axes of the variants. */
  schema?: readonly Attribute[];
}) {
  const productId = product.id;
  const { t } = useTranslation();
  const { can } = useSession();
  const client = useQueryClient();
  const confirm = useConfirmDelete();
  const [target, setTarget] = useFormValues<AssetTarget>({
    role: 'design',
    scope: 'order',
    values: {},
  });
  const [editing, setEditing] = useState<Asset | null>(null);
  const [error, setError] = useState<unknown>(null);
  const key = salesKeys.assets(productId);
  const list = usePagedList(key, {}, (page, signal) => listAssets(productId, page, signal), {
    limit: null,
  });
  const refresh = () => client.invalidateQueries({ queryKey: key });
  const upload = useMutation({
    mutationFn: async (file: File) => {
      const stored = await uploadFile(file, { owner: productArn(productId), purpose: target.role });
      return createAsset(productId, {
        ...target,
        file_id: stored.id,
        name: file.name,
        notes: '',
      });
    },
    onSuccess: (a) => {
      toast.success(t('sales.assets.uploaded', { name: a.name }));
      void refresh();
    },
  });
  const canUpload = can(P.salesAssetCreate) && can(P.salesProductUpdate);

  async function open(a: Asset) {
    setError(null);
    try {
      const { url } = await fileUrl(a.file_id, 'original');
      window.open(url, '_blank', 'noopener');
    } catch (err) {
      setError(err);
    }
  }

  const actions = (a: Asset): RowAction[] => [
    { id: 'open', label: t('sales.assets.open'), onAction: () => void open(a) },
    ...(can(P.salesAssetUpdate)
      ? [{ id: 'edit', label: t('common.edit'), onAction: () => setEditing(a) }]
      : []),
    ...(can(P.salesAssetDelete)
      ? [
          {
            id: 'delete',
            label: t('common.delete'),
            destructive: true,
            onAction: async () => {
              if (!(await confirm(t('sales.assets.deleteConfirm', { name: a.name })))) return;
              try {
                await deleteAsset(productId, a.id);
                toast.success(t('sales.deleted'));
                void refresh();
              } catch (err) {
                setError(err);
              }
            },
          },
        ]
      : []),
  ];

  return (
    <section
      aria-labelledby="assets-title"
      className="flex flex-col gap-4 border-secondary border-t pt-4"
    >
      <h3 id="assets-title" className="font-semibold text-md text-primary">
        {t('sales.assets.title')}
      </h3>
      {canUpload && (
        <div className="flex flex-col gap-3 rounded-lg bg-secondary p-3">
          <div className="grid @md:grid-cols-2 gap-3">
            <TargetFields value={target} onChange={setTarget} product={product} schema={schema} />
          </div>
          <FileUpload
            label={t('sales.assets.upload')}
            hint={t('sales.assets.hint')}
            accept={ACCEPT}
            value={null}
            isDisabled={upload.isPending}
            onChange={(file) => file && upload.mutate(file)}
          />
          {upload.isPending && (
            <p role="status" className="text-sm text-tertiary">
              {t('sales.assets.uploading')}
            </p>
          )}
          {upload.isError && <ProblemAlert error={upload.error} />}
        </div>
      )}
      {error ? <ProblemAlert error={error} /> : null}
      <DataTable<Asset>
        label={t('sales.assets.title')}
        {...list}
        getRowId={(a) => a.id}
        empty={<EmptyState compact title={t('sales.assets.empty')} />}
        onRowAction={(a) => void open(a)}
        rowActions={actions}
        columns={[
          {
            id: 'name',
            header: t('sales.assets.fields.name'),
            isRowHeader: true,
            cell: (a) => <span className="block max-w-[max(14rem,30cqi)] truncate">{a.name}</span>,
          },
          {
            id: 'role',
            header: t('sales.assets.fields.role'),
            cell: (a) => t(`sales.assets.roles.${a.role}`),
          },
          ...(product.variants.length > 0
            ? [
                {
                  id: 'variant',
                  header: t('sales.assets.fields.variant'),
                  cell: (a: Asset) =>
                    Object.values(a.values ?? {}).join(' / ') || t('sales.assets.everyVariant'),
                },
              ]
            : []),
          {
            id: 'scope',
            header: t('sales.assets.fields.scope'),
            hideBelow: 'sm',
            cell: (a) => t(`sales.assets.scopes.${a.scope}`),
          },
        ]}
      />
      {editing && (
        <AssetEditModal
          product={product}
          schema={schema}
          asset={editing}
          onClose={() => setEditing(null)}
        />
      )}
    </section>
  );
}

type AssetTarget = Pick<AssetInput, 'role' | 'scope' | 'values'>;

/** What a file is and what it applies to. */
function TargetFields({
  value,
  onChange,
  product,
  schema,
}: {
  value: AssetTarget;
  onChange: (patch: Partial<AssetTarget>) => void;
  product: Product;
  schema: readonly Attribute[];
}) {
  const { t } = useTranslation();
  const axes = product.variants.length > 0 ? product.variant_axes : [];
  return (
    <>
      <SelectField
        label={t('sales.assets.fields.role')}
        value={value.role}
        onChange={(role) => onChange({ role: role as AssetRole })}
        options={ASSET_ROLES.map((r) => ({ id: r, label: t(`sales.assets.roles.${r}`) }))}
      />
      <SelectField
        label={t('sales.assets.fields.scope')}
        value={value.scope}
        onChange={(scope) => onChange({ scope: scope as AssetScope })}
        options={ASSET_SCOPES.map((s) => ({ id: s, label: t(`sales.assets.scopes.${s}`) }))}
      />
      {axes.map((axis) => {
        const { [axis]: chosen = '', ...others } = value.values ?? {};
        const all = t('sales.assets.everyVariant');
        return (
          <SelectField
            key={axis}
            label={schema.find((a) => a.key === axis)?.label ?? axis}
            value={chosen}
            placeholder={all}
            onChange={(x) => onChange({ values: x ? { ...others, [axis]: x } : others })}
            options={[
              { id: '', label: all },
              ...[...new Set(product.variants.map((v) => v.values[axis] ?? ''))]
                .filter(Boolean)
                .map((x) => ({ id: x, label: x })),
            ]}
          />
        );
      })}
    </>
  );
}

function AssetEditModal({
  product,
  schema,
  asset,
  onClose,
}: {
  product: Product;
  schema: readonly Attribute[];
  asset: Asset;
  onClose: () => void;
}) {
  const { t } = useTranslation();
  const [v, set] = useFormValues<AssetInput>({
    name: asset.name,
    role: asset.role,
    scope: asset.scope,
    notes: asset.notes,
    values: asset.values ?? {},
  });
  const form = useFormSave({
    validate: () => ({
      input: { ...v, name: v.name.trim(), notes: v.notes.trim() },
      errors: { name: v.name.trim() ? undefined : 'required' },
    }),
    save: (input) => updateAsset(product.id, asset.id, input),
    invalidate: [salesKeys.assets(product.id)],
    onSaved: onClose,
  });
  const field = bindFields(v, set, form.errors);
  return (
    <FormModal onClose={onClose} title={asset.name} {...form.modal}>
      <TextInput
        label={t('sales.assets.fields.name')}
        isRequired
        maxLength={200}
        {...field('name')}
      />
      {form.errors.values && (
        <p role="alert" className="text-error-primary text-sm">
          {t('sales.assets.noVariant')}
        </p>
      )}
      <TargetFields value={v} onChange={set} product={product} schema={schema} />
      <TextAreaField
        label={t('sales.assets.fields.notes')}
        rows={3}
        maxLength={2000}
        {...field('notes')}
      />
    </FormModal>
  );
}
