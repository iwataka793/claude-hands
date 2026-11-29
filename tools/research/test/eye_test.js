// 汎用の目と頭を、作業場（node）で合成の画面で試す。node tools/research/test/eye_test.js
const path = require('path');
const { createEye } = require(path.join(__dirname, '..', 'eye.js'));
const { createBrain } = require(path.join(__dirname, '..', 'brain.js'));
const W = 512, H = 448;
const img = { width: W, height: H, data: new Uint8ClampedArray(W * H * 4) };
let shift = 0;
function bgPix(x, y) { const xx = x + shift; const tile = ((xx >> 5) + (y >> 5)) & 1; return y > 380 ? [60, 90 + (tile ? 20 : 0), 70] : [100 + (tile ? 30 : 0), 120, 160 - (xx % 64)]; }
function rect(x0, y0, w, h, c, stripe) { for (let y = Math.max(0, y0 | 0); y < Math.min(H, (y0 + h) | 0); y++) for (let x = Math.max(0, x0 | 0); x < Math.min(W, (x0 + w) | 0); x++) { const i = (y * W + x) * 4, dk = stripe && ((x - x0 + y) % 12 < 4) ? 0.6 : 1; img.data[i] = c[0] * dk; img.data[i + 1] = c[1] * dk; img.data[i + 2] = c[2] * dk; img.data[i + 3] = 255; } }
function person(x, footY, cs, f) { // 体の色 2 つ・息をするように少し動く
  const breathe = (f >> 3) & 1, sway = ((f >> 4) & 1) * 4; x += sway;
  rect(x - 20, footY - 120 + breathe, 40, 50, cs[0], 1); rect(x - 22, footY - 70, 44, 70, cs[1], 1); rect(x - 10, footY - 140 + breathe, 20, 20, cs[2], 1);
}
function draw(f, s) {
  for (let y = 0; y < H; y++) for (let x = 0; x < W; x++) { const c = bgPix(x, y), i = (y * W + x) * 4; img.data[i] = c[0]; img.data[i + 1] = c[1]; img.data[i + 2] = c[2]; img.data[i + 3] = 255; }
  rect(30, 20, 200, 10, [40, 40, 40]); rect(282, 20, 200, 10, [40, 40, 40]); // ゲージの枠
  rect(30, 20, 200 * s.l1, 10, [250, 220, 40]); rect(482 - 200 * s.l2, 20, 200 * s.l2, 10, [250, 220, 40]);
  if (s.showA) person(s.ax, 400, [[240, 240, 240], [230, 230, 235], [200, 40, 40]], f);
  if (s.showB) person(s.bx, 400 - s.bJump, [[40, 160, 60], [200, 180, 30], [150, 100, 60]], f + 3);
  if (s.proj) rect(s.px, 320, 24, 16, [60, 120, 255]);
}
const eye = createEye();
const res = { idStable: 0, idTotal: 0, airOK: 0, airN: 0, groundOK: 0, groundN: 0, rebind: null, barOK: 0, barN: 0, posErr: [], proj: 0 };
let st = { ax: 140, bx: 370, bJump: 0, showA: true, showB: true, l1: 1, l2: 1, proj: false, px: 0 };
let idA = null, idB = null, named = false;
for (let f = 1; f <= 900; f++) {
  // 動き：B は左右に歩き、200〜260 コマで跳ぶ。A は 400〜460 で近づく。300〜310 は場面が動く。500〜600 は B が消える。飛び道具は 650〜700
  st.bx = 370 + Math.sin(f / 40) * 40; st.ax = f > 400 && f < 460 ? 140 + (f - 400) : (f >= 460 ? 200 : 140);
  st.bJump = f >= 200 && f < 260 ? Math.sin((f - 200) / 60 * Math.PI) * 110 : 0;
  shift = f >= 300 && f < 310 ? (f - 300) * 6 : (f >= 310 ? 60 : 0);
  st.showB = !(f >= 500 && f < 600);
  st.l1 = Math.max(0, 1 - f / 1200); st.l2 = Math.max(0, 1 - f / 900);
  st.proj = f >= 650 && f < 700; st.px = 220 + (f - 650) * 3;
  draw(f, st);
  const m = eye.step(img);
  if (f === 120 && !named) { // 名前付け（Claude が 1 回見て付ける役）
    const near = x => m.tracks.filter(t => Math.abs(t.x - x) < 40).sort((a, b) => b.size - a.size)[0]; // 絵を見て名前を付ける役（Claude）の代わり
    idA = near(st.ax).id; idB = near(st.bx).id; eye.name(idA, 'me'); eye.name(idB, 'opponent');
    const bs = m.bars.slice().sort((a, b) => a.x0 - b.x0);
    const bl = eye.map.bars; if (bl.length >= 2) { eye.name(bl[0].id, 'meLife'); eye.name(bl[1].id, 'opLife'); }
    named = true;
  }
  if (named) {
    const a = eye.byName('me'), b = eye.byName('opponent');
    if (f < 300 || (f > 330 && f < 500)) { res.idTotal++; if (a && b) res.idStable++; }
    if (b && f >= 215 && f < 245) { res.airN++; if (b.air) res.airOK++; }
    if (b && f >= 150 && f < 195) { res.groundN++; if (!b.air) res.groundOK++; }
    if (b && f > 130 && f < 300) res.posErr.push(Math.abs(b.x - st.bx));
    if (f > 600 && res.rebind === null && eye.byName('opponent')) res.rebind = f - 600;
    const lb = eye.bar('opLife'); if (lb && f > 130 && f < 880) { res.barN++; if (Math.abs(lb.value - st.l2) < 0.06) res.barOK++; }
    if (st.proj && m.tracks.some(t => !t.name && Math.abs(t.y - 328) < 20 && t.w < 60)) res.proj++;
  }
}
const pe = res.posErr.sort((a, b) => a - b);
const out = {
  '名前が付いたまま見えていた（コマの割合）': Math.round(res.idStable / res.idTotal * 100) + ' 点',
  '跳んだのを空中と見た': Math.round(res.airOK / res.airN * 100) + ' 点',
  '立っているのを地上と見た': Math.round(res.groundOK / res.groundN * 100) + ' 点',
  '相手の横の位置のずれ（中央値・ピクセル）': pe[pe.length >> 1],
  '消えて出直してから名前が付き直すまで（コマ）': res.rebind,
  'ゲージの値が 6% 以内で合った': Math.round(res.barOK / res.barN * 100) + ' 点',
  '飛び道具を名前の無い物として見つけたコマ（50 中）': res.proj,
  '1 コマの時間（ミリ秒）': eye.stats(),
};
console.log(JSON.stringify(out, null, 1));
// 頭：おもちゃの相手で、手探りが得な役に寄るか
const brain = createBrain({ window: 1, explore: 0.1 });
const truth = { 'close|still|G|-': 'retreat', 'mid|in|G|-': 'poke', 'far|still|G|-': 'projectile', 'close|in|A|-': 'antiAir' };
const sits = [{ x: 100, vx: 0, air: false, d: 40 }, { x: 200, vx: -1, air: false, d: 110 }, { x: 300, vx: 0, air: false, d: 200 }, { x: 100, vx: -1, air: true, d: 40 }];
let life = { me: 100, op: 100 }, hits = [0, 0], late = [0, 0];
for (let i = 0; i < 4000; i++) {
  const sp = sits[i % 4]; const me = { x: 0 }, op = { x: sp.d, vx: sp.vx, air: sp.air };
  const s = brain.situation(me, op); const r = brain.choose(s, i);
  brain.did(r, s, i, { me: 100, op: 100 });
  const good = truth[s.key] === r; // 正しい役なら相手が 6 減る・違えば 4 受ける（ほかの役でも少しはあり）
  brain.tick(i + 1, { me: good ? 100 : (r === 'guard' ? 99 : 96), op: good ? 94 : 100 });
  if (i < 400) { hits[0]++; if (good) hits[1]++; } if (i >= 3600) { late[0]++; if (good) late[1]++; }
}
console.log(JSON.stringify({ '近くで止まった相手（正解は下がる）の選び方': brain.report()['close|still|G|-'], '手探り：最初の 400 回で得な役を選んだ': Math.round(hits[1] / hits[0] * 100) + ' 点', '最後の 400 回': Math.round(late[1] / late[0] * 100) + ' 点' }));
