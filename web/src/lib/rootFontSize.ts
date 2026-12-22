/** Pixels in one rem: the root size follows the screen (styles/global.css). */
export function rootFontSize(): number {
  if (typeof document === 'undefined') return 16;
  return Number.parseFloat(getComputedStyle(document.documentElement).fontSize) || 16;
}
