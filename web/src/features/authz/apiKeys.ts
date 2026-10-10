import type { ApiKey } from '../../api/authzTypes';
import type { StatusTone } from '../../components/StatusBadge';
import { PATTERNS } from '../../lib/forms';

export type KeyState = 'active' | 'revoked' | 'expired';

/** Lifecycle state of a key. */
export function keyState(key: ApiKey, now = Date.now()): KeyState {
  if (key.revoked_at) return 'revoked';
  if (key.expires_at && Date.parse(key.expires_at) <= now) return 'expired';
  return 'active';
}

export const KEY_STATE_TONES: Record<KeyState, StatusTone> = {
  active: 'success',
  revoked: 'error',
  expired: 'gray',
};

/** Parses one CIDR per line (or comma); returns the list or the validation code. */
export function parseCidrs(text: string): { cidrs: string[]; error?: string } {
  const cidrs = text
    .split(/[\n,]/)
    .map((s) => s.trim())
    .filter(Boolean);
  if (cidrs.length > 50) return { cidrs, error: 'max' };
  if (cidrs.some((c) => !PATTERNS.cidr.test(c))) return { cidrs, error: 'invalid_cidr' };
  return { cidrs };
}
