import { keepPreviousData, useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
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
} from '../../api/salesTypes';
import { ProblemAlert } from '../../app/ProblemAlert';
import { useSession } from '../../app/SessionContext';
import { DataTable, type RowAction } from '../../components/data-table/DataTable';
import { EmptyState } from '../../components/EmptyState';
import { mergeFieldErrors } from '../../components/form/errors';
import { FileUpload } from '../../components/form/FileUpload';
import { FormModal } from '../../components/form/FormModal';
import { SelectField, TextAreaField, TextInput } from '../../components/form/fields';
import { useConfirm } from '../../components/overlay/ConfirmDialog';
import { toast } from '../../components/toast';
import { Permissions as P } from '../../lib/permissions';
import { useCursorPagination } from '../../lib/useCursorPagination';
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
export function ProductAssets({ productId }: { productId: string }) {
  const { t } = useTranslation();
  const { can } = useSession();
  const client = useQueryClient();
  const confirm = useConfirm();
  const pager = useCursorPagination(productId);
  const [role, setRole] = useState<AssetRole>('design');
  const [scope, setScope] = useState<AssetScope>('order');
  const [editing, setEditing] = useState<Asset | null>(null);
  const [error, setError] = useState<unknown>(null);
  const key = salesKeys.assets(productId);
  const query = useQuery({
    queryKey: [...key, pager.cursor],
    queryFn: ({ signal }) => listAssets(productId, { cursor: pager.cursor }, signal),
    placeholderData: keepPreviousData,
  });
  const refresh = () => client.invalidateQueries({ queryKey: key });
  const upload = useMutation({
    mutationFn: async (file: File) => {
      const stored = await uploadFile(file, { owner: productArn(productId), purpose: role });
      return createAsset(productId, {
        file_id: stored.id,
        name: file.name,
        role,
        scope,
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
              const ok = await confirm({
                title: t('sales.assets.deleteConfirm', { name: a.name }),
                destructive: true,
                confirmLabel: t('common.delete'),
              });
              if (!ok) return;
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
          <div className="grid gap-3 sm:grid-cols-2">
            <SelectField
              label={t('sales.assets.fields.role')}
              value={role}
              onChange={(r) => setRole(r as AssetRole)}
              options={ASSET_ROLES.map((r) => ({ id: r, label: t(`sales.assets.roles.${r}`) }))}
            />
            <SelectField
              label={t('sales.assets.fields.scope')}
              value={scope}
              onChange={(s) => setScope(s as AssetScope)}
              options={ASSET_SCOPES.map((s) => ({ id: s, label: t(`sales.assets.scopes.${s}`) }))}
            />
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
        rows={query.data?.items}
        getRowId={(a) => a.id}
        isLoading={query.isPending}
        error={query.error}
        onRetry={() => void query.refetch()}
        empty={<EmptyState compact title={t('sales.assets.empty')} />}
        onRowAction={(a) => void open(a)}
        rowActions={actions}
        pagination={pager.props(query.data?.next_cursor)}
        columns={[
          {
            id: 'name',
            header: t('sales.assets.fields.name'),
            isRowHeader: true,
            cell: (a) => <span className="block max-w-56 truncate">{a.name}</span>,
          },
          {
            id: 'role',
            header: t('sales.assets.fields.role'),
            cell: (a) => t(`sales.assets.roles.${a.role}`),
          },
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
          productId={productId}
          asset={editing}
          onClose={() => setEditing(null)}
          onSaved={refresh}
        />
      )}
    </section>
  );
}

function AssetEditModal({
  productId,
  asset,
  onClose,
  onSaved,
}: {
  productId: string;
  asset: Asset;
  onClose: () => void;
  onSaved: () => void;
}) {
  const { t } = useTranslation();
  const [v, setV] = useState<AssetInput>({
    name: asset.name,
    role: asset.role,
    scope: asset.scope,
    notes: asset.notes,
  });
  const [errors, setErrors] = useState<Record<string, string>>({});
  const save = useMutation({
    mutationFn: (input: AssetInput) => updateAsset(productId, asset.id, input),
    onSuccess: () => {
      toast.success(t('common.saved'));
      onSaved();
      onClose();
    },
  });
  const all = mergeFieldErrors(errors, save.error);
  return (
    <FormModal
      isOpen
      onOpenChange={(o) => !o && onClose()}
      title={asset.name}
      onSubmit={() => {
        const found: Record<string, string> = v.name.trim() ? {} : { name: 'required' };
        setErrors(found);
        if (!found.name) save.mutate({ ...v, name: v.name.trim(), notes: v.notes.trim() });
      }}
      isSubmitting={save.isPending}
      error={save.error}
    >
      <TextInput
        label={t('sales.assets.fields.name')}
        isRequired
        maxLength={200}
        value={v.name}
        error={all.name}
        onChange={(name) => setV((c) => ({ ...c, name }))}
      />
      <SelectField
        label={t('sales.assets.fields.role')}
        value={v.role}
        onChange={(role) => setV((c) => ({ ...c, role: role as AssetRole }))}
        options={ASSET_ROLES.map((r) => ({ id: r, label: t(`sales.assets.roles.${r}`) }))}
      />
      <SelectField
        label={t('sales.assets.fields.scope')}
        value={v.scope}
        onChange={(scope) => setV((c) => ({ ...c, scope: scope as AssetScope }))}
        options={ASSET_SCOPES.map((s) => ({ id: s, label: t(`sales.assets.scopes.${s}`) }))}
      />
      <TextAreaField
        label={t('sales.assets.fields.notes')}
        rows={3}
        maxLength={2000}
        value={v.notes}
        error={all.notes}
        onChange={(notes) => setV((c) => ({ ...c, notes }))}
      />
    </FormModal>
  );
}
