// ゲージの試し（11-30 本物の画面で見つけた不具合の形）。node tools/research/test/bar_test.js
// ストII の上のゲージ：y 70〜84 の黄色（#f7de00）、減った分は赤（#f74200）、真ん中に KO の印。自分のゲージは左から、相手のは右から減る
// ①のあと 50 コマは画面が明るくなる途中の暗い黄色（本物ではこの色で覚えて、ずっと 0 と読んだ）
// 場面：① 試合の前の暗い画面（真ん中に絵。本物では黒い線が横 0〜115 と 392〜512 に残った。0〜150 コマ）② 満タン（150〜350）
//       ③ 自分は 30%・相手は 20% 減った状態（350〜600）④ 次のラウンドで満タン（600〜700）
const fs = require('fs'), path = require('path');
const W = 512, H = 448, data = new Uint8ClampedArray(W * H * 4);
let raf = null;
global.performance = require('perf_hooks').performance;
global.KeyboardEvent = class { constructor(t, o) { Object.assign(this, o); } };
global.requestAnimationFrame = cb => { raf = cb; };
const ctx = { getImageData: () => ({ width: W, height: H, data }), drawImage() {}, fillRect() {}, strokeRect() {}, fillText() {} };
global.document = { querySelector: () => ({ width: W, height: H, getContext: () => ctx }), createElement: () => ({ getContext: () => ctx, toDataURL: () => '' }), dispatchEvent() {} };
for (const f of ['eye.js', 'brain.js', 'body.js', 'games/sf2-ryu.js']) (0, eval)(fs.readFileSync(path.join(__dirname, '..', f), 'utf8'));
const rect = (x0, y0, w, h, c) => { for (let y = y0; y < y0 + h; y++) for (let x = x0; x < x0 + w; x++) { const i = (y * W + x) * 4; data[i] = c[0]; data[i + 1] = c[1]; data[i + 2] = c[2]; data[i + 3] = 255; } };
let Y = [247, 222, 0], R = [247, 66, 0], WH = [247, 247, 247];
function gauges(me, op) { // me・op：残り 0〜1
  rect(60, 68, 186, 2, WH); rect(266, 68, 186, 2, WH); rect(60, 86, 186, 2, WH); rect(266, 86, 186, 2, WH);
  const lw = 176, l = Math.round(lw * me), r = Math.round(lw * op);
  rect(64, 70, lw - l, 15, R); rect(64 + lw - l, 70, l, 15, Y);   // 自分：左から減る
  rect(272, 70, r, 15, Y); rect(272 + r, 70, lw - r, 15, R);       // 相手：右から減る
  rect(240, 62, 32, 26, [20, 60, 200]);                             // KO の印
}
const body = createBody(Object.assign({}, SF2_RYU)).start(), log = [];
for (let F = 1; F <= 700; F++) {
  if (F <= 150) { rect(0, 0, W, H, [0, 0, 0]); for (let y = 40; y < 300; y++) { const half = 40 + (y - 40) * 0.6; rect(Math.round(256 - half), y, Math.round(half * 2), 1, [180, 60, 60]); } } // 暗い画面と真ん中の絵
  else { const dim = F > 150 && F <= 200; Y = dim ? [201, 181, 0] : [247, 222, 0]; R = dim ? [201, 54, 0] : [247, 66, 0]; // 151〜200：画面が明るくなる途中の暗い色（11-30 本物）
    rect(0, 0, W, H, [80, 110, 140]); rect(0, 380, W, 68, [120, 80, 60]); if (F <= 350 || F > 600) gauges(1, 1); else gauges(0.7, 0.8); }
  const cb = raf; raf = null; cb(F * 16.7);
  if ([140, 340, 420, 590, 690].includes(F)) { const a = body.eye.bar('meLife'), b = body.eye.bar('opLife'); log.push([F, a && [a.x0, a.x1, Math.round(a.value * 100)], b && [b.x0, b.x1, Math.round(b.value * 100)], body.last.map.bars.length]); }
}
const at = F => log.find(x => x[0] === F);
const ok = [
  ['暗い画面のあと、満タンで左右のゲージに名前', !!(at(340)[1] && at(340)[2] && at(340)[1][1] <= 256 && at(340)[2][0] >= 256 && at(340)[1][2] >= 97 && at(340)[2][2] >= 97)],
  ['減ったとき、自分 70・相手 80 と読める', !!(at(420)[1] && at(420)[2] && Math.abs(at(420)[1][2] - 70) <= 3 && Math.abs(at(420)[2][2] - 80) <= 3)],
  ['次のラウンドで満タン 100 と読める', !!(at(690)[1] && at(690)[2] && at(690)[1][2] >= 97 && at(690)[2][2] >= 97)],
];
console.log(JSON.stringify({ '記録（コマ・自分 [左端 右端 残り]・相手・ゲージ候補の数）': log, '確かめ': ok.map(([k, v]) => k + '：' + (v ? '合う' : '違う')) }, null, 1));
process.exit(ok.every(x => x[1]) ? 0 : 1);
