// 体の「抑制」と「予測を判断に使う」を、前の体と比べる。node tools/research/test/body_reflex_test.js [前のフォルダ]
// 合成の画面：相手が歩いて近づき、跳び込んでくる（50 コマ：25 上がって 25 降りる）。3 回に 1 回は跳ばずに飛び道具を撃つ
const path = require('path'), fs = require('fs');
const NEW = path.join(__dirname, '..'), OLD = process.argv[2];
const W = 512, H = 448;
function run(dir) {
  const data = new Uint8ClampedArray(W * H * 4), keys = []; let rafCb = null, T = 0, F = 0;
  let seed = 12345; Math.random = () => (seed = (seed * 1103515245 + 12345) % 2147483648) / 2147483648; // 同じ乱数で比べる
  global.performance = require('perf_hooks').performance;
  global.KeyboardEvent = class { constructor(type, o) { this.type = type; Object.assign(this, o); } };
  global.requestAnimationFrame = cb => { rafCb = cb; };
  const ctx = { getImageData: () => ({ width: W, height: H, data }), drawImage() {}, fillRect() {}, strokeRect() {}, fillText() {} };
  global.document = { querySelector: () => ({ width: W, height: H, getContext: () => ctx }), createElement: () => ({ getContext: () => ctx, toDataURL: () => '' }), dispatchEvent: e => keys.push([F, e.type, e.key]) };
  for (const f of ['eye.js', 'brain.js', 'body.js', 'games/sf2-ryu.js']) (0, eval)(fs.readFileSync(f === 'eye.js' ? path.join(NEW, f) : path.join(dir, f), 'utf8')); // 目はどちらも今の目
  const rect = (x0, y0, w, h, c, st) => { for (let y = Math.max(0, y0 | 0); y < Math.min(H, (y0 + h) | 0); y++) for (let x = Math.max(0, x0 | 0); x < Math.min(W, (x0 + w) | 0); x++) { const i = (y * W + x) * 4, dk = st && ((x - x0 + y) % 12 < 4) ? 0.6 : 1; data[i] = c[0] * dk; data[i + 1] = c[1] * dk; data[i + 2] = c[2] * dk; data[i + 3] = 255; } };
  const person = (x, footY, cs, f) => { const b = (f >> 3) & 1, s = ((f >> 4) & 1) * 4; x += s; rect(x - 20, footY - 120 + b, 40, 50, cs[0], 1); rect(x - 22, footY - 70, 44, 70, cs[1], 1); rect(x - 10, footY - 140 + b, 20, 20, cs[2], 1); };
  const body = createBody(Object.assign({}, SF2_RYU, { evMax: 100000 })).start();
  const dbg = { n: 0, fight: 0, op: 0, air: 0, airN: 0, conf: [], why: {} }; global.DBGO = dbg;
  const jumps = [], projs = []; let st = { bx: 400, by: 0, px: null };
  for (F = 1; F <= 3000; F++) {
    const k = F - 200, cyc = Math.floor(k / 200), ph = k % 200;
    if (k > 0) {
      const jumpCyc = cyc % 3 !== 2;
      if (ph < 80) { st.bx = 400 - ph * 1.75; st.by = 0; }              // 歩いて近づく（400 → 260）
      else if (ph < 130 && jumpCyc) { const t = ph - 80; st.bx = 260 - t * 1.4; st.by = Math.sin(t / 50 * Math.PI) * 120; if (t === 0) jumps.push(F); } // 跳び込み
      else if (ph < 130) { st.by = 0; if (ph === 80) { st.px = st.bx - 30; projs.push(F); } }   // 飛び道具
      else { st.by = 0; st.bx = Math.min(400, st.bx + 2.5); }            // 下がる
      if (st.px !== null) { st.px -= 5; if (st.px < 120) st.px = null; }
    }
    rect(0, 0, W, H, [90, 110, 150]); rect(0, 390, W, 58, [70, 100, 80]);
    if (F < 200) rect(150, 200, 200, 40, [200, 60, 60]); else {
      rect(64, 64, 176, 12, [250, 220, 40]); rect(272, 64, 176, 12, [250, 220, 40]);
      person(150, 395, [[240, 240, 240], [230, 230, 235], [200, 40, 40]], F);
      person(st.bx, 395 - st.by, [[40, 160, 60], [200, 180, 30], [150, 100, 60]], F + 3);
      if (st.px !== null) rect(st.px, 320, 24, 16, [60, 120, 255]);
    }
    T += 16.7; const cb = rafCb; rafCb = null; cb && cb(T);
    if (process.env.DBG && F > 200) { const L = body.last; dbg.n++; if (L && L.fight) dbg.fight++; if (L && L.op) { dbg.op++; if (st.by > 20) { dbg.airN++; if (L.op.air) dbg.air++; } dbg.conf.push(L.op.conf); } if (process.env.DBG3 && [205,215,240,280,330,380,420,470].includes(F)) { const e = body.eye; console.log(F, 'bx', Math.round(st.bx), 'by', Math.round(st.by), 'fg', e.map.fg, 'cam', e.map.cam.join(''), JSON.stringify(e.map.tracks.concat(e.map.hidden).map(t => [t.id, t.name, t.state, t.conf, t.x, t.size].join(':')))); }
      if (process.env.DBG2 && L && !L.me && F % 150 === 0) { const e = body.eye, fm = e.find('me'); console.log(F, 'bx', Math.round(st.bx), 'find(me)', fm && [fm.id, fm.state, fm.conf, fm.x, fm.size].join(':'), 'near150', JSON.stringify(e.map.tracks.concat(e.map.hidden).filter(t => Math.abs(t.x - 150) < 60).map(t => [t.id, t.name, t.state, t.conf, t.x, t.size].join(':')))); }
      if (!L || !L.fight) { const m = L && L.map; dbg.why[(!L ? 'none' : (!L.me ? 'me ' : '') + (!L.op ? 'op ' : '') + (!body.eye.bar('meLife') ? 'b1 ' : '') + (!body.eye.bar('opLife') ? 'b2' : ''))] = (dbg.why[(!L ? 'none' : (!L.me ? 'me ' : '') + (!L.op ? 'op ' : '') + (!body.eye.bar('meLife') ? 'b1 ' : '') + (!body.eye.bar('opLife') ? 'b2' : ''))] || 0) + 1; } }
  }
  // 数える
  const ev = body.ev.length >= 400 ? null : body.ev; // 400 を超えると古いのが消えるので、全部残る長さにしてある
  const E = body.ev, inWin = (a, b) => E.filter(e => e[0] >= a && e[0] < b);
  let react = [], early = 0, miss = 0, walkAir = 0;
  for (const t0 of jumps) {
    const aa = inWin(t0, t0 + 50).find(e => e[1] === 'antiAir');
    if (!aa) miss++; else { react.push(aa[0] - t0); if (aa[0] - t0 < 25) early++; }
    walkAir += inWin(t0, t0 + 50).filter(e => e[1] === 'approach').length;
  }
  let pr = [], offAtProj = 0;
  const offDetail = [];
  for (const t0 of projs) { inWin(t0, t0 + 25).filter(e => ['poke', 'approach', 'throw', 'sweep', 'jab'].includes(e[1])).forEach(e => offDetail.push((e[0] - t0) + e[1] + '(' + e[2] + ')')); const g = inWin(t0, t0 + 40).find(e => e[1] === 'guard' || e[1] === 'retreat'); pr.push(g ? g[0] - t0 : null); offAtProj += inWin(t0, t0 + 25).filter(e => ['poke', 'approach', 'throw', 'sweep', 'jab'].includes(e[1])).length; }
  const med = a => { const s = a.filter(x => x !== null).sort((x, y) => x - y); return s.length ? s[s.length >> 1] : null; };
  return { '跳び込みの数': jumps.length, '対空を出せた': jumps.length - miss, '対空までのコマ（中央値）': med(react), '跳び上がり中に出した早すぎる対空': early, '相手が空中なのに前に歩いた回数': walkAir,
    '飛び道具の数': projs.length, '飛び道具から守りまでのコマ（中央値）': med(pr), '守りが無かった飛び道具': pr.filter(x => x === null).length, '飛び道具が来ている間に攻めた回数': offAtProj,
    '攻めた中身（撃ってから何コマ目）': offDetail.join(' '), '止めた回数': body.ev.filter(e => e[1] === '!stop').length, '頭の 1 コマ（p95 ミリ秒）': body.stats().brain.p95, '1 本目のイベント数': E.length };
}
if (OLD) { console.log('前', JSON.stringify(run(OLD))); if (process.env.DBG) { const d = global.DBGO; d.conf.sort((a,b)=>a-b); console.log(JSON.stringify({ n: d.n, fight: d.fight, op: d.op, air: d.air + '/' + d.airN, confMed: d.conf[d.conf.length >> 1], why: d.why })); } }
console.log('後', JSON.stringify(run(NEW))); if (process.env.DBG) { const d = global.DBGO; d.conf.sort((a,b)=>a-b); console.log(JSON.stringify({ n: d.n, fight: d.fight, op: d.op, air: d.air + '/' + d.airN, confMed: d.conf[d.conf.length >> 1], why: d.why })); }
