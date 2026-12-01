// 難しい試し v1（2026-11-30）：本物のプレイのコマと正解の枠で、目の「位置の正しさ」を 0〜100 点で出す
// きっかけ：クラウドの合成の試し（eye_test）は背景に無い色の四角で人を作っていて、色だけで通ってしまった。本物では象・背景の人に貼り付いた
// 使い方：node tools/research/test/hard_test.js <コマのフォルダ> [--only=雪] [--eye=<eye.js の場所>]
//   コマのフォルダ（公開 repo に入れない。PC と作業場の中だけ）：f00000.png, f00001.png …（512×448・連番）と truth.json
//   truth.json = { "brief": { "at": 説明するコマ, "ignore": [[x,y,w,h]], "floor": 床の高さ },
//                  "boxes": { "コマ番号": { "me": [x,y,w,h], "opponent": [x,y,w,h] } } }   （Claude が方眼の絵を見て付ける。説明の枠は brief.at の正解を使う）
//   PNG を読むのに pngjs を使う（作業場の /home/claude/work に入れた。NODE_PATH=/home/claude/work/node_modules）
// 意地悪の種類（同じコマに手を加えて、色に頼っていないかを見る）
//   そのまま／雪（人の枠の外を白くする）／置物（説明のときの人の絵を、動かない置物として反対側に貼る＝象と同じ「色も形も同じだが動かない」）
//   暗い（全体を 55%＝ラウンドの始めの暗さ）／揺れ（画面全体を左右に揺らす＝カメラが動く）
// 点：正解の枠が付いたコマごとに、目の枠の真ん中が正解の枠（8 ピクセル広げた）に入れば当たり。見えていないと言ったら「見えない」、違う所を指したら「外れ」
//   正解で「写っていない」コマ（ゲームが位置を出さなかった）で目が「見える」と言ったら「いないのに見えると言った」（幻）
//   外れのうち確信度 0.8 以上のものを「自信のある外れ」として別に数える（いちばん危ない：体は疑わずに動く）
const path = require('path'), fs = require('fs');
const { PNG } = require('pngjs');
const args = process.argv.slice(2), dir = args.find(a => !a.startsWith('--'));
const opt = Object.fromEntries(args.filter(a => a.startsWith('--')).map(a => { const [k, v] = a.slice(2).split('='); return [k, v === undefined ? true : v]; }));
if (!dir) { console.log('コマのフォルダを渡してください'); process.exit(1); }
const { createEye } = require(opt.eye ? path.resolve(opt.eye) : path.join(__dirname, '..', 'eye.js'));
require(path.join(__dirname, '..', 'games', 'sf2-ryu.js'));
const eyeCfg = Object.assign({}, (globalThis.SF2_RYU && globalThis.SF2_RYU.eye) || {}, opt.eyeopt ? JSON.parse(opt.eyeopt) : {}); // --eyeopt='{"liveF":45}' で目の設定を足して比べる
const truth = JSON.parse(fs.readFileSync(path.join(dir, 'truth.json'), 'utf8'));
const files = fs.readdirSync(dir).filter(n => /^f\d+\.png$/.test(n)).sort();
const first = PNG.sync.read(fs.readFileSync(path.join(dir, files[0]))), W = first.width, H = first.height; // 大きさはコマから（ストII は 512×448・アタリは 3 倍で 480×630）
const frames = files.map(n => { const p = PNG.sync.read(fs.readFileSync(path.join(dir, n))); if (p.width !== W || p.height !== H) throw new Error(n + ' の大きさが ' + p.width + '×' + p.height); return p.data; });
const names = ['me', 'opponent'];
const labeled = Object.keys(truth.boxes).map(Number).sort((a, b) => a - b);
const after = labeled.filter(i => i > truth.brief.at), sheetAt = new Set([0, 1, 2, 3, 4, 5].map(k => after[Math.floor((k + 0.5) * after.length / 6)]).filter(x => x !== undefined)); // シートに出すコマ：説明のあとから 6 枚を等間隔

// 正解の枠を全部のコマへ（付けたコマの間はまっすぐつなぐ）。雪・置物で使う
function boxAt(i, n) {
  if (truth.boxes[i] && truth.boxes[i][n]) return truth.boxes[i][n];
  let a = null, b = null; for (const k of labeled) { if (k <= i && truth.boxes[k][n]) a = k; if (k >= i && truth.boxes[k][n] && b === null) b = k; }
  if (a === null || b === null) return null; if (a === b) return truth.boxes[a][n];
  const u = (i - a) / (b - a), A = truth.boxes[a][n], B = truth.boxes[b][n]; return A.map((v, j) => v + (B[j] - v) * u);
}
const inBox = (x, y, b, m) => b && x >= b[0] - m && x <= b[0] + b[2] + m && y >= b[1] - m && y <= b[1] + b[3] + m;

// 置物を置く横の位置：説明のときのどの人の枠とも重ならず、いちばん離れた所（説明の絵の人に置物がかぶると、説明そのものが置物の色を覚えてしまう）
const statueX = {};
function statueDx(n, b) {
  if (statueX[n] !== undefined) return statueX[n];
  const at = truth.boxes[truth.brief.at] || {}, others = Object.values(at).concat(Object.keys(statueX).map(k => { const c = at[k]; return [c[0] + statueX[k], c[1], c[2], c[3]]; }));
  let best = null, bd = -1;
  for (let x = 0; x + b[2] <= W; x += 4) { const gap = Math.min(...others.map(o => Math.max(o[0] - (x + b[2]), x - (o[0] + o[2])))); if (gap > bd) { bd = gap; best = x; } }
  return (statueX[n] = Math.round(best - b[0]));
}
const variants = {
  'そのまま': { make: (d) => d },
  '雪': { make: (d, i) => { const o = Uint8ClampedArray.from(d), bs = names.map(n => boxAt(i, n)); if (!bs[0] && !bs[1]) return o; for (let y = 0; y < H; y++) { if (truth.brief.ignore && truth.brief.ignore.some(g => inBox(0, y, [0, g[1], W, g[3]], 0))) continue; for (let x = 0; x < W; x++) { if (bs.some(b => inBox(x, y, b, 0))) continue; const k = (y * W + x) * 4, l = (d[k] * 3 + d[k + 1] * 6 + d[k + 2]) / 10, v = 215 + l * 0.15; o[k] = v; o[k + 1] = v; o[k + 2] = Math.min(255, v + 12); } } return o; } },
  '置物': { make: (d, i) => { const o = Uint8ClampedArray.from(d), src = frames[truth.brief.at]; for (const n of names) { const b = truth.boxes[truth.brief.at] && truth.boxes[truth.brief.at][n]; if (!b) continue; const dx = statueDx(n, b); for (let y = Math.max(0, b[1] | 0); y < Math.min(H, (b[1] + b[3]) | 0); y++) for (let x = Math.max(0, b[0] | 0); x < Math.min(W, (b[0] + b[2]) | 0); x++) { const tx = x + dx; if (tx < 0 || tx >= W) continue; const s = (y * W + x) * 4, t = (y * W + tx) * 4; o[t] = src[s]; o[t + 1] = src[s + 1]; o[t + 2] = src[s + 2]; } } return o; } },
  '暗い': { make: (d) => { const o = Uint8ClampedArray.from(d); for (let k = 0; k < o.length; k += 4) { o[k] *= 0.55; o[k + 1] *= 0.55; o[k + 2] *= 0.55; } return o; } },
  '揺れ': { shift: i => Math.round(24 * Math.sin(i / 20)), make: (d, i) => { const s = Math.round(24 * Math.sin(i / 20)), o = new Uint8ClampedArray(d.length); for (let y = 0; y < H; y++) for (let x = 0; x < W; x++) { const sx = x - s, t = (y * W + x) * 4; if (sx < 0 || sx >= W) { o[t + 3] = 255; continue; } const k = (y * W + sx) * 4; o[t] = d[k]; o[t + 1] = d[k + 1]; o[t + 2] = d[k + 2]; o[t + 3] = 255; } return o; } },
};

// 新しい目（--det=model.onnx）：every コマに 1 回見て、答えは lag コマあとに届く（ブラウザの Worker と同じ形）。目は eye2.js（feed がある目）
let DET = null; const EVERY = +(opt.every || 6), LAG = +(opt.lag || 4);
async function detInit() { if (!opt.det) return; const ort = require('onnxruntime-web'); ort.env.wasm.numThreads = 1; const e2 = require(path.join(__dirname, '..', 'eye2.js')); DET = { ort, e2, sess: await ort.InferenceSession.create(path.resolve(opt.det)), S: +(opt.size || 416) }; }
async function detect(data) {
  const { ort, e2, sess, S } = DET, lb = e2.letterbox(W, H, S), N = S * S, f = new Float32Array(3 * N).fill(114 / 255);
  for (let y = 0; y < lb.nh; y++) { const sy = Math.min(H - 1, (y + 0.5) / lb.s - 0.5), y0 = Math.max(0, Math.floor(sy)), y1 = Math.min(H - 1, y0 + 1), wy = Math.max(0, sy - y0);
    for (let x = 0; x < lb.nw; x++) { const sx = Math.min(W - 1, (x + 0.5) / lb.s - 0.5), x0 = Math.max(0, Math.floor(sx)), x1 = Math.min(W - 1, x0 + 1), wx = Math.max(0, sx - x0), o = (y + lb.py) * S + x + lb.px;
      for (let c = 0; c < 3; c++) { const a = data[(y0 * W + x0) * 4 + c], b = data[(y0 * W + x1) * 4 + c], cc = data[(y1 * W + x0) * 4 + c], d = data[(y1 * W + x1) * 4 + c]; f[c * N + o] = ((a * (1 - wx) + b * wx) * (1 - wy) + (cc * (1 - wx) + d * wx) * wy) / 255; } } }
  const out = await sess.run({ images: new ort.Tensor('float32', f, [1, 3, S, S]) }), o = out[sess.outputNames[0]];
  const dets = e2.decode(o.data, o.dims[2], lb, 0.3, 8); return { dets, tags: dets.map(b => e2.tagOf(data, W, H, b)) };
}
async function run(vName) {
  const v = variants[vName], eye = createEye(Object.assign({}, eyeCfg)), sh = i => (v.shift ? v.shift(i) : 0);
  const q = []; const sc = { me: { hit: 0, none: 0, miss: 0, sure: 0, n: 0, abs: 0, ghost: 0 }, opponent: { hit: 0, none: 0, miss: 0, sure: 0, n: 0, abs: 0, ghost: 0 } }, ms = [], bad = [], sheets = [];
  for (let i = 0; i < frames.length; i++) {
    const data = v.make(frames[i], i);
    if (DET) { while (q.length && q[0].at <= i) { const a = q.shift(); eye.feed(a.f, a.dets, a.tags); } if (i % EVERY === 0) { const r = await detect(data); q.push({ at: i + LAG, f: i + 1, dets: r.dets, tags: r.tags }); } }
    const t0 = process.hrtime.bigint();
    eye.step({ width: W, height: H, data }); ms.push(Number(process.hrtime.bigint() - t0) / 1e6);
    if (i === truth.brief.at) { const tb = truth.boxes[i] || {}; eye.brief({ actors: names.filter(n => tb[n]).map(n => ({ name: n, box: [tb[n][0] + sh(i), tb[n][1], tb[n][2], tb[n][3]] })), ignore: truth.brief.ignore, floor: truth.brief.floor }); }
    if (opt.sheet && sheetAt.has(i)) sheets.push({ i, data, eye: names.map(n => eye.byName(n)), gt: names.map(n => truth.boxes[i][n] && [truth.boxes[i][n][0] + sh(i), truth.boxes[i][n][1], truth.boxes[i][n][2], truth.boxes[i][n][3]]) });
    if (i <= truth.brief.at || !truth.boxes[i]) continue;
    for (const n of names) {
      const g = truth.boxes[i][n]; if (!g) { if (Object.keys(truth.boxes[i]).length || truth.absentOk) { sc[n].abs++; if (eye.byName(n)) sc[n].ghost++; } continue; } const gb = [g[0] + sh(i), g[1], g[2], g[3]], s = sc[n]; s.n++;
      const t = eye.byName(n);
      if (!t) { s.none++; continue; }
      const cy = t.bottom - t.h / 2;
      if (inBox(t.x, cy, gb, 8)) s.hit++; else { s.miss++; const sure = (t.conf || 0) >= 0.8; if (sure) s.sure++; if (bad.length < 6) bad.push(i + ' ' + n + '：目 ' + Math.round(t.x) + ',' + Math.round(cy) + '／正解 ' + Math.round(gb[0] + gb[2] / 2) + ',' + Math.round(gb[1] + gb[3] / 2) + (sure ? '（自信あり）' : '')); }
    }
  }
  if (opt.sheet && sheets.length) saveSheet(vName, sheets);
  const pt = s => s.n ? Math.round(s.hit / s.n * 100) : null, srt = ms.slice().sort((a, b) => a - b);
  return { name: vName, me: pt(sc.me), op: pt(sc.opponent), sc, p95: Math.round(srt[Math.floor(srt.length * 0.95)] * 10) / 10, bad };
}

// 確かめ用のシート（--sheet=<フォルダ>）：正解の枠（自分＝緑・相手＝水色）と目の枠（自分＝赤・相手＝紫）を 6 枚並べる
function saveSheet(vName, sh) {
  const cols = 3, rows = Math.ceil(sh.length / cols), o = new PNG({ width: W * cols, height: H * rows });
  sh.forEach((s, k) => { const ox = (k % cols) * W, oy = Math.floor(k / cols) * H;
    for (let y = 0; y < H; y++) for (let x = 0; x < W; x++) { const a = (y * W + x) * 4, b = ((oy + y) * W * cols + ox + x) * 4; o.data[b] = s.data[a]; o.data[b + 1] = s.data[a + 1]; o.data[b + 2] = s.data[a + 2]; o.data[b + 3] = 255; }
    const rect = (r, c) => { if (!r) return; const [x0, y0, w, h] = r.map(Math.round); for (let t = 0; t < 2; t++) { for (let x = x0; x <= x0 + w; x++) for (const y of [y0 + t, y0 + h - t]) put(x, y, c); for (let y = y0; y <= y0 + h; y++) for (const x of [x0 + t, x0 + w - t]) put(x, y, c); } };
    const put = (x, y, c) => { if (x < 0 || y < 0 || x >= W || y >= H) return; const b = ((oy + y) * W * cols + ox + x) * 4; o.data[b] = c[0]; o.data[b + 1] = c[1]; o.data[b + 2] = c[2]; };
    rect(s.gt[0], [0, 255, 0]); rect(s.gt[1], [0, 255, 255]);
    s.eye.forEach((t, j) => t && rect([t.x - t.w / 2, t.bottom - t.h, t.w, t.h], j ? [255, 0, 255] : [255, 0, 0]));
  });
  fs.mkdirSync(opt.sheet, { recursive: true }); fs.writeFileSync(path.join(opt.sheet, vName + '.png'), PNG.sync.write(o));
}
console.log('コマ ' + frames.length + '・正解の枠のあるコマ ' + labeled.length + '・説明 ' + truth.brief.at + ' コマ目');
const list = opt.only ? [opt.only] : Object.keys(variants);
(async () => { await detInit(); const rows = []; for (const n of list) rows.push(await run(n));
for (const r of rows) {
  const f = s => '当たり ' + s.hit + '・見えない ' + s.none + '・外れ ' + s.miss + '（自信あり ' + s.sure + '）／' + s.n + (s.abs ? '・いないのに見えると言った ' + s.ghost + '／' + s.abs : '');
  console.log('\n【' + r.name + '】自分 ' + r.me + ' 点・相手 ' + r.op + ' 点・目の時間 95% ' + r.p95 + ' ミリ秒');
  console.log('  自分：' + f(r.sc.me)); console.log('  相手：' + f(r.sc.opponent));
  for (const b of r.bad) console.log('  例 ' + b);
}
const all = rows.flatMap(r => [r.me, r.op]).filter(x => x !== null);
console.log('\n合計（平均）' + (all.length ? Math.round(all.reduce((a, b) => a + b, 0) / all.length) : '-') + ' 点');
})();
