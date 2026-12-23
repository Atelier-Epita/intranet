/** An asset that can be attached as a design. */
export interface DesignAsset {
  id: string;
  name: string;
}

export interface ParsedMapping {
  mapping: { code: string; asset_id: string }[];
  /** 1-based lines that could not be read or whose file is unknown. */
  errors: number[];
}

/**
 * Reads a "code;file name" list (separator `;`, `,` or tab, one line per piece) into a design
 * mapping. File names are matched with the asset names, ignoring case and spaces around them.
 */
export function parseMapping(text: string, assets: DesignAsset[]): ParsedMapping {
  const byName = new Map(assets.map((a) => [a.name.trim().toLowerCase(), a.id]));
  const out: ParsedMapping = { mapping: [], errors: [] };
  text.split(/\r?\n/).forEach((raw, i) => {
    const line = raw.trim();
    if (!line) return;
    const cut = line.search(/[;,\t]/);
    const code = cut < 0 ? '' : line.slice(0, cut).trim();
    const name = cut < 0 ? '' : line.slice(cut + 1).trim();
    const id = byName.get(name.toLowerCase());
    if (!code || !id) {
      out.errors.push(i + 1);
      return;
    }
    out.mapping.push({ code, asset_id: id });
  });
  return out;
}
