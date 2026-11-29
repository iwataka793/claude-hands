// 見覚え（型合わせ）の比べ。node tools/research/test/look_test.js [OpenCV.js のファイル]
// 場面：ゆっくりスクロールする画面に人物 2 人。同じ色で形だけ違うアイコン（▶ と ×、32×32）が 40 コマごとにあちこちに 25 コマ出る（▶だけ・×だけ・両方）
// やること：▶ だけを見つける。比べ：今の目（色のしるしで名前を付け直す）・look.js（自分で書いた型合わせ）・OpenCV.js（matchTemplate）
const path = require('path');
const { makeImg, background, person, rect, A_COL, B_COL } = require('./eye_compare.js');
const { createEye } = require(path.join(__dirname, '..', 'eye.js'));
const { createLook } = require(path.join(__dirname, '..', 'look.js'));
const W = 512, H = 448, now = () => require('perf_hooks').performance.now();
let seed = 99; const rnd = () => (seed = (seed * 1103515245 + 12345) % 2147483648) / 2147483648;
function icon(img, x, y, kind) {
  rect(img, x, y, 32, 32, [245, 245, 245]);
  for (let j = 0; j < 24; j++) for (let i = 0; i < 24; i++) {
    const on = kind === 'A' ? (i <= j * 2 && i <= (23 - j) * 2) /* ▶ */ : (Math.abs(i - j) < 4 || Math.abs(i - (23 - j)) < 4) /* × */;
    if (on) rect(img, x + 4 + i, y + 4 + j, 1, 1, [220, 30, 30]);
  }
}
function scene() { // 毎コマの出し物を先に決める（どのやり方にも同じ）
  seed = 99; const fr = []; let ev = null;
  for (let f = 1; f <= 1200; f++) {
    let show = [];
    if (f >= 20 && f < 36) show = [['A', 300, 120]]; // 覚える用
    else if (f >= 60) { const k = (f - 60) % 40; if (k === 0) { const r = rnd(), pos = () => [20 + Math.floor(rnd() * 440), 60 + Math.floor(rnd() * 140)]; const a = pos(); let b = pos(); while (Math.abs(a[0] - b[0]) < 60 && Math.abs(a[1] - b[1]) < 60) b = pos(); ev = r < 0.34 ? [['A', ...a]] : r < 0.67 ? [['B', ...b]] : [['A', ...a], ['B', ...b]]; ev.f0 = f; } show = k < 25 && ev ? ev : []; }
    fr.push({ f, show, f0: ev && ev.f0, cam: Math.floor(f / 3) });
  }
  return fr;
}
function draw(img, s) { background(img, s.cam); person(img, 150, 395, A_COL, s.f); person(img, 360 + Math.sin(s.f / 50) * 25, 395, B_COL, s.f + 3); for (const [k, x, y] of s.show) icon(img, x, y, k); }
function score(name, frames, detect) {
  const img = makeImg(); const r = { aN: 0, hit: 0, lat: [], falseF: 0, noA: 0, ms: [] }; const seen = new Set();
  for (const s of frames) {
    draw(img, s);
    const t0 = now(); const got = detect(img, s); r.ms.push(now() - t0);
    if (s.f < 60) continue;
    const A = s.show.find(q => q[0] === 'A');
    if (A) { r.aN++; if (got && Math.abs(got.x - A[1]) <= 4 && Math.abs(got.y - A[2]) <= 4) { r.hit++; if (!seen.has(s.f0)) { seen.add(s.f0); r.lat.push(s.f - s.f0); } } else if (got) r.falseF++; }
    else { r.noA++; if (got) r.falseF++; }
  }
  const ms = r.ms.slice(60).sort((a, b) => a - b), lat = r.lat.sort((a, b) => a - b);
  return { 'やり方': name, '▶ が出ている間に正しく見つけた（点）': Math.round(r.hit / r.aN * 100), '出てから見つけるまで（コマ・中央値）': lat.length ? lat[lat.length >> 1] : null, '▶ じゃない所を ▶ と言ったコマ': r.falseF + '／' + (r.aN + r.noA), '1 回（ミリ秒 平均／最大）': (Math.round(ms.reduce((a, b) => a + b, 0) / ms.length * 100) / 100) + '／' + Math.round(ms[ms.length - 1] * 100) / 100 };
}
async function main() {
  const frames = scene(), out = [];
  // 1. 今の目：30 コマ目に ▶ の物に名前を付け、あとはメモ（色のしるし）で付け直す
  { const eye = createEye(); out.push(score('今の目（色のしるし）', frames, (img, s) => { const m = eye.step(img); if (s.f === 30) { const t = m.tracks.filter(t => Math.abs(t.x - 316) < 20 && Math.abs(t.y - 136) < 20)[0]; if (t) eye.name(t.id, 'play'); } const b = eye.byName('play'); return b ? { x: Math.round(b.x - b.w / 2), y: Math.round(b.bottom - b.h) } : null; })); }
  // 2. look.js
  { const L = createLook(); out.push(score('look.js（自分で書いた型合わせ）', frames, (img, s) => { if (s.f === 30) L.learn('play', img, 300, 120, 32, 32); if (s.f < 31) return null; const g = L.find('play', img, { min: 90 }); return g[0] || null; })); }
  // 3. OpenCV.js
  const cvPath = process.argv[2];
  if (cvPath) {
    let cv = require(cvPath); if (cv instanceof Promise) cv = await cv; else if (!cv.Mat) await new Promise(res => { cv.onRuntimeInitialized = res; });
    let tpl = null; const thr = Number(process.env.CVTHR || 0.1);
    const t1 = now(); const probe = new cv.Mat(H, W, cv.CV_8UC4); probe.delete(); const loadMs = Math.round(now() - t1);
    out.push(score('OpenCV.js（matchTemplate・差の割合 ' + thr + ' 未満）', frames, (img, s) => {
      const src = cv.matFromImageData(img);
      if (s.f === 30) { tpl = src.roi(new cv.Rect(300, 120, 32, 32)).clone(); }
      let res = null;
      if (tpl && s.f >= 31) { const dst = new cv.Mat(); cv.matchTemplate(src, tpl, dst, cv.TM_SQDIFF_NORMED); const mm = cv.minMaxLoc(dst); if (mm.minVal < thr) res = { x: mm.minLoc.x, y: mm.minLoc.y, v: mm.minVal }; dst.delete(); }
      src.delete(); return res;
    }));
  }
  for (const r of out) console.log(JSON.stringify(r));
}
main();
