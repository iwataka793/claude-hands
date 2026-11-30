// 意地悪なゲーム場 v1（2026-11-30）：作業場（node）で 2D の格闘ゲームのような画面を作り、コマ（PNG）と正解の枠（truth.json）を出す
// きっかけ：合成の試し（eye_test）は背景に無い色の四角で人を作っていて、色だけで通ってしまった。ここでは人の形（頭・胴・腕・足・輪郭）で、
//   ストIIで起きたこと（象＝同じ色の大きな背景・背景の人・暗転・視差スクロール）と、それ以上の意地悪を、つまみで足せるようにした
// 正解はゲーム場自身が出す（人が付けない）。外の素材は使わない（人の形もコードで描く）
// 使い方：node tools/research/test/arena.js <出力フォルダ> [--level=0〜3] [--seed=1] [--frames=600] [--knobs=camo,statue,...]
//   出力は hard_test.js でそのまま採点できる（公開 repo に入れない。作業場だけ）
// つまみ（level で決まる。--knobs で個別に足す・--no=statue で外す）
//   level 0：単純な背景・カメラ固定
//   level 1：視差スクロール（奥ほどゆっくり・床は奥行き）・背景で動く小さな人（群衆）
//   level 2：＋同じ色の背景（camo：象のような人と同じ色の大きな飾り）・置物（人と同じ姿の動かない像）・暗転（ラウンドの切り替わり）・雪（手前を降る粒）
//   level 3：＋揺れ（カメラ）・点滅（相手が 1 コマおきに消える期間）・同じ見た目（2 人とも同じ服）・組み合い（2 人が重なる）
const fs = require('fs'), path = require('path');
const { PNG } = require('pngjs');
const args = process.argv.slice(2), outDir = args.find(a => !a.startsWith('--'));
const opt = Object.fromEntries(args.filter(a => a.startsWith('--')).map(a => { const [k, v] = a.slice(2).split('='); return [k, v === undefined ? true : v]; }));
if (!outDir) { console.log('出力フォルダを渡してください'); process.exit(1); }
const level = +(opt.level || 0), seed = +(opt.seed || 1), N = +(opt.frames || 600);
const LV = [[], ['parallax', 'crowd'], ['parallax', 'crowd', 'camo', 'statue', 'fade', 'snow'], ['parallax', 'crowd', 'camo', 'statue', 'fade', 'snow', 'shake', 'flicker', 'mirror', 'clinch']];
const K = new Set(LV[Math.min(3, level)].concat(opt.knobs ? String(opt.knobs).split(',') : []));
if (opt.no) for (const k of String(opt.no).split(',')) K.delete(k);
const W = 512, H = 448, WORLD = K.has('parallax') ? 1100 : 512, FLOOR = 400, HORIZON = 300;

let s0 = seed >>> 0; const rnd = () => { s0 = (s0 + 0x6D2B79F5) >>> 0; let t = s0; t = Math.imul(t ^ (t >>> 15), t | 1); t ^= t + Math.imul(t ^ (t >>> 7), t | 61); return ((t ^ (t >>> 14)) >>> 0) / 4294967296; };
const buf = new Uint8ClampedArray(W * H * 4);
let bb = null, paint = true; // bb：人を描くときに、描いた点の外枠を集める（正解の枠）
function put(x, y, c) { x |= 0; y |= 0; if (x < 0 || y < 0 || x >= W || y >= H) return; if (bb) { if (x < bb[0]) bb[0] = x; if (y < bb[1]) bb[1] = y; if (x > bb[2]) bb[2] = x; if (y > bb[3]) bb[3] = y; } if (!paint) return; const i = (y * W + x) * 4; buf[i] = c[0]; buf[i + 1] = c[1]; buf[i + 2] = c[2]; buf[i + 3] = 255; }
function rect(x0, y0, w, h, c) { for (let y = Math.max(0, y0 | 0); y < Math.min(H, (y0 + h) | 0); y++) for (let x = Math.max(0, x0 | 0); x < Math.min(W, (x0 + w) | 0); x++) put(x, y, c); }
function capsule(x0, y0, x1, y1, r, c) { const minx = Math.min(x0, x1) - r, maxx = Math.max(x0, x1) + r, miny = Math.min(y0, y1) - r, maxy = Math.max(y0, y1) + r, dx = x1 - x0, dy = y1 - y0, L = dx * dx + dy * dy || 1;
  for (let y = Math.floor(miny); y <= maxy; y++) for (let x = Math.floor(minx); x <= maxx; x++) { const t = Math.max(0, Math.min(1, ((x - x0) * dx + (y - y0) * dy) / L)), ex = x0 + t * dx - x, ey = y0 + t * dy - y; if (ex * ex + ey * ey <= r * r) put(x, y, c); } }
function ellipse(cx, cy, rx, ry, c) { for (let y = Math.floor(cy - ry); y <= cy + ry; y++) for (let x = Math.floor(cx - rx); x <= cx + rx; x++) { const u = (x - cx) / rx, v = (y - cy) / ry; if (u * u + v * v <= 1) put(x, y, c); } }
const shade = (c, k) => [c[0] * k, c[1] * k, c[2] * k];

// 人の形：頭・胴・腕 2・足 2（関節つき）。ポーズで形が変わる。輪郭（暗い線）を先に太く描いてから中を塗る
const PAL = { A: { cloth: [232, 232, 226], accent: [205, 30, 30], skin: [232, 182, 140], hair: [40, 30, 30], line: [20, 20, 30] },
  B: { cloth: [222, 178, 40], accent: [230, 120, 30], skin: [168, 108, 68], hair: null, line: [30, 20, 10] } };
function person(x, foot, face, pose, ph, pal, sc) {
  const S = sc || 1, f = face, crouch = pose === 'crouch' ? 22 : 0, hipY = foot - (72 - crouch) * S, shY = hipY - 46 * S, hdY = shY - 14 * S;
  const sw = pose === 'walk' ? Math.sin(ph) : 0, J = [];
  const leg = (side) => { const kx = x + f * (side * 8 + sw * side * 10 + (crouch ? 12 : 0)) * S, ky = hipY + (36 - crouch * 0.6) * S, fx = x + f * (side * 12 + sw * side * 16) * S, fy = foot; if (pose === 'kick' && side > 0) return [[x, hipY, x + f * 30 * S, hipY - 6 * S], [x + f * 30 * S, hipY - 6 * S, x + f * 62 * S, hipY - 14 * S]]; if (pose === 'jump') return [[x, hipY, x + f * (side * 6 + 14) * S, hipY + 22 * S], [x + f * (side * 6 + 14) * S, hipY + 22 * S, x + f * side * 4 * S, hipY + 40 * S]]; return [[x + f * side * 6 * S, hipY, kx, ky], [kx, ky, fx, fy]]; };
  const arm = (side) => { const sx = x + f * side * 4 * S; if (pose === 'punch' && side > 0) return [[sx, shY + 4 * S, sx + f * 30 * S, shY + 2 * S], [sx + f * 30 * S, shY + 2 * S, sx + f * 60 * S, shY]]; const ex = sx + f * (16 + side * 6 + Math.sin(ph * 0.5) * 3) * S, ey = shY + 22 * S, hx = sx + f * (24 + side * 4) * S, hy = shY + 6 * S; return [[sx, shY + 4 * S, ex, ey], [ex, ey, hx, hy]]; };
  const parts = [];
  for (const [a, b] of [arm(-1)]) { parts.push([a, 6, 'skinB']); parts.push([b, 5, 'skinB']); }
  for (const seg of leg(-1)) parts.push([seg, 8, 'clothB']);
  parts.push([[x, hipY, x + f * 2 * S, shY], 14, 'cloth']);
  for (const seg of leg(1)) parts.push([seg, 8, 'cloth']);
  for (const [a, b] of [arm(1)]) { parts.push([a, 6, 'skin']); parts.push([b, 5, 'skin']); }
  const col = n => n === 'cloth' ? pal.cloth : n === 'clothB' ? shade(pal.cloth, 0.78) : n === 'skin' ? pal.skin : shade(pal.skin, 0.8);
  for (const [s, r] of parts) capsule(s[0], s[1], s[2], s[3], (r + 2) * S, pal.line); // 輪郭
  ellipse(x + f * 3 * S, hdY, 11 * S, 12 * S, pal.line);
  for (const [s, r, n] of parts) capsule(s[0], s[1], s[2], s[3], r * S, col(n));
  rect(x - 13 * S, hipY - 4 * S, 26 * S, 6 * S, pal.accent); // 帯
  ellipse(x + f * 3 * S, hdY, 9 * S, 10 * S, pal.skin);
  if (pal.hair) rect(x - 7 * S + f * 3 * S, hdY - 10 * S, 14 * S, 6 * S, pal.hair);
  rect(x - 9 * S + f * 3 * S, hdY - 4 * S, 18 * S, 3 * S, pal.accent); // 鉢巻
  rect(x + f * 7 * S - 1, hdY - 1, 2, 2, pal.line); // 目
}

// 試合の動き：2 人がそれぞれ、近づく・下がる・跳ぶ・しゃがむ・突く・蹴る・待つ を気ままに選ぶ
const F = [{ wx: WORLD / 2 - 90, y: 0, vy: 0, vx: 0, pose: 'stand', t: 0, ph: 0, pal: PAL.A, life: 1 }, { wx: WORLD / 2 + 90, y: 0, vy: 0, vx: 0, pose: 'stand', t: 0, ph: 1, pal: K.has('mirror') ? PAL.A : PAL.B, life: 1 }];
function think(me, op) {
  if (me.t-- > 0) return; const d = op.wx - me.wx, r = rnd();
  me.t = 15 + (rnd() * 30 | 0); me.vx = 0;
  if (r < 0.3) { me.pose = 'walk'; me.vx = Math.sign(d) * 2.2; } else if (r < 0.45) { me.pose = 'walk'; me.vx = -Math.sign(d) * 1.8; }
  else if (r < 0.58 && me.y === 0) { me.pose = 'jump'; me.vy = 9; me.vx = (rnd() - 0.4) * 5 * Math.sign(d); }
  else if (r < 0.68) me.pose = 'crouch'; else if (r < 0.8) { me.pose = 'punch'; me.t = 14; } else if (r < 0.88) { me.pose = 'kick'; me.t = 16; } else me.pose = 'stand';
}
const statues = K.has('statue') ? [{ wx: 160, face: 1, pose: 'stand' }, { wx: WORLD - 170, face: -1, pose: 'punch' }].filter(s => s.wx > 40 && s.wx < WORLD - 40) : [];
const crowd = K.has('crowd') ? Array.from({ length: 9 }, (_, k) => ({ wx: 60 + k * (WORLD - 120) / 8, ph: rnd() * 6, pal: K.has('camo') ? (k % 2 ? PAL.A : PAL.B) : { cloth: [90, 90, 110], accent: [70, 70, 80], skin: [120, 100, 90], hair: [50, 50, 50], line: [30, 30, 40] } })) : [];
const flakes = K.has('snow') ? Array.from({ length: 70 }, () => ({ x: rnd() * W, y: rnd() * H, v: 1 + rnd() * 2 })) : [];

function background(cam, f) {
  const p1 = K.has('parallax') ? 0.35 : 0, p2 = K.has('parallax') ? 0.65 : 0;
  for (let y = 0; y < HORIZON; y++) for (let x = 0; x < W; x++) { const wx = x + cam * p1, pil = ((wx | 0) % 150 + 150) % 150 < 26; put(x, y, pil ? [60, 112, 110] : [92 + (y >> 4) * 2, 62, 52]); }
  if (K.has('camo')) for (let k = 0; k < 3; k++) { const ex = 120 + k * 330 - cam * p1 * 1.6; // 象のような大きな飾り：人と同じ色（白い服・肌の色）で、輪郭もある
    ellipse(ex, 215, 70, 58, [30, 30, 40]); ellipse(ex, 215, 66, 54, k % 2 ? PAL.A.cloth : [200, 200, 205]); ellipse(ex + 40, 250, 22, 50, PAL.B.skin); ellipse(ex - 30, 170, 18, 16, PAL.B.cloth); }
  for (let y = HORIZON; y < H; y++) { const k = 0.55 + 0.75 * (y - HORIZON) / (H - HORIZON), off = cam * (K.has('parallax') ? k : 0); for (let x = 0; x < W; x++) { const wx = x + off, t = (((wx / 48) | 0) + ((y - HORIZON) / 18 | 0)) & 1; put(x, y, t ? [70, 120, 112] : [58, 104, 98]); } }
  for (const c of crowd) { const sx = c.wx - cam * p2; if (sx < -30 || sx > W + 30) continue; person(sx, HORIZON + 2, c.wx > WORLD / 2 ? -1 : 1, (f >> 4) % 3 === 0 ? 'punch' : 'stand', f * 0.2 + c.ph, c.pal, 0.45); } // 背景で動く小さな人
  for (const s of statues) person(s.wx - cam, FLOOR, s.face, s.pose, 0, F[0].pal, 1); // 置物：自分と同じ姿で動かない
}

fs.mkdirSync(outDir, { recursive: true }); for (const n of fs.readdirSync(outDir)) fs.unlinkSync(path.join(outDir, n));
const boxes = {}, BRIEF = 40; let cam = (WORLD - W) / 2;
for (let f = 0; f < N; f++) {
  for (let k = 0; k < 2; k++) { const me = F[k], op = F[1 - k]; think(me, op); me.ph += me.pose === 'walk' ? 0.25 : 0.12; // 立っているだけでも体が揺れる（本物のストIIと同じ。置物は揺れない） me.wx += me.vx; if (me.y > 0 || me.vy > 0) { me.y += me.vy; me.vy -= 0.45; if (me.y <= 0) { me.y = 0; me.vy = 0; me.vx = 0; me.pose = 'stand'; } }
    me.wx = Math.max(40, Math.min(WORLD - 40, me.wx)); }
  if (!K.has('clinch') && Math.abs(F[0].wx - F[1].wx) < 56) { const m = (F[0].wx + F[1].wx) / 2, s = F[0].wx < F[1].wx ? -1 : 1; F[0].wx = m + s * 28; F[1].wx = m - s * 28; }
  if (K.has('parallax')) cam += (((F[0].wx + F[1].wx) / 2 - W / 2) - cam) * 0.15; cam = Math.max(0, Math.min(WORLD - W, cam));
  const camS = cam + (K.has('shake') && (f % 90) < 12 ? Math.round(Math.sin(f * 2.3) * 7) : 0), shakeY = K.has('shake') && (f % 90) < 12 ? Math.round(Math.cos(f * 3.1) * 4) : 0;
  bb = null; paint = true; background(camS, f);
  const tb = {};
  for (let k = 0; k < 2; k++) { const me = F[k], op = F[1 - k], face = op.wx > me.wx ? 1 : -1, hide = k === 1 && K.has('flicker') && ((f >= 150 && f < 260) || (f >= 420 && f < 470)) && f % 2 === 1;
    bb = [1e9, 1e9, -1, -1]; paint = !hide; person(me.wx - camS, FLOOR - me.y + shakeY, face, me.pose, me.ph, me.pal, 1); paint = true;
    if (bb[2] >= 0) tb[k ? 'opponent' : 'me'] = [bb[0], bb[1], bb[2] - bb[0] + 1, bb[3] - bb[1] + 1]; bb = null; }
  for (const p of flakes) { p.y += p.v; p.x += Math.sin((f + p.v * 50) * 0.05) * 0.6; if (p.y > H) { p.y = 0; p.x = rnd() * W; } rect(p.x, p.y, 3, 3, K.has('camo') ? PAL.A.cloth : [245, 245, 250]); } // 雪：手前を降る（人を少し隠す）
  rect(30, 18, 200, 14, [20, 20, 20]); rect(282, 18, 200, 14, [20, 20, 20]); rect(32, 20, 196 * F[0].life, 10, [247, 222, 0]); rect(480 - 196 * F[1].life, 20, 196 * F[1].life, 10, [247, 222, 0]); // ゲージ
  if (K.has('fade')) { const cyc = f % 300, k = f < 25 ? 0.15 + 0.85 * f / 25 : cyc > 270 ? Math.max(0.15, 1 - (cyc - 270) / 15) : cyc < 20 && f >= 300 ? 0.15 + 0.85 * cyc / 20 : 1; if (k < 1) for (let i = 0; i < buf.length; i += 4) { buf[i] *= k; buf[i + 1] *= k; buf[i + 2] *= k; } }
  if (f % 5 === 0 || f === BRIEF) boxes[f] = tb;
  const png = new PNG({ width: W, height: H }); png.data.set(buf); fs.writeFileSync(path.join(outDir, 'f' + String(f).padStart(5, '0') + '.png'), PNG.sync.write(png));
}
fs.writeFileSync(path.join(outDir, 'truth.json'), JSON.stringify({ brief: { at: BRIEF, ignore: [[0, 0, W, 40]], floor: FLOOR }, boxes, source: 'arena level ' + level + ' seed ' + seed + ' knobs ' + [...K].join(',') }));
console.log('ゲーム場 level ' + level + '・つまみ ' + ([...K].join('・') || 'なし') + '・' + N + ' コマ → ' + outDir);
