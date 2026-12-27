// The field: ten recorded minutes of a server, and one unbroken zoom from all of its requests to the one that broke the number.
// Everything comes from site/data.js (made from results/long/spop-25.txt); where the points stand is field.js. Scroll (journey.js) is the zoom.
// The points are written into the picture's own pixels, row by row, so a machine without a graphics chip draws them as fast as one with.
import { Journey, track, clamp, mix, smooth } from "./journey.js";
import { tile, cols, phase, holes, seconds, ROWS, LOW, FINE } from "./field.js";

const R = window.WHODUNIT.run, T0 = seconds(R.began), at = (t) => seconds(t) - T0;                       // seconds since the recording began
const LONG = at(R.last.at), XA = at(R.half.since), XB = at(R.half.until), S0 = at(R.second.since), S1 = at(R.second.until), XR = at(R.request.sent);
const SEVEN = R.without.packets, APART = 0.004, ROW7 = 32, DOT = 0.56;   // that client's packets: only the request's time is in the output, the others are set beside it, between two rows
const KEPT = (() => {                                                // the snapshots that are left at the end: the newest 30 a second apart, the older ones half a minute apart (docs/limits.md)
  const out = [], step = XB - XA; for (let i = 0; i < 30; i++) out.push(LONG - i * step / 30);
  for (let x = XB + step; x < LONG - 29.5; x += step) out.push(x); for (let x = XA - step; x >= 0; x -= step) out.push(x);
  return out;
})();
const HOLES = holes(), STOPS = [0, 0.18, 0.36, 0.54, 0.72, 1], REST = 0.028;
const two = (n) => String(n).padStart(2, "0");
const clock = (t, n) => { const a = Math.floor((T0 + t) * 10 ** Math.max(0, n) + 1e-6) / 10 ** Math.max(0, n), s = a % 60; return two(Math.floor(a / 3600)) + ":" + two(Math.floor(a / 60) % 60) + (n < 0 ? "" : ":" + (n ? s.toFixed(n).padStart(n + 3, "0") : two(Math.floor(s)))); };

// alpha: false: the browser takes the pixels as they are written. With a see-through canvas it worked through all of them once more in each frame,
// and on a slow machine without a graphics card a zoom lost every sixth frame to that
const cv = document.getElementById("scene"), g = cv.getContext("2d", { alpha: false });
const INK = [246, 245, 241], GROUND = [14, 15, 18], FIELD = "#0e0f12", RED = "#ff3b2b", inkOf = (a) => `rgba(${INK},${a})`;
// a pixel is written as its colour: the field's, and for each 255th of paper that shows in it so much more of red, green and blue
const BASE = (255 << 24) | (GROUND[2] << 16) | (GROUND[1] << 8) | GROUND[0], [PR, PG, PB] = INK.map((v, k) => (v - GROUND[k]) / 255);
const ADD = Int32Array.from({ length: 256 }, (_, a) => (Math.round(PB * a) << 16) | (Math.round(PG * a) << 8) | Math.round(PR * a));
const put = (q, w) => { pix[q - 3] += w * PR | 0; pix[q - 2] += w * PG | 0; pix[q - 1] += w * PB | 0; };   // q: the fourth number of the pixel
let snap = false, Wc = 0, Hc = 0, dpr = 1, Wd = 0, Hd = 0, head = 0, rows = 0, step = 2, whole = true, img, out, pix, narrow = false, WIN, zoom, base = 0, P = 1, drawn = "";
function size() {
  const box = cv.getBoundingClientRect(); dpr = Math.min(2, devicePixelRatio || 1); Wc = box.width; Hc = box.height; Wd = Math.round(Wc * dpr); Hd = Math.round(Hc * dpr);
  if (!Wd || !Hd) return; if (cv.width !== Wd || cv.height !== Hd) { cv.width = Wd; cv.height = Hd; }
  narrow = Wc < 900; head = Math.round(30 * dpr); rows = Hd - head - Math.round((narrow ? 84 : 58) * dpr);
  step = rows * 0.78 / ROWS; step = step >= 2 ? Math.floor(step) : 2 * ROWS <= rows * 0.88 ? 2 : step >= 1.22 ? step : 1; whole = step % 1 === 0;   // a row is a whole number of pixels high wherever two fit
  img = g.createImageData(Wd, rows); pix = img.data; out = new Int32Array(pix.buffer);   // Int32: a whole pixel stays a small number, which the browser adds fastest before it has made the loops fast
  // the far view: the places of the finest level that has room stand a whole number of pixels apart, so that each point is whole pixels. A narrower window shows fewer points, and says so.
  const room = Wd - 2 * Math.round((narrow ? 13 : 28) * dpr); let each; base = 1; do each = Math.floor(room / cols(--base)); while (each < 2 && base > -2);
  each = Math.max(1, each); P = each / dpr;                                                    // P: how far apart the places of the far view stand, in pixels
  const wide = LONG * Wd / (each * cols(base)), left = -Math.round((Wd - each * cols(base)) / 2) * wide / Wd, far = [left, left + wide], near = narrow ? 0.0024 : 0.004, seat = narrow ? 0.5 : 0.2, row = APART * (SEVEN - 1) / 2 + (narrow ? 0.004 : 0.008);
  WIN = [far, [XA - 2.1, XB + 2.1], [S0 - 0.07, S1 + 0.07], [XR - row, XR + row], [XR - seat * near, XR + (1 - seat) * near], far];   // what each stop shows, from when to when
  const nodes = []; STOPS.forEach((s, i) => nodes.push([Math.max(0, s - REST), Math.log(WIN[i][1] - WIN[i][0])], [Math.min(1, s + REST), Math.log(WIN[i][1] - WIN[i][0])]));
  zoom = track(nodes); drawn = "";
}
/** The moment in the middle of the picture and how many seconds it shows: between two stops the zoom keeps one moment of the recording in its place. */
function view(p) {
  let i = 0; while (i < STOPS.length - 2 && p >= STOPS[i + 1]) i++;
  const [a0, a1] = WIN[i], [b0, b1] = WIN[i + 1], w = Math.exp(zoom(p)), k = (w - (b1 - b0)) / (a1 - a0 - (b1 - b0));
  return [mix((b0 + b1) / 2, (a0 + a1) / 2, k), w];
}
const tiles = new Map();
const get = (k) => { let t = tiles.get(k); if (t) tiles.delete(k); else { t = tile(FINE, k); if (tiles.size > 40) tiles.delete(tiles.keys().next().value); } tiles.set(k, t); return t; };
/** The finest level's tiles on the zoom's way are made one at a time before the zoom gets there, and their points are written once with no ink,
 *  so that no frame waits for them or for the browser to make the writing fast. */
function warm() {
  const want = new Set(), wj = LONG / cols(FINE);
  for (let p = 0.2; p < 0.8; p += 0.004) { const [mid, w] = view(p); if (wj * Wc / w < P * 0.5) continue; for (let k = Math.max(0, Math.floor((mid - w / 2) / wj)) >> 8; k <= Math.min(cols(FINE) - 1, Math.floor((mid + w / 2) / wj)) >> 8; k++) want.add(k); }
  const list = [...want].slice(0, 36), next = () => { if (!list.length) return; const t = get(list.shift()); splat(t.xs, t.us, 0, Math.min(t.xs.length, 6000), Wd / 256, 0, [2], 1.2, 0); setTimeout(next, 40); }; setTimeout(next, 600);
}

/* The band is dark (--field) and its points are paper (--field-ink). A point is how much paper shows in a pixel, and it is written as that colour at once (ADD, put):
   the canvas is opaque, and nothing goes over all the pixels a second time, here or in the browser.
   Where rows are a whole number of pixels high no two points share a pixel, and there the sums are in whole numbers and a pixel is written as one number. */
/** One line of pixels: a point's width of ink (d, at most 2) every s pixels from x to end, as dark as v. */
function quick(p0, x, s, end, d, v) {
  const S = Math.round(s * 65536), E = Math.round(end * 65536), D = Math.round(d * 256), V = v | 0;
  if (D <= 256) for (let at = Math.round(x * 65536); at <= E; at += S) { const f = (at >> 8) & 255, c = 256 - f < D ? 256 - f : D, p = p0 + (at >> 16); out[p] += ADD[(V * c) >> 8]; out[p + 1] += ADD[(V * (D - c)) >> 8]; }
  else for (let at = Math.round(x * 65536); at <= E; at += S) { const f = (at >> 8) & 255, c0 = 256 - f < D ? 256 - f : D, c1 = D - c0 < 256 ? D - c0 : 256, c2 = D - c0 - c1, p = p0 + (at >> 16); out[p] += ADD[(V * c0) >> 8]; out[p + 1] += ADD[(V * c1) >> 8]; if (c2 > 0) out[p + 2] += ADD[(V * c2) >> 8]; }
}
/** The same for any height of row, and for taking a point away again (v under 0): it stops at white and at ink. */
function line(q0, x, s, end, d, v) {
  for (; x <= end; x += s) { const xi = x | 0, c0 = Math.min(1 - (x - xi), d), c1 = Math.min(1, d - c0), c2 = d - c0 - c1, q = q0 + xi * 4; put(q, v * c0); put(q + 4, v * c1); if (c2 > 0) put(q + 8, v * c2); }
}
/** The points of one row: every s pixels from x to end, their middle at height y, each d pixels across and as dark as a (of 255). */
function row(y, x, s, end, d, a) {
  const W4 = Wd * 4, half = d / 2; x -= half; end = Math.min(end - half, Wd - d - 2); if (x < 0) x += Math.ceil(-x / s) * s; if (snap) x = Math.round(x); if (x > end) return;
  if (d <= 2) {
    const tall = d < 1.5 || step < 3 ? 1 : 2, v = a * Math.min(1, d / tall), top = y - tall / 2, yi = Math.floor(top + 0.01), over = top - yi;   // a line of pixels stays free between two rows
    if (whole && a > 0) for (let k = 0; k < tall; k++) quick((yi + k) * Wd, x, s, end, d, v);
    else if (whole || over < 0.03) for (let k = 0; k < tall; k++) line((yi + k) * W4 + 3, x, s, end, d, v);
    else { line(yi * W4 + 3, x, s, end, d, v * (1 - over)); if (tall === 2) line((yi + 1) * W4 + 3, x, s, end, d, v); line((yi + tall) * W4 + 3, x, s, end, d, v * over); }
    return;
  }
  const h = Math.round(d), y0 = Math.round(y - h / 2);
  for (let k = 0; k < h; k++) {                                       // discs, line by line
    const wide = Math.sqrt(1 - ((k + 0.5) / h * 2 - 1) ** 2) * d, q0 = (y0 + k) * W4 + 3, shift = (d - wide) / 2;
    for (let at = x + shift; at <= end + shift; at += s) { let q = q0 + (at | 0) * 4, left = wide, c = Math.min(1 - (at - (at | 0)), left); put(q, a * c); q += 4; left -= c; while (left >= 1) { put(q, a); q += 4; left -= 1; } if (left > 0) put(q, a * left); }
  }
}
/** The finest level, point by point: x = xs * sx + ox, in the row that us names, from the line tops[n] down. A copy is the field's upper rows (us under part) from x0 to x1, once in each strip. */
function splat(xs, us, i0, i1, sx, ox, tops, d, a, x0 = 0, x1 = Wd, part = 2) {
  const W4 = Wd * 4, lo = Math.max(0, x0), hi = Math.min(Wd - d - 2, x1), half = d / 2, n = tops.length;
  if (d <= 2) {
    const tall = d < 1.5 || step < 3 ? 1 : 2, v = a * Math.min(1, d / tall), D = Math.round(d * 256), V = v | 0;
    for (let i = i0; i < i1; i++) {
      const u = us[i]; if (u >= part) continue; const x = xs[i] * sx + ox - half; if (x < lo || x > hi) continue;
      const mid = ((u * ROWS) | 0) * step + step / 2 - tall / 2;
      if (whole) {
        const at = (x * 256) | 0, f = at & 255, c0 = 256 - f < D ? 256 - f : D, c1 = D - c0 < 256 ? D - c0 : 256, c2 = D - c0 - c1, m0 = ADD[(V * c0) >> 8], m1 = ADD[(V * c1) >> 8], m2 = ADD[(V * c2) >> 8];
        for (let s = 0; s < n; s++) for (let k = 0, p = (tops[s] + Math.floor(mid + 0.01)) * Wd + (at >> 8); k < tall; k++, p += Wd) { out[p] += m0; out[p + 1] += m1; if (c2 > 0) out[p + 2] += m2; }
      } else {
        const xi = x | 0, c0 = Math.min(1 - (x - xi), d), c1 = Math.min(1, d - c0), c2 = d - c0 - c1;
        for (let s = 0; s < n; s++) {
          const y = tops[s] + mid, yi = y | 0, over = y - yi;
          for (let k = 0, q = yi * W4 + xi * 4 + 3; k <= tall; k++, q += W4) { const w = v * (k === 0 ? 1 - over : k === tall ? over : 1); put(q, w * c0); put(q + 4, w * c1); if (c2 > 0) put(q + 8, w * c2); }
        }
      }
    }
    return;
  }
  const h = Math.round(d), wide = new Float32Array(h); for (let r = 0; r < h; r++) wide[r] = Math.sqrt(1 - ((r + 0.5) / h * 2 - 1) ** 2) * half;       // half the width of the disc in each of its lines
  for (let i = i0; i < i1; i++) {
    const cx = xs[i] * sx + ox; if (cx < half + 1 || cx > hi) continue;
    let q0 = Math.round(tops[0] + (((us[i] * ROWS) | 0) + 0.5) * step - h / 2) * W4 + 3;
    for (let r = 0; r < h; r++, q0 += W4) { const x = cx - wide[r]; let q = q0 + (x | 0) * 4, left = 2 * wide[r], c = Math.min(1 - (x - (x | 0)), left); put(q, a * c); q += 4; left -= c; while (left >= 1) { put(q, a); q += 4; left -= 1; } if (left > 0) put(q, a * left); }
  }
}

const TICKS = [600, 120, 60, 30, 10, 5, 1, 0.5, 0.1, 0.05, 0.01, 0.005, 0.001], PLACES = [-1, -1, -1, 0, 0, 0, 0, 1, 1, 2, 2, 3, 3];
const PANEL = document.getElementById("src"), HIT = PANEL.querySelector(".hit"), WORDS = document.querySelector("#req span");
const req = document.getElementById("req"), scale = document.getElementById("scale"), root = document.documentElement;
let pan = 0, panTo = 0, hover = -1, held = false, shown = 1, said = "";
function draw(j) {
  if (!Wd) return;
  const p = j.p, [mid, w] = view(p);
  if (!held && Math.abs(j.v) > 0.004) panTo *= Math.exp(-j.dt * 5);                         // the zoom takes the picture back to its own way
  pan = held || j.still ? panTo : mix(panTo, pan, Math.exp(-j.dt * 14));
  const lo = 0.46 * w, hi = LONG - 0.46 * w, c = lo > hi ? mid : clamp(mid + pan, lo, hi); pan = c - mid; if (held || lo > hi) panTo = pan; else panTo = clamp(mid + panTo, lo, hi) - mid;
  shown = w; j.mid = c;                                                                     // the moment in the middle, for the checks
  const key = [p.toFixed(6), pan.toPrecision(9), hover, held, Wd, Hd, j.ready].join(); if (key === drawn) return; drawn = key;

  const pps = Wd / w, tl = c - w / 2, X = (t) => (t - tl) * pps, px = (n) => n * dpr, apart = (lv) => LONG / cols(lv) * pps / dpr;      // apart: how far apart the places of a level stand now, in pixels
  let full = base; while (full < FINE - 1 && apart(full + 1) >= P) full++;                  // the finest level that is all there; the next one is coming in between its places
  snap = whole && full === base && Math.abs(apart(full) * dpr - Math.round(apart(full) * dpr)) < 1e-6;   // at the far stops each point is whole pixels
  const grow = clamp(2 * apart(full + 1) / P - 1), fine = apart(FINE), one = smooth(P * 0.5, P, fine), high = step / dpr;   // one: 0 to 1 as each packet gets its own point
  let d = px(clamp(0.4 * Math.sqrt(Math.max(P, fine) * high), DOT * Math.sqrt(P * high), narrow ? 3.4 : 4.2)); if (d < 2.6) d = d < 1.5 ? 1 : Math.min(2, Math.max(1, Math.round(P * dpr) - 1));   // a point is as large as the room around it allows, and a small one is whole pixels
  const dim = smooth(0.4, 0.5, p) * (1 - smooth(0.8, 0.88, p)), dark = 236 * (1 - 0.56 * dim), small = (k) => d * (0.45 + 0.55 * k);
  const lower = smooth(0.11, 0.17, p) * (1 - smooth(0.44, 0.52, p)) + (narrow ? smooth(0.58, 0.66, p) : smooth(0.9, 0.97, p)), once = smooth(0.12, 0.18, p) * (1 - smooth(0.22, 0.29, p)), thrice = smooth(0.3, 0.37, p) * (1 - smooth(0.42, 0.5, p));
  const fieldH = ROWS * step, spare = rows - fieldH, gap = px(22), top = (whole ? Math.round(spare / 2 * (1 - lower) / step) * step : Math.round(spare / 2 * (1 - lower))) + 2, n = thrice > 0 ? 3 : once > 0 ? 1 : 0;
  const lines = n ? Math.max(2, Math.floor(((spare - gap) / n - (n > 1 ? gap * 0.7 : 0)) / step)) : 0, tops = []; for (let s = 0; s < n; s++) tops.push(Math.round(fieldH + gap + s * (lines * step + gap * 0.7)));   // a copy: so many of the field's upper rows, in each strip
  const x0 = X(n === 3 ? S0 : XA), x1 = X(n === 3 ? S1 : XB), pale = (n === 3 ? thrice : once) * 200, dc = Math.min(d, 2);

  const t0 = performance.now(), used = Math.min(rows, Math.ceil(n ? tops[n - 1] + lines * step + 3 : top + fieldH + 3));   // the lines of pixels that hold points
  out.fill(BASE, 0, used * Wd);                                                             // the field, with no paper showing yet
  const wide = LONG / cols(full), s = wide * pps, comes = full + 1 < FINE && grow > 0.02;
  for (let r = 0; r < ROWS; r++) {
    const f = phase(r, full), first = ((Math.max(0, Math.ceil(tl / wide - f)) + f) * wide - tl) * pps, last = Math.min(Wd, ((cols(full) - 1 + f) * wide - tl) * pps) + 0.75, between = f < 0.5 ? s / 2 : -s / 2, y = top + (r + 0.5) * step;
    row(y, first, s, last, d, dark); if (comes) row(y, first + between, s, last + between, small(grow), dark * grow);
    if (r < lines && x1 > x0) for (const t of tops) { const from = first + Math.max(0, Math.ceil((x0 - first) / s)) * s; row(t + (r + 0.5) * step, from, s, Math.min(last, x1), dc, pale); if (comes) row(t + (r + 0.5) * step, from + between + (from + between < x0 ? s : 0), s, Math.min(last + between, x1), Math.min(small(grow), 2), pale * grow); }
  }
  const ta = performance.now();
  for (const [lv, m, r] of HOLES) {                                      // the far view's empty places: what was drawn there is claimed away again
    if (lv > full + (comes ? 1 : 0)) continue; const x = ((m + phase(r, lv)) * LONG / cols(lv) - tl) * pps; if (x < 2 || x > Wd - 2) continue;
    const k = lv > full ? grow : 1; row(top + (r + 0.5) * step, x, Wd, x + 0.5, lv > full ? small(k) : d, -dark * k); if (r < lines && x >= x0 && x <= x1) for (const t of tops) row(t + (r + 0.5) * step, x, Wd, x + 0.5, lv > full ? Math.min(small(k), 2) : dc, -pale * k);
  }
  const tb = performance.now();
  if (one > 0.02) {                                                       // the finest level: each packet has its point
    const wj = LONG / cols(FINE), a = Math.max(0, Math.floor(tl / wj) - 1), b = Math.min(cols(FINE) - 1, Math.floor((tl + w) / wj) + 1), own = [top];
    for (let k = a >> 8; k <= b >> 8; k++) {
      const t = get(k), i0 = t.start[Math.max(a - t.c0, 0)], i1 = t.start[Math.min(b - t.c0, t.n - 1) + 1]; if (i1 <= i0) continue;
      splat(t.xs, t.us, i0, i1, wj * pps, (t.c0 * wj - tl) * pps, own, small(one), dark * one);
      if (n && x1 > x0) splat(t.xs, t.us, i0, i1, wj * pps, (t.c0 * wj - tl) * pps, tops, Math.min(small(one), 2), pale * one, x0, x1, lines / ROWS);
    }
  }
  const t1 = performance.now(); g.putImageData(img, 0, head, 0, 0, Wd, used); g.fillStyle = FIELD; g.fillRect(0, head + used, Wd, rows - used); const t2 = performance.now();

  // over the points: snapshots as upright lines, the times, that client's packets
  g.fillRect(0, 0, Wd, head); g.fillRect(0, head + rows, Wd, Hd - head - rows);
  const mono = (size, weight = 500) => { g.font = `${weight} ${Math.round(size * dpr)}px "Red Hat Mono", ui-monospace, monospace`; };
  const rule = (t, y0, y1, thick, a, clear = 0) => {                // clear: so much of the points beside the line is claimed away, and it stands free
    const x = X(t); if (x < -2 || x > Wd + 2 || a <= 0) return; const solid = Math.max(1, Math.floor(thick + 1e-6)), rest = Math.max(0, thick - solid), wide = solid + (rest > 0.02 ? 1 : 0), left = Math.round(x - solid / 2);
    if (clear) { g.fillStyle = FIELD; g.globalAlpha = Math.min(1, a * 2); g.fillRect(left - clear, y0, wide + 2 * clear, y1 - y0); g.globalAlpha = 1; }
    g.fillStyle = inkOf(a); g.fillRect(left, y0, solid, y1 - y0);
    if (rest > 0.02) { g.fillStyle = inkOf(a * rest); g.fillRect(left + solid, y0, 1, y1 - y0); }   // the part of a pixel it is thicker by, as that much ink
  };
  const label = (text, x, y, a, align = "center", whole = false, plate = false) => {   // whole: only where all of it has room at its own place; plate: the points behind it are covered
    if (a <= 0 || x < -px(30) || x > Wd + px(30)) return; g.textAlign = align; const wide = g.measureText(text).width, half = align === "center" ? wide / 2 + px(6) : px(6); if (whole && (x < half || x > Wd - half)) return;
    if (plate) { g.fillStyle = FIELD; g.globalAlpha = a; g.fillRect(clamp(x, half, Wd - half) - (align === "center" ? wide / 2 : 0) - px(7), y - px(13), wide + px(14), px(18)); g.globalAlpha = 1; }
    g.fillStyle = inkOf(a); g.fillText(text, clamp(x, half, Wd - half), y); };
  const fieldTop = head + top, fieldBottom = fieldTop + fieldH, under = n ? head + tops[n - 1] + lines * step + px(3) : fieldBottom + px(5);
  const pair = smooth(0.03, 0.1, p) * (1 - smooth(0.9, 0.97, p)), second = smooth(0.2, 0.3, p) * (1 - smooth(0.46, 0.54, p));
  const free = Math.round(px(1.5)), near = pps / dpr > 7;                                   // the newest thirty stand a second apart: free only where there is room between them
  const thin = 0.6 * clamp(pps / dpr / 7, 0.3, 1);                                          // where the newest thirty stand closer than they are wide, they are fainter: a band, not the brightest thing
  KEPT.forEach((t, i) => rule(t, fieldTop - px(6), fieldBottom + px(6), px(1), i < 30 ? thin : 0.6, i >= 30 || near ? free : 0));
  for (const t of [XA, XB]) rule(t, fieldTop - px(9), n === 1 ? Math.round(mix(fieldBottom + px(5), under, once)) : fieldBottom + px(5), px(mix(1, 1.6, pair)), mix(0.6, 1, pair), free);
  for (const t of [S0, S1]) rule(t, fieldTop - px(9), n === 3 ? Math.round(mix(fieldBottom + px(5), under, thrice)) : fieldBottom + px(5), px(1.4), second, free);
  if (n === 3) rule(XR, head + tops[0] - px(4), under, px(1.4), thrice * (1 - smooth(0.4, 0.46, p)));
  mono(11, 600); g.textBaseline = "alphabetic"; const over = fieldTop - px(14);
  const first = 1 - smooth(0.02, 0.07, p), count = (v) => v.toLocaleString("en-US"), upper = fieldTop - px(32);
  if (first > 0) {                                                  // the first screen names what stands in it; of the snapshots it says as much as has room beside that
    const far = Wd * LONG / (WIN[0][1] - WIN[0][0]), names = (narrow ? "" : "Redis 6.0.9 under load: ") + count(R.requests) + " requests" + (narrow ? "" : `, ${R.began} to ${R.last.at}`);
    const marks = (narrow ? [] : ["upright lines: the snapshots that were kept, the newest a second apart", "upright lines: snapshots that were kept"]).find((t) => g.measureText(names).width + g.measureText(t).width + px(28) <= far) || "lines: snapshots";
    label(names, Math.max(px(6), X(0)), upper, first, "left"); label(marks, Math.min(Wd - px(6), X(LONG)), upper, first, "right");
  }
  const bracket = (a, b, text, al) => {                              // what the next stop looks into
    if (al <= 0) return; const xa = Math.round(X(a)), xb = Math.round(X(b)), y = fieldTop - px(9), t = Math.max(1, Math.round(px(1.4)));
    g.fillStyle = inkOf(al); g.fillRect(xa, y, xb - xa + t, t); g.fillRect(xa, y, t, px(9)); g.fillRect(xb, y, t, px(9)); label(text, (xa + xb) / 2, over, al); claimed.push([...spanOf(text, (xa + xb) / 2), al]);
  };
  // on a narrow window a bracket's words can stand where a line's time stands: there the time gives way
  const claimed = [], spanOf = (text, x) => { const wide = g.measureText(text).width, half = wide / 2 + px(6), c = clamp(x, half, Wd - half); return [c - wide / 2 - px(8), c + wide / 2 + px(8)]; };
  const yields = (text, x) => { const [lo, hi] = spanOf(text, x); let k = 1; for (const [a, b, al] of claimed) if (lo < b && hi > a) k = Math.min(k, clamp(1 - 2.5 * al)); return k; };   // it comes when the words are nearly gone: two texts in one place read as a misprint
  bracket(XA, XB, count(R.walk.packets) + " packets", first);
  bracket(S0, S1, count(R.replays[0].packets) + " packets", smooth(0.1, 0.16, p) * (1 - smooth(0.2, 0.26, p)));
  bracket(XR - APART * 3, XR + APART * 3, SEVEN + " of one client", smooth(0.28, 0.34, p) * (1 - smooth(0.4, 0.46, p)));
  for (const [text, t, al] of [[R.half.since, XA, pair * (1 - second)], [R.half.until, XB, pair * (1 - second)], [R.second.since, S0, second], [R.second.until, S1, second]]) label(text, X(t), over, al * yields(text, X(t)));
  mono(10.5); for (let k = 0; k < n; k++) label(n === 3 ? "replay " + (k + 1) : "a copy plays it again", Math.max(x0, 0) + px(8), head + tops[k] - px(5), Math.max(0, 2 * (n === 3 ? thrice : once) - 1) * 0.8, "left", false, n === 3);

  const there = one * (1 - smooth(0.8, 0.86, p)), alone = smooth(0.42, 0.52, p), close = smooth(0.6, 0.7, p), ry = fieldTop + ROW7 * step, rx = X(XR);
  if (there > 0) {
    if (alone > 0) { g.fillStyle = inkOf(0.5 * alone * there * (1 - close)); g.fillRect(X(XR - APART * 3), Math.round(ry - px(0.5)), X(XR + APART * 3) - X(XR - APART * 3), Math.max(1, px(1))); }
    for (let i = 0; i < SEVEN; i++) { if (i === 3) continue; g.fillStyle = inkOf(there); g.beginPath(); g.arc(X(XR + (i - 3) * APART), ry, small(one) / 2 * (1 + 0.9 * alone), 0, 7); g.fill(); }
    g.globalAlpha = there; g.fillStyle = RED; g.beginPath(); g.arc(rx, ry, Math.max(small(one) * 0.85, px(3)) * (1 + 0.5 * alone + 0.9 * close), 0, 7); g.fill();
    g.globalAlpha = there * (1 - close); g.strokeStyle = RED; g.lineWidth = px(1.5); g.beginPath(); g.arc(rx, ry, px(10), 0, 7); g.stroke(); g.globalAlpha = 1;
    mono(11, 600); label(R.request.client, X(XR - APART * 3), ry - px(16), alone * (1 - close) * there, "left", false, true);
  }
  const join = smooth(0.66, 0.72, p) * (1 - smooth(0.78, 0.84, p));
  if (join > 0 && PANEL.offsetWidth) {                                   // from the request to the line it reached, around the panel's corner
    const t = Math.max(2, Math.round(px(2))), h = t / 2, seg = (xa, ya, xb, yb) => g.fillRect(Math.round(Math.min(xa, xb) - h), Math.round(Math.min(ya, yb) - h), Math.round(Math.abs(xb - xa)) + t, Math.round(Math.abs(yb - ya)) + t);
    const edge = PANEL.offsetLeft * dpr, ptop = (PANEL.offsetTop - cv.offsetTop) * dpr, hy = ptop + (HIT.offsetTop + HIT.offsetHeight / 2) * dpr, xg = Math.max(px(5), edge - px(14)), from = rx + (24 + WORDS.offsetWidth) * dpr + px(8);
    g.fillStyle = RED; g.globalAlpha = join;
    if (!narrow && from < xg) { seg(from, ry, xg, ry); seg(xg, ry, xg, hy); }
    else { const ym = Math.max(ry + px(16), ptop - px(10)); seg(rx, ry + px(13), rx, ym); seg(rx, ym, xg, ym); seg(xg, ym, xg, hy); }
    seg(xg, hy, edge, hy); g.globalAlpha = 1;
  }
  const gone = smooth(0.92, 0.98, p);
  // where they stood, nothing stands
  if (gone > 0) { g.globalAlpha = gone; g.fillStyle = FIELD; g.beginPath(); g.arc(rx, ry, px(9), 0, 7); g.fill(); g.strokeStyle = RED; g.lineWidth = px(2.2); g.stroke(); g.globalAlpha = 1; mono(11, 600); label("here stood the " + SEVEN + " that are left out", rx + px(14), fieldTop - px(14), gone, "left"); rule(XR, fieldTop - px(9), ry - px(8), px(1), gone * 0.8); }

  if (gone > 0) {                                                     // the two numbers, to one scale
    const x0 = Math.max(px(6), Math.round(X(0))), all = Math.round(X(LONG) - X(0)), y = fieldBottom + px(27), thick = Math.round(px(12)); mono(12.5, 600);
    label("with them, server.dirty is " + count(R.last.value), x0, y - px(7), gone, "left"); g.fillRect(x0, y, all, thick);
    label("without them, " + count(R.without.value) + ", on the same scale", x0, y + px(33), gone, "left"); g.fillStyle = inkOf(0.16 * gone); g.fillRect(x0, y + px(40), all, thick); g.fillStyle = inkOf(gone); g.fillRect(x0, y + px(40), Math.max(Math.round(px(1.5)), Math.round(all * R.without.value / R.last.value)), thick);
  }
  // the times under the field: a finer step comes in as the zoom makes room for its labels
  const shows = []; let places = -1; TICKS.forEach((every, i) => { const room = px(26 + 6.8 * (PLACES[i] < 0 ? 5 : 8 + (PLACES[i] && PLACES[i] + 1))), a = smooth(room * 0.86, room, every * pps); if (a > 0) { shows.push([every, a, PLACES[i]]); places = PLACES[i]; } });
  mono(11); const floor = head + rows, done = new Set();
  g.fillStyle = inkOf(0.5); g.fillRect(Math.max(0, X(0)), floor, Math.min(Wd, X(LONG)) - Math.max(0, X(0)), Math.max(1, px(1)));
  for (const [every, a, digits] of shows) for (let i = Math.ceil((T0 + tl) / every - 1e-9); i * every <= T0 + tl + w; i++) {
    const t = i * every - T0, id = Math.round(t * 1000); if (t < -1e-6 || t > LONG + 1e-6 || done.has(id)) continue; done.add(id);
    const x = X(t); g.fillStyle = inkOf(0.5 * a); g.fillRect(Math.round(x), floor, Math.max(1, px(1)), px(6)); const said = clock(t, digits), wide = g.measureText(said).width / 2; label(said, Math.max(Math.min(x, X(LONG) - wide), X(0) + wide), floor + px(20), 0.72 * a, "center", true);
  }
  if (hover >= 0 && !held && !narrow) { const t = tl + hover * dpr / pps, x = hover * dpr; if (t >= 0 && t <= LONG) { g.fillStyle = inkOf(0.55); g.fillRect(Math.round(x), fieldTop - px(9), Math.max(1, px(1)), fieldH + px(14)); mono(11, 600); label(clock(t, Math.max(0, places + 1)), x, over, [XA, XB, S0, S1].some((s) => Math.abs(X(s) - x) < px(110)) && pair + second > 0.4 ? 0 : 1); } }

  // the words that stand in the picture, and what one point stands for
  const text = smooth(0.62, 0.7, p) * (1 - smooth(0.76, 0.84, p)); req.style.opacity = text.toFixed(3);
  if (text > 0) { const box = cv.getBoundingClientRect(); req.style.transform = `translate(${(rx / dpr).toFixed(1)}px,${(box.top + ry / dpr).toFixed(1)}px)`; }
  const per = 100 * 2 ** -base, each = per * w / (WIN[0][1] - WIN[0][0]), says = one >= 1 ? "Each point is one packet." : each > per * 0.995 ? `One point is ${per} requests.` : `One point is about ${Math.max(2, Math.round(each))} packets.`;
  if (says !== said) scale.textContent = said = says;
  root.classList.toggle("deep", w < LONG * 0.9);
  j.cost = [ta - t0, tb - ta, t1 - tb, t2 - t1, performance.now() - t2];                                      // milliseconds: the points, into the canvas, what lies over them
}
addEventListener("resize", size); size();
const trip = new Journey({ onFrame: draw, follow: 5, alive: false });
window.__stage = trip; trip.canvas = cv;

/* ---- the visitor moves in time: a drag on the field, or the arrow keys ---- */
cv.addEventListener("pointerdown", (e) => { if (e.button) return; held = true; cv.setPointerCapture(e.pointerId); cv.classList.add("held"); cv.dataset.x = e.clientX; });
cv.addEventListener("pointermove", (e) => { hover = e.pointerType === "mouse" ? e.clientX : -1; if (held) { panTo = pan - (e.clientX - cv.dataset.x) * shown / Wc; pan = panTo; cv.dataset.x = e.clientX; } });
for (const kind of ["pointerup", "pointercancel"]) cv.addEventListener(kind, () => { held = false; cv.classList.remove("held"); trip.wake(); });
cv.addEventListener("pointerleave", () => { hover = -1; trip.wake(); });
addEventListener("keydown", (e) => { if ((e.key === "ArrowLeft" || e.key === "ArrowRight") && !e.target.closest?.("input, textarea, select, pre, summary")) panTo += (e.key === "ArrowLeft" ? -0.14 : 0.14) * shown; });

const rail = [...document.querySelectorAll(".rail [data-goto]")]; let stood = -1, aimed = -1;
const mark = (now) => { if (now !== stood) { stood = now; rail.forEach((b, i) => i === now ? b.setAttribute("aria-current", "step") : b.removeAttribute("aria-current")); } };
rail.forEach((b, i) => b.addEventListener("click", () => mark(aimed = i)));   // the mark leaves for the pressed stop at once
trip.onDom = () => { if (aimed >= 0) { if (Math.abs(trip.p - +rail[aimed].dataset.goto) < 0.02) aimed = -1; return; } let now = 0; rail.forEach((b, i) => { if (trip.p >= +b.dataset.goto - 0.05) now = i; }); mark(now); };
addEventListener("scroll", () => { const h = root.classList; h.toggle("past", scrollY > trip.long + innerHeight * 0.45); h.toggle("under", scrollY > trip.long + innerHeight); }, { passive: true });   // the bar leaves over the plain pages, and the words of the field once they are covered

/* ---- travelling by itself: a stop of the rail, and Ask, which zooms in stop by stop; anything the visitor does takes over ---- */
let walk = 0;
const halt = () => { walk++; aimed = -1; trip.follow = 5; };
for (const kind of ["wheel", "touchstart", "keydown", "pointerdown"]) addEventListener(kind, (e) => { if (!e.target.closest?.("#ask")) halt(); }, { passive: true });
const glide = (to, secs, then) => {                                   // it leaves at once and lands softly
  const me = ++walk, from = scrollY, began = performance.now(); trip.follow = 14;   // its own way is smooth already: the picture keeps close to it, and a press is answered at once
  const step = (now) => { if (me !== walk) return; const k = clamp((now - began) / 1000 / secs); scrollTo({ top: mix(from, to, 1 - (1 - k) ** 2.4), behavior: "instant" }); if (k < 1) requestAnimationFrame(step); else { trip.follow = 5; then?.(me); } };
  requestAnimationFrame(step);
};
trip.goto = (p) => trip.still ? scrollTo({ top: p * trip.long }) : glide(p * trip.long, clamp(0.9 + 1.6 * Math.abs(p - trip.p), 0.9, 2.2));
const LEGS = [[0.18, 3.2, 2.4], [0.36, 3.2, 2.6], [0.54, 3, 2.6], [0.72, 3, 4.4], [1, 4.4, 0]];   // [stop, seconds on the way, seconds there]
document.getElementById("ask").addEventListener("click", () => {
  if (trip.still) return trip.goto(0.72);                             // reduced motion: straight to the request and its line
  let leg = 0;
  const next = () => { if (leg === LEGS.length) return; const [to, go, stay] = LEGS[leg++]; glide(to * trip.long, go, (me) => setTimeout(() => { if (me === walk) next(); }, stay * 1000)); };
  next();
});

/* ---- the plain pages after the field, from the same recorded outputs: filled once the field is drawn, so that no frame has all of it to do ---- */
const el = (tag, cls, text) => { const e = document.createElement(tag); if (cls) e.className = cls; if (text != null) e.textContent = text; return e; };
const SRC = "https://github.com/itssaharsh/whodunit/blob/main/";
function fill() {
document.getElementById("printed").textContent = R.answer.join("\n");
for (const r of window.WHODUNIT.five) {
  const tr = el("tr"), file = el("a", "", r.output.split("/").pop()), first = el("td"); file.href = SRC + r.output; first.append(file); tr.append(first);
  for (const cell of [r.wrote.line + ", " + r.request.text.replace(/\\r\\n$/, ""), r.a_second.toLocaleString("en-US"), r.without.value.toLocaleString("en-US"), r.checked.seconds + " s"]) tr.append(el("td", "", cell));
  document.querySelector("#five tbody").append(tr);
}
window.WHODUNIT.ten.forEach((m, i) => {
  const d = el("details"), s = el("summary"), more = el("div", "more"), fix = el("p"), link = el("a", "", "the public fix"), src = el("a", "", m.output), req = el("p"), from = el("p");
  d.id = "m" + i; s.append(el("span", "srv", m.server), el("span", "", m.mistake), el("span", "where", m.function + " at " + m.line), el("span", "sec", m.seconds + " s"));
  req.append("The request it was working on: ", el("code", "", m.request));
  link.href = m.fix; fix.append(link, m.same ? " changed that very function." : " changed " + m.fixed + ", which is in the call chain below.");
  const pre = el("pre", "", m.answer.join("\n"));
  src.href = SRC + m.output; from.append("Recorded in ", src, ".");
  more.append(req, fix, pre, from); d.append(s, more); document.getElementById("list").append(d);
});
open();
}
const open = () => { const d = /^#m\d$/.test(location.hash) && document.querySelector(location.hash); if (d) { halt(); d.open = true; d.scrollIntoView({ block: "start" }); } };
addEventListener("hashchange", open);
const ask = new URLSearchParams(location.search); trip.ready = false;
// the page is painted once, then the field is drawn (before the type is there), then the plain pages are filled: three frames' work is not put into one
// the field is a picture until it is touched: after its first frame the loop rests (awake = 0), and anything the visitor does wakes it
trip.t = 4;
const begun = new Promise((done) => requestAnimationFrame(() => setTimeout(() => { if (ask.has("p")) trip.shot(+ask.get("p"), +(ask.get("t") || 4)); else if (!ask.has("shot")) { trip.go(); trip.awake = 0; } setTimeout(fill, 80); done(); })));
Promise.all([begun, document.fonts.ready]).then(() => { size(); trip.ready = true; if (ask.has("p")) trip.shot(+ask.get("p"), +(ask.get("t") || 4)); else { if (!ask.has("shot")) trip.render(); if (!trip.still) warm(); } });
