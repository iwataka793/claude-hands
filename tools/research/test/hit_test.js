// 当たったときの原因分け（hits）と番号付きシート（markSheet）を、偽のページで確かめる。node tools/research/test/hit_test.js
// 場面：S1 相手は見えている → 手・頭のどれか / S2 相手が消えてから当たる → 目:見失い / S3 相手が 1 コマで遠くへ飛ぶ → 目:取り違え
//       S4 動かない小さい物が急に自分の横に出て当たる → 目:飛び道具の見落とし / S5 飛び道具が飛んでくるのが見えている → 手・頭のどれか
const path = require('path'), fs = require('fs');
const W = 512, H = 448, data = new Uint8ClampedArray(W * H * 4);
let rafCb = null, T = 0, F = 0; const texts = [];
let seed = 777; Math.random = () => (seed = (seed * 1103515245 + 12345) % 2147483648) / 2147483648;
global.performance = require('perf_hooks').performance;
global.KeyboardEvent = class { constructor(type, o) { this.type = type; Object.assign(this, o); } };
global.requestAnimationFrame = cb => { rafCb = cb; };
const mkCtx = () => ({ getImageData: () => ({ width: W, height: H, data }), drawImage() {}, fillRect() {}, strokeRect() {}, fillText: t => texts.push(t) });
global.document = { querySelector: () => ({ width: W, height: H, getContext: mkCtx }), createElement: () => ({ getContext: mkCtx, toDataURL: () => 'data:' }), dispatchEvent() {} };
for (const f of ['eye.js', 'brain.js', 'body.js', 'games/sf2-ryu.js']) (0, eval)(fs.readFileSync(path.join(__dirname, '..', f), 'utf8'));
const rect = (x0, y0, w, h, c, st) => { for (let y = Math.max(0, y0 | 0); y < Math.min(H, (y0 + h) | 0); y++) for (let x = Math.max(0, x0 | 0); x < Math.min(W, (x0 + w) | 0); x++) { const i = (y * W + x) * 4, dk = st && ((x - x0 + y) % 12 < 4) ? 0.6 : 1; data[i] = c[0] * dk; data[i + 1] = c[1] * dk; data[i + 2] = c[2] * dk; data[i + 3] = 255; } };
const person = (x, footY, cs, f) => { const b = (f >> 3) & 1, s = ((f >> 4) & 1) * 4; x += s; rect(x - 20, footY - 120 + b, 40, 50, cs[0], 1); rect(x - 22, footY - 70, 44, 70, cs[1], 1); rect(x - 10, footY - 140 + b, 20, 20, cs[2], 1); };
const body = createBody(Object.assign({}, SF2_RYU, { evMax: 100000 })).start();
const hitAt = [500, 760, 1045, 1252, 1500];  // 体力を減らすコマ（3 コマで 10 点）
let l1 = 1, bx = 330, showB = true, px = null, py = 0, sheet = null;
for (F = 1; F <= 1700; F++) {
  if (F >= 700 && F < 820) showB = false; else showB = true;           // S2：相手が消える
  if (F === 820) bx = 330;
  if (F === 1040) bx = 230;                                            // S3：1 コマで 100 動く
  if (F === 1120) bx = 330;
  if (F >= 1250 && F < 1262) { px = 192; py = 340; } else if (F >= 1440 && F < 1502) { px = 330 - (F - 1440) * 3; py = 330; } else px = null; // S4 急に出る／S5 飛んでくる
  for (const h of hitAt) if (F >= h && F < h + 3) l1 -= 0.1 / 3;
  if (F === 1650) sheet = body.markSheet(8);
  rect(0, 0, W, H, [90, 110, 150]); rect(0, 390, W, 58, [70, 100, 80]);
  if (F < 200) rect(150, 200, 200, 40, [200, 60, 60]); else {
    rect(64, 64, 176, 12, [200, 40, 20]); rect(272, 64, 176, 12, [200, 40, 20]);
    rect(64, 64, 176 * l1, 12, [250, 220, 40]); rect(272, 64, 176, 12, [250, 220, 40]);
    person(150, 395, [[240, 240, 240], [230, 230, 235], [200, 40, 40]], F);
    if (showB) person(bx, 395, [[40, 160, 60], [200, 180, 30], [150, 100, 60]], F + 3);
    if (px !== null) rect(px - 12, py, 24, 16, [60, 120, 255]);
  }
  T += 16.7; const cb = rafCb; rafCb = null; cb && cb(T);
}
const want = ['act', 'eye:lost', 'eye:swap', 'eye:projMiss', 'act'];
const got = hitAt.map(h => body.hits.find(x => x.f >= h && x.f < h + 10));
const ok = got.map((x, i) => !!x && (want[i].includes(':') ? x.cause === want[i] : x.cause.startsWith(want[i] + ':')));
const nm = sheet && sheet.marks.filter(m => m.name === 'me' || m.name === 'opponent');
const hs = body.hitSheet(1);
console.log(JSON.stringify({
  '当たり（コマ・原因・減った点・相手が見えていた割合・最後の役）': got.map(x => x && [x.f, x.cause, x.dmg, x.vis, x.role]),
  '思った原因と合ったか': ok.map((v, i) => 'S' + (i + 1) + ':' + (v ? '合う' : '違う')).join(' '),
  '余分に数えた当たり': body.hits.filter(x => !hitAt.some(h => x.f >= h && x.f < h + 10)).map(x => [x.f, x.cause]),
  '原因ごと': body.stats().hits,
  '番号付きシート：番号の数・自分と相手の番号': sheet && [sheet.marks.length, nm.map(m => m.name + '=' + m.no)],
  '番号が絵に描かれたか': !!sheet && nm.every(m => texts.includes(String(m.no))),
  '番号で名前を付けられるか': !!sheet && body.nameMark(sheet, nm.find(m => m.name === 'opponent').no, 'opponent'),
  '当たりのシート（S2）：写真の枚数・原因': hs && [hs.frames.length, hs.hit.cause],
}, null, 1));
process.exit(ok.every(Boolean) ? 0 : 1);
