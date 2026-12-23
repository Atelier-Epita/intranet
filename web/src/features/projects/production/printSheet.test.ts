import { describe, expect, it } from 'vitest';
import { labelSize, printHtml, sheetHtml } from './printSheet';

const svg = (w: number, h: number) => `<svg xmlns="x" width="${w}mm" height="${h}mm"><g/></svg>`;

describe('label sheet', () => {
  it('reads the size of a label', () => {
    expect(labelSize(svg(62, 100))).toEqual({ width: 62, height: 100 });
    expect(labelSize('<svg/>')).toEqual({ width: 62, height: 29 });
  });

  it('puts the labels on A4 paper at their size', () => {
    const html = sheetHtml([svg(62, 29), svg(62, 100)], 'sheet', 'A <b>');
    expect(html).toContain('size: A4');
    expect(html).toContain('width: 62mm; height: 100mm;');
    expect(html).toContain('A &lt;b&gt;');
    // Labels are pictures: nothing of theirs is part of the page.
    expect(html).not.toContain('<svg');
  });

  it('gives each format its own page on a label printer', () => {
    const html = sheetHtml([svg(62, 29), svg(62, 100), svg(62, 29)], 'single', 'Labels');
    expect(html.match(/@page/g)).toHaveLength(2);
    expect(html).toContain('@page l62x100 { size: 62mm 100mm; margin: 0; }');
    expect(html).toContain('page: l62x29;');
  });

  it('prints from a hidden frame', async () => {
    const done = printHtml('<p>x</p>');
    const frame = document.querySelector('iframe') as HTMLIFrameElement;
    let printed = 0;
    if (frame.contentWindow) frame.contentWindow.print = () => printed++;
    frame.dispatchEvent(new Event('load'));
    await done;
    expect(printed).toBe(1);
    frame.remove();
  });
});
