import { Button } from '@ui/base/buttons/button';
import { type PointerEvent, useEffect, useId, useRef, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { CheckboxField } from './form/fields';

type Point = [number, number];
const WIDTH = 600;
const HEIGHT = 200;

function escapeXml(text: string): string {
  return text.replace(/[<>&"']/g, (c) => `&#${c.charCodeAt(0)};`);
}

/** Serialises strokes as an SVG document (no hard-coded colour: `currentColor`). */
export function signatureSvg(strokes: Point[][], width = WIDTH, height = HEIGHT): string {
  const d = strokes
    .filter((s) => s.length > 0)
    .map((s) => s.map(([x, y], i) => `${i ? 'L' : 'M'}${x.toFixed(1)} ${y.toFixed(1)}`).join(' '))
    .join(' ');
  return (
    `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 ${width} ${height}" width="${width}" height="${height}">` +
    `<path d="${d}" fill="none" stroke="currentColor" stroke-width="3" stroke-linecap="round" stroke-linejoin="round"/></svg>`
  );
}

/** Typed signature (accessible alternative to drawing). */
export function typedSignatureSvg(name: string): string {
  return (
    `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 ${WIDTH} ${HEIGHT}" width="${WIDTH}" height="${HEIGHT}">` +
    `<text x="20" y="120" font-family="cursive" font-size="48" fill="currentColor">${escapeXml(name)}</text></svg>`
  );
}

export interface SignaturePadProps {
  /** Name used by the typed alternative. */
  signerName: string;
  /** Receives the SVG file, or null when the pad is empty. */
  onChange: (file: File | null) => void;
}

/** On-screen signature (finger, stylus or mouse) with a typed-name alternative. */
export function SignaturePad({ signerName, onChange }: SignaturePadProps) {
  const { t } = useTranslation();
  const id = useId();
  const canvasRef = useRef<HTMLCanvasElement>(null);
  const strokes = useRef<Point[][]>([]);
  const drawing = useRef(false);
  const [typed, setTyped] = useState(false);
  const [empty, setEmpty] = useState(true);
  const onChangeRef = useRef(onChange);
  onChangeRef.current = onChange;

  useEffect(() => {
    if (!typed) return;
    const name = signerName.trim();
    onChangeRef.current(name ? toFile(typedSignatureSvg(name)) : null);
  }, [typed, signerName]);

  function point(e: PointerEvent<HTMLCanvasElement>): Point {
    const rect = e.currentTarget.getBoundingClientRect();
    const sx = rect.width ? WIDTH / rect.width : 1;
    const sy = rect.height ? HEIGHT / rect.height : 1;
    return [(e.clientX - rect.left) * sx, (e.clientY - rect.top) * sy];
  }

  function draw() {
    const canvas = canvasRef.current;
    const ctx = canvas?.getContext('2d');
    if (!canvas || !ctx) return;
    ctx.clearRect(0, 0, WIDTH, HEIGHT);
    ctx.strokeStyle = getComputedStyle(canvas).color || 'currentColor';
    ctx.lineWidth = 3;
    ctx.lineCap = 'round';
    for (const stroke of strokes.current) {
      ctx.beginPath();
      stroke.forEach(([x, y], i) => {
        if (i) ctx.lineTo(x, y);
        else ctx.moveTo(x, y);
      });
      ctx.stroke();
    }
  }

  function start(e: PointerEvent<HTMLCanvasElement>) {
    drawing.current = true;
    e.currentTarget.setPointerCapture?.(e.pointerId);
    strokes.current.push([point(e)]);
  }

  function move(e: PointerEvent<HTMLCanvasElement>) {
    if (!drawing.current) return;
    strokes.current.at(-1)?.push(point(e));
    draw();
  }

  function end() {
    if (!drawing.current) return;
    drawing.current = false;
    setEmpty(false);
    onChange(toFile(signatureSvg(strokes.current)));
  }

  function clear() {
    strokes.current = [];
    setEmpty(true);
    draw();
    onChange(null);
  }

  return (
    <div className="flex min-w-0 flex-col gap-2" data-ui>
      <span id={`${id}-label`} className="font-medium text-secondary text-sm">
        {t('signature.label')}
      </span>
      <span id={`${id}-hint`} className="text-sm text-tertiary">
        {t('signature.hint')}
      </span>
      {!typed && (
        <>
          <canvas
            ref={canvasRef}
            className="h-48 w-full cursor-crosshair touch-none rounded-xl bg-primary text-primary shadow-xs ring-1 ring-primary ring-inset"
            width={WIDTH}
            height={HEIGHT}
            role="img"
            aria-labelledby={`${id}-label`}
            aria-describedby={`${id}-hint`}
            onPointerDown={start}
            onPointerMove={move}
            onPointerUp={end}
            onPointerLeave={end}
          />
          <Button
            size="sm"
            color="secondary"
            className="self-start"
            isDisabled={empty}
            onPress={clear}
          >
            {t('signature.clear')}
          </Button>
        </>
      )}
      <CheckboxField
        label={t('signature.typed')}
        checked={typed}
        onChange={(checked) => {
          setTyped(checked);
          if (!checked) clear();
        }}
      />
    </div>
  );
}

function toFile(svg: string): File {
  return new File([svg], 'signature.svg', { type: 'image/svg+xml' });
}
