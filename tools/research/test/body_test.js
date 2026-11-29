// 体（body.js）とストII の設定を、偽のページで動かす。node tools/research/test/body_test.js
const path = require('path'), fs = require('fs');
const W = 512, H = 448, data = new Uint8ClampedArray(W * H * 4);
const keys = []; let rafCb = null, T = 0;
global.performance = require('perf_hooks').performance;
global.KeyboardEvent = class { constructor(type, o) { this.type = type; Object.assign(this, o); } };
global.requestAnimationFrame = cb => { rafCb = cb; };
const fakeCtx = { getImageData: () => ({ width: W, height: H, data }), drawImage() {}, fillRect() {}, strokeRect() {}, fillText() {} };
global.document = { querySelector: () => ({ width: W, height: H, getContext: () => fakeCtx }), createElement: () => ({ getContext: () => fakeCtx, toDataURL: () => 'data:' }), dispatchEvent: e => keys.push([F, e.type, e.key]) };
for (const f of ['eye.js', 'brain.js', 'body.js', 'games/sf2-ryu.js']) (0, eval)(fs.readFileSync(path.join(__dirname, '..', f), 'utf8'));
function rect(x0, y0, w, h, c, stripe) { for (let y = Math.max(0, y0 | 0); y < Math.min(H, (y0 + h) | 0); y++) for (let x = Math.max(0, x0 | 0); x < Math.min(W, (x0 + w) | 0); x++) { const i = (y * W + x) * 4, dk = stripe && ((x - x0 + y) % 12 < 4) ? 0.6 : 1; data[i] = c[0] * dk; data[i + 1] = c[1] * dk; data[i + 2] = c[2] * dk; data[i + 3] = 255; } }
function person(x, footY, cs, f) { const b = (f >> 3) & 1, s = ((f >> 4) & 1) * 4; x += s; rect(x - 20, footY - 120 + b, 40, 50, cs[0], 1); rect(x - 22, footY - 70, 44, 70, cs[1], 1); rect(x - 10, footY - 140 + b, 20, 20, cs[2], 1); }
let F = 0, st = { menu: true, l1: 1, l2: 1, ax: 150, bx: 360, jump: 0 };
function draw() {
  rect(0, 0, W, H, [90, 110, 150]); rect(0, 390, W, 58, [70, 100, 80]);
  if (st.menu) { rect(150, 200, 200, 40, [200, 60, 60]); return; }
  rect(64, 64, 176, 12, [200, 40, 20]); rect(272, 64, 176, 12, [200, 40, 20]);
  rect(64, 64, 176 * st.l1, 12, [250, 220, 40]); rect(448 - 176 * st.l2, 64, 176 * st.l2, 12, [250, 220, 40]);
  person(st.ax, 395, [[240, 240, 240], [230, 230, 235], [200, 40, 40]], F);
  person(st.bx, 395 - st.jump, [[40, 160, 60], [200, 180, 30], [150, 100, 60]], F + 3);
}
const body = createBody(SF2_RYU).start();
for (F = 1; F <= 1500; F++) {
  st.menu = F < 200 || (F > 1300 && F < 1400);
  if (!st.menu) { const k = F - 200; st.bx = 360 - Math.min(150, k * 0.3) + Math.sin(k / 30) * 20; st.jump = (k % 300) > 250 ? Math.sin(((k % 300) - 250) / 50 * Math.PI) * 100 : 0; st.l2 = Math.max(0, 1 - k / 900); st.l1 = Math.max(0.2, 1 - k / 2500); if (F >= 1400) { st.l1 = 1; st.l2 = 1; } }
  draw(); T += 16.7; const cb = rafCb; rafCb = null; cb && cb(T);
}
const st2 = body.stats();
const byF = f => keys.filter(k => k[0] < f);
console.log(JSON.stringify({
  '試合の外で押したキー（200 コマまで）': [...new Set(byF(200).filter(k => k[1] === 'keydown').map(k => k[2]))],
  '試合中に X（ポーズ）を押した回数': keys.filter(k => k[0] >= 260 && k[0] < 1290 && k[1] === 'keydown' && k[2] === 'x').length,
  '名前（自分・相手・自分の体力・相手の体力）': st2.named,
  '役の回数': body.ev.reduce((o, e) => (o[e[1]] = (o[e[1]] || 0) + 1, o), {}),
  'ラウンド': st2.rounds,
  '目（ミリ秒）': st2.eye, '頭 p95': st2.brain.p95, '決まりを超えたコマ': st2.over,
  '場面×役の覚え（一部）': Object.fromEntries(Object.entries(body.brain.report()).slice(0, 3)),
}, null, 1));
