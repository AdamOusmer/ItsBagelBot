// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

export const PATCHES = 26;
export const COATS = 10;

const key = /* glsl */ `const vec3 KEY = vec3(-0.46, 0.68, 0.57);`;

const lips = /* glsl */ `
uniform vec3 uMouthAt, uMouthU, uMouthV, uMouthN;
uniform vec4 uMouth;
uniform float uMouthDeep, uMouthWrap;
vec3 lips(vec3 p) {
  vec3 d = p - uMouthAt;
  float back = dot(d, uMouthN) + uMouthWrap;
  return vec3(atan(dot(d, uMouthU), max(back, 0.001)) * uMouthWrap / uMouth.x, dot(d, uMouthV), back);
}
float lipLine(float x) {
  float bow = max(0.0, 1.0 - x * x), w = uMouth.x;
  float smile = -uMouth.y * w * 0.55 * bow + uMouth.y * w * 0.2;
  float cat = -abs(sin(clamp(x, -1.0, 1.0) * 3.14159)) * w * 0.3 * (0.5 + uMouth.y);
  return mix(smile, cat, uMouth.w);
}`;

export const vertex = /* glsl */ `
${key}
#ifdef USE_SKINNING
attribute float aHead;
uniform vec4 uJaw, uCheek, uLump;
uniform vec2 uFull;
uniform vec3 uLumpTo;
${lips}
#endif
attribute vec4 aTint;
attribute vec3 aSoft;
attribute float aMark, aShade, aLine;
uniform float uLine;
varying vec3 vRest, vN, vAt;
varying vec4 vTint;
varying float vMark, vShade, vHead;
#include <skinning_pars_vertex>
void main() {
  vRest = position; vTint = aTint; vMark = aMark; vShade = aShade; vHead = 0.0;
  vec3 objectNormal = normal, soft = aSoft, transformed = position;
  #ifdef USE_SKINNING
  vHead = aHead;
  if (uJaw.w > 0.001 && aHead > 0.01) {
    vec3 l = lips(position);
    float bow = max(0.0, 1.0 - l.x * l.x), drop = uMouth.z * uMouthDeep * sqrt(bow);
    float turn = uJaw.w * aHead * smoothstep(0.0, drop + 0.03, lipLine(l.x) - l.y) * pow(max(0.0, 1.0 - 0.36 * l.x * l.x), 1.2) * smoothstep(uJaw.y, uJaw.y + 0.22, position.z);
    vec2 arm = position.yz - uJaw.xy;
    float cs = cos(turn), sn = sin(turn);
    transformed.yz = uJaw.xy + vec2(arm.x * cs - arm.y * sn, arm.x * sn + arm.y * cs);
  }
  vec3 ball = vec3(abs(position.x), position.yz) - uCheek.xyz + vec3(0.02, 0.05, 0.02);
  float cheek = exp(-dot(ball, ball) / (uCheek.w * uCheek.w * 3.2)) * (position.x > 0.0 ? uFull.x : uFull.y) * aHead;
  vec3 far = position - uLump.xyz;
  float along = dot(far, uLumpTo) / 0.14;
  transformed += normal * (cheek * uCheek.w * 1.15 + uLump.w * exp(-along * along - dot(far, far) / 0.36));
  #include <skinbase_vertex>
  #include <skinnormal_vertex>
  soft = (skinMatrix * vec4(soft, 0.0)).xyz;
  #include <skinning_vertex>
  #endif
  float full = min(1.0, length(objectNormal) * 1.4);
  vec3 out_ = normalize(mat3(modelMatrix) * objectNormal);
  vec4 at = modelMatrix * vec4(transformed, 1.0);
  at.xyz += out_ * uLine * full * mix(1.25, 0.62, smoothstep(-0.7, 0.8, dot(out_, KEY))) * length(modelMatrix[1].xyz) * aLine;
  vN = mat3(modelMatrix) * soft; vAt = at.xyz;
  vec4 seen = viewMatrix * at;
  gl_Position = projectionMatrix * seen;
  if (uLine > 0.0) {
    vec4 back = projectionMatrix * vec4(seen.xy, seen.z - uLine * (aMark < 0.5 ? 1.6 : 0.3), 1.0);
    gl_Position.z = back.z / back.w * gl_Position.w;
  }
}`;

const light = /* glsl */ `
${key}
float hash(vec3 p) { p = fract(p * 0.3183099 + 0.1); p *= 17.0; return fract(p.x * p.y * p.z * (p.x + p.y + p.z)); }
float cloud(vec3 p) {
  vec3 i = floor(p), f = fract(p);
  f = f * f * (3.0 - 2.0 * f);
  vec4 low = vec4(hash(i), hash(i + vec3(1, 0, 0)), hash(i + vec3(0, 1, 0)), hash(i + vec3(1, 1, 0)));
  vec4 high = vec4(hash(i + vec3(0, 0, 1)), hash(i + vec3(1, 0, 1)), hash(i + vec3(0, 1, 1)), hash(i + vec3(1, 1, 1)));
  vec4 side = mix(low, high, f.z);
  vec2 row = mix(side.xz, side.yw, f.x);
  return mix(row.x, row.y, f.y);
}
float crisp(float v) { float w = fwidth(v) * 0.75 + 1e-4; return smoothstep(-w, w, v); }
vec3 dusk(vec3 c) { return max(mix(vec3(dot(c, vec3(0.3, 0.59, 0.11))), c, 1.14), 0.0) * vec3(0.69, 0.56, 0.74); }
vec3 ink(vec3 c) { return mix(dusk(c) * 0.085, vec3(0.022, 0.008, 0.014), 0.35); }
vec3 lit(vec3 c, vec3 N, float shade, float sun, float shine, float hand) {
  float day = crisp(dot(N, KEY) + (min(shade, 0.75) - 0.75) * 0.4 + 0.1 + hand) * sun;
  vec3 out_ = mix(dusk(c), c, day);
  if (shine < 0.5) return out_;
  return mix(out_, vec3(1.0, 0.98, 0.95), crisp(dot(N, normalize(KEY + vec3(0.0, 0.1, 1.0))) - 0.965) * 0.85);
}
vec3 screen(vec3 c) {
  c = clamp(c, 0.0, 1.0);
  return mix(c * 12.92, 1.055 * pow(c, vec3(0.41666)) - 0.055, step(0.0031308, c));
}`;

const varyings = /* glsl */ `
precision highp float;
varying vec3 vRest, vN, vAt;
varying vec4 vTint;
varying float vMark, vShade, vHead;
uniform float uLine;`;

const marks = /* glsl */ `
uniform int uCount;
uniform vec4 uPatch[${PATCHES * 5}];
vec3 turn(vec3 v, vec4 q) { return v + 2.0 * cross(q.xyz, cross(q.xyz, v) + q.w * v); }
float spots(vec3 p, float seed) {
  vec3 i = floor(p), f = fract(p);
  float best = 9.0;
  for (int x = -1; x <= 1; x++) for (int y = -1; y <= 1; y++) for (int z = -1; z <= 1; z++) {
    vec3 g = vec3(x, y, z), o = vec3(hash(i + g + seed), hash(i + g + seed + 11.0), hash(i + g + seed + 23.0));
    float r = 0.7 + 0.6 * hash(i + g + seed + 37.0);
    best = min(best, length(g + 0.2 + 0.6 * o - f) / r);
  }
  return best;
}
float cover(float d) { float w = fwidth(d) * 0.75 + 1e-5; return 1.0 - smoothstep(-w, w, d); }
float tufts(vec2 at, float fur) {
  if (fur < 1.0) return 0.0;
  float t = atan(at.y, at.x) / 6.28318 * floor(fur), k = floor(t), lean = fract(t);
  float low = smoothstep(0.35, -0.45, at.y / (length(at) + 1e-4));
  return (abs(lean - 0.36) * (lean < 0.36 ? 2.78 : 1.56) - 0.5) * fract(fur) * (0.55 + 0.7 * hash(vec3(k, floor(fur), 3.0))) * low;
}
vec3 paint(vec3 p, vec3 c, float hand) {
  for (int i = 0; i < uCount; i++) {
    vec4 a = uPatch[i * 5], b = uPatch[i * 5 + 1], q = uPatch[i * 5 + 2], col = uPatch[i * 5 + 3], e = uPatch[i * 5 + 4];
    if (abs(e.w - vMark) > 0.5) continue;
    vec3 s = b.w > 0.5 ? vec3(abs(p.x), p.yz) : p;
    s = turn(s - a.xyz, q);
    float k = length(s * b.xyz), g = length(s * b.xyz * b.xyz), small = min(1.0, 3.0 / max(b.x, max(b.y, b.z)));
    float d = k * (k - 1.0) / max(g, 1e-4) + hand * small * small + tufts(s.xy * b.xy, a.w), m = cover(d);
    if (e.x > 0.0) m *= cover((spots(p * e.x, e.z) - e.y) / e.x);
    c = mix(c, col.rgb, m);
  }
  return c;
}`;

const eyes = /* glsl */ `
uniform vec3 uEyeAt[2], uEyeU[2], uEyeV[2], uEyeN[2], uIris;
uniform vec4 uLid[2];
uniform vec2 uGaze[2], uEyeSize;
uniform float uPupil, uDizzy;
const vec3 WHITE = vec3(1.0);
void eye(int i, vec3 p, inout vec3 c, inout float flat_) {
  vec3 d = p - uEyeAt[i];
  if (dot(d, uEyeN[i]) < -0.16 || dot(d, d) > 0.4) return;
  vec2 g = uGaze[i], e = vec2(dot(d, uEyeU[i]), dot(d, uEyeV[i])) / (uEyeSize * (1.0 + 0.5 * max(0.0, uPupil - 1.0))) - g * 0.42;
  float far = length(e);
  if (far > 1.7) return;
  float px = fwidth(e.y) + 1e-4;
  vec4 lid = uLid[i];
  float bow = 1.0 - e.x * e.x, arc = lid.z * (0.62 * bow - 0.3) - (1.0 - abs(lid.z)) * 0.12 * bow;
  float rimY = sqrt(max(bow, 0.0));
  float top = mix(rimY + 0.06, arc, lid.x) + lid.w * e.x * (1.0 - lid.x) - max(lid.w, 0.0) * 0.12;
  float low = mix(-rimY - 0.06, arc, max(lid.x, lid.y));
  float open = 1.0 - smoothstep(1.0 - px, 1.0 + px, far);
  open *= smoothstep(top + px, top - px, e.y) * smoothstep(low - px, low + px, e.y);
  float wide = uPupil * 1.12;
  vec2 r = (e - g * max(0.0, 1.0 - wide) * 1.4) / wide;
  float ring = length(r), rp = fwidth(ring) + 1e-4, bead = 1.0 - smoothstep(1.0 - rp, 1.0 + rp, ring);
  vec3 dark = mix(uIris * 0.07, vec3(0.014, 0.007, 0.014), 0.55);
  vec3 iris = mix(dark, uIris, crisp(length(r - vec2(0.0, 0.3)) - 0.78) * (1.0 - crisp(ring - 0.76)));
  vec2 h = (r - vec2(-0.27, 0.36)) / vec2(0.32, 0.27), h2 = (r - vec2(0.27, -0.24)) / vec2(0.13, 0.11);
  iris = mix(iris, WHITE, (1.0 - crisp(min(length(h), length(h2)) - 1.0)) * step(0.62, uPupil));
  vec3 ball = mix(WHITE, iris, bead);
  if (uDizzy > 0.0) ball = mix(WHITE, dark, crisp(0.24 - abs(fract(far * 1.7 - atan(e.y, i == 0 ? e.x : -e.x) / 6.28318 - uDizzy) - 0.5)));
  float bare = step(wide, 0.97) + step(1e-4, uDizzy);
  ball = mix(ball, uInk, smoothstep(0.88 - px, 0.88 + px, far) * min(bare, 1.0));
  c = mix(c, ball, open);
  flat_ = max(flat_, open);
  float shut = smoothstep(0.45, 0.95, max(lid.x, 0.0));
  float line = abs(e.y - arc) - 0.15 * (0.42 + 0.58 * sqrt(max(bow, 0.0))) * shut;
  float tip = 1.0 - smoothstep(0.96, 1.04, abs(e.x));
  float lash = (1.0 - smoothstep(-px, px, line)) * tip * step(0.01, shut);
  c = mix(c, uInk, lash);
  float edge = (1.0 - smoothstep(0.1 - px, 0.1 + px, abs(e.y - top))) * (1.0 - smoothstep(1.0, 1.0 + px * 2.0, far));
  edge *= smoothstep(0.02, 0.12, lid.x + abs(lid.w)) * (1.0 - shut);
  c = mix(c, uInk, edge);
  flat_ = max(flat_, max(lash, edge));
}`;

const mouth = /* glsl */ `
${lips}
uniform vec3 uMouthMore;
uniform float uYum;
void tongue(vec2 t, float wide, float thick, inout vec3 c, inout float flat_) {
  float tip = wide * 1.5 * uYum;
  float lick = length(vec2(t.x / wide, min(0.0, t.y) / max(tip, 0.001))), rim = thick * 0.8 / wide, lp = fwidth(lick) + 1e-4;
  float out_ = (1.0 - smoothstep(1.0 + rim - lp, 1.0 + rim + lp, lick)) * step(t.y, 0.0);
  float fold = (1.0 - smoothstep(rim * 0.45, rim * 0.45 + lp, abs(t.x) / wide)) * step(-tip * 0.62, t.y) * 0.45;
  c = mix(c, mix(vec3(0.93, 0.28, 0.33), uInk, max(smoothstep(1.0 - lp, 1.0 + lp, lick), fold)), out_);
  flat_ = max(flat_, out_);
}
void mouth(vec3 p, inout vec3 c, inout float flat_) {
  if (uMouth.x <= 0.0) return;
  vec3 l = lips(p);
  if (l.z < 0.02 || abs(l.x) > 1.35) return;
  float w = uMouth.x, x = l.x, ax = abs(x), bow = max(0.0, 1.0 - x * x), top = lipLine(x);
  vec2 q = vec2(x * w, l.y);
  if (abs(q.y) > w * 2.2 + 0.2) return;
  float drop = uMouth.z * uMouthDeep;
  float bowl = top - drop * sqrt(bow);
  top += uMouthMore.x * uMouth.z * min(w * 0.55, 0.05) * sqrt(bow);
  float px = fwidth(q.y) + 1e-5, px2 = fwidth(x) + 1e-5;
  float inside = smoothstep(top + px, top - px, q.y) * smoothstep(bowl - px, bowl + px, q.y) * (1.0 - smoothstep(1.0 - px2, 1.0 + px2, ax)) * step(0.004, drop);
  vec3 hole = vec3(0.17, 0.022, 0.05);
  float back = length(vec2(x * 1.25, (q.y - bowl) / max(drop, 0.001) * 1.5 - 0.08));
  hole = mix(hole, vec3(0.86, 0.2, 0.25), 1.0 - smoothstep(0.62, 0.62 + px / max(drop, 0.001) * 1.6, back));
  float saw = uMouthMore.y * sqrt(max(0.0, 1.0 - 1.7 * abs(fract(x * uMouthMore.z + 0.5) - 0.5))) * smoothstep(0.0, 0.25, bow);
  hole = mix(hole, vec3(1.0, 0.98, 0.93), smoothstep(top - saw - px, top - saw + px, q.y) * step(0.001, uMouthMore.y) * smoothstep(0.0, 0.3, uMouth.z));
  c = mix(c, hole, inside);
  float thick = max(0.012, w * 0.06) * (0.4 + 0.6 * sqrt(bow));
  float line = 1.0 - smoothstep(thick - px, thick + px, abs(q.y - top));
  float under = (1.0 - smoothstep(thick * 0.7 - px, thick * 0.7 + px, abs(q.y - bowl))) * step(0.004, drop);
  float drawn = max(line, under) * (1.0 - smoothstep(1.0 - px2, 1.0 + px2, ax));
  if (uYum > 0.02) tongue(vec2((x - 0.45) * w, q.y - lipLine(0.45)), clamp(w * 0.3, 0.035, 0.075), thick, c, flat_);
  c = mix(c, uInk, drawn);
  flat_ = max(flat_, max(inside, drawn));
}`;

const cheeks = /* glsl */ `
uniform vec4 uCheek;
uniform vec3 uCheekColor;
uniform vec2 uFull;
uniform float uBlush;
void cheeks(vec3 p, inout vec3 c) {
  vec3 s = (vec3(abs(p.x), p.yz) - uCheek.xyz) / (uCheek.w * vec3(1.0, 0.68, 1.0));
  c = mix(c, uCheekColor, crisp(uBlush - length(s)) * 0.62 * step(0.05, uBlush));
  float much = p.x > 0.0 ? uFull.x : uFull.y;
  if (much < 0.25 || p.z < 0.0) return;
  vec2 d = vec2(abs(p.x), p.y) - uCheek.xy + vec2(0.02, 0.05);
  float along = (atan(d.y, -d.x) + 0.45) / 0.85, thin = 0.016 * min(much, 1.0) * sqrt(max(0.0, 1.0 - along * along));
  c = mix(c, uInk, cover(abs(length(d) - uCheek.w * 1.35) - thin) * step(0.001, thin));
}`;

const headShadow = /* glsl */ `
uniform mat4 uSkull;
float sun(vec3 at) {
  if (uSkull[3][3] < 0.5) return 1.0;
  vec3 o = (uSkull * vec4(at, 1.0)).xyz, d = mat3(uSkull) * KEY;
  float b = dot(o, d), a = dot(d, d), k = b * b / a - dot(o, o) + 0.95, hit = crisp(k);
  return vHead > 0.85 || b > 0.0 && (dot(o, o) > 1.0 || vHead > 0.5) ? 1.0 : 1.0 - hit;
}`;

export const drawn = /* glsl */ `
${varyings}
uniform vec3 uTop, uInk;
uniform vec4 uCoat[${COATS}];
uniform float uToast;
${light}
${marks}
${eyes}
${mouth}
${cheeks}
${headShadow}
void main() {
  vec3 c = vTint.rgb;
  float flat_ = 0.0, hand = cloud(vRest * 5.0) - 0.5;
  if (vMark < 0.5) c = uTop;
  else if (uCoat[int(vMark + 0.5)].a > 0.5) c = uCoat[int(vMark + 0.5)].rgb;
  c = paint(vRest, c, hand * 0.022);
  if (uToast > 0.0) c *= mix(vec3(1.0), vec3(0.42, 0.27, 0.2), uToast * mix(0.55, 1.0, crisp(cloud(vRest * 9.0) - 0.5)));
  if (uLine > 0.0) { gl_FragColor = vec4(screen(ink(c)), 1.0); return; }
  if (vMark < 0.5 && uEyeSize.x > 0.0) {
    cheeks(vRest, c);
    eye(0, vRest, c, flat_);
    eye(1, vRest, c, flat_);
    mouth(vRest, c, flat_);
  }
  gl_FragColor = vec4(screen(mix(lit(c, normalize(vN), vShade, sun(vAt), vTint.a, hand * 0.09), c, flat_)), 1.0);
}`;

export const plain = /* glsl */ `
${varyings}
${light}
void main() {
  vec3 c = uLine > 0.0 ? ink(vTint.rgb) : lit(vTint.rgb, normalize(vN), vShade, 1.0, vTint.a, 0.0);
  gl_FragColor = vec4(screen(c), 1.0);
}`;
