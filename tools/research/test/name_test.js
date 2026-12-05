// 名前の試し v2（2026-12-01 夜）：合わせた目（eye2.js）が 2 人の名前（自分・相手）を取り違えないか・見失わないか・位置が飛ばないかを、2P の録画で数える
//   体の当たりの原因分け（body.js の eye:swap）は「相手が 5 コマ見えない＋似た大きさの物がいる」「相手が 1 コマで 60 ドット以上飛んだ」も含むので、別々に数える
// 正解は手で付けない：録画の始め（ラウンドの始め＝1P が左）の 2 人の色（名札）を覚え、各コマで「その色にいちばん近い枠」をその人とする
//   2 人の色が近い組み合わせ（リュウとケンなど・名札の違いが 0.25 未満）はこの物差しでは測れないので外す
// 目の答えは作業場にとってある新しい目の答え（det_<目>.json：3 コマに 1 回・元の絵の座標）を使う（目をもう一度動かさない）。答えは 1 コマ遅れて渡す
// 使い方：NODE_PATH=/home/claude/work/node_modules node tools/research/test/name_test.js <録画のフォルダ>… [--det=det_actor5.onnx.json] [--eyeopt='{"colW":3}'] [--sheet=<フォルダ>]
//   出るもの：録画ごとに「正しい・取り違え・どちらでもない」のコマ数と、取り違えが始まった回数（ok→取り違え）
// 2026-12-05：「誰か」まで答える目（actor7id）を同じ物差しで測る形を足した（目と体は変えない）
//   --byclass：名前を目の答えの種類（キャラ名）だけで付ける（色の目・名札・追いかけを使わない）。届いた答えに
//     その人の種類が無ければ「見えない」。自分＝始めに左にいた人の名前（id.json の枠から）。--names=RYU,KEN で自分・相手の名前を決めてもよい
//   --gt=id：正解を id.json（自動の正解：名前の表示＋色の名札。どの目の答えにも依らない）で数える。どの目でも同じコマを数える
//   --gt=truth：正解を手で付けた truth.json（rec2・rec3＝リュウ対ケン。色が近くて色の物差しでは測れない録画）で数える
const path = require('path'), fs = require('fs');
const { PNG } = require('pngjs');
const args = process.argv.slice(2), dirs = args.filter(a => !a.startsWith('--'));
const opt = Object.fromEntries(args.filter(a => a.startsWith('--')).map(a => { const i = a.indexOf('='); return i < 0 ? [a.slice(2), true] : [a.slice(2, i), a.slice(i + 1)]; }));
const E2M = require(path.join(__dirname, '..', 'eye2.js')), { tagOf, iou } = E2M, createEye2 = E2M.createEye2;
require(path.join(__dirname, '..', 'games', 'sf2-ryu.js'));
const tdist = (a, b) => { let s = 0; for (let i = 0; i < 64; i++) s += Math.abs(a[i] - b[i]); return s / 2; };
const LAG = +(opt.lag || 1);
function lifeFull(data, W) { // 自分（左）の体力の帯が満タンか（74 行目の 70〜230 が黄色）
  let y = 0, n = 0; for (let x = 70; x < 230; x++) { const k = (74 * W + x) * 4; n++; if (data[k] > 230 && data[k + 1] > 200 && data[k + 2] < 60) y++; } return y / n > 0.9;
}
const NAMES = ['RYU', 'E.HONDA', 'BLANKA', 'GUILE', 'KEN', 'CHUN LI', 'ZANGIEF', 'DHALSIM'];
function classEye(nameMe, nameOp) { // 目の答えの種類だけで 2 人の名前を付ける（eye2 と同じ口：feed・step・byName）
  const ci = { me: NAMES.indexOf(nameMe), opponent: NAMES.indexOf(nameOp) }, cur = { me: null, opponent: null };
  const o = { f: 0, feed(f, dets) { for (const n of ['me', 'opponent']) { let best = null; for (const b of dets) if (b[5] === ci[n] && (!best || b[4] > best[4])) best = b;
      cur[n] = best ? { x: best[0] + best[2] / 2, bottom: best[1] + best[3], w: best[2], h: best[3] } : null; } },
    step() { o.f++; }, byName: n => cur[n] };
  return o;
}
function runOne(dir) {
  const detF = path.join(dir, opt.det || 'det_actor5.onnx.json'); if (!fs.existsSync(detF)) return { dir, skip: '目の答えが無い' };
  const D = JSON.parse(fs.readFileSync(detF, 'utf8')), keys = Object.keys(D).map(Number).sort((a, b) => a - b);
  const files = fs.readdirSync(dir).filter(n => /^f\d+\.png$/.test(n)).sort(); if (!files.length) return { dir, skip: 'コマが無い' };
  const read = i => PNG.sync.read(fs.readFileSync(path.join(dir, files[i])));
  const big = k => (D[k] || []).filter(b => b[4] >= 0.3 && b[3] >= 60 && b[2] >= 28);
  // 1. 録画の始めで 2 人の色を覚える（はっきり離れた背の高い枠がちょうど 2 つ・左＝1P）
  let ref = null;
  for (const k of keys.slice(0, 40)) { const bs = big(k); if (bs.length !== 2 || iou(bs[0], bs[1]) > 0) continue; bs.sort((a, b) => a[0] - b[0]); if (bs[1][0] - (bs[0][0] + bs[0][2]) < 40) continue;
    const p = read(k); ref = { k, me: tagOf(p.data, p.width, p.height, bs[0]), op: tagOf(p.data, p.width, p.height, bs[1]) }; break; }
  if (!ref) return { dir, skip: '始めに 2 人が並ぶコマが無い' };
  let TJ = opt.gt === 'truth' ? JSON.parse(fs.readFileSync(path.join(dir, 'truth.json'), 'utf8')).boxes : null;
  const sep = tdist(ref.me, ref.op); if (sep < 0.25 && !TJ && opt.gt !== 'id') return { dir, skip: '2 人の色が近い（' + Math.round(sep * 100) + '）' };
  let nm = null; // --byclass・--gt=id の自分・相手の名前
  if (opt.byclass || opt.gt === 'id') {
    if (opt.names) nm = opt.names.split(',');
    else { const ij = path.join(dir, 'id.json'); if (!fs.existsSync(ij)) return { dir, skip: '名前（id.json）が無い' };
      const J = JSON.parse(fs.readFileSync(ij, 'utf8')), fk = Object.keys(J.frames).map(Number).sort((a, b) => Math.abs(a - ref.k) - Math.abs(b - ref.k))[0], bs0 = J.frames[fk], rb = big(ref.k).sort((a, b) => a[0] - b[0])[0];
      const m = bs0.slice().sort((a, b) => iou(b, rb) - iou(a, rb))[0][4]; nm = [m, J.names[0] === m ? J.names[1] : J.names[0]];
      if (opt.gt === 'id') { TJ = {}; for (const [k, v] of Object.entries(J.frames)) { const a = v.find(b => b[4] === nm[0]), c = v.find(b => b[4] === nm[1]); if (a && c) TJ[k] = { me: a.slice(0, 4), opponent: c.slice(0, 4) }; } } }
  }
  // 2. 目を動かす（色の目は毎コマ・新しい目の答えは 3 コマに 1 回・LAG コマ遅れ）
  const eyeCfg = Object.assign({}, (globalThis.SF2_RYU && globalThis.SF2_RYU.eye) || {}, opt.eyeopt ? JSON.parse(opt.eyeopt) : {});
  let curData = null, curW = 512;
  eyeCfg.autoOk = () => !!curData && lifeFull(curData, curW);
  const eye = opt.byclass ? classEye(nm[0], nm[1]) : createEye2(eyeCfg), q = [], mk = () => ({ ok: 0, swap: 0, other: 0, none: 0, events: 0, judged: 0 }), sc = { me: mk(), opponent: mk(), steps: 0, jumps: { me: 0, opponent: 0 }, lost5: { me: 0, opponent: 0 } }, sheets = [];
  const prev = {}, lastX = {}, unseen = { me: 0, opponent: 0 };
  const last = Math.min(files.length - 1, keys[keys.length - 1] + 3);
  for (let i = keys[0]; i <= last; i++) {
    const p = read(i); curData = p.data; curW = p.width;
    while (q.length && q[0].at <= i) { const a = q.shift(); eye.feed(a.f, a.dets, a.tags); }
    if (D[i]) { const dets = D[i].filter(b => b[4] >= 0.3).slice(0, 8); q.push({ at: i + LAG, f: eye.f + 1, dets, tags: dets.map(b => tagOf(p.data, p.width, p.height, b)) }); }
    eye.step({ width: p.width, height: p.height, data: p.data });
    if (i > ref.k) { sc.steps++; // 毎コマ：位置が 1 コマで 60 ドット以上飛んだ・5 コマ続けて見えない（体の原因分けと同じ決まり）
      for (const n of ['me', 'opponent']) { const t = eye.byName(n);
        if (t) { if (lastX[n] !== undefined && Math.abs(t.x - lastX[n]) > 60) sc.jumps[n]++; lastX[n] = t.x; if (unseen[n] >= 5) sc.lost5[n]++; unseen[n] = 0; } else { unseen[n]++; lastX[n] = undefined; } } }
    if (i <= ref.k || (TJ ? !TJ[i] : !D[i])) continue;
    // 3. 正解：名札が「その人」の色に近い枠（もう 1 人の色よりはっきり近い）。--gt=truth なら手で付けた枠
    const bs = TJ ? [] : big(i), gt = TJ ? { me: TJ[i].me, opponent: TJ[i].opponent } : {};
    for (const [n, r, o] of (TJ ? [] : [['me', ref.me, ref.op], ['opponent', ref.op, ref.me]])) {
      let best = null; for (const b of bs) { const t = tagOf(p.data, p.width, p.height, b), d = tdist(t, r), e = tdist(t, o); if (d < 0.45 && d < e - 0.1 && (!best || d < best[0])) best = [d, b]; }
      if (best) gt[n] = best[1]; }
    if (!gt.me || !gt.opponent || iou(gt.me, gt.opponent) > 0.3) continue;
    for (const n of ['me', 'opponent']) { const S = sc[n], mine = gt[n], theirs = gt[n === 'me' ? 'opponent' : 'me'], t = eye.byName(n); S.judged++;
      if (!t) { S.none++; prev[n] = null; continue; }
      const cx = t.x, cy = t.bottom - t.h / 2, inb = (b, m) => cx >= b[0] - m && cx <= b[0] + b[2] + m && cy >= b[1] - m && cy <= b[1] + b[3] + m;
      const r = inb(mine, 8) ? 'ok' : inb(theirs, 8) ? 'swap' : 'other'; S[r]++;
      if (r === 'swap' && prev[n] !== 'swap') { S.events++; if (opt.sheet && sheets.length < 6) sheets.push({ i, data: p.data, W: p.width, H: p.height, gt, eye: [eye.byName('me'), eye.byName('opponent')] }); }
      prev[n] = r; }
  }
  if (opt.sheet && sheets.length) saveSheet(path.basename(dir), sheets);
  return { dir, sep: Math.round(sep * 100), sc, nm };
}
function saveSheet(name, sh) { // 取り違えが始まったコマ：正解（自分＝緑・相手＝水色）と目（自分＝赤・相手＝紫）
  const W = sh[0].W, H = sh[0].H, cols = 3, rows = Math.ceil(sh.length / cols), o = new PNG({ width: W * cols, height: H * rows });
  sh.forEach((s, k) => { const ox = (k % cols) * W, oy = Math.floor(k / cols) * H;
    for (let y = 0; y < H; y++) for (let x = 0; x < W; x++) { const a = (y * W + x) * 4, b = ((oy + y) * W * cols + ox + x) * 4; o.data[b] = s.data[a]; o.data[b + 1] = s.data[a + 1]; o.data[b + 2] = s.data[a + 2]; o.data[b + 3] = 255; }
    const put = (x, y, c) => { if (x < 0 || y < 0 || x >= W || y >= H) return; const b = ((oy + y) * W * cols + ox + x) * 4; o.data[b] = c[0]; o.data[b + 1] = c[1]; o.data[b + 2] = c[2]; };
    const rect = (r, c) => { if (!r) return; const [x0, y0, w, h] = r.map(Math.round); for (let t = 0; t < 3; t++) { for (let x = x0; x <= x0 + w; x++) for (const y of [y0 + t, y0 + h - t]) put(x, y, c); for (let y = y0; y <= y0 + h; y++) for (const x of [x0 + t, x0 + w - t]) put(x, y, c); } };
    rect(s.gt.me, [0, 255, 0]); rect(s.gt.opponent, [0, 255, 255]);
    s.eye.forEach((t, j) => t && rect([t.x - t.w / 2 + 4, t.bottom - t.h + 4, t.w - 8, t.h - 8], j ? [255, 0, 255] : [255, 0, 0]));
  });
  fs.mkdirSync(opt.sheet, { recursive: true }); fs.writeFileSync(path.join(opt.sheet, name + '.png'), PNG.sync.write(o));
}
const add = (A, B) => { for (const k in B) { if (typeof B[k] === 'object') { A[k] = A[k] || {}; add(A[k], B[k]); } else A[k] = (A[k] || 0) + B[k]; } };
const show = (label, sc) => { const f = S => { const p = x => Math.round(100 * x / Math.max(1, S.judged)); return '正しい ' + p(S.ok) + '%・取り違え ' + p(S.swap) + '%（' + S.events + ' 回）・別の所 ' + p(S.other) + '%・見えない ' + p(S.none) + '%'; };
  const per = x => Math.round(1000 * x / Math.max(1, sc.steps));
  console.log(label + '\n  自分：' + f(sc.me) + '\n  相手：' + f(sc.opponent) + '\n  1000 コマあたり：位置が飛んだ 自分 ' + per(sc.jumps.me) + '・相手 ' + per(sc.jumps.opponent) + '／5 コマ以上見えなかった 自分 ' + per(sc.lost5.me) + '・相手 ' + per(sc.lost5.opponent)); };
const tot = {}; let used = 0;
for (const d of dirs) { const r = runOne(d);
  if (r.skip) { console.log(path.basename(d), '外す：' + r.skip); continue; }
  used++; add(tot, r.sc); show(path.basename(d) + '（色の違い ' + r.sep + '・測ったコマ ' + r.sc.me.judged + (r.nm ? '・自分 ' + r.nm[0] + '・相手 ' + r.nm[1] : '') + '）', r.sc); }
if (used) show('【合計】録画 ' + used + ' 本', tot);
