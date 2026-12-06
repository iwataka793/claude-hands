// 操作研究のテスト品：ストリートファイター II（カプコンタウン・SNES 版）の選手 v1（2026-11-29）
// 目：canvas（512×448）の画素だけ。体力ゲージ（黄色の数）・動いている列（コマの差）・リュウの白い道着
// 手：document への keydown / keyup（矢印・A=弱P・S=中P・Backspace=強P・Z=弱K・X=中K・C=強K・Enter）
// 作戦の板：SF.board。判断：SF.decide（Claude が止めずに差し替える）。記録：SF.log・SF.ev
(() => {
  if (window.SF && window.SF.stop) window.SF.stop();
  window.TEST_ARMED = false;
  const cv = document.getElementById('canvas'), cx = cv.getContext('2d', { willReadFrequently: true });
  // カプコンタウンの「キー変更」で W・A・S・D の割り当てにしたとき（2026-11-29 に確かめた。矢印の割り当てでは強パンチ＝Backspace でポーズになった）
  const KM = { U: ['w', 'KeyW', 87], D: ['s', 'KeyS', 83], L: ['a', 'KeyA', 65], R: ['d', 'KeyD', 68], LP: ['j', 'KeyJ', 74], MP: ['i', 'KeyI', 73], HP: ['u', 'KeyU', 85], LK: ['k', 'KeyK', 75], MK: ['l', 'KeyL', 76], HK: ['o', 'KeyO', 79], ST: ['x', 'KeyX', 88] };
  const held = {};
  const KEY = (n, down) => { if (!!held[n] === down) return; held[n] = down; const m = KM[n]; document.dispatchEvent(new KeyboardEvent(down ? 'keydown' : 'keyup', { key: m[0], code: m[1], keyCode: m[2], which: m[2], bubbles: true, cancelable: true })); };
  const SF = window.SF = {
    ver: 13, on: true, f: 0,
    board: { keepAway: 125, approachV: 0.6, tipMin: 120, pokeMin: 90, pokeMax: 170, walkP: 0.08, comboP: 0.15, throwMax: 50, fireMin: 150, aaRange: 150, close: 70, fireCool: 50, airRise: 70, blockMs: 300, motionThr: 60, autoNext: true, shadow: [33, 90, 49], shTol: 8, shY0: 370, shY1: 420, floor: 238, sigFloorY: 395, sigAir: 45 },
    me: null, op: null, life: [0, 0], log: [], ev: [], round: null, q: [], stLog: [],
  };
  // 手：コマ単位の入力の列（[コマ, キー, 押す/離す]）
  const now = () => SF.f;
  SF.seq = (steps) => { let t = now(); for (const [dt, keys, hold] of steps) { t += dt; for (const k of keys) { SF.q.push([t, k, true]); SF.q.push([t + (hold || 3), k, false]); } } SF.q.sort((a, b) => a[0] - b[0]); };
  const releaseAll = () => Object.keys(held).forEach(k => KEY(k, false));
  // 目
  const Y0 = 150, Y1 = 410, H = Y1 - Y0;
  let prevBand = null;
  // 体力：黄色の数。枠：黄色＋赤（減った分）がそろっていれば試合中
  function lifeOf(x0, x1) { const d = cx.getImageData(x0, 70, x1 - x0, 1).data; let y = 0, r = 0; for (let i = 0; i < d.length; i += 4) { if (d[i] > 190 && d[i + 1] > 160 && d[i + 2] < 90) y++; else if (d[i] > 150 && d[i + 1] < 110 && d[i + 2] < 90) r++; } return { y, bar: y + r >= 150 }; }
  function see() {
    const band = cx.getImageData(0, Y0, 512, H).data;
    const mot = new Float32Array(256), white = new Float32Array(256), low = new Int16Array(256).fill(-1), top = new Int16Array(256).fill(-1);
    let moving = 0;
    for (let cxI = 0; cxI < 256; cxI++) {
      const x = cxI * 2;
      for (let y = 0; y < H; y += 3) {
        const i = (y * 512 + x) * 4;
        if (band[i] > 200 && band[i + 1] > 200 && band[i + 2] > 190) white[cxI]++;
        if (prevBand) { const dv = Math.abs(band[i] - prevBand[i]) + Math.abs(band[i + 1] - prevBand[i + 1]) + Math.abs(band[i + 2] - prevBand[i + 2]); if (dv > SF.board.motionThr) { mot[cxI]++; if (top[cxI] < 0) top[cxI] = y; low[cxI] = y; } }
      }
      if (mot[cxI] > 0) moving++;
    }
    prevBand = band;
    return { mot, white, low, top, moving };
  }
  function shadows() {
    const b = SF.board, y0 = b.shY0, h = b.shY1 - b.shY0, d = cx.getImageData(0, y0, 512, h).data, cnt = new Float32Array(256);
    for (let c = 0; c < 256; c++) for (let y = 0; y < h; y += 2) { const i = (y * 512 + c * 2) * 4; if (Math.abs(d[i] - b.shadow[0]) <= b.shTol && Math.abs(d[i + 1] - b.shadow[1]) <= b.shTol && Math.abs(d[i + 2] - b.shadow[2]) <= b.shTol) cnt[c]++; }
    return humps(cnt, 1).filter(q => q.e - q.s >= 6).map(q => ({ x: Math.round(q.x * 2), w: (q.e - q.s) * 2, m: q.m }));
  }
  SF.shadows = shadows;
  // 影の色を見つける：足もとの帯で、床より暗く、幅 30〜130 のかたまり 1〜2 個にだけ出る色（面ごとに違う）
  function learnShadow() {
    const b = SF.board, y0 = b.shY0, h = b.shY1 - b.shY0, d = cx.getImageData(0, y0, 512, h).data, cols = new Map();
    let bsum = 0, bn = 0;
    for (let y = 0; y < h; y += 2) for (let x = 0; x < 512; x += 2) { const i = (y * 512 + x) * 4, k = (d[i] << 16) | (d[i + 1] << 8) | d[i + 2]; let c = cols.get(k); if (!c) { c = new Uint8Array(256); cols.set(k, c); } c[x >> 1] = 1; bsum += d[i] + d[i + 1] + d[i + 2]; bn++; }
    const avg = bsum / bn; let best = null;
    for (const [k, c] of cols) {
      const r = k >> 16, g = (k >> 8) & 255, bl = k & 255; if (r + g + bl > avg * 0.8) continue;
      const runs = []; let st = -1; for (let i = 0; i <= 256; i++) { const v = i < 256 && c[i]; if (v && st < 0) st = i; else if (!v && st >= 0) { if (i - st >= 3) runs.push([st, i]); st = -1; } }
      const big = runs.filter(q => (q[1] - q[0]) * 2 >= 30 && (q[1] - q[0]) * 2 <= 130), tot = runs.reduce((a, q) => a + q[1] - q[0], 0);
      if (big.length < 1 || big.length > 2 || tot > 140) continue;
      const score = big.reduce((a, q) => a + q[1] - q[0], 0) * (big.length === 2 ? 2 : 1);
      if (!best || score > best.score) best = { score, rgb: [r, g, bl], n: big.length };
    }
    if (best) { const old = b.shadow; b.shadow = best.rgb; if (shadows().length === 2) { SF.known = (SF.known || []).filter(c => c.join() !== best.rgb.join()).concat([best.rgb]); SF.learned = (SF.learned || []).concat([[SF.f, best.rgb.join(',')]]).slice(-10); } else { b.shadow = old; best = null; } }
    return best;
  }
  SF.learnShadow = learnShadow;
  // 影が取れないときの目：リュウ＝足もとの帯（y 330〜390）の白い道着、相手＝同じ帯で動いている列（リュウから離れた一番大きいかたまり）
  function bodyEye(s) {
    const d = cx.getImageData(0, 330, 512, 60).data, wcol = new Float32Array(256);
    for (let c = 0; c < 256; c++) for (let y = 0; y < 60; y += 3) { const i = (y * 512 + c * 2) * 4; if (d[i] > 200 && d[i + 1] > 200 && d[i + 2] > 190 && Math.abs(d[i] - d[i + 2]) < 40) wcol[c]++; }
    const wh = humps(wcol, 2).filter(q => (q.e - q.s) * 2 >= 16).sort((a, b) => b.m - a.m);
    if (!wh.length) return false;
    const me = Math.round(wh[0].x * 2);
    const m2 = new Float32Array(256); for (let c = 0; c < 256; c++) { let n = 0; for (let y = 180; y < 240; y += 3) if (s.low[c] >= y || s.top[c] >= 0 && s.top[c] <= y && s.low[c] >= y) n++; m2[c] = Math.abs(c * 2 - me) > 40 ? s.mot[c] : 0; }
    const hs = humps(m2, 2).sort((a, b) => b.m - a.m);
    if (!hs.length) return false;
    const h = hs[0]; let lo = -1, tp = H; for (let i = h.s; i < h.e; i++) { if (s.low[i] > lo) lo = s.low[i]; if (s.top[i] >= 0 && s.top[i] < tp) tp = s.top[i]; }
    SF.me = me; SF.op = { x: Math.round(h.x * 2), low: lo, top: tp, f: SF.f, w: (h.e - h.s) * 2, body: true };
    return true;
  }
  // 相手のしるしの色：ラウンドの始め（リュウ左 x≈155・相手右 x≈330）に、相手の場所にだけ出る色を覚える
  const qk = (d, i) => ((d[i] >> 3) << 10) | ((d[i + 1] >> 3) << 5) | (d[i + 2] >> 3);
  function learnSig() {
    const d = cx.getImageData(0, 200, 512, 196).data, cnt = (x0, x1) => { const m = new Map(); for (let y = 0; y < 196; y += 2) for (let x = x0; x < x1; x += 2) { const k = qk(d, (y * 512 + x) * 4); m.set(k, (m.get(k) || 0) + 1); } return m; };
    const op = cnt(285, 380), me = cnt(110, 205), bg1 = cnt(0, 80), bg2 = cnt(440, 512), mid = cnt(215, 275);
    const sig = [...op].filter(([k, n]) => n >= 6 && !me.has(k) && !bg1.has(k) && !bg2.has(k) && (mid.get(k) || 0) < n / 4).sort((a, b) => b[1] - a[1]).slice(0, 10).map(a => a[0]);
    if (sig.length >= 2) { SF.sig = new Set(sig); SF.sigAt = SF.f; const e = sigEye(); SF.sigBase = e ? e.lowY : null; }
    return sig.length;
  }
  SF.learnSig = learnSig;
  function sigEye() {
    if (!SF.sig) return null;
    const y0 = 160, h = 240, d = cx.getImageData(0, y0, 512, h).data, col = new Float32Array(256), low = new Int16Array(256).fill(-1), top = new Int16Array(256).fill(-1);
    for (let c = 0; c < 256; c++) for (let y = 0; y < h; y += 2) { if (SF.sig.has(qk(d, (y * 512 + c * 2) * 4))) { col[c]++; if (top[c] < 0) top[c] = y + y0; low[c] = y + y0; } }
    const hs = humps(col, 1).filter(q => q.m >= 6).sort((a, b) => b.m - a.m);
    if (!hs.length) return null;
    const q = hs[0]; let lo = -1, tp = 999; for (let i = q.s; i < q.e; i++) { if (low[i] > lo) lo = low[i]; if (top[i] >= 0 && top[i] < tp) tp = top[i]; }
    return { x: Math.round(q.x * 2), lowY: lo, topY: tp, m: q.m };
  }
  SF.sigEye = sigEye;
  function humps(arr, thr) { const out = []; let s = -1, sum = 0, mass = 0; for (let i = 0; i <= 256; i++) { const v = i < 256 ? arr[i] : 0; if (v >= thr) { if (s < 0) { s = i; sum = 0; mass = 0; } sum += v * i; mass += v; } else if (s >= 0) { if (i - s >= 3) out.push({ s, e: i, x: sum / mass, m: mass }); s = -1; } } return out; }
  let lastFire = -999, sample = 0;
  function frame() {
    if (!SF.on) return;
    SF.f++;
    while (SF.q.length && SF.q[0][0] <= SF.f) { const [, k, d] = SF.q.shift(); KEY(k, d); }
    SF.q.sort((a, b) => a[0] - b[0]);
    const A = lifeOf(64, 240), B2 = lifeOf(272, 448), fight = A.bar && B2.bar;
    const l1 = fight ? A.y : -1, l2 = fight ? B2.y : -1;
    SF.life = [l1, l2]; SF.fight = fight;
    if (SF.f % 2 === 0) {
      const s = see();
      // 影（足もとの決まった色）で 2 人の位置。動き（コマの差）で相手が跳んでいるか
      let sh = shadows();
      if (sh.length !== 2 && SF.known) for (const c of SF.known) { const old = SF.board.shadow; SF.board.shadow = c; const t = shadows(); if (t.length === 2) { sh = t; break; } SF.board.shadow = old; }
      if (sh.length === 1 && sh[0].w > 100) { const q = sh[0], a1 = { x: q.x - q.w / 4 | 0, w: q.w / 2 }, a2 = { x: q.x + q.w / 4 | 0, w: q.w / 2 }; sh = [a1, a2]; }
      if (fight && SF.needSig && l1 >= 170 && l2 >= 170) { if (learnSig() >= 2) SF.needSig = false; }
      // 外の目（SF.extEye があるとき。名前の付いた枠で 2 人の位置を返す：sf2live.js）。無いときは今までどおり
      const ex = fight && SF.extEye ? SF.extEye() : null;
      const se = fight && !ex ? sigEye() : null;
      if (ex) { if (ex.me !== null && ex.op) { SF.me = ex.me; SF.op = ex.op; } }
      else if (se) {
        // リュウ：影があれば相手から遠い方、無ければ白い道着
        let me = null;
        if (sh.length >= 2) { sh.sort((a, b) => Math.abs(b.x - se.x) - Math.abs(a.x - se.x)); me = sh[0].x; }
        else if (bodyEye(s)) me = SF.me;
        if (me !== null) { SF.me = me; SF.op = { x: se.x, low: (SF.sigBase != null && se.lowY < SF.sigBase - SF.board.sigAir) ? 0 : SF.board.floor, top: se.topY, f: SF.f, sig: true, lowY: se.lowY }; }
      } else if (sh.length >= 2) {
        sh.sort((a, b) => a.x - b.x);
        let a = sh[0], c = sh[sh.length - 1];
        if (SF.me !== null && Math.abs(c.x - SF.me) < Math.abs(a.x - SF.me)) [a, c] = [c, a];
        SF.me = a.x;
        let lo = -1, tp = H; for (let i = Math.max(0, (c.x >> 1) - 20); i < Math.min(256, (c.x >> 1) + 20); i++) { if (s.low[i] > lo) lo = s.low[i]; if (s.top[i] >= 0 && s.top[i] < tp) tp = s.top[i]; }
        SF.op = { x: c.x, low: lo, top: tp, f: SF.f, w: c.w };
      } else if (fight && bodyEye(s)) {
      } else if (fight && l1 >= 170 && l2 >= 170 && SF.f - (SF.lastLearn || 0) > 20) { SF.lastLearn = SF.f; learnShadow(); }
      if (SF.me !== null && SF.op && SF.f - SF.op.f < 10 && SF.q.length === 0 && fight && l1 > 0) { // 相手の帯が 0 に見えても動き続ける（残りがわずかだと黄色が 1 ドットも残らず 0 と読める。12-06 夜：48 回のうち 4 回、倒したと思って止まり、そのまま負けた）
        const a = SF.decide({ me: SF.me, op: SF.op, dist: Math.abs(SF.op.x - SF.me), right: SF.op.x > SF.me, life: SF.life, f: SF.f, lastFire }, SF.board);
        if (a) { SF.act(a, SF.op.x > SF.me); if (a === 'fire' || a === 'pokefire') lastFire = SF.f; SF.ev.push([SF.f, a, Math.abs(SF.op.x - SF.me), SF.op.low, l1, l2]); if (SF.ev.length > 300) SF.ev.shift(); }
      }
    }
    // 1 本の記録：どちらかの体力が 0 になったら
    if (!SF.round && l1 > 0 && l2 > 0 && l1 + l2 > 300) { SF.round = { f0: SF.f, acts: {} }; SF.needSig = true; }
    // 1 本の終わり：自分が 0 ならすぐ負け。相手の 0 は 300 コマ（5 秒）続いて自分が残っていれば勝ち（わずかに残っているだけのことがあるので）
    SF.opZero = l2 === 0 ? (SF.opZero || 0) + 1 : 0;
    if (SF.round && (l1 === 0 || (SF.opZero >= 300 && l1 > 0))) { SF.round.win = l1 > 0; SF.round.me = l1; SF.round.op = l2; SF.round.sec = Math.round((SF.f - SF.round.f0) / 60); SF.round.acts = SF.ev.filter(e => e[0] >= SF.round.f0).reduce((o, e) => (o[e[1]] = (o[e[1]] || 0) + 1, o), {}); SF.log.push(SF.round); SF.round = null; releaseAll(); SF.q = []; }
    // 次へ進む（2026-12-06 夜に直した）：前は試合の外で 2 秒ごとに ST と LP を交互に押していて、ボーナスの面（体力の帯が無い）では ST が一時停止を入れたり切ったりした。
    //   いまは試合の外では LP だけ。ST（スタート・一時停止）は、画面の真ん中が 1 秒以上まったく動かないとき（一時停止・待ちの画面）と、試合の外が 30 秒続いたときだけ
    if (SF.f % 4 === 0) { const d = cx.getImageData(0, 100, 512, 300).data; let h = 0; for (let i = 0; i < d.length; i += 40) h = (h * 31 + d[i] + d[i + 1]) | 0; SF.frozen = h === SF.lastHash ? (SF.frozen || 0) + 4 : 0; SF.lastHash = h; }
    if (!fight) SF.idle = (SF.idle || 0) + 1; else SF.idle = 0;
    if (SF.board.autoNext) {
      const stuck = SF.frozen >= 60, long = SF.idle >= 1800 && SF.idle % 600 === 0;
      if ((stuck || long) && SF.f - (SF.lastSt || -999) > 120) { SF.tap('ST'); SF.lastSt = SF.f; SF.stLog.push([SF.f, stuck ? 'frozen' : 'long', fight]); if (SF.stLog.length > 200) SF.stLog.shift(); }
      else if (!fight && SF.idle % 120 === 0) SF.tap('LP');
    }
    requestAnimationFrame(frame);
  }
  // 技（right=相手が右）
  SF.act = (a, right) => {
    const F = right ? 'R' : 'L', B = right ? 'L' : 'R';
    if (a === 'fire') SF.seq([[0, ['D'], 4], [3, ['D', F], 4], [3, [F], 4], [1, ['MP'], 4]]); // 波動拳 ↓↘→＋P
    else if (a === 'dp') SF.seq([[0, [F], 3], [3, ['D'], 4], [3, ['D', F], 4], [1, ['LP'], 4]]); // 昇龍拳（弱：対空向き） →↓↘＋P
    else if (a === 'sweep') SF.seq([[0, ['D', 'HK'], 5]]);
    else if (a === 'poke') SF.seq([[0, ['D', 'MK'], 5]]); // しゃがみ中K
    else if (a === 'pokefire') SF.seq([[0, ['D', 'MK'], 5], [5, ['D', F], 3], [3, [F], 3], [1, ['MP'], 4]]); // しゃがみ中K→波動拳
    else if (a === 'jabsweep') SF.seq([[0, ['D', 'LP'], 4], [10, ['D', 'HK'], 5]]); // しゃがみ弱P→足払い
    else if (a === 'throw') SF.seq([[0, [F], 6], [2, ['HP'], 4]]); // 投げ（近くで前＋強P）
    else if (a === 'dpm') SF.seq([[0, [F], 3], [3, ['D'], 4], [3, ['D', F], 4], [1, ['MP'], 4]]); // 中昇龍拳
    else if (a === 'block') SF.seq([[0, ['D', B], 18]]);
    else if (a === 'walk') SF.seq([[0, [F], 10]]);
    else if (a === 'back') SF.seq([[0, [B], 10]]);
  };
  // 判断 v9（2026-11-29）：調べた立ち回り（近づく相手に置く・止まった相手に先端・下がる相手は追う・近くで止まれば投げ）と、
  // 記録で決めた数字（中昇龍は空振りで受けた 6.0／回 → 跳んだと見る高さを 70 に・中K→波動は受けた 2.1 → 減らす）
  SF.hist2 = [];
  SF.decide = (s, b) => {
    const H = SF.hist2; H.push([s.f, s.op.x, s.dist]); while (H.length && s.f - H[0][0] > 20) H.shift();
    const v = H.length > 2 ? (H[0][2] - s.dist) / (s.f - H[0][0]) : 0; // 正＝近づいてくる
    const air = s.op.low >= 0 && s.op.low < b.floor - b.airRise;
    const r = Math.random();
    if (air) return s.dist < b.aaRange ? 'dpm' : (s.dist < b.fireMin ? 'block' : null);
    if (s.dist < b.throwMax) return Math.abs(v) < 0.3 ? (r < 0.6 ? 'throw' : 'jabsweep') : (r < 0.5 ? 'jabsweep' : 'block');
    if (s.dist < b.close) return r < 0.5 ? 'sweep' : 'block';
    if (s.dist <= b.pokeMax + 20 && v > b.approachV) return 'poke';
    if (s.dist >= b.tipMin && s.dist <= b.pokeMax) return r < b.comboP ? 'pokefire' : (r < 0.75 ? 'poke' : 'block');
    if (s.dist >= b.pokeMin && s.dist < b.tipMin) return r < 0.5 ? 'back' : 'block';
    if (s.dist >= b.fireMin && v < -b.approachV) return s.f - s.lastFire > b.fireCool ? 'fire' : 'walk';
    if (s.dist >= b.fireMin && s.f - s.lastFire > b.fireCool) return r < 0.2 ? 'walk' : 'fire';
    if (s.dist > b.pokeMax) return r < 0.3 ? 'walk' : 'block';
    return 'block';
  };
  // 近すぎる間合い（keepAway 未満）では下がる（ザンギエフ戦で決めた。中昇龍は別）
  { const base = SF.decide; SF.decide = (s, b) => { const a = base(s, b); if (b.keepAway && s.dist < b.keepAway && a !== 'dpm') { const r = Math.random(); return r < 0.6 ? 'back' : (r < 0.8 ? 'poke' : 'block'); } return a; }; }
  // 技ごとの「出した直後に与えた・受けた」（1 回あたり）。Claude が作戦を直すときに読む
  SF.perAct = (fromF) => { const E = SF.ev.filter(e => e[0] >= (fromF || 0)), st = {}; for (let i = 0; i < E.length - 1; i++) { const a = E[i], c = E[i + 1]; if (c[0] - a[0] > 120 || a[4] < 0 || c[4] < 0) continue; const q = st[a[1]] || (st[a[1]] = { n: 0, g: 0, t: 0 }); q.n++; q.g += Math.max(0, a[5] - c[5]); q.t += Math.max(0, a[4] - c[4]); } const o = {}; for (const k in st) o[k] = [st[k].n, Math.round(st[k].g / st[k].n * 10) / 10, Math.round(st[k].t / st[k].n * 10) / 10]; return o; };
  SF.stop = () => { SF.on = false; releaseAll(); };
  SF.stats = () => ({ rounds: SF.log.length, wins: SF.log.filter(r => r.win).length, log: SF.log.slice(-6), me: SF.me, op: SF.op, life: SF.life });
  SF.tap = (n, ms = 120) => { KEY(n, true); setTimeout(() => KEY(n, false), ms); };
  requestAnimationFrame(frame);
  return 'sf2 player v1';
})();
