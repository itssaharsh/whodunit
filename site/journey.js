// journey.js (prod-ui 2.0.0): a page you travel through. Scroll becomes one damped number, p, from 0 to 1, that can be turned round at any
// moment. It works alone for a place drawn with HTML, SVG or a 2D canvas; stage.js adds a three.js scene to it.
//
//   const trip = new Journey({ onFrame(j) { strip.style.transform = `translateX(${-j.p * 80}%)`; } }); trip.go();
//
//   p, speed, t     where the visitor is, how fast they are moving, seconds since the start (for idle life)
//   track(nodes)    a smooth curve through values keyed to p; two close nodes make a rest, a long gap makes a move
//   chapters        [data-from][data-to] blocks: .on while p is inside, their [data-words] arrive one word after another
//   stops           [data-goto=".4"] travels there; inside a [data-rail] each stop gets aria-current and --k, its progress
//   long            the scroll the journey takes, to the end of .journey: a plain section may follow it
//   pause           <button data-hold>Pause</button> stops what moves by itself (whatever follows t) and lets it go again; scroll still travels
//   wake()          the loop rests where nothing can change: under reduced motion, while paused, behind a plain section, and with alive: false
//                   wherever the visitor stands still. Scroll, keys and the pointer wake it; a page that changes by itself (a photo, a timer) calls wake()
//   pointer         x and y from -1 to 1, eased; px and py in pixels
//   reduced motion  no travel, no drift: each chapter rests at one place (data-rest, else its middle) and cross-fades (fade)
//   shot(p, t)      draw one moment and stop the clock, for scripts/shots.py

export const clamp = (v, a = 0, b = 1) => Math.min(b, Math.max(a, v));
export const mix = (a, b, k) => a + (b - a) * k;
export const smooth = (a, b, v) => { const k = clamp((v - a) / (b - a)); return k * k * (3 - 2 * k); };

/** A smooth curve through nodes [[at, value or [values]], ...]: cubic, passes through every node, never overshoots a flat run. */
export function track(nodes) {
  const at = nodes.map((n) => n[0]), v = nodes.map((n) => [].concat(n[1])), dim = v[0].length, m = [];
  for (let i = 0; i < at.length; i++) m.push(v[i].map((_, d) => {
    if (i === 0 || i === at.length - 1) return 0;
    const l = (v[i][d] - v[i - 1][d]) / (at[i] - at[i - 1]), r = (v[i + 1][d] - v[i][d]) / (at[i + 1] - at[i]);
    return l * r <= 0 ? 0 : (2 * l * r) / (l + r);                         // harmonic mean: monotone between nodes
  }));
  return (p) => {
    if (p <= at[0]) return dim > 1 ? v[0] : v[0][0];
    if (p >= at[at.length - 1]) return dim > 1 ? v[at.length - 1] : v[at.length - 1][0];
    let i = 1; while (at[i] < p) i++;
    const h = at[i] - at[i - 1], k = (p - at[i - 1]) / h, k2 = k * k, k3 = k2 * k;
    const out = v[i].map((b, d) => (2 * k3 - 3 * k2 + 1) * v[i - 1][d] + (k3 - 2 * k2 + k) * h * m[i - 1][d] + (3 * k2 - 2 * k3) * b + (k3 - k2) * h * m[i][d]);
    return dim > 1 ? out : out[0];
  };
}

/** A value on a critically damped spring, for choices: s.to = 41; s.step(dt); draw(s.at). A second press midway just turns it round. */
export function spring(at, stiffness = 150) {
  const c = 2 * Math.sqrt(stiffness);
  return { at, to: at, v: 0, step(dt) { const n = Math.max(1, Math.ceil(dt / 0.008)), d = dt / n; for (let i = 0; i < n; i++) { this.v += (stiffness * (this.to - this.at) - c * this.v) * d; this.at += this.v * d; } if (Math.abs(this.v) < 1e-4 && Math.abs(this.to - this.at) < 1e-4) { this.at = this.to; this.v = 0; } return this.at; } };
}

export class Journey {
  constructor({ onFrame = () => {}, follow = 7.5, alive = true } = {}) {
    Object.assign(this, { onFrame, follow, alive, t: 0, p: 0, v: 0, speed: 0, to: 0, dt: 0, seen: true, held: false, awake: 0 });
    this.still = matchMedia("(prefers-reduced-motion: reduce)").matches;
    this.pointer = { x: 0, y: 0, tx: 0, ty: 0, px: -9, py: -9 };
    addEventListener("pointermove", (e) => { const q = this.pointer; q.tx = (e.clientX / innerWidth) * 2 - 1; q.ty = 1 - (e.clientY / innerHeight) * 2; q.px = e.clientX; q.py = e.clientY; }, { passive: true });
    addEventListener("resize", () => this.size());
    document.addEventListener("visibilitychange", () => { this.seen = !document.hidden; this.wake(); });
    for (const kind of ["pointermove", "pointerdown", "wheel", "touchmove", "scroll", "resize", "keydown", "focus", "click", "input", "webglcontextrestored"]) addEventListener(kind, () => this.wake(), { passive: true, capture: true });
    document.addEventListener("click", (e) => { const g = e.target.closest?.("[data-goto]"); if (g) { e.preventDefault(); this.goto(+g.dataset.goto); } if (e.target.closest?.("[data-hold]")) this.pause(); });
    this.chapters = [...document.querySelectorAll("[data-from]")].map((el) => { const on = el.classList.contains("on"); words(el); reach(el, on); return { el, a: +el.dataset.from, b: +el.dataset.to, on }; });
    this.stops = [...document.querySelectorAll("[data-rail] [data-goto]")].map((el) => ({ el, at: +el.dataset.goto }));
    this.w = innerWidth; this.h = innerHeight;
  }
  size() { this.w = innerWidth; this.h = this.canvas?.clientHeight || innerHeight; }                          // the canvas keeps its height when a phone hides its address bar
  /** How far the page scrolls while the journey lasts, in pixels. */
  get long() { const box = (this.road ??= document.querySelector(".journey"))?.getBoundingClientRect(); return (box?.height ? box.bottom + scrollY : document.documentElement.scrollHeight) - innerHeight; }
  scroll() { const { long } = this; return long > 0 ? clamp(scrollY / long) : 0; }
  goto(p) { scrollTo({ top: p * this.long, behavior: this.still ? "auto" : "smooth" }); }
  /** Hold what moves by itself, or let it go: pause(), or the page's own [data-hold] button. */
  pause(on = !this.held) { this.held = on; for (const b of document.querySelectorAll("[data-hold]")) b.setAttribute("aria-pressed", on); this.wake(); }
  /** Something may change: the loop runs for at least the next 3.4 seconds, and starts again if it was resting. It never starts a page that has not called go() yet. */
  wake() { this.awake = performance.now() + 3400; if (this.resting && this.seen) { this.resting = false; this.go(); } }
  /** True where the next frame would be the same picture. */
  same() {
    if (!this.drawn || this.curtain || this.v || (this.fade ?? 1) < 1) return false;
    return scrollY > this.long + innerHeight || (performance.now() > this.awake && (this.still || (this.t > 3 && (this.held || !this.alive))));
  }
  step(dt) {
    this.dt = dt; this.t += this.still || this.curtain || (this.held && this.t > 3) ? 0 : dt; this.to = this.scroll();
    if (this.still && this.chapters.length) {
      let c; for (const x of this.chapters) if (this.to >= x.a && (!c || x.a > c.a)) c = x;                      // the latest one begun, whatever their order on the page
      c ??= this.chapters[0]; const rest = clamp(+(c.el.dataset.rest ?? (Math.max(0, c.a) + Math.min(1, c.b)) / 2));
      if (rest !== this.p) { this.fade = 0; this.p = rest; } this.fade = Math.min(1, (this.fade ?? 1) + dt * 3);
    } else {                                                                 // critically damped, stable at any frame rate
      const w = this.follow, n = Math.max(1, Math.ceil(dt / 0.008)), d = dt / n;
      for (let i = 0; i < n; i++) { this.v += (w * w * (this.to - this.p) - 2 * w * this.v) * d; this.p += this.v * d; }
      if (Math.abs(this.v) < 1e-6 && Math.abs(this.to - this.p) < 1e-6) { this.v = 0; this.p = this.to; }
    }
    this.speed = mix(this.speed, Math.abs(this.v), 1 - Math.exp(-dt * 10));
    const q = this.pointer, k = 1 - Math.exp(-dt * 3); q.x += (q.tx - q.x) * k; q.y += (q.ty - q.y) * k;
  }
  render() { this.onFrame(this); this.dom(); this.reveal(); }
  /** The page may show what it draws: html gets .drawn, once. */
  reveal() { if (!this.drawn) { this.drawn = true; document.documentElement.classList.add("drawn"); } }
  dom() {
    for (const c of this.chapters) { const on = this.p >= c.a && this.p < c.b; if (on !== c.on) { c.on = on; c.el.classList.toggle("on", on); reach(c.el, on); } }
    let now = -1; this.stops.forEach((s, i) => { if (this.p >= s.at - 0.04) now = i; });
    this.stops.forEach((s, i) => { const end = this.stops[i + 1]?.at ?? 1, k = i < now ? 1 : i > now ? 0 : clamp((this.p - s.at) / Math.max(0.01, end - s.at)); if (Math.abs(k - (s.k ?? -1)) > 0.004) s.el.style.setProperty("--k", (s.k = k).toFixed(3)); if ((i === now) !== s.on) { s.on = i === now; s.on ? s.el.setAttribute("aria-current", "step") : s.el.removeAttribute("aria-current"); } });
    this.onDom?.(this);
  }
  /** One frame at a chosen place and moment, for stills. */
  shot(p, t = 4, speed = 0) { this.stop = true; this.p = p; this.v = 0; this.dt = t - this.t; this.t = t; this.speed = speed; this.fade = 1; this.curtain = false; this.look?.(); this.render(); this.reveal(); }
  go() {
    if (this.running || this.stop) return; this.running = true; this.wake(); let last = performance.now(), late = 0;
    const loop = (now) => {
      if (!this.seen || this.stop || this.same()) { this.running = false; this.resting = !this.stop; return; }
      const ms = Math.max(0, now - last); last = now; late = ms > 50 ? late + 1 : 0;                     // one late frame is a hitch and is not made up for; three in a row are a slow machine, and there a change must still end when it should
      const began = performance.now(); this.step(Math.min(late > 2 ? 0.7 : 0.05, ms / 1000)); this.look?.(); this.render(); this.measure?.(ms, performance.now() - began);
      requestAnimationFrame(loop);
    };
    requestAnimationFrame(loop);
  }
}

/** Tab reaches only the controls of the chapter on the screen (data-keep: of this one always). Its words stay readable to a screen reader, so nothing is made inert. */
function reach(el, on) {
  if (el.hasAttribute("data-keep")) return;
  for (const c of el.querySelectorAll("a[href], button, input, select, textarea, summary, [tabindex]")) {
    if (!on && c.dataset.tab === undefined) { c.dataset.tab = c.getAttribute("tabindex") ?? ""; c.tabIndex = -1; }
    else if (on && c.dataset.tab !== undefined) { if (c.dataset.tab) c.setAttribute("tabindex", c.dataset.tab); else c.removeAttribute("tabindex"); delete c.dataset.tab; }
  }
  if (!on && el.contains(document.activeElement)) document.activeElement.blur();
}

/** Wrap every word of the lines marked data-words, so they can arrive one after another (world.css moves them). A heading keeps its sentence as its name, and a word in an <em> or a link stays in it. */
export function words(root) {
  let i = 0;
  for (const el of root.matches("[data-words]") ? [root] : root.querySelectorAll("[data-words]")) {
    if (el.querySelector(".w")) continue;
    const named = /^H[1-6]$/.test(el.tagName) && !el.querySelector("a, button"); if (named) el.setAttribute("aria-label", el.textContent.trim().replace(/\s+/g, " "));      // a plain paragraph may not carry a name, and a link in a heading needs its own words
    const cut = (from) => { for (const n of [...from.childNodes]) { if (n.nodeType === 1) { cut(n); continue; } if (n.nodeType !== 3) continue; const bits = [];
      for (const w of n.data.split(/(\s+)/)) { if (!w) continue; if (!w.trim()) { bits.push(" "); continue; } const s = document.createElement("span"); s.className = "w"; if (named) s.setAttribute("aria-hidden", "true"); s.style.setProperty("--i", i++); s.textContent = w; bits.push(s); } n.replaceWith(...bits); } }; cut(el);
  }
}

/** A photograph (or any image) over a canvas in two colours, dithered; the detail follows a focus point: open is how far it reaches, in window heights, 0 is nowhere. For the picture staging. */
export function dither(canvas, image, { ink = [0.08, 0.12, 0.3], paper = [0.96, 0.93, 0.86], cell = 3 } = {}) {
  const g = canvas.getContext("webgl2"); if (!g) return null;
  const sh = (t, s) => { const o = g.createShader(t); g.shaderSource(o, s); g.compileShader(o); if (!g.getShaderParameter(o, g.COMPILE_STATUS)) throw new Error(g.getShaderInfoLog(o)); return o; }, pr = g.createProgram();
  g.attachShader(pr, sh(g.VERTEX_SHADER, "#version 300 es\nvoid main(){ vec2 p = vec2((gl_VertexID << 1) & 2, gl_VertexID & 2); gl_Position = vec4(p * 2. - 1., 0., 1.); }"));
  g.attachShader(pr, sh(g.FRAGMENT_SHADER, `#version 300 es
    precision highp float; uniform sampler2D img; uniform vec2 res, size, focus; uniform vec3 ink, paper; uniform float cell, zoom, open; out vec4 o;
    float bayer(vec2 p){ ivec2 q = ivec2(p) & 7; int v = 0; for (int i = 0; i < 3; i++) { int x = (q.x >> i) & 1, y = (q.y >> i) & 1; v += (((x ^ y) << 1) | y) << (2 * (2 - i)); } return (float(v) + .5) / 64.; }
    vec2 cover(vec2 u){ float a = res.x / res.y, b = size.x / size.y; return a > b ? vec2(u.x, (u.y - .5) * b / a + .5) : vec2((u.x - .5) * a / b + .5, u.y); }
    float tone(vec2 u){ vec3 c = texture(img, cover((u - focus) / zoom + focus)).rgb; return dot(c, vec3(.25, .62, .13)); }
    void main(){ vec2 f = vec2(gl_FragCoord.x, res.y - gl_FragCoord.y); float near = open > 0. ? 1. - smoothstep(0., open, distance(f, focus * res) / res.y) : 0., s = near > .5 ? max(1., cell * .5) : cell; vec2 c = floor(f / s);
      float t = tone((c + .5) * s / res); t = clamp((t - .5) * 1.25 + .5, 0., 1.); o = vec4(mix(ink, paper, step(bayer(c), t)), 1.); }`));
  g.linkProgram(pr); g.useProgram(pr); g.bindTexture(g.TEXTURE_2D, g.createTexture()); g.texImage2D(g.TEXTURE_2D, 0, g.RGBA, g.RGBA, g.UNSIGNED_BYTE, image);
  for (const [k, v] of [[g.TEXTURE_MIN_FILTER, g.LINEAR], [g.TEXTURE_MAG_FILTER, g.LINEAR], [g.TEXTURE_WRAP_S, g.CLAMP_TO_EDGE], [g.TEXTURE_WRAP_T, g.CLAMP_TO_EDGE]]) g.texParameteri(g.TEXTURE_2D, k, v);
  const u = (n) => g.getUniformLocation(pr, n); g.uniform3fv(u("ink"), ink); g.uniform3fv(u("paper"), paper); g.uniform2f(u("size"), image.naturalWidth || image.width, image.naturalHeight || image.height);
  return { draw({ focus = [0.5, 0.5], zoom = 1, open = 0 } = {}) { const d = Math.min(2, devicePixelRatio || 1), w = Math.round(canvas.clientWidth * d), h = Math.round(canvas.clientHeight * d); if (canvas.width !== w || canvas.height !== h) { canvas.width = w; canvas.height = h; } g.viewport(0, 0, w, h);
    g.uniform2f(u("res"), w, h); g.uniform2fv(u("focus"), focus); g.uniform1f(u("cell"), cell * d); g.uniform1f(u("zoom"), zoom); g.uniform1f(u("open"), open); g.drawArrays(g.TRIANGLES, 0, 3); } };
}
