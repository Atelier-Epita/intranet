import { useMutation } from '@tanstack/react-query';
import { ButtonUtility } from '@ui/base/buttons/button-utility';
import { File04, Trash01, UploadCloud02 } from '@untitledui/icons';
import { useId } from 'react';
import { useTranslation } from 'react-i18next';
import type { PersonalizationField } from '../../api/personalizationTypes';
import { ProblemAlert } from '../../app/ProblemAlert';
import { FilePickButton } from '../../components/FilePickButton';
import { type FieldErrors, useErrorMessage } from '../../components/form/errors';
import { SelectField, TextAreaField } from '../../components/form/fields';
import { StatusBadge } from '../../components/StatusBadge';
import { FileThumb } from './FileValueView';
import {
  entriesOf,
  type FieldEntry,
  type FileValue,
  isFilled,
  isImage,
  type PersonalizationValue,
  withValue,
} from './personalization';

export interface PersonalizationInputsProps {
  fields: readonly PersonalizationField[];
  values: readonly PersonalizationValue[];
  onChange: (values: PersonalizationValue[]) => void;
  /** Keyed `<prefix><field key>`. */
  errors: FieldErrors;
  prefix: string;
  /** Files of the other lines, offered again. */
  known: readonly FileValue[];
  /** Turns a picked file into a value; omitted when files cannot be added here. */
  attach?: (file: File) => FileValue | Promise<FileValue>;
  /** Why files cannot be added. */
  attachHint?: string;
}

/** Texts, files and pictures asked by an article. */
export function PersonalizationInputs(props: PersonalizationInputsProps) {
  const { fields, values, onChange, errors, prefix } = props;
  const { t } = useTranslation();
  const entries = entriesOf(fields, values);
  if (entries.length === 0) return null;
  return (
    <div className="flex flex-col gap-3">
      <p className="text-secondary text-sm font-medium">{t('sales.options.personalization')}</p>
      {entries.map((entry) => {
        const set = (patch: Partial<PersonalizationValue>) =>
          onChange(withValue(values, { ...entry, ...patch }));
        const error = errors[`${prefix}${entry.key}`];
        const isMissing = entry.required && !isFilled(entry);
        return entry.type === 'text' ? (
          <TextAreaField
            key={entry.key}
            label={entry.label}
            isRequired={entry.required}
            rows={entry.maxLength > 40 ? 2 : 1}
            maxLength={entry.maxLength}
            value={entry.text}
            error={error}
            hint={
              isMissing
                ? [entry.help, t('sales.lines.missingHint')].filter(Boolean).join(' · ')
                : entry.help
            }
            onChange={(text) => set({ text })}
          />
        ) : (
          <FilesField
            key={entry.key}
            {...props}
            entry={entry}
            error={error}
            isMissing={isMissing}
            onFiles={(files) => set({ files })}
          />
        );
      })}
    </div>
  );
}

interface FilesFieldProps extends PersonalizationInputsProps {
  entry: FieldEntry;
  error?: string;
  isMissing: boolean;
  onFiles: (files: FileValue[]) => void;
}

function FilesField({
  entry,
  error,
  isMissing,
  known,
  attach,
  attachHint,
  onFiles,
}: FilesFieldProps) {
  const { t } = useTranslation();
  const labelId = useId();
  const message = useErrorMessage()(error);
  const image = entry.type === 'image';
  const room = entry.maxFiles - entry.files.length;
  const add = useMutation({
    mutationFn: (files: File[]) => Promise.all((attach ? files : []).map((f) => attach?.(f))),
    onSuccess: (added) => onFiles([...entry.files, ...added.filter((f) => f !== undefined)]),
  });
  const again = known.filter(
    (f) => (!image || isImage(f)) && !entry.files.some((used) => used.id === f.id),
  );
  return (
    // biome-ignore lint/a11y/useSemanticElements: a fieldset cannot be a flex column everywhere.
    <div role="group" aria-labelledby={labelId} className="flex flex-col gap-1.5">
      <p id={labelId} className="text-secondary flex items-center gap-2 text-sm font-medium">
        <span>
          {entry.label}
          {entry.required && <span className="text-brand-tertiary"> *</span>}
        </span>
        {isMissing && <StatusBadge tone="warning">{t('sales.lines.toProvide')}</StatusBadge>}
      </p>
      {entry.files.length > 0 && (
        <ul className="flex flex-col gap-2">
          {entry.files.map((file) => (
            <li key={file.id} className="flex items-center gap-3">
              {isImage(file) ? (
                <FileThumb file={file} />
              ) : (
                <File04 className="text-fg-quaternary size-5 shrink-0" aria-hidden="true" />
              )}
              <span className="text-primary min-w-0 flex-1 truncate text-sm">{file.name}</span>
              <ButtonUtility
                color="tertiary"
                size="xs"
                icon={Trash01}
                tooltip={t('sales.lines.removeFile', { name: file.name })}
                aria-label={t('sales.lines.removeFile', { name: file.name })}
                onPress={() => onFiles(entry.files.filter((f) => f.id !== file.id))}
              />
            </li>
          ))}
        </ul>
      )}
      {room > 0 && (
        <div className="flex flex-wrap items-end gap-2">
          {attach && (
            <FilePickButton
              label={t(image ? 'sales.lines.pickImage' : 'sales.lines.pickFile')}
              icon={UploadCloud02}
              accept={image ? 'image/*' : ''}
              multiple={room > 1}
              disabled={add.isPending}
              onFiles={(files) => files.length > 0 && add.mutate(files.slice(0, room))}
            />
          )}
          {again.length > 0 && (
            <SelectField
              className="min-w-48 flex-1"
              label={t('sales.lines.reuse')}
              value=""
              onChange={(id) => {
                const file = again.find((f) => f.id === id);
                if (file) onFiles([...entry.files, file]);
              }}
              options={again.map((f) => ({ id: f.id, label: f.name }))}
            />
          )}
        </div>
      )}
      {add.isPending && (
        <p role="status" className="text-tertiary text-sm">
          {t('sales.lines.uploading')}
        </p>
      )}
      {add.isError && <ProblemAlert error={add.error} />}
      {message && (
        <p role="alert" className="text-error-primary text-sm">
          {message}
        </p>
      )}
      {(entry.help || (!attach && attachHint)) && (
        <p className="text-tertiary text-sm">
          {[entry.help, !attach && attachHint].filter(Boolean).join(' · ')}
        </p>
      )}
    </div>
  );
}
