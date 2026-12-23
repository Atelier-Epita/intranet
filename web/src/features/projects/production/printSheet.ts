/** `sheet`: as many labels as fit on A4 paper; `single`: one label per page, for a label printer. */
export type SheetLayout = 'sheet' | 'single';

const SIZE = /<svg[^>]*\swidth="(\d+(?:\.\d+)?)mm"[^>]*\sheight="(\d+(?:\.\d+)?)mm"/;

/** Size of a label in millimetres, read from its SVG. */
export function labelSize(svg: string): { width: number; height: number } {
  const [, width = '62', height = '29'] = SIZE.exec(svg) ?? [];
  return { width: Number(width), height: Number(height) };
}

/** Printable page holding the labels at their real size. */
export function sheetHtml(svgs: readonly string[], layout: SheetLayout, title: string): string {
  const sizes = svgs.map(labelSize);
  const names = sizes.map(({ width, height }) => `l${width}x${height}`.replaceAll('.', '_'));
  const pages =
    layout === 'sheet'
      ? '@page { size: A4; margin: 10mm; }'
      : // Formats may differ: each one has its own page size.
        [
          ...new Set(
            sizes.map(
              ({ width, height }, i) =>
                `@page ${names[i]} { size: ${width}mm ${height}mm; margin: 0; }`,
            ),
          ),
        ].join('\n');
  // A picture cannot run anything, whatever the label holds.
  const images = svgs.map((svg, i) => {
    const { width, height } = sizes[i] ?? labelSize(svg);
    const page = layout === 'single' ? `page: ${names[i]};` : '';
    return `<img alt="" src="data:image/svg+xml,${encodeURIComponent(svg)}" style="width: ${width}mm; height: ${height}mm; ${page}">`;
  });
  const body =
    layout === 'sheet'
      ? 'display: flex; flex-wrap: wrap; align-content: flex-start; gap: 4mm;'
      : 'display: block;';
  const image = layout === 'sheet' ? 'break-inside: avoid;' : 'display: block; break-after: page;';
  return `<!doctype html><html><head><meta charset="utf-8"><title>${escapeHtml(title)}</title><style>
${pages}
body { margin: 0; ${body} }
img { ${image} }
</style></head><body>${images.join('')}</body></html>`;
}

const escapeHtml = (s: string) =>
  s.replaceAll('&', '&amp;').replaceAll('<', '&lt;').replaceAll('>', '&gt;');

/** Opens the print dialog of the browser on a page, without leaving the current one. */
export function printHtml(html: string): Promise<void> {
  return new Promise((resolve, reject) => {
    const frame = document.createElement('iframe');
    frame.setAttribute('aria-hidden', 'true');
    frame.tabIndex = -1;
    // Not `display: none`, which some browsers print as an empty page.
    frame.style.cssText = 'position: fixed; right: 0; bottom: 0; width: 0; height: 0; border: 0;';
    frame.srcdoc = html;
    frame.addEventListener('load', async () => {
      const view = frame.contentWindow;
      if (!view) {
        frame.remove();
        reject(new Error('no print window'));
        return;
      }
      await Promise.all([...view.document.images].map((i) => i.decode().catch(() => undefined)));
      view.addEventListener('afterprint', () => setTimeout(() => frame.remove()));
      view.print();
      resolve();
    });
    document.body.append(frame);
  });
}
