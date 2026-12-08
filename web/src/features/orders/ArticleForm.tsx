import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { Button } from '@ui/base/buttons/button';
import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import { listFiles, uploadFile } from '../../api/files';
import { saveArticle } from '../../api/orders';
import { type Article, type Operation, TECHNIQUES, ZONES } from '../../api/orderTypes';
import { getProject, projectArn } from '../../api/projects';
import { ProblemAlert } from '../../app/ProblemAlert';
import { FileUpload } from '../../components/form/FileUpload';
import { FormModal } from '../../components/form/FormModal';
import { CheckboxField, SelectField, TextAreaField, TextInput } from '../../components/form/fields';
import { projectKeys } from '../projects/queries';
import { fieldErrors, orderKeys } from './shared';

const NONE = 'none';

const BLANK: Operation = {
  id: '',
  label: '',
  zone: 'back',
  technique: 'embroidery',
  minutes: 10,
  personalised: false,
};

/** Files of the order's project, with an upload field. */
function useProjectFiles(id: string) {
  const client = useQueryClient();
  const project = useQuery({
    queryKey: projectKeys.detail(id),
    queryFn: ({ signal }) => getProject(id, signal),
  });
  const owner = project.data ? projectArn(project.data) : '';
  const files = useQuery({
    queryKey: ['files', 'owner', owner, 'order'],
    queryFn: ({ signal }) => listFiles(owner, { limit: 100 }, signal),
    enabled: owner !== '',
  });
  const upload = useMutation({
    mutationFn: (file: File) => uploadFile(file, { owner, purpose: 'document' }),
    onSuccess: () => client.invalidateQueries({ queryKey: ['files', 'owner', owner] }),
  });
  return { files: files.data?.items ?? [], upload };
}

/** Create or edit an article: garment, sizes, markings and their files. */
export function ArticleForm({
  id,
  article,
  onClose,
}: {
  id: string;
  article?: Article;
  onClose: () => void;
}) {
  const { t } = useTranslation();
  const client = useQueryClient();
  const { files, upload } = useProjectFiles(id);
  const [label, setLabel] = useState(article?.label ?? '');
  const [color, setColor] = useState(article?.color ?? '');
  const [sizes, setSizes] = useState(article?.sizes.join(' ') ?? 'XS S M L XL XXL');
  const [sheet, setSheet] = useState(article?.sheet_file_id ?? '');
  const [mockup, setMockup] = useState(article?.mockup_file_ids[0] ?? '');
  const [operations, setOperations] = useState<Operation[]>(article?.operations ?? [BLANK]);
  const change = (index: number, patch: Partial<Operation>) =>
    setOperations(operations.map((o, i) => (i === index ? { ...o, ...patch } : o)));
  const fileOptions = [
    { id: NONE, label: t('orders.files.none') },
    ...files.map((f) => ({ id: f.id, label: f.name })),
  ];
  const picked = (v: string) => (v === NONE ? '' : v);
  const save = useMutation({
    mutationFn: () =>
      saveArticle(
        id,
        {
          label,
          color,
          sizes: sizes.split(/[\s,;]+/).filter(Boolean),
          operations,
          sheet_file_id: sheet,
          mockup_file_ids: mockup ? [mockup, ...(article?.mockup_file_ids.slice(1) ?? [])] : [],
        },
        article?.id,
      ),
    onSuccess: () => {
      void client.invalidateQueries({ queryKey: orderKeys.all });
      onClose();
    },
  });

  const errors = fieldErrors(save.error);

  return (
    <FormModal
      isOpen
      variant="slideout"
      onOpenChange={(open) => !open && onClose()}
      title={t(article ? 'orders.setup.edit' : 'orders.setup.add')}
      onSubmit={() => save.mutate()}
      isSubmitting={save.isPending}
      error={save.error}
    >
      <TextInput
        label={t('orders.fields.label')}
        value={label}
        onChange={setLabel}
        error={errors.label}
        isRequired
      />
      <TextInput label={t('orders.fields.color')} value={color} onChange={setColor} />
      <TextInput
        label={t('orders.fields.sizes')}
        hint={t('orders.fields.sizesHint')}
        error={errors.sizes}
        value={sizes}
        onChange={setSizes}
      />
      <FileUpload
        label={t('orders.files.upload')}
        hint={t('orders.files.uploadHint')}
        value={null}
        isDisabled={upload.isPending}
        onChange={(file) => file && upload.mutate(file)}
      />
      {upload.isError && <ProblemAlert error={upload.error} />}
      <SelectField
        label={t('orders.files.sheet')}
        value={sheet || NONE}
        onChange={(v) => setSheet(picked(v))}
        options={fileOptions}
      />
      <SelectField
        label={t('orders.files.mockupField')}
        value={mockup || NONE}
        onChange={(v) => setMockup(picked(v))}
        options={fileOptions}
      />
      {operations.map((o, i) => (
        // Rows are only appended or removed; the index keeps focus while typing.
        // biome-ignore lint/suspicious/noArrayIndexKey: new operations have no ID yet.
        <fieldset key={i} className="flex flex-col gap-3 rounded-xl p-3 ring-1 ring-secondary">
          <legend className="px-1 font-semibold text-primary text-sm">
            {t('orders.setup.operation', { number: i + 1 })}
          </legend>
          <TextInput
            label={t('orders.fields.operation')}
            error={errors[`operations[${i}].label`]}
            value={o.label}
            onChange={(v) => change(i, { label: v })}
            isRequired
          />
          <div className="grid gap-3 sm:grid-cols-3">
            <SelectField
              label={t('orders.fields.technique')}
              value={o.technique}
              onChange={(v) => change(i, { technique: v as Operation['technique'] })}
              options={TECHNIQUES.map((v) => ({ id: v, label: t(`orders.techniques.${v}`) }))}
            />
            <SelectField
              label={t('orders.fields.zone')}
              value={o.zone}
              onChange={(v) => change(i, { zone: v as Operation['zone'] })}
              options={ZONES.map((v) => ({ id: v, label: t(`orders.zones.${v}`) }))}
            />
            <TextInput
              label={t('orders.fields.minutes')}
              value={String(o.minutes)}
              onChange={(v) => change(i, { minutes: Number(v.replace(/\D/g, '')) })}
              inputMode="numeric"
            />
          </div>
          <SelectField
            label={t('orders.files.machine')}
            value={o.file_id || NONE}
            onChange={(v) => change(i, { file_id: picked(v) })}
            options={fileOptions}
          />
          <TextAreaField
            label={t('orders.fields.notes')}
            value={o.notes ?? ''}
            onChange={(v) => change(i, { notes: v })}
          />
          <CheckboxField
            label={t('orders.fields.personalised')}
            hint={t('orders.fields.personalisedHint')}
            checked={o.personalised}
            onChange={(personalised) => change(i, { personalised })}
          />
          {operations.length > 1 && (
            <Button
              color="link-destructive"
              size="sm"
              className="self-start"
              onPress={() => setOperations(operations.filter((_, j) => j !== i))}
            >
              {t('orders.setup.removeOperation')}
            </Button>
          )}
        </fieldset>
      ))}
      <Button
        color="secondary"
        className="self-start"
        onPress={() => setOperations([...operations, BLANK])}
      >
        {t('orders.setup.addOperation')}
      </Button>
    </FormModal>
  );
}
