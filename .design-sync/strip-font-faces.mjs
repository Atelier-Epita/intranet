// Drops @font-face rules (root-relative /assets URLs) from the compiled CSS; fonts ship via cfg.extraFonts instead.
import { readFileSync, writeFileSync } from 'node:fs';
const f = process.argv[2];
writeFileSync(f, readFileSync(f, 'utf8').replace(/@font-face\s*\{[^}]*\}/g, ''));
