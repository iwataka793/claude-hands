// 目の「前」と「後」を、同じ合成の画面で比べる。node tools/research/test/eye_compare.js [前の eye.js] [後の eye.js]
// 場面：S1 スクロール（奥と手前で流れる速さが違う）・S2 柱の陰を通る・S3 跳ぶ物の 6 コマ先・S4 いなくなった物を「見えている」と言わないか
const path = require('path');
const files = [process.argv[2] || path.join(__dirname, '..', 'eye.js'), process.argv[3]].filter(Boolean);
const W = 512, H = 448;
function makeImg() { return { width: W, height: H, data: new Uint8ClampedArray(W * H * 4) }; }
function put(img, x, y, c) { const i = (y * W + x) * 4; img.data[i] = c[0]; img.data[i + 1] = c[1]; img.data[i + 2] = c[2]; img.data[i + 3] = 255; }
function rect(img, x0, y0, w, h, c, stripe) { for (let y = Math.max(0, y0 | 0); y < Math.min(H, (y0 + h) | 0); y++) for (let x = Math.max(0, x0 | 0); x < Math.min(W, (x0 + w) | 0); x++) { const dk = stripe && ((x - x0 + y) % 12 < 4) ? 0.6 : 1; put(img, x, y, [c[0] * dk, c[1] * dk, c[2] * dk]); } }
// 背景：奥（y<250）・中（250〜380）・床（380〜）。cam はカメラの位置。奥は半分の速さで流れる
function background(img, cam) {
  for (let y = 0; y < H; y++) {
    const off = y < 250 ? cam * 0.5 : cam; // 奥と手前で速さが違う
    for (let x = 0; x < W; x++) {
      const xx = Math.floor(x + off);
      let c;
      if (y < 250) { const t = ((xx >> 4) * 7 + (y >> 4) * 3) % 5; c = [90 + t * 12, 110 + t * 6, 150 - t * 8]; }
      else if (y < 380) { const t = ((xx >> 5) + (y >> 5)) & 1; c = t ? [150, 120, 90] : [130, 100, 80]; }
      else { const t = ((xx >> 3) ^ (y >> 3)) & 1; c = t ? [70, 100, 80] : [80, 112, 92]; }
      put(img, x, y, c);
    }
  }
}
function person(img, x, footY, cs, f) { const b = (f >> 3) & 1, s = ((f >> 4) & 1) * 4; x += s; rect(img, x - 20, footY - 120 + b, 40, 50, cs[0], 1); rect(img, x - 22, footY - 70, 44, 70, cs[1], 1); rect(img, x - 10, footY - 140 + b, 20, 20, cs[2], 1); }
const A_COL = [[240, 240, 240], [230, 230, 235], [200, 40, 40]], B_COL = [[40, 160, 60], [200, 180, 30], [150, 100, 60]];
const med = a => { if (!a.length) return null; const s = a.slice().sort((x, y) => x - y); return Math.round(s[s.length >> 1] * 10) / 10; };
const pct = (a, b) => b ? Math.round(a / b * 100) : null;

function runScene(createEye, scene) {
  const img = makeImg(), eye = createEye(), st = { cam: 0, ax: 150, bx: 360, by: 0, showB: true, pillar: false, c: null };
  let named = false; const r = { vis: 0, visN: 0, err: [], ghost: [], falseVis: 0, absent: 0, idSame: null, reName: null, predErr: [], linErr: [], hidErr: [], confAbsent: [] };
  let idB = null, hist = [];
  for (let f = 1; f <= scene.frames; f++) {
    scene.move(f, st);
    background(img, st.cam);
    person(img, st.ax, 395, A_COL, f);
    if (st.showB) person(img, st.bx, 395 - st.by, B_COL, f + 3);
    if (st.pillar) rect(img, 255, 180, 100, 230, [60, 50, 45]);
    const m = eye.step(img);
    if (f === (scene.nameAt || 120)) {
      const near = x => m.tracks.filter(t => Math.abs(t.x - x) < 40).sort((a, b) => b.size - a.size)[0];
      const a = near(st.ax), b = near(st.bx); if (a) eye.name(a.id, 'me'); if (b) { eye.name(b.id, 'opponent'); idB = b.id; } named = !!(a && b);
    }
    if (!named || f <= (scene.nameAt || 120) + 5) continue;
    const ob = eye.byName('opponent');
    const dP = Math.abs(st.bx - 305), partial = st.pillar && dP > 28 && dP < 76; // 柱（255〜355）に体（±26）が半分かかる
    const truthVisible = st.showB && !(st.pillar && dP <= 28) && !partial;
    if (partial) continue;
    if (scene.score(f)) {
      r.visN++; if (ob && truthVisible) r.vis++;
      if (ob && truthVisible) r.err.push(Math.abs(ob.x - (st.bx + (((f + 3) >> 4) & 1) * 4)));
      r.ghost.push(m.tracks.filter(t => !t.name && t.size >= 20).length);
    }
    if (!truthVisible) { r.absent++; if (ob) r.falseVis++; if (eye.find) { const h = eye.find('opponent'); if (h) { r.hidErr.push(Math.abs(h.x - st.bx)); if (h.conf !== undefined) r.confAbsent.push(h.conf); } } }
    if (scene.reappear && f > scene.reappear && r.reName === null && ob) { r.reName = f - scene.reappear; r.idSame = ob.id === idB; }
    // 6 コマ先の予測
    hist.push({ f, x: st.bx, y: 395 - st.by - 70 });
    if (scene.predict && ob && truthVisible && f > 140) {
      const pred = eye.predict ? eye.predict('opponent', 6) : null;
      const lin = { x: ob.x + ob.vx * 6, y: ob.y + ob.vy * 6 };
      (r._pend || (r._pend = [])).push({ f: f + 6, pred, lin, dy0: ob.y - (395 - st.by - 70) });
    }
    if (r._pend) while (r._pend.length && r._pend[0].f === f) { const p = r._pend.shift(); if (!truthVisible) continue; const ty = 395 - st.by - 70; if (p.pred) r.predErr.push(Math.hypot(p.pred.x - st.bx, p.pred.y - p.dy0 - ty)); r.linErr.push(Math.hypot(p.lin.x - st.bx, p.lin.y - p.dy0 - ty)); }
  }
  const s = eye.stats();
  return { '相手が見えていた（点）': pct(r.vis, r.visN), '位置のずれ（中央値 px）': med(r.err), '名前の無い大きな物（平均の数）': r.ghost.length ? Math.round(r.ghost.reduce((a, b) => a + b, 0) / r.ghost.length * 10) / 10 : null,
    'いないのに見えていると言ったコマ': r.absent ? r.falseVis + '／' + r.absent : '-', '出直してから名前まで（コマ）': r.reName, '同じ番号のまま': r.idSame,
    '隠れている間の位置の見積もりのずれ（中央値 px）': med(r.hidErr), 'いない間の確信度（中央値）': med(r.confAbsent),
    '6 コマ先の予測のずれ（中央値 px）': med(r.predErr), '速さだけの予測のずれ（中央値 px）': med(r.linErr), '1 コマ（ミリ秒 平均／p95／最大）': [s.avg, s.p95, s.max].join('／') };
}
const scenes = {
  'S1 スクロール': { frames: 600, move(f, st) { st.cam = f > 150 && f < 450 ? (f - 150) * 3 : (f >= 450 ? 900 : 0); st.bx = 360 + Math.sin(f / 50) * 25; }, score: f => f > 150 && f < 450 },
  'S2 柱の陰': { frames: 500, reappear: 0, move(f, st) { st.pillar = true; st.bx = f < 150 ? 420 : Math.max(180, 420 - (f - 150) * 2); }, score: f => f > 150 && f < 400 },
  'S3 跳ぶ': { frames: 600, predict: true, nameAt: 170, move(f, st) { const k = f % 90; st.by = k < 50 ? Math.sin(k / 50 * Math.PI) * 120 : 0; st.bx = 360 + Math.sin(f / 60) * 40; }, score: f => f > 150 },
  'S4 いなくなる': { frames: 500, reappear: 330, move(f, st) { st.showB = !(f >= 250 && f < 330); st.bx = 360; }, score: f => f > 150 },
};
// S2 の「出直し」は柱の左に出た瞬間
scenes['S2 柱の陰'].reappear = 150 + Math.ceil((420 - (305 - 76)) / 2);
module.exports = { makeImg, background, person, rect, A_COL, B_COL, runScene, scenes };
if (require.main === module) for (const file of files) {
  delete require.cache[require.resolve(file)];
  const { createEye } = require(file);
  console.log('=== ' + path.basename(path.dirname(file)) + '/' + path.basename(file));
  for (const [name, sc] of Object.entries(scenes)) console.log(name, JSON.stringify(runScene(createEye, sc)));
}
