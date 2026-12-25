import { Button } from '@ui/base/buttons/button';
import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import type { Personalization, PersonalizationFile } from '../../../api/personalizationTypes';
import type { ProductionItem } from '../../../api/projectProductionTypes';
import { CopyButton } from '../../../components/CopyButton';
import { FileButton } from '../../../components/FileButton';
import { PanelSection } from '../../../components/PanelSection';
import { FileImage } from '../../../components/PhotoGallery';
import { isImage } from '../../lines/personalization';
import { allOptions, isLive, itemTitle } from './items';

/** Pictures shown before "Show all". */
const FEW = 6;

const isPicture = (f: PersonalizationFile) => isImage(f) && f.content_type !== 'image/svg+xml';

/** Texts, files and pictures given for one element. */
function Values({ values }: { values: readonly Personalization[] }) {
  const { t } = useTranslation();
  const [all, setAll] = useState(false);
  return (
    <dl className="flex flex-col gap-3">
      {values.map((v) => {
        const pictures = (v.files ?? []).filter(isPicture);
        const files = (v.files ?? []).filter((f) => !isPicture(f));
        const shown = all ? pictures : pictures.slice(0, FEW);
        return (
          <div key={v.key} className="flex flex-col gap-1.5">
            <dt className="text-tertiary text-sm">{v.label}</dt>
            {v.text && (
              <dd className="flex items-start justify-between gap-2">
                <span className="text-md text-primary min-w-0 font-medium break-words whitespace-pre-line">
                  {v.text}
                </span>
                <span className="shrink-0">
                  <CopyButton value={v.text} label={t('projects.production.copyText')} />
                </span>
              </dd>
            )}
            {shown.length > 0 && (
              <dd>
                <ul className="grid grid-cols-[repeat(auto-fill,minmax(7rem,1fr))] gap-3">
                  {shown.map((f) => (
                    <li key={f.id} className="min-w-0">
                      <FileImage fileId={f.id} alt={f.name} />
                      <span className="text-tertiary block truncate text-xs">{f.name}</span>
                    </li>
                  ))}
                </ul>
                {shown.length < pictures.length && (
                  <Button color="link-color" size="sm" onPress={() => setAll(true)}>
                    {t('projects.production.allPictures', { count: pictures.length })}
                  </Button>
                )}
              </dd>
            )}
            {files.length > 0 && (
              <dd className="flex flex-wrap gap-2">
                {files.map((f) => (
                  <FileButton key={f.id} id={f.id} label={f.name} />
                ))}
              </dd>
            )}
          </div>
        );
      })}
    </dl>
  );
}

const filled = (item: ProductionItem) =>
  (item.personalization ?? []).filter((p) => p.text || (p.files?.length ?? 0) > 0);

/** Everything to put on an item: its own texts and files, then the ones of each live option. */
export function ToApply({ item }: { item: ProductionItem }) {
  const { t } = useTranslation();
  const parts = [item, ...allOptions(item).filter(isLive)].flatMap((part) => {
    const values = filled(part);
    return values.length > 0 ? [{ part, values }] : [];
  });
  if (parts.length === 0) return null;
  return (
    <PanelSection title={t('projects.production.toApply')}>
      <ul className="flex flex-col gap-3">
        {parts.map(({ part, values }) => (
          <li key={part.id} className="border-secondary flex flex-col gap-2 rounded-lg border p-3">
            {part.id !== item.id && (
              <p className="text-primary text-sm font-semibold">{itemTitle(part)}</p>
            )}
            <Values values={values} />
          </li>
        ))}
      </ul>
    </PanelSection>
  );
}
