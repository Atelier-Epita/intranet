const ALPHABET = '0123456789ABCDEFGHJKMNPQRSTVWXYZ';

/** New ULID, for the records linked together before the server has stored them. */
export function ulid(now = Date.now()): string {
  let time = '';
  for (let i = 0, rest = now; i < 10; i++, rest = Math.floor(rest / 32)) {
    time = ALPHABET.charAt(rest % 32) + time;
  }
  const random = crypto.getRandomValues(new Uint8Array(16));
  return time + Array.from(random, (byte) => ALPHABET.charAt(byte % 32)).join('');
}
