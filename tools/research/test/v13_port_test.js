// 前の選手 v13 の判断を、新しい頭（brain.js＋games/sf2-ryu.js の基本の重み）に移せたかの試し。node tools/research/test/v13_port_test.js
// v13 は元のファイル（player-sf2.js）をそのまま読み込み、SF.decide を呼ぶ（書き写さない）。地上の相手だけ（空中・飛び道具は新しい体のやり方に変えた）
// 間合い 20〜300（10 ずつ）× 相手が近づく・止まる・離れる × 波動拳が撃てる・冷まし中 で、それぞれ 3000 回くじを引き、選んだ割合の違いを比べる
const fs = require('fs'), path = require('path');
global.window = global;
global.KeyboardEvent = class { constructor(t, o) { Object.assign(this, o); } };
global.requestAnimationFrame = () => {};
global.document = { getElementById: () => ({ getContext: () => ({ getImageData: (x, y, w, h) => ({ data: new Uint8ClampedArray(w * h * 4) }) }) }), dispatchEvent() {} };
(0, eval)(fs.readFileSync(path.join(__dirname, '..', 'player-sf2.js'), 'utf8'));
for (const f of ['brain.js', 'games/sf2-ryu.js']) (0, eval)(fs.readFileSync(path.join(__dirname, '..', f), 'utf8'));
const SF = window.SF; SF.stop();
const MAP = { dpm: 'antiAir', block: 'guard', back: 'retreat', walk: 'approach', fire: 'projectile', jabsweep: 'jab', poke: 'poke', pokefire: 'pokefire', sweep: 'sweep', throw: 'throw' };
// 合格は「最初の値（seed）なし」で v13 と同じ割合か（違いが 10 点以下）。最初の値（v13 の記録の損得）を入れた形は、違いを数字で出すだけ
const N = 3000;
function compare(useSeed) {
const brain = createBrain(Object.assign({}, SF2_RYU.brain, { explore: 0 }, useSeed ? {} : { seed: {} }));
const rows = []; let worst = null, sum = 0, cnt = 0;
for (let d = 20; d <= 300; d += 10) for (const [mv, v] of [['近づく', 0.8], ['止まる', 0], ['離れる', -0.8]]) for (const ready of [true, false]) {
  const a = {}, b = {};
  for (let i = 0; i < N; i++) {
    const f = 1000; SF.hist2 = [[f - 20, 100 + d, d + 20 * v], [f - 10, 100 + d, d + 10 * v]]; // v13 は記録が 3 つ以上で速さを出す（いまのコマで 3 つ）
    const r = SF.decide({ me: 100, op: { x: 100 + d, low: SF.board.floor }, dist: d, right: true, life: [176, 176], f, lastFire: ready ? f - 999 : f - 10 }, SF.board);
    const k = r ? MAP[r] : '（なし）'; a[k] = (a[k] || 0) + 1;
    const s = brain.situation({ x: 100 }, { x: 100 + d, vx: -v, vy: 0, air: false }, { proj: false, pred: null });
    const c = brain.choose(s, f, x => !!SF2_RYU.roles[x] && (x !== 'projectile' || ready));
    b[c || '（なし）'] = (b[c || '（なし）'] || 0) + 1;
  }
  const keys = new Set([...Object.keys(a), ...Object.keys(b)]); let tv = 0; for (const k of keys) tv += Math.abs((a[k] || 0) - (b[k] || 0)) / N; tv = Math.round(tv / 2 * 100);
  sum += tv; cnt++;
  const pct = o => Object.entries(o).sort((x, y) => y[1] - x[1]).map(([k, n]) => k + ' ' + Math.round(n / N * 100)).join('・');
  const row = { d, mv, ready, tv, v13: pct(a), new: pct(b) }; rows.push(row);
  if (!worst || tv > worst.tv) worst = row;
}
const bad = rows.filter(r => r.tv > 10);
console.log((useSeed ? '最初の値あり' : '最初の値なし（合格の判定）'), JSON.stringify({ '比べた場面': cnt, '違い（0〜100 点。0＝同じ割合）平均': Math.round(sum / cnt), '一番違う場面': worst, '違いが 10 点を超えた場面の数': bad.length }));
for (const r of bad.slice(0, 12)) console.log('  ', r.d, r.mv, r.ready ? '撃てる' : '冷まし中', '違い', r.tv, '｜v13', r.v13, '｜新', r.new);
return bad.length;
}
const fail = compare(false); compare(true);
process.exit(fail ? 1 : 0);
