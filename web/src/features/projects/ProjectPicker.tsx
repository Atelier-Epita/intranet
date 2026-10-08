import { useQuery } from '@tanstack/react-query';
import { ButtonUtility } from '@ui/base/buttons/button-utility';
import { cx } from '@ui/utils/cx';
import { XClose } from '@untitledui/icons';
import { type ReactNode, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { getProject, listProjects } from '../../api/projects';
import type { Project } from '../../api/projectTypes';
import { AsyncPicker } from '../../components/form/AsyncPicker';
import { projectKeys } from './queries';

export interface ProjectPickerProps {
  /** Selected project ID ('' when none). */
  value: string;
  onChange: (id: string, project?: Project) => void;
  /** Visible label. Without it the picker is named "Projet" (legacy external `<label>`). */
  label?: string;
  hint?: ReactNode;
  /** Validation code shown under the picker. */
  error?: string;
  isRequired?: boolean;
  /** Input id, so that an external `<label htmlFor>` points at the picker. */
  id?: string;
  /** Kept for compatibility with the legacy `Field` wrapper (unused). */
  name?: string;
  'aria-invalid'?: boolean;
  'aria-describedby'?: string;
  /** Restricts the search to a site. */
  site?: string;
  disabled?: boolean;
  className?: string;
}

/**
 * Project search-as-you-type picker (AsyncPicker): type at least two characters to search
 * projects by name or tag. The selected project's name is shown, falling back to its ID when it
 * cannot be read; a clear button removes the selection.
 */
export function ProjectPicker({
  value,
  onChange,
  label,
  hint,
  error,
  isRequired,
  id,
  site,
  disabled,
  className,
  'aria-invalid': ariaInvalid,
}: ProjectPickerProps) {
  const { t } = useTranslation();
  const [picked, setPicked] = useState<Pick<Project, 'id' | 'name'> | null>(null);
  const known = picked?.id === value ? picked : null;
  const resolved = useQuery({
    queryKey: projectKeys.detail(value),
    queryFn: ({ signal }) => getProject(value, signal),
    enabled: Boolean(value) && !known,
    retry: false,
    staleTime: 5 * 60_000,
  });
  const selectedLabel = value ? (known?.name ?? resolved.data?.name ?? value) : undefined;

  return (
    <div className={cx('flex min-w-0 items-end gap-1', className)}>
      <AsyncPicker<Project>
        id={id}
        className="min-w-0 flex-1"
        label={label}
        aria-label={label ? undefined : t('projects.picker.label')}
        hint={hint}
        error={error ?? (ariaInvalid ? 'invalid' : undefined)}
        isRequired={isRequired}
        isDisabled={disabled}
        placeholder={t('projects.picker.placeholder')}
        value={value}
        selectedLabel={selectedLabel}
        onChange={(next, project) => {
          if (project) setPicked({ id: project.id, name: project.name });
          onChange(next, project);
        }}
        search={async (q, signal) => (await listProjects({ q, site, limit: 10 }, signal)).items}
        queryKey={[...projectKeys.lists(), 'picker', site]}
        getId={(p) => p.id}
        getLabel={(p) => p.name}
        getDescription={(p) => p.site_id}
      />
      {value && !disabled && (
        <ButtonUtility
          className={cx('mb-1.5', (hint || error) && 'mb-8')}
          color="tertiary"
          size="xs"
          icon={XClose}
          tooltip={t('projects.picker.clear')}
          aria-label={t('projects.picker.clear')}
          onPress={() => {
            setPicked(null);
            onChange('');
          }}
        />
      )}
    </div>
  );
}
