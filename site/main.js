// The lawn: ten recorded minutes of a server, drawn from site/data.js. One stripe is one second, one post is one snapshot,
// and the request stands where it was sent. The camera is a pinhole on a 2D canvas; scroll (journey.js) walks it back.
import { Journey, track, clamp, mix, smooth } from "./journey.js";
import GLYPHS from "./glyphs.js";

const R = window.WHODUNIT.run;
const secs = (t) => { const [h, m, s] = t.split(":"); return h * 3600 + m * 60 + +s; };
const END = secs(R.last.at);
const at = (t) => -(((END - secs(t)) % 86400 + 86400) % 86400);     // a recorded time as a place: seconds before the last snapshot
const XR = at(R.request.sent), XA = at(R.half.since), XB = at(R.half.until), XS0 = at(R.second.since), XS1 = at(R.second.until);
const POSTS = R.snapshots, LONG = POSTS - 1, HALF = 95;              // stripes, and half the lawn's width
const CH = 8, TH = 6, NH = 19, NT = 6, NX = 14;                      // the request's letters and the number's digits: height, thickness, where
const K = (-XR - TH) / CH;                                           // the sun is so low that the shade of a capital ends at the last snapshot
const LANE = -91, FENCE = -97.5;                                    // the lane where the copies run, and the posts beside it
const REQUEST = R.request.text.replace(/\\r\\n$/, "");
const KEPT = (() => {                                                // the snapshots that are left at the end: the newest 30 a second apart, the older ones half a minute apart (docs/limits.md)
  const out = [], step = XB - XA; for (let i = 0; i < 30; i++) out.push(-i * step / 30);
  for (let x = XB; x < -29.5; x += step) out.push(x); for (let x = XA; x >= -LONG; x -= step) out.push(x);
  return out;
})();

const canvas = document.getElementById("scene"), g = canvas.getContext("2d");   // drawn again only when the view changes
const haze = document.getElementById("air"), air = haze.getContext("2d");       // what drifts has a sheet of its own, so the lawn is not drawn again for it
let dpr = 1, px = 1, scale = 0, drawn = "", idle = 0;                // on a machine that paints it too slowly the canvas holds fewer pixels while the view moves
const SIZES = [1, 0.5, 0.34];
let W = 0, H = 0, tall = false;
const cam = { x: 0, y: 0, z: 0, fx: 0, fy: 0, fz: 0, rx: 0, ry: 0, ux: 0, uy: 0, uz: 0, fl: 1000, cx: 0, cy: 0 };
function aim(px, py, pz, tx, ty, tz, fl) {
  let fx = tx - px, fy = ty - py, fz = tz - pz; const l = Math.hypot(fx, fy, fz); fx /= l; fy /= l; fz /= l;
  let rx = fy, ry = -fx; const rl = Math.hypot(rx, ry) || 1; rx /= rl; ry /= rl;
  Object.assign(cam, { x: px, y: py, z: pz, fx, fy, fz, rx, ry, ux: ry * fz, uy: -rx * fz, uz: rx * fy - ry * fx, fl });
}
const NEAR = 0.06, sc = new Float64Array(3 * 1024), cl = new Float64Array(3 * 1100), one = new Float64Array(3);
/** One closed outline, given in the world, added to the path; cut where it passes behind the lens. */
function poly(w, n) {
  let any = false, all = true;
  for (let i = 0; i < n; i++) {
    const x = w[3 * i] - cam.x, y = w[3 * i + 1] - cam.y, z = w[3 * i + 2] - cam.z, cz = x * cam.fx + y * cam.fy + z * cam.fz;
    sc[3 * i] = x * cam.rx + y * cam.ry; sc[3 * i + 1] = x * cam.ux + y * cam.uy + z * cam.uz; sc[3 * i + 2] = cz; if (cz > NEAR) any = true; else all = false;
  }
  if (!any) return false;
  let m = n, s = sc;
  if (!all) {
    m = 0; s = cl;
    for (let i = 0; i < n; i++) {
      const j = (i + 1) % n, az = sc[3 * i + 2], bz = sc[3 * j + 2];
      if (az > NEAR) { cl[3 * m] = sc[3 * i]; cl[3 * m + 1] = sc[3 * i + 1]; cl[3 * m + 2] = az; m++; }
      if ((az > NEAR) !== (bz > NEAR)) { const k = (NEAR - az) / (bz - az); cl[3 * m] = sc[3 * i] + k * (sc[3 * j] - sc[3 * i]); cl[3 * m + 1] = sc[3 * i + 1] + k * (sc[3 * j + 1] - sc[3 * i + 1]); cl[3 * m + 2] = NEAR; m++; }
    }
    if (m < 3) return false;
  }
  for (let i = 0; i < m; i++) { const k = cam.fl / s[3 * i + 2], X = cam.cx + s[3 * i] * k, Y = cam.cy - s[3 * i + 1] * k; i ? g.lineTo(X, Y) : g.moveTo(X, Y); }
  g.closePath(); return true;
}
/** One point of the world on the screen: [x, y, how far in front], or null behind the lens. */
function see(x, y, z) {
  x -= cam.x; y -= cam.y; z -= cam.z; const cz = x * cam.fx + y * cam.fy + z * cam.fz; if (cz <= NEAR) return null;
  const k = cam.fl / cz; one[0] = cam.cx + (x * cam.rx + y * cam.ry) * k; one[1] = cam.cy - (x * cam.ux + y * cam.uy + z * cam.uz) * k; one[2] = cz; return one;
}
const quad = new Float64Array(12);
function q4(ax, ay, az, bx, by, bz, cx, cy, cz, dx, dy, dz) { quad[0] = ax; quad[1] = ay; quad[2] = az; quad[3] = bx; quad[4] = by; quad[5] = bz; quad[6] = cx; quad[7] = cy; quad[8] = cz; quad[9] = dx; quad[10] = dy; quad[11] = dz; return poly(quad, 4); }

/* ---- letters that stand: a word as slabs, its sunlit face at x, its shaded face th further on ---- */
const turn = (() => { const c = GLYPHS.O.c[0]; let a = 0; for (let i = 0; i < c.length; i++) { const j = (i + 1) % c.length; a += c[i][0] * c[j][1] - c[j][0] * c[i][1]; } return a < 0 ? 1 : -1; })();
function word(text, ch) {
  let wide = 0; for (const c of text) wide += GLYPHS[c].w * ch;
  let y = -wide / 2; const out = [];
  for (const c of text) { const gl = GLYPHS[c]; if (gl.c.length) out.push({ y0: y, mid: y + gl.w * ch / 2, c: gl.c, ch }); y += gl.w * ch; }
  return out;
}
const buf = new Float64Array(3 * 1024);
function cap(gl, x, sink) {
  for (const c of gl.c) {
    let n = 0;
    for (let i = 0, k = c.length; i < k; i++) {                      // what has sunk below the lawn is cut off
      const a = c[i], b = c[(i + 1) % k], az = a[1] - sink, bz = b[1] - sink;
      if (az >= 0) { buf[3 * n] = x; buf[3 * n + 1] = gl.y0 + a[0] * gl.ch; buf[3 * n + 2] = az * gl.ch; n++; }
      if ((az >= 0) !== (bz >= 0)) { const t = az / (az - bz); buf[3 * n] = x; buf[3 * n + 1] = gl.y0 + (a[0] + t * (b[0] - a[0])) * gl.ch; buf[3 * n + 2] = 0; n++; }
    }
    if (n > 2) poly(buf, n);
  }
}
const walls = [];
function slab(gl, x, th, sink, ink) {
  const dx = cam.x - (x + th / 2), dy = cam.y - gl.mid, far = Math.hypot(dx, dy, cam.z - gl.ch / 2), px = gl.ch * cam.fl / far;
  if (px < 1.5 || (1 - sink) * gl.ch < 0.01) return;
  const front = cam.x > x + th, back = cam.x < x;
  if (px > 9) {
    walls.length = 0;
    for (const c of gl.c) for (let i = 0, n = c.length; i < n; i++) {
      const a = c[i], b = c[(i + 1) % n], ay = gl.y0 + a[0] * gl.ch, az = (a[1] - sink) * gl.ch, by = gl.y0 + b[0] * gl.ch, bz = (b[1] - sink) * gl.ch;
      if (az < 0 && bz < 0) continue;
      const ny = -(bz - az) * turn, nz = (by - ay) * turn, my = (ay + by) / 2, mz = (az + bz) / 2;
      if ((cam.y - my) * ny + (cam.z - mz) * nz <= 0) continue;
      const l = Math.hypot(ny, nz) || 1; walls.push({ ay, az, by, bz, lit: nz / l, d: (cam.y - my) ** 2 + (cam.z - mz) ** 2 });
    }
    if (px > 60) walls.sort((p, q) => q.d - p.d);
    let now = ""; g.lineWidth = 0.8; g.lineJoin = "round"; g.beginPath();
    for (const w of walls) { const fill = w.lit > 0.3 ? ink.top : w.lit < -0.3 ? ink.under : ink.side; if (fill !== now) { if (now) { g.fillStyle = g.strokeStyle = now; g.fill(); g.stroke(); g.beginPath(); } now = fill; } q4(x, w.ay, Math.max(0, w.az), x, w.by, Math.max(0, w.bz), x + th, w.by, Math.max(0, w.bz), x + th, w.ay, Math.max(0, w.az)); }
    if (now) { g.fillStyle = g.strokeStyle = now; g.fill(); g.stroke(); }
  }
  if (front || back) { g.beginPath(); cap(gl, front ? x + th : x, sink); g.fillStyle = front ? ink.shade : ink.sun; g.fill("evenodd"); }
}
const BRICK = { sun: "#e9452f", shade: "#8e1712", top: "#f2603e", side: "#b3221a", under: "#5c0e0c" };
const BONE = { sun: "#fffdf2", shade: "#eef7ee", top: "#fffbe2", side: "#cfe3d4", under: "#9dbba9" };
const request = word(REQUEST, CH), numbers = { was: word(String(R.last.value), NH), without: word(String(R.without.value), NH) };

/* ---- what lies on the ground ---- */
function shadeOf(glyphs, x, k) {              // the shade of standing digits: their own outline, laid down k times as long
  for (const gl of glyphs) for (const c of gl.c) { const n = c.length; for (let i = 0; i < n; i++) { buf[3 * i] = x + c[i][1] * gl.ch * k; buf[3 * i + 1] = gl.y0 + c[i][0] * gl.ch; buf[3 * i + 2] = 0; } poly(buf, n); }
}
const bands = (() => {                         // the three words of the request, from where to where each stands across the lawn
  const out = []; let end = -1e9;
  for (const gl of request) { const to = 2 * gl.mid - gl.y0; if (gl.y0 - end > 0.3 * CH) out.push([gl.y0, to]); else out[out.length - 1][1] = to; end = to; }
  return out;
})();
const COLS = 71, ROWS = Math.ceil(R.replays[0].packets / COLS), LAST = R.replays[0].packets - (ROWS - 1) * COLS, TW = 1136, TH2 = 96, TALL = 0.09;
const tufts = [0, 1, 2, 3].map((v) => {       // the stripe of that second in the lane holds one blade for each packet of the replay, row behind row
  const c = document.createElement("canvas"), x = c.getContext("2d"); c.width = TW; c.height = TH2; let s = 7 + v;
  const rnd = () => (s = (s * 16807) % 2147483647) / 2147483647;
  for (let i = 0; i < COLS; i++) { const at = (i + 0.2 + 0.6 * rnd()) / COLS * TW, h = 44 + 50 * rnd(), lean = (rnd() - 0.4) * 12; x.fillStyle = i & 1 ? "#2f8f52" : "#8be39a"; x.beginPath(); x.moveTo(at - 3.4, TH2); x.lineTo(at + 3.4, TH2); x.lineTo(at + lean, TH2 - h); x.fill(); }
  return c;
});

const state = { lit: 0 };
const motes = Array.from({ length: 46 }, (_, i) => ({ a: (i * 0.618) % 1, b: (i * 0.371) % 1, c: (i * 0.137) % 1 }));
function drift(j) {                                                  // motes in the low sun: all that moves while the visitor rests
  air.clearRect(0, 0, W, H); if (j.still) return; air.fillStyle = "rgba(255,250,214,.8)";
  for (const m of motes) { const x = ((m.a + j.t * 0.004 * (0.4 + m.c)) % 1) * W, y = ((m.b + Math.sin(j.t * 0.21 + m.a * 9) * 0.012 + j.t * 0.002) % 1) * H; air.globalAlpha = 0.16 + 0.3 * m.c; air.beginPath(); air.arc(x, y, 0.6 + m.c * 1.6, 0, 7); air.fill(); }
}
function sky() {
  const hx = cam.fx, hy = cam.fy, hl = Math.hypot(hx, hy) || 1, far = see(cam.x + hx / hl * 1e6, cam.y + hy / hl * 1e6, cam.z), hz = far ? far[1] : (cam.fz < 0 ? -1e5 : 1e5);
  if (hz > 0) { const s = g.createLinearGradient(0, Math.min(0, hz - H), 0, hz); s.addColorStop(0, "#5aa7ea"); s.addColorStop(0.55, "#a9d2ee"); s.addColorStop(1, "#fff1b8"); g.fillStyle = s; g.fillRect(0, 0, W, Math.min(H, hz) + 1); }
  if (hz < H) { const m = g.createLinearGradient(0, Math.max(0, hz), 0, Math.max(0, hz) + H * 0.9); m.addColorStop(0, "#d9e7a0"); m.addColorStop(0.18, "#bfdc7c"); m.addColorStop(1, "#a9d068"); g.fillStyle = m; g.fillRect(0, Math.max(0, hz), W, H); }
  g.fillStyle = "rgba(96,150,48,.09)"; g.beginPath(); for (let x = -4000; x < 1400; x += 160) q4(x, -3000, 0, x, 3000, 0, x + 80, 3000, 0, x + 80, -3000, 0); g.fill();   // the meadow is mown too, in wide bands
  const s = see(cam.x - 1e6, cam.y, cam.z + 1e6 / K); if (s) { g.fillStyle = "#fffdf0"; g.beginPath(); g.arc(s[0], s[1], Math.max(9, cam.fl * 0.022), 0, 7); g.fill(); }
  return hz;
}
function sun(hz) {
  const s = see(cam.x - 1e6, cam.y, cam.z + 1e6 / K); if (!s) return;
  const x = s[0], y = s[1], r = Math.max(W, H);
  g.globalCompositeOperation = "screen";
  let v = g.createRadialGradient(x, y, 0, x, y, r * 0.9); v.addColorStop(0, "rgba(255,244,190,.95)"); v.addColorStop(0.05, "rgba(255,236,160,.7)"); v.addColorStop(0.3, "rgba(255,226,140,.22)"); v.addColorStop(1, "rgba(255,226,140,0)"); g.fillStyle = v; g.fillRect(0, 0, W, H);
  g.globalCompositeOperation = "source-over";
}
function lawn() {
  g.beginPath(); q4(-LONG - 5, -HALF - 1, 0, -LONG - 5, HALF + 1, 0, 35, HALF + 1, 0, 35, -HALF - 1, 0); g.fillStyle = "#3f9d58"; g.fill();   // its edge
  g.beginPath(); q4(-LONG - 4, -HALF, 0, -LONG - 4, HALF, 0, 34, HALF, 0, 34, -HALF, 0); g.fillStyle = "#57c173"; g.fill();
  g.beginPath(); for (let m = 0; m < LONG; m += 120) q4(-m - 60, -HALF, 0, -m - 60, HALF, 0, -m, HALF, 0, -m, -HALF, 0); g.fillStyle = "#4fb86a"; g.fill();   // every other minute a shade darker
  const a = see(cam.x + cam.fx * 400, cam.y + cam.fy * 400, 0), mid = Math.hypot(cam.x - clamp(cam.x + cam.fx * 300, -LONG, 0), cam.z), size = cam.fl / mid * Math.abs(cam.z) / mid;
  g.globalAlpha = clamp(0.2 + size * 0.5, 0.25, 1); g.beginPath();
  for (let i = 0; i < LONG; i += 2) { const d2 = (cam.x + i + 0.5) ** 2 + cam.z * cam.z; if (cam.fl * Math.abs(cam.z) / d2 > 0.7 || d2 < 900) q4(-i - 1, -HALF, 0, -i - 1, HALF, 0, -i, HALF, 0, -i, -HALF, 0); }
  g.fillStyle = "#49b066"; g.fill(); g.globalAlpha = 1;
}
function shade(sink) {                         // the sun is low: the shade of the request lies over everything after it, as far as the last snapshot
  const reach = (1 - sink) * CH * K;
  g.globalCompositeOperation = "multiply"; g.fillStyle = "#62a08c"; g.beginPath();
  if (reach > 0.5) for (const [a, b] of bands) q4(XR + TH, a, 0, XR + TH, b, 0, XR + TH + reach, b, 0, XR + TH + reach, a, 0);
  g.fill(); g.beginPath(); shadeOf(state.lit > 0.5 ? numbers.without : numbers.was, NX + NT, 0.42); g.fill("evenodd");
  g.globalCompositeOperation = "source-over";
}
function fence() {
  const by = new Map();
  for (const x of KEPT) {
    const a = see(x, FENCE, 0); if (!a) continue; const ax = a[0], ay = a[1], d = a[2], b = see(x, FENCE, 2.2); if (!b) continue;
    if (ax < -40 || ax > W + 40) continue;
    const w = Math.max(1, Math.round(0.16 * cam.fl / d)); let path = by.get(w); if (!path) by.set(w, path = new Path2D()); path.moveTo(ax, ay); path.lineTo(b[0], b[1]);
  }
  g.strokeStyle = "#fffdf2"; g.lineCap = "butt"; for (const [w, path] of by) { g.lineWidth = w; g.stroke(path); }
}
function pole(x, y, h, flag, colour) {
  const a = see(x, y, 0); if (!a) return; const ax = a[0], ay = a[1], d = a[2], b = see(x, y, h); if (!b) return; const bx = b[0], byy = b[1];
  g.strokeStyle = "#fffdf2"; g.lineWidth = Math.max(1, 0.1 * cam.fl / d); g.beginPath(); g.moveTo(ax, ay); g.lineTo(bx, byy); g.stroke();
  g.beginPath(); quad[0] = x; quad[1] = y; quad[2] = h; quad[3] = x + flag * 0.8; quad[4] = y - flag * 0.6; quad[5] = h - flag * 0.28; quad[6] = x; quad[7] = y; quad[8] = h - flag * 0.56; if (poly(quad, 3)) { g.fillStyle = colour; g.fill(); }
}
function box(x0, x1, y0, y1, z0, z1, top, side, sun, back) {      // faces that look at the camera only
  const face = (c, ...p) => { g.beginPath(); if (q4(...p)) { g.fillStyle = c; g.fill(); } };
  if (cam.x < x0) face(sun, x0, y0, z0, x0, y1, z0, x0, y1, z1, x0, y0, z1); if (cam.x > x1) face(back, x1, y0, z0, x1, y1, z0, x1, y1, z1, x1, y0, z1);
  if (cam.y < y0) face(side, x0, y0, z0, x1, y0, z0, x1, y0, z1, x0, y0, z1); if (cam.y > y1) face(side, x0, y1, z0, x1, y1, z0, x1, y1, z1, x0, y1, z1);
  if (cam.z > z1) face(top, x0, y0, z1, x1, y0, z1, x1, y1, z1, x0, y1, z1);
}
function mower(x, y) {                                               // a copy of the machine: it starts at a snapshot and runs forward over the packets
  const x0 = x - 1.9, y0 = y - 0.8, y1 = y + 0.8, hx = x0 - 0.5, hz = 1.9;
  const bar = () => { const a = see(x0 + 0.1, y0 + 0.1, 0.72), ax = a && a[0], ay = a && a[1], b = see(hx, y0 + 0.1, hz), bx = b && b[0], by = b && b[1], c = see(hx, y1 - 0.1, hz), cx = c && c[0], cy = c && c[1], d = see(x0 + 0.1, y1 - 0.1, 0.72); if (!a || !b || !c || !d) return; g.strokeStyle = "#0b2a17"; g.lineJoin = g.lineCap = "round"; g.lineWidth = Math.max(1, 0.09 * cam.fl / d[2]); g.beginPath(); g.moveTo(ax, ay); g.lineTo(bx, by); g.lineTo(cx, cy); g.lineTo(d[0], d[1]); g.stroke(); };
  const wheels = (wy0, wy1) => { box(x0 + 0.12, x0 + 0.62, wy0, wy1, 0, 0.6, "#143f22", "#0b2a17", "#143f22", "#0b2a17"); box(x - 0.62, x - 0.12, wy0, wy1, 0, 0.6, "#143f22", "#0b2a17", "#143f22", "#0b2a17"); };
  if (cam.x > x0) bar();                                             // the handle is behind the deck when seen from in front
  wheels(cam.y < y ? y1 : y0 - 0.14, cam.y < y ? y1 + 0.14 : y0);    // the far pair first
  box(x0, x, y0, y1, 0.14, 0.72, "#fffdf2", "#e2ecdf", "#fffdf2", "#b9cdbd");
  box(x0 + 0.4, x - 0.25, y0 + 0.18, y1 - 0.18, 0.72, 1.15, "#f4dc43", "#d9b92e", "#ffe96b", "#bf9f24");
  wheels(cam.y < y ? y0 - 0.14 : y1, cam.y < y ? y0 : y1 + 0.14);
  if (cam.x <= x0) bar();
}
function grass() {
  const far = Math.hypot(cam.x - XR, cam.y - LANE, cam.z); if (far > 70) return;
  g.beginPath(); if (q4(XS0, LANE - 2.5, 0, XS0, LANE + 2.5, 0, XS1, LANE + 2.5, 0, XS1, LANE - 2.5, 0)) { g.fillStyle = "#6fd086"; g.fill(); }
  if (far > 14) return;
  g.globalAlpha = clamp((14 - far) / 4);
  for (let k = 0; k < ROWS; k++) {                                   // the far rows first
    const r = cam.y < LANE ? ROWS - 1 - k : k, y = LANE - 2.5 + (r + 0.5) / ROWS * 5, a = see(XS0, y, 0); if (!a) continue;
    const ax = a[0], ay = a[1], b = see(XS1, y, 0); if (!b) continue; const bx = b[0], by = b[1], c = see(XS0, y, TALL); if (!c || ay - c[1] < 1.5) continue;
    const wide = r === ROWS - 1 ? TW * LAST / COLS : TW;
    g.setTransform(px * (bx - ax) / TW, px * (by - ay) / TW, px * (ax - c[0]) / TH2, px * (ay - c[1]) / TH2, px * c[0], px * c[1]); g.drawImage(tufts[(r * 7) % 4], 0, 0, wide, TH2, 0, 0, wide, TH2);
  }
  g.setTransform(px, 0, 0, px, 0, 0); g.globalAlpha = 1;
}
function theirs() {                                                   // the 7 packets of that client, and among them the request
  if (Math.hypot(cam.x - XR, cam.y - LANE, cam.z) > 46) return;
  if (state.lit > 0.5) return;
  g.fillStyle = "#e9452f"; g.beginPath();
  for (let k = 0; k < R.without.packets; k++) {                      // the request's own blade is the tall one
    const x = k ? mix(XS0, XS1, (k + 1) / 8) : XR, y = LANE + (k ? ((k * 37) % 7 - 3) * 0.015 : 0), h = k ? 0.24 : 0.62, b = k ? 0.02 : 0.034;
    quad[0] = x - b; quad[1] = y; quad[2] = 0; quad[3] = x + b; quad[4] = y; quad[5] = 0; quad[6] = x + b * 0.6; quad[7] = y; quad[8] = h; poly(quad, 3);
  }
  g.fill();
}
/* ---- the copies and their marks ---- */
const STOPS = (() => {                                               // where the one copy stopped: the two recorded moments, the others spaced evenly round them
  const n = R.walk.stops, before = 3, after = n - 2 - before, out = [];
  for (let i = 1; i <= before; i++) out.push(mix(XA, XS0, i / (before + 1)));
  out.push(XS0, XS1);
  for (let i = 1; i <= after; i++) out.push(mix(XS1, XB, i / (after + 1)));
  return out;
})();
function copies(p) {                                                  // [where x y, how much of it is there]
  const list = [], gone = 1 - smooth(0.86, 0.9, p), eleven = smooth(0.08, 0.12, p) * (1 - smooth(0.56, 0.6, p));
  if (eleven > 0) for (let i = 0; i < R.half.copies; i++) list.push([XA + 1.6 + i * 2.55, FENCE - 15.5, eleven]);     // the eleven, on the meadow before the two flags
  const walk = mix(XA, XB, smooth(0.25, 0.34, p)), one = smooth(0.235, 0.25, p) * gone; if (one > 0) list.push([walk, LANE, one]);   // the one that stops 29 times
  R.replays.forEach((_, k) => { const a = smooth(0.44 + 0.012 * k, 0.452 + 0.012 * k, p) * gone; if (a > 0) list.push([mix(XS0, XR, smooth(0.455 + 0.014 * k, 0.5 + 0.014 * k, p)), LANE + (k - 1) * 1.7, a]); });   // the three replays halt at the write
  return { list, walk, gone: one };
}

/* ---- labels pinned to places of the lawn ---- */
const pins = [
  { at: [XR + TH / 2, -86, CH + 1.2], say: REQUEST, a: 0.15, b: 0.3, tone: "red", wide: true },
  { at: [XA, FENCE, 10.4], say: R.half.since, a: 0.15, b: 0.43, side: "left" }, { at: [XB, FENCE, 10.4], say: R.half.until, a: 0.15, b: 0.43 },
  { at: [(XS0 + XS1) / 2, LANE - 2.5, 0], say: "between " + R.second.since + " and " + R.second.until, a: 0.3, b: 0.43, side: "under" },
  { at: [XR, LANE, 0.66], say: R.request.client + ", " + R.request.sent, a: 0.47, b: 0.57, tone: "red" },
];
const pinned = document.getElementById("pins");
for (const pin of pins) { pin.el = document.createElement("div"); const s = document.createElement("span"); s.textContent = pin.say; if (pin.tone) s.className = pin.tone; if (pin.side) pin.el.className = pin.side; pin.el.append(s); pinned.append(pin.el); }
const legend = document.querySelector(".legend");
function label(p) {
  for (const pin of pins) {
    const s = p >= pin.a && p < pin.b && !(tall && pin.wide) ? see(...pin.at) : null, on = !!s && s[0] > 0 && s[0] < W && s[1] > (tall ? 132 : 70), half = pin.say.length * 3.7 + 12;
    if (on) pin.el.style.transform = "translate(" + clamp(s[0], pin.side === "left" ? 2 * half - 10 : half, W - half).toFixed(1) + "px," + s[1].toFixed(1) + "px)";
    if (on !== pin.on) { pin.on = on; pin.el.classList.toggle("on", on); }
  }
  legend.classList.toggle("far", p > 0.06);                           // what the legend says of the request holds for the first stop
}

/* ---- the walk: where the camera stands at each place of the journey ---- */
let path = null;
/** The first stop, fitted to this window: the request's letters come under the words, the number stands on the bottom edge, and all of it is inside. */
function fit(pose, top, bottom) {
  aim(pose[0], pose[1], pose[2], pose[3], pose[4], pose[5], 1); cam.cx = cam.cy = 0;
  const a = see(XR, 0, CH)[1], b = see(NX + NT, 0, 0)[1], half = Math.max(Math.abs(see(NX + NT, -88, 0)[0]), Math.abs(see(NX + NT, 88, 0)[0]));
  const fl = Math.min((bottom - top) / (b - a), (W / 2 - 16) / half);
  cam.cx = W / 2;
  return [...pose, fl / H, ((top + bottom) / 2 - fl * (a + b) / 2) / H - 0.5];
}
function route() {
  const over = document.querySelector(tall ? ".q" : ".first").getBoundingClientRect().bottom, under = tall ? document.querySelector(".known").getBoundingClientRect().top - 22 : H - 96;
  const END1 = tall ? fit([1000, 0, 300, -262, 0, 0], Math.min(over + 44, under - 150), under) : fit([1000, 10, 172, -262, 0, 0], Math.min(over + 62, H * 0.6), under);                                                   // [p, [from x y z, towards x y z, lens in window heights, how far the picture is shifted down]]
  const last = document.querySelector('[data-rest="1"]'), under6 = last.querySelector(".note").getBoundingClientRect().top - 14;   // the last stop has other words over it than the first
  const END6 = tall ? fit([1000, 0, 300, -262, 0, 0], Math.min(last.querySelector("h2").getBoundingClientRect().bottom + 30, under6 - 150), under6) : END1;
  const S2 = [-507, -152, 22, -507, -88, 2, 1.25, 0.12], S3 = [-497, -106, 6, -497, -89, 1.2, 0.62, 0.12], S4 = [-500.5, -97, 2.2, -507.3, -92.5, 0.4, 1.25, 0.12], S5 = [-486, 80.5, 3.5, -494, 74.5, 3.5, 0.8, 0.1];
  const wide = [
    [0, END1], [0.035, END1],
    [0.1, [200, -60, 130, -420, -60, 0, 3.6, 0.08]], [0.15, [-380, -170, 60, -480, -90, 0, 1.6, 0.1]],
    [0.19, S2], [0.23, S2], [0.33, S3], [0.4, S3], [0.48, S4], [0.54, S4],
    [0.6, [-486, -70, 4.5, -500, -58, 4.2, 0.95, 0.06]], [0.66, [-486, 10, 4.5, -500, 22, 4.2, 0.95, 0.06]],
    [0.72, S5], [0.84, S5],
    [0.9, [-300, 30, 90, -480, 10, 0, 1.8, 0.06]], [0.95, [300, 15, 150, -330, 0, 0, 4.5, 0.08]],
    [1, END6],
  ];
  // a narrow window: the same places through a wider lens, each in the middle of what is free between its heading and its note
  const lens = (c, k, down, dx = 0, dy = 0) => [c[0], c[1], c[2], c[3] + dx, c[4] + dy, c[5], c[6] * k, down];
  const mid = (rest) => (104 + document.querySelector('[data-rest="' + rest + '"] .note').getBoundingClientRect().top) / 2 / H - 0.5;
  const high = wide.map(([p, c]) => [p, c === END1 || c === END6 ? c : c === S2 ? [-497.5, -152, 22, -497.5, -88, 2, 0.58, mid(".21")] : c === S3 ? [-494.5, -108, 6, -494.5, -89, 1.2, 0.27, mid(".365")] : c === S4 ? lens(c, 0.5, mid(".51")) : c === S5 ? lens(c, 0.3, mid(".78") + 0.02, -2, 3) : lens(c, 0.5, -0.14)]);
  path = track(tall ? high : wide);
}
function size() {
  dpr = Math.min(2, devicePixelRatio || 1); W = canvas.clientWidth; H = canvas.clientHeight; tall = W < 760 || W / H < 0.8;
  haze.width = W; haze.height = H; cam.cx = W / 2; drawn = ""; scale = 0; route();
}
function draw(j) {
  const c = window.__cam || path(j.p), sink = state.lit = smooth(0.845, 0.9, j.p), crew = copies(j.p), view = c.map((v, i) => v.toFixed(i < 6 ? 3 : 4)).join() + sink.toFixed(3) + crew.list.map((m) => m[0].toFixed(2) + m[2].toFixed(2)).join(); aim(c[0], c[1], c[2], c[3], c[4], c[5], c[6] * H); cam.cy = H * (0.5 + (c[7] || 0));
  const moves = state.moved = view !== drawn; idle = moves ? 0 : idle + 1;
  const want = moves ? SIZES[j.level] : idle > 5 ? 1 : scale;         // at rest for six frames: once more at full size
  let fresh = moves;
  if (want !== scale) { scale = want; px = dpr * scale; canvas.width = Math.round(W * px); canvas.height = Math.round(H * px); g.setTransform(px, 0, 0, px, 0, 0); fresh = true; }
  if (fresh) { drawn = view; scene(sink, crew); }
  label(j.p); drift(j);
}
function scene(sink, crew) {
  g.clearRect(0, 0, W, H); const hz = sky(); lawn(); grass(); shade(sink); fence();
  const things = [];
  g.globalCompositeOperation = "multiply"; g.fillStyle = "#62a08c"; g.beginPath(); for (const [x, y, a] of crew.list) if (a > 0.99) q4(x - 1.9, y - 0.8, 0, x - 1.9, y + 0.8, 0, x + 3, y + 0.8, 0, x + 3, y - 0.8, 0); g.fill(); g.globalCompositeOperation = "source-over";   // their shade, as one
  for (const [x, y, a] of crew.list) things.push({ d: (cam.x - x) ** 2 + (cam.y - y) ** 2, f: () => { g.globalAlpha = a; mower(x, y); g.globalAlpha = 1; } });
  for (const x of [XA, XB, 0]) things.push({ d: (cam.x - x) ** 2 + (cam.y - FENCE) ** 2, f: () => pole(x, FENCE, 9, 3, "#f4dc43") });
  if (crew.gone > 0) STOPS.forEach((x) => { if (x <= crew.walk + 0.01) things.push({ d: (cam.x - x) ** 2 + (cam.y - LANE - 2.9) ** 2, f: () => { g.globalAlpha = crew.gone; pole(x, LANE + 2.9, 2.2, 0.9, "#f4dc43"); g.globalAlpha = 1; } }); });
  for (const gl of request) things.push({ d: (cam.x - XR) ** 2 + (cam.y - gl.mid) ** 2, f: () => slab(gl, XR, TH, sink, BRICK) });
  for (const gl of state.lit > 0.5 ? numbers.without : numbers.was) things.push({ d: (cam.x - NX) ** 2 + (cam.y - gl.mid) ** 2, f: () => slab(gl, NX, NT, 0, BONE) });
  things.sort((a, b) => b.d - a.d); for (const t of things) t.f();
  theirs(); sun(hz);
}
addEventListener("resize", size); size();
const trip = new Journey({ onFrame: draw, follow: 5 });
window.__stage = trip; trip.canvas = canvas;
const rail = [...document.querySelectorAll(".rail [data-goto]")]; let stood = -1, aimed = -1;
const mark = (now) => { if (now !== stood) { stood = now; rail.forEach((b, i) => i === now ? b.setAttribute("aria-current", "step") : b.removeAttribute("aria-current")); } };
rail.forEach((b, i) => b.addEventListener("click", () => mark(aimed = i)));   // the mark leaves for the pressed stop at once
trip.onDom = () => { if (aimed >= 0) { if (Math.abs(trip.p - +rail[aimed].dataset.goto) < 0.02) aimed = -1; return; } let now = 0; rail.forEach((b, i) => { if (trip.p >= +b.dataset.goto - 0.05) now = i; }); mark(now); };
let late = 0, was = false; trip.level = 0;
trip.measure = (ms) => {                                             // ms is what the frame before this one took: four long ones in a row while the view moves, and the canvas gets smaller
  if (was) { late = ms > 22 ? late + 1 : 0; if (late > 3 && trip.level < 2) { trip.level++; late = 0; } }
  was = state.moved;
};
addEventListener("scroll", () => { const h = document.documentElement.classList; h.toggle("past", scrollY > trip.long + innerHeight * 0.45); h.toggle("under", scrollY > trip.long + innerHeight); }, { passive: true });   // the bar leaves over the plain pages, and the words of the lawn once they are covered

/* ---- travelling by itself: a stop of the rail, and Ask, which walks back stop by stop; anything the visitor does takes over ---- */
let walk = 0;
const halt = () => { walk++; aimed = -1; };
for (const kind of ["wheel", "touchstart", "keydown", "pointerdown"]) addEventListener(kind, (e) => { if (!e.target.closest?.("#ask")) halt(); }, { passive: true });
const glide = (to, seconds, then) => {                                // it leaves at once and lands softly
  const me = ++walk, from = scrollY, began = performance.now();
  const step = (now) => { if (me !== walk) return; const k = clamp((now - began) / 1000 / seconds); scrollTo({ top: mix(from, to, 1 - (1 - k) ** 2.4), behavior: "instant" }); if (k < 1) requestAnimationFrame(step); else then?.(me); };
  requestAnimationFrame(step);
};
trip.goto = (p) => trip.still ? scrollTo({ top: p * trip.long }) : glide(p * trip.long, clamp(0.9 + 1.6 * Math.abs(p - trip.p), 0.9, 2.2));
const LEGS = [[0.21, 3.2, 2.6], [0.365, 2.6, 2.8], [0.51, 2.6, 2.8], [0.78, 3.8, 4.4], [1, 3.6, 0]];   // [stop, seconds on the way, seconds there]
document.getElementById("ask").addEventListener("click", () => {
  if (trip.still) return trip.goto(0.78);                             // reduced motion: straight to the line and the request
  let leg = 0;
  const next = () => { if (leg === LEGS.length) return; const [to, go, stay] = LEGS[leg++]; glide(to * trip.long, go, (me) => setTimeout(() => { if (me === walk) next(); }, stay * 1000)); };
  next();
});

/* ---- the plain pages after the lawn, from the same recorded outputs ---- */
const el = (tag, cls, text) => { const e = document.createElement(tag); if (cls) e.className = cls; if (text != null) e.textContent = text; return e; };
const SRC = "https://github.com/itssaharsh/whodunit/blob/main/";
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
const open = () => { const d = /^#m\d$/.test(location.hash) && document.querySelector(location.hash); if (d) { halt(); d.open = true; d.scrollIntoView({ block: "start" }); } };
addEventListener("hashchange", open); open();
const ask = new URLSearchParams(location.search);
document.fonts.ready.then(() => { size(); trip.ready = true; if (ask.has("cam")) window.__cam = ask.get("cam").split(",").map(Number); if (ask.has("p")) trip.shot(+ask.get("p"), +(ask.get("t") || 4)); else if (!ask.has("shot")) trip.go(); });
