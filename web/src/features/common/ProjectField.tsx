import { useQuery } from '@tanstack/react-query';
import { Button } from '@ui/base/buttons/button';
import { useTranslation } from 'react-i18next';
import { getProject, listProjects } from '../../api/projects';
import type { Project } from '../../api/projectTypes';
import { AsyncPicker } from '../../components/form/AsyncPicker';
import { projectKeys } from '../projects/queries';

export interface ProjectFieldProps {
  label: string;
  /** Selected project ID ('' when none). */
  value: string;
  onChange: (id: string) => void;
  /** Restricts the search to a site. */
  site?: string;
  error?: string;
  hint?: string;
  isDisabled?: boolean;
  className?: string;
}

/**
 * Project search-as-you-type field (name or tag, 2 characters minimum) with a clear button;
 * the selected project's name is resolved from its ID.
 */
export function ProjectField({
  label,
  value,
  onChange,
  site,
  error,
  hint,
  isDisabled,
  className,
}: ProjectFieldProps) {
  const { t } = useTranslation();
  const resolved = useQuery({
    queryKey: projectKeys.detail(value),
    queryFn: ({ signal }) => getProject(value, signal),
    enabled: Boolean(value),
    retry: false,
    staleTime: 5 * 60_000,
  });
  const selectedLabel = value ? (resolved.data?.name ?? value) : undefined;
  return (
    <div className={className ?? 'flex min-w-0 flex-col gap-1'}>
      <AsyncPicker<Project>
        label={label}
        value={value}
        onChange={(id) => onChange(id)}
        search={(q, signal) => listProjects({ q, site, limit: 10 }, signal).then((p) => p.items)}
        queryKey={[...projectKeys.lists(), 'picker', site ?? '']}
        getId={(p) => p.id}
        getLabel={(p) => p.name}
        getDescription={(p) => p.site_id}
        selectedLabel={selectedLabel}
        placeholder={t('projects.picker.placeholder')}
        error={error}
        hint={hint}
        isDisabled={isDisabled}
      />
      {value && !isDisabled && (
        <Button
          color="link-gray"
          size="sm"
          className="self-start"
          aria-label={`${t('ui.picker.clear')} : ${label}`}
          onPress={() => onChange('')}
        >
          {t('ui.picker.clear')}
        </Button>
      )}
    </div>
  );
}
