// field.js: where each point of the field stands. The outputs in results/ give counts and one time, not a place for every packet,
// so the points are set evenly: 175 rows, and in each row a place every so often. A nearer view shows the places between them:
// each level halves the spacing. A far view shows the levels up to 0 on a wide window (one point for every 100 requests), up to -1
// or -2 on a narrower one (one for every 200 or 400); with level 7 each packet has its point. `node site/field.js` counts them against site/data.js.
export const ROWS = 175, COLS = 688, TILE = 256, LOW = -4, FINE = 7;
export const hash = (a, b, c) => { let h = Math.imul(a ^ 0x9e3779b9, 0x85ebca6b) ^ Math.imul((b + 0x165667b1) | 0, 0xc2b2ae35) ^ Math.imul((c + 0x27d4eb2f) | 0, 0x9e3779b1); h ^= h >>> 15; h = Math.imul(h, 0x2c1b3c6d); h ^= h >>> 12; h = Math.imul(h, 0x297a2d39); return (h ^ (h >>> 15)) >>> 0; };
export const cols = (j) => (j <= 0 ? COLS >> -j : COLS << j);       // how many places a row has from the first snapshot to the last, with the levels up to j
const PHASE = new Uint32Array(ROWS).map((_, r) => hash(977, r, 3));  // where a row's first place is, as a part of the widest spacing: no two rows stand in step
/** Row r's places with the levels up to j are at (m + phase) spacings of that level, m from 0. */
export const phase = (r, j) => (j > LOW ? (PHASE[r] << (j - LOW)) >>> 0 : PHASE[r]) / 4294967296;
const own = (j, m, r) => j === LOW || (((m - (PHASE[r] >>> (32 - (j - LOW)))) & 1) === 1);   // false where place m is a coarser level's
// a place is left empty where its second number is under these: so many that a far view holds one point for every 400, 200 or 100 requests, and the named second its packets
export const KEEP = { farther: 17808430, far: 18469524, field: 17425949, fine: 1835559851 };
const keep = (j) => (j < -1 ? KEEP.farther : j === -1 ? KEEP.far : j === 0 ? KEEP.field : j === FINE ? KEEP.fine : 0);
/** The points that level j adds in 256 places: xs in places from the tile's first, us from 0 (top) to 1, start[c] the first point of place c.
 *  Only the finest level stands a little off its places along its row (a sixth of the spacing at most): the others are exactly on them. */
export function tile(j, k) {
  const c0 = k * TILE, n = Math.min(TILE, cols(j) - c0), xs = new Float32Array(n * ROWS), us = new Float32Array(n * ROWS), start = new Uint32Array(n + 1), least = keep(j), off = j === FINE ? 0.3 : 0;
  let at = 0;
  for (let c = 0; c < n; c++) {
    start[c] = at;
    for (let r = 0; r < ROWS; r++) {
      if (!own(j, c0 + c, r) || (least && hash(j + 77, c0 + c, r) < least)) continue;
      const h = hash(j, c0 + c, r);
      xs[at] = c + phase(r, j) + ((h & 0xffff) / 65536 - 0.5) * off; us[at++] = (r + 0.5) / ROWS;
    }
  }
  start[n] = at;
  return { j, c0, n, start, xs: xs.slice(0, at), us: us.slice(0, at) };
}
/** The places of the far view that are left empty: [level, place, row]. */
export function holes() {
  const out = [];
  for (let j = LOW; j <= 0; j++) for (let m = 0; m < cols(j); m++) for (let r = 0; r < ROWS; r++) if (own(j, m, r) && hash(j + 77, m, r) < keep(j)) out.push([j, m, r]);
  return out;
}
/** How many points of the levels up to `upto` stand from a to b, in a recording that is `long` seconds. */
export function count(long, a, b, upto = FINE) {
  let n = 0;
  for (let j = LOW; j <= upto; j++) {
    const w = long / cols(j), last = Math.min(cols(j) - 1, Math.floor(b / w) + 1);
    for (let k = Math.floor(Math.max(0, a / w - 1) / TILE); k * TILE <= last; k++) { const t = tile(j, k); for (let i = 0; i < t.xs.length; i++) { const x = (t.c0 + t.xs[i]) * w; if (x >= a && x < b) n++; } }
  }
  return n;
}
export const seconds = (t) => { const [h, m, s] = t.split(":"); return h * 3600 + m * 60 + +s; };

if (typeof process !== "undefined" && process.argv[1]?.endsWith("field.js")) {          // the self-check
  globalThis.window = {}; await import("./data.js"); const R = window.WHODUNIT.run, t0 = seconds(R.began), at = (t) => seconds(t) - t0, long = at(R.last.at);
  const far = [-2, -1, 0].map((upto) => count(long, -1, long + 1, upto)), second = count(long, at(R.second.since), at(R.second.until)) + R.without.packets;
  const right = far.every((n, i) => n === Math.round(R.requests / [400, 200, 100][i])) && second === R.replays[0].packets && holes().length === COLS * ROWS - far[2];
  console.log(`field: ${far.join(", ")} points for ${R.requests} requests (one for every 400, 200, 100: the narrower the window, the fewer), ${second} in the named second (${R.replays[0].packets} packets): ${right ? "ok" : "WRONG"}`);
  process.exit(right ? 0 : 1);
}
