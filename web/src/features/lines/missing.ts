import { type LinePlace, optionsOf, type TreeLine } from './lineOrder';
import { missingFields, type PersonalizationValue } from './personalization';
import { type CatalogueRef, groupOptions, type LineCatalogue } from './useLineCatalogue';

type Line = TreeLine & CatalogueRef & { personalization: readonly PersonalizationValue[] };

/** What a line still needs before the order can be confirmed. */
export interface MissingParts {
  fields: string[];
  groups: string[];
}

/** Required fields and option groups of a line without anything yet; empty while loading. */
export function missingParts<L extends Line>(
  catalogue: LineCatalogue,
  lines: readonly L[],
  line: L,
): MissingParts {
  const configuration = catalogue.configurationOf(line.product_id);
  if (!configuration || catalogue.isLoading) return { fields: [], groups: [] };
  const options = optionsOf(lines, line.key);
  return {
    fields: missingFields(configuration.fields, line.personalization).map((f) => f.label),
    groups: groupOptions(catalogue, line, options)
      .groups.filter(
        ({ group }) =>
          group.required &&
          !options.some((o) => catalogue.covers(group.category_id, catalogue.categoryOf(o))),
      )
      .map(({ group }) => group.name),
  };
}

export interface MissingLine<L extends TreeLine> {
  place: LinePlace<L>;
  /** Names of the fields and option groups to fill in. */
  labels: string[];
}

/** Lines to complete, in order. */
export const missingLines = <L extends Line>(
  catalogue: LineCatalogue,
  places: readonly LinePlace<L>[],
): MissingLine<L>[] => {
  const lines = places.map((p) => p.line);
  return places
    .map((place) => {
      const { fields, groups } = missingParts(catalogue, lines, place.line);
      return { place, labels: [...fields, ...groups] };
    })
    .filter((m) => m.labels.length > 0);
};
