// 合わせた目 v1（2026-12-01）：色の目（eye.js）＋新しい目（人を見つける小さい AI・遅れて届く）
// 人（me・opponent）の枠：新しい目の答え（f コマ目の枠）を、名札（色の割合 64 色）と「人は瞬間移動しない」で追い、
//   答えが届かないあいだは前の動きでのばす（体の速い道）。答えは数コマ遅れて届く前提（feed(f, dets) の f は見たコマ）
// 体力の帯・飛び道具（名前の無い小さい物）：今までどおり色の目（毎コマ）
// 使い方は eye.js と同じ（step・brief・byName・find・bar・predict・name）。足したもの：feed・tagOf・decode・letterbox
// 追い方は作業場の試作（vision/neweye.py）と同じ決まり：門＝0.6×幅＋12×間（見失い中は広げる）・名札の重み 2・重なった枠では名札を覚え直さない・
//   見失った人は名札が 1 つだけはっきり合う枠から拾い直す・説明のときの名札 tag0 で「誰か」を決める（idg。本物のリュウとケンで同じ人 0.35 以下・違う人 0.38 以上）
(function (root) {
  const base = root.createEye || (typeof require === 'function' ? require('./eye.js').createEye : null);
  const NAMES = ['me', 'opponent'];
  function tagOf(data, W, H, b) { // 名札：枠の中の色の割合（各色を 4 段に＝64 色）
    const h = new Float64Array(64); let n = 0;
    const x0 = Math.max(0, Math.floor(b[0])), y0 = Math.max(0, Math.floor(b[1])), x1 = Math.min(W, Math.floor(b[0] + b[2])), y1 = Math.min(H, Math.floor(b[1] + b[3]));
    for (let y = y0; y < y1; y++) for (let x = x0; x < x1; x++) { const k = (y * W + x) * 4; h[(data[k] >> 6) * 16 + (data[k + 1] >> 6) * 4 + (data[k + 2] >> 6)]++; n++; }
    if (n) for (let i = 0; i < 64; i++) h[i] /= n;
    return h;
  }
  const tdist = (a, b) => { let s = 0; for (let i = 0; i < 64; i++) s += Math.abs(a[i] - b[i]); return s / 2; }; // 0（同じ色）〜1（違う色）
  const iou = (a, b) => { const ix = Math.max(0, Math.min(a[0] + a[2], b[0] + b[2]) - Math.max(a[0], b[0])), iy = Math.max(0, Math.min(a[1] + a[3], b[1] + b[3]) - Math.max(a[1], b[1])), i = ix * iy; return i / (a[2] * a[3] + b[2] * b[3] - i + 1e-9); };
  // 新しい目の入り口の形：灰色で囲って S×S に縮める（学習と同じ）
  function letterbox(W, H, S) { const s = Math.min(S / W, S / H), nw = Math.round(W * s), nh = Math.round(H * s); return { s, nw, nh, px: (S - nw) >> 1, py: (S - nh) >> 1, S }; }
  // 新しい目の答え [1,5,N]（真ん中x・真ん中y・幅・高さ・確かさ）を、元の絵の枠 [x,y,w,h,conf] に直す（重なりは 0.5 で 1 つに）
  function decode(arr, N, lb, minConf, maxN) {
    const c = [];
    for (let i = 0; i < N; i++) { const sc = arr[4 * N + i]; if (sc > (minConf || 0.3)) c.push([arr[i], arr[N + i], arr[2 * N + i], arr[3 * N + i], sc]); }
    c.sort((x, y) => y[4] - x[4]); const k = [];
    for (const b of c) { const q = [b[0] - b[2] / 2, b[1] - b[3] / 2, b[2], b[3]]; if (k.every(z => iou(q, z) < 0.5)) k.push(q.concat([b[4]])); if (k.length >= (maxN || 8)) break; }
    return k.map(b => [(b[0] - lb.px) / lb.s, (b[1] - lb.py) / lb.s, b[2] / lb.s, b[3] / lb.s, b[4]]);
  }
  function createEye2(opt) {
    const o = Object.assign({ stillN: 4, stillIou: 0.9, stillTag: 0.02, mix: true, idg: 0.42, colW: 2.0, gateK: 0.6, gateStep: 12, minVis: 0.5, airPx: 24, floor: null, autoMin: 60, mixLag: 30, needAgree: false, zoneTtl: 600, zoneTag: 0.1, supV: 3 }, opt || {});
    const E = base(o.color || {});
    const E2 = { base: E, map: null, tr: {}, lastFeed: null, nFeed: 0, f: 0, img: null, dets: null };
    let floorY = o.floor;
    function est(s, f) { const d = f - s.f; return [s.b[0] + s.v[0] * d, s.b[1] + s.v[1] * d, s.b[2], s.b[3]]; }
    function asTrack(n, s, f) { // 体から見た物の形（eye.js の物と同じ名前の値）
      const b = est(s, f), bottom = b[1] + b[3];
      s.base = s.base === undefined ? bottom : Math.max(bottom, s.base - 0.05); // 足もとのいつもの高さ（いちばん下。ゆっくり戻す）
      const fl = floorY !== null && floorY !== undefined ? Math.min(floorY, s.base) : s.base, air = bottom < fl - o.airPx;
      return { id: n, name: n, x: b[0] + b[2] / 2, y: b[1] + b[3] / 2, w: b[2], h: b[3], bottom, vx: s.v[0], vy: s.v[1], air, conf: Math.round(s.conf * 100) / 100, taught: true, age: f - s.born, seenF: s.f, lag: f - s.f, size: b[2] * b[3] };
    }
    // f コマ目の答え。dets = [[x,y,w,h,conf], ...]（元の絵の座標）・tags = 枠ごとの名札（tagOf。見たコマの絵で作る）
    E2.feed = (f, dets, tags) => {
      E2.dets = { f, dets, tags }; E2.nFeed++;
      // 置物：前の答えとほぼ同じ場所・同じ色のまま still コマ以上続く枠は人ではない（ただし全部が止まっている＝ゲームが止まったときは外さない）
      // 追っている人の今の場所に重なる枠は置物にしない（じっとしゃがんでいる人を置物と間違えない。12-01 本物で見つけた）
      const onPerson = dets.map(q => Object.values(E2.tr).some(s => s.conf >= o.minVis && iou(est(s, f), q) > 0.5));
      const prev = E2.prevDets || [], still = dets.map((q, j) => { if (onPerson[j]) return 0; let k = 0; for (const p of prev) if (iou(p.b, q) > o.stillIou && tdist(p.tag, tags[j]) < o.stillTag) k = Math.max(k, p.still + 1); return k; });
      E2.prevDets = dets.map((q, j) => ({ b: q, tag: tags[j], still: still[j] }));
      // 一度置物と分かった場所は覚えておく（人が前を通って止まっていない回が混じっても、同じ場所・同じ色なら置物のまま）
      E2.zones = (E2.zones || []).filter(z => f - z.seen < o.zoneTtl);
      dets.forEach((q, j) => { if (still[j] >= o.stillN && !E2.zones.some(z => iou(z.b, q) > 0.7)) E2.zones.push({ b: q, tag: tags[j], seen: f }); });
      const inZone = j => !onPerson[j] && E2.zones.some(z => { const hit = iou(z.b, dets[j]) > 0.7 && tdist(z.tag, tags[j]) < o.zoneTag; if (hit) z.seen = f; return hit; });
      E2.dets.kept = dets; if (o.stillN && dets.length && dets.some((q, j) => still[j] < o.stillN && !inZone(j))) { const keep = dets.map((q, j) => still[j] < o.stillN && !inZone(j)); E2.statues = dets.filter((q, j) => !keep[j]); dets = dets.filter((q, j) => keep[j]); tags = tags.filter((t, j) => keep[j]); E2.dets.kept = dets; } else E2.statues = [];
      // ラウンドの始め（o.autoOk が偽→真になったとき。ストII は体力の帯が 2 本とも満タンになったとき）は、名前を付け直す（相手が替わる・位置が戻る）
      const ok = o.autoOk ? !!o.autoOk(E2) : false; if (ok && !E2.prevOk) E2.needAuto = true; E2.prevOk = ok;
      const trs = Object.values(E2.tr); if (trs.length && trs.every(s => s.conf < o.minVis)) E2.needAuto = true; // 2 人とも見失った（試合の合間・コンティニュー）：次に始まったら付け直す
      if (E2.needAuto && ok && E2.auto(f, dets, tags)) { E2.needAuto = false; return; }
      const tr = E2.tr; if (!Object.keys(tr).length) { E2.auto(f, dets, tags); return; }
      const gap = E2.lastFeed === null ? 1 : Math.max(1, f - E2.lastFeed); E2.lastFeed = f;
      for (const n in tr) { const s = tr[n], b = est(s, f); s.b = b; s.f = f; } // 前の動きで f コマ目までのばす
      if (!dets.length) { for (const n in tr) { const s = tr[n]; s.conf *= 0.7; s.v = [s.v[0] * 0.8, s.v[1] * 0.8]; } return; }
      const cand = [];
      for (const n in tr) { const s = tr[n];
        for (let j = 0; j < dets.length; j++) { const q = dets[j];
          const px = Math.hypot(s.b[0] + s.b[2] / 2 - q[0] - q[2] / 2, s.b[1] + s.b[3] / 2 - q[1] - q[3] / 2), W0 = Math.max(s.b[2], 40);
          if (px > o.gateK * W0 + o.gateStep * gap * (1 + (1 - s.conf))) continue; // 人は瞬間移動しない（見失い中は少し広げる）
          const own = tdist(tags[j], s.tag0); let oth = 9; for (const k in tr) if (k !== n) oth = Math.min(oth, tdist(tags[j], tr[k].tag0));
          if (o.idg && (own > o.idg || own > oth + 0.05)) continue; // 名札が合わない（別の人の方に似ている）
          cand.push([px / W0 + o.colW * tdist(tags[j], s.tag), n, j]); } }
      cand.sort((a, b) => a[0] - b[0]); const usedN = new Set(), usedJ = new Set();
      for (const [, n, j] of cand) {
        if (usedN.has(n) || usedJ.has(j)) continue; usedN.add(n); usedJ.add(j);
        const s = tr[n], q = dets[j], prev = s.prevB || s.b, pf = s.prevF === undefined ? f - gap : s.prevF;
        const dt = Math.max(1, f - pf); s.v = [0.6 * s.v[0] + 0.4 * (q[0] - prev[0]) / dt, 0.6 * s.v[1] + 0.4 * (q[1] - prev[1]) / dt];
        s.b = q.slice(0, 4); s.prevB = s.b; s.prevF = f; s.conf = Math.min(1, s.conf + 0.25);
        let over = false; for (const k in tr) if (k !== n && iou(q, tr[k].b) > 0.1) over = true;
        if (!over) for (let i = 0; i < 64; i++) s.tag[i] = 0.9 * s.tag[i] + 0.1 * tags[j][i]; // 重なった枠では名札を覚え直さない
      }
      for (const n in tr) { const s = tr[n]; if (usedN.has(n) || s.conf >= o.minVis) continue; // 見失った人：名札が 1 つだけはっきり合う枠から拾い直す
        const cs = []; for (let j = 0; j < dets.length; j++) if (!usedJ.has(j)) cs.push([tdist(tags[j], s.tag0), j]); cs.sort((a, b) => a[0] - b[0]);
        const best = cs[0]; if (!best) continue; let other = 9; for (const k in tr) if (k !== n) other = Math.min(other, tdist(tags[best[1]], tr[k].tag0));
        if (best[0] < 0.35 && (cs.length === 1 || cs[1][0] - best[0] > 0.15) && other - best[0] > 0.1) { usedN.add(n); usedJ.add(best[1]); s.b = dets[best[1]].slice(0, 4); s.prevB = s.b; s.prevF = f; s.v = [0, 0]; s.conf = 0.6; } }
      for (const n in tr) { if (usedN.has(n)) continue; const s = tr[n]; const over = dets.some(q => iou(s.b, q) > 0.2); s.conf *= over ? 0.97 : 0.7; s.v = [s.v[0] * 0.8, s.v[1] * 0.8]; }
    };
    function start(f, list) { // list = [[name, box, tag]]
      E2.tr = {}; for (const [n, b, t] of list) E2.tr[n] = { b: b.slice(0, 4), v: [0, 0], conf: 1, tag: Float64Array.from(t), tag0: Float64Array.from(t), f, born: f, prevB: b.slice(0, 4), prevF: f };
      E2.lastFeed = f;
    }
    // 名前の付け方（説明が無いとき）：背の高い枠がちょうど 2 つのコマで、左＝自分・右＝相手（ストII はラウンドの始めに 1P が左）。o.autoOk(E2) で場面を絞れる
    E2.auto = (f, dets, tags) => {
      if (o.noAuto) return false; const big = dets.map((d, j) => [d, j]).filter(([d]) => d[3] >= o.autoMin);
      if (big.length !== 2 || (o.autoOk && !o.autoOk(E2)) || iou(big[0][0], big[1][0]) > 0.05) return false; big.sort((a, b) => a[0][0] - b[0][0]);
      start(f, [['me', big[0][0], tags[big[0][1]]], ['opponent', big[1][0], tags[big[1][1]]]]); E2.autoF = f; return true;
    };
    E2.step = img => {
      E2.f++; E2.img = img; const m = E.step(img);
      const tracks = m.tracks.filter(t => !NAMES.includes(t.name)), hidden = (m.hidden || []).filter(t => !NAMES.includes(t.name));
      for (const n in E2.tr) { let t = asTrack(n, E2.tr[n], E2.f);
        // 色の目の同じ名前の物が、新しい目の見積もりの近くにいれば、そちらを使う（毎コマ見ているので細かい動きに強い）。離れていれば新しい目を信じ、色の目をそこへ戻す
        const c = o.mix ? m.tracks.find(u => u.name === n) : null;
        if (c) { // 色の目の物が、新しい目の最新の答えのどれかの近く（遅れの間に動ける分を足す）にいれば「人の上にいる」＝色の目を使う
          const L = E2.dets ? E2.f - E2.dets.f : 99, live = E2.dets ? E2.dets.kept : [];
          const sup = live.some(q => Math.abs(q[0] + q[2] / 2 - c.x) < 0.5 * q[2] + o.supV * L && Math.abs(q[1] + q[3] / 2 - (c.bottom - c.h / 2)) < 0.5 * q[3] + o.supV * L);
          const agree = Math.abs(c.x - t.x) < Math.max(0.6 * t.w, 30);
          if (sup && (agree || t.conf < o.minVis || !o.needAgree) && L <= o.mixLag) t = Object.assign({}, c, { id: n, conf: Math.max(t.conf, c.conf || 0), taught: true, lag: t.lag, src: 'color' });
          else if (t.conf >= o.minVis) { c.x = t.x; c.bottom = t.bottom; c.vx = t.vx; c.vy = t.vy; } }
        (t.conf >= o.minVis ? tracks : hidden).push(t); }
      E2.map = Object.assign({}, m, { tracks, hidden, f: E2.f });
      return E2.map;
    };
    E2.brief = b => {
      const r = E.brief(o.mix ? b : Object.assign({}, b, { actors: [] }));
      if (b.floor !== undefined) floorY = b.floor;
      const img = E2.img, acts = (b.actors || []).filter(a => a.box && NAMES.includes(a.name));
      if (img && acts.length) start(E2.f, acts.map(a => [a.name, a.box, tagOf(img.data, img.width, img.height, a.box)]));
      return r + '・人 ' + acts.length;
    };
    E2.byName = n => (E2.map && E2.map.tracks.find(t => t.name === n)) || null;
    E2.find = n => (E2.map && (E2.map.tracks.find(t => t.name === n) || E2.map.hidden.find(t => t.name === n))) || null;
    E2.predict = (n, ahead) => { const s = E2.tr[n]; if (!s) return E.predict(n, ahead); const b = est(s, E2.f + (ahead || 1)); return { x: Math.round(b[0] + b[2] / 2), y: Math.round(b[1] + b[3] / 2), conf: Math.round(s.conf * 100) / 100 }; };
    E2.bar = n => E.bar(n);
    E2.name = (id, name, opts) => (NAMES.includes(name) && !o.mix) ? false : E.name(id, name, opts); // mix のときは色の目にも人の名前を付ける
    E2.forget = () => { E.forget(); E2.tr = {}; E2.lastFeed = null; };
    E2.stats = () => Object.assign(E.stats(), { feeds: E2.nFeed, lag: E2.dets ? E2.f - E2.dets.f : null });
    E2.exportMemo = () => E.exportMemo(); E2.importMemo = s => E.importMemo(s);
    return E2;
  }
  const api = { createEye2, tagOf, decode, letterbox, iou };
  Object.assign(root, api);
  if (typeof module !== 'undefined' && module.exports) module.exports = Object.assign({ createEye: createEye2 }, api);
})(typeof globalThis !== 'undefined' ? globalThis : this);
