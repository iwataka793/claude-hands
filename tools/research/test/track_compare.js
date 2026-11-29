// 目の「追いかけ」の比べ（eye_compare に無い場面）。node tools/research/test/track_compare.js <目 A> [<目 B> ...]
// S5 すれ違い：2 人が歩いて重なり、通り抜ける / S6 火花：小さい光が 7 コマごとに 2 コマだけ出る / S7 瞬間移動：相手が 1 コマで 130 動き、100 コマ後に戻る
// S8 背景のちらつき：背景の一部が時々色を変える（Web の広告・点滅のような）
const path = require('path');
const { makeImg, background, person, rect, A_COL, B_COL } = require('./eye_compare.js');
const files = process.argv.slice(2);
const med = a => { if (!a.length) return null; const s = a.slice().sort((x, y) => x - y); return Math.round(s[s.length >> 1] * 10) / 10; };
const pct = (a, b) => b ? Math.round(a / b * 100) : null;
let seed = 1; const rnd = () => (seed = (seed * 1103515245 + 12345) % 2147483648) / 2147483648;
function run(createEye, sc) {
  seed = 4242; const img = makeImg(), eye = createEye(), st = { ax: 150, bx: 360, sparks: [], blink: false };
  const r = { n: 0, right: 0, wrong: 0, lost: 0, unnamed: [], back: [], idSame: [] }; let idB = null, idA = null;
  for (let f = 1; f <= sc.frames; f++) {
    sc.move(f, st);
    background(img, 0);
    if (st.blink) rect(img, 40, 120, 60, 40, (f >> 2) & 1 ? [250, 250, 250] : [20, 20, 20]);
    person(img, st.ax, 395, A_COL, f);
    person(img, st.bx, 395, B_COL, f + 3);
    for (const s of st.sparks) rect(img, s[0], s[1], 12, 12, [255, 240, 120]);
    const m = eye.step(img);
    if (f === 120) { const near = x => m.tracks.filter(t => Math.abs(t.x - x) < 40).sort((a, b) => b.size - a.size)[0]; const a = near(st.ax), b = near(st.bx); if (a) { eye.name(a.id, 'me'); idA = a.id; } if (b) { eye.name(b.id, 'opponent'); idB = b.id; } }
    if (f <= 125 || !sc.score(f)) continue;
    r.n++;
    const ob = eye.byName('opponent'), me = eye.byName('me');
    if (!ob) r.lost++; else if (Math.abs(ob.x - st.bx) < 30) r.right++; else r.wrong++;
    if (me && Math.abs(me.x - st.ax) >= 30) r.wrong++;
    r.unnamed.push(m.tracks.filter(t => !t.name).length);
    if (sc.backs) for (const b of sc.backs) if (f >= b && f < b + 60 && !r.back.some(x => x[0] === b)) { if (ob && Math.abs(ob.x - st.bx) < 30) { r.back.push([b, f - b]); r.idSame.push(ob.id === idB); } }
  }
  const s = eye.stats();
  const o = { '相手を正しく追えた（点）': pct(r.right, r.n), '取り違えたコマ（自分か相手が別の所）': r.wrong, '相手が見えなかったコマ': r.lost, '名前の無い物（平均の数）': Math.round(r.unnamed.reduce((a, b) => a + b, 0) / (r.unnamed.length || 1) * 10) / 10 };
  if (sc.backs) { o['動いてから拾い直すまで（コマ）'] = r.back.map(x => x[1]).join('・') || 'なし'; o['同じ番号のまま'] = r.idSame.every(Boolean) && r.idSame.length === sc.backs.length; }
  o['1 コマ（ミリ秒 平均／p95）'] = s.avg + '／' + s.p95;
  return o;
}
const scenes = {
  'S5 すれ違い': { frames: 520, move(f, st) { const k = Math.max(0, Math.min(1, (f - 160) / 300)); st.ax = 150 + k * 220; st.bx = 370 - k * 220; }, score: f => f > 130 },
  'S6 火花': { frames: 500, move(f, st) { st.bx = 360 + Math.sin(f / 50) * 25; if (f % 7 === 0) st.sparks = [[100 + rnd() * 320, 200 + rnd() * 150], [100 + rnd() * 320, 200 + rnd() * 150]]; else if (f % 7 === 2) st.sparks = []; }, score: f => f > 140 },
  'S7 瞬間移動': { frames: 500, backs: [300, 400], move(f, st) { st.bx = f >= 300 && f < 400 ? 230 : 360; }, score: f => f > 130 },
  'S8 背景のちらつき': { frames: 500, move(f, st) { st.blink = f > 150 && (f % 40) < 20; st.bx = 360 + Math.sin(f / 50) * 25; }, score: f => f > 140 },
};
for (const file of files) {
  delete require.cache[require.resolve(file)];
  const { createEye } = require(file);
  console.log('=== ' + path.basename(path.dirname(file)));
  for (const [name, sc] of Object.entries(scenes)) console.log(name, JSON.stringify(run(createEye, sc)));
}
