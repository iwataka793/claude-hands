// 汎用の目（画像の目）v1（2026-11-29）。RESEARCH-DESIGN の 13
// 入力：RGBA の絵（ImageData か {data,width,height}）。ゲームのプログラムは読まない（画面の絵だけ）
// 出力：画面の地図 EYE.map = { f, ms, tracks:[物], bars:[ゲージ], fg }
//   物：{ id, name, x, y, w, h, bottom, vx, vy, air, size, age, sig }  ゲージ：{ id, name, value(0〜1), len, max }
// 作り：①セル（既定 4×4）ごとに 1 点を読む ②止まっている間に背景を覚え、背景と違うセル＝前景 ③前景をかたまりに分ける
//       ④前のコマの物と、位置と色のしるしで対応づける（くっついたかたまりは、しるしの色で分ける）⑤ときどき：ゲージを探す・名前を付け直す
// 名前：EYE.name(id, '名前') で、しるし（色）と場所の手がかりをメモに残す。物が消えて出直しても、メモから同じ名前を付け直す
(function (root) {
  const now = (typeof performance !== 'undefined' && performance.now) ? () => performance.now() : () => Date.now();
  function createEye(opt) {
    const o = Object.assign({
      cell: 4,            // 何ピクセルごとに 1 点読むか
      diff: 60,           // 背景と違うとみなす差（R+G+B）
      stableF: 60,        // 何コマ同じ色なら背景として覚えるか
      shiftFrac: 0.45,    // 前景がこの割合を超えたら場面が動いた（背景を覚え直す）
      minCells: 6,        // かたまりの最小セル数
      maxJump: 60,        // 1 コマで動ける距離（ピクセル）
      ttl: 45,            // 見えなくなってから何コマ覚えておくか
      slowEvery: 10,      // 遅い道を何コマごとに動かすか
      airPx: 24,          // 足もとがいつもより何ピクセル上なら空中か
      barBands: [[0, 0.2], [0.8, 1]], // ゲージを探す高さ（画面の上 20%・下 20%）
      barMinLen: 60,      // ゲージの最小の長さ（ピクセル）
      budgetMs: 4,
    }, opt || {});
    let W = 0, H = 0, gw = 0, gh = 0, bg, bgOk, stable, last, fg, lab;
    let tracks = [], nextId = 1, f = 0, bars = [], nextBar = 1, occ = null;
    const memo = { tracks: [], bars: [] }; // 名前のメモ
    const perf = { n: 0, sum: 0, max: 0, over: 0, last: 0, hist: [] };
    const E = { map: null, perf, memo, opt: o };

    function init(w, h) {
      W = w; H = h; gw = Math.floor(w / o.cell); gh = Math.floor(h / o.cell);
      const n = gw * gh;
      bg = new Int32Array(n); bgOk = new Uint8Array(n); stable = new Uint16Array(n); last = new Int32Array(n).fill(-1);
      fg = new Uint8Array(n); lab = new Int32Array(n); occ = new Uint8Array(n);
    }
    const rgb = (d, x, y) => { const i = (y * W + x) * 4; return (d[i] << 16) | (d[i + 1] << 8) | d[i + 2]; };
    const dist = (a, b) => Math.abs((a >> 16) - (b >> 16)) + Math.abs(((a >> 8) & 255) - ((b >> 8) & 255)) + Math.abs((a & 255) - (b & 255));
    const q4 = c => (((c >> 20) & 15) << 8) | (((c >> 12) & 15) << 4) | ((c >> 4) & 15); // しるし用に 4 ビットずつ
    function sigSim(a, b) { // しるしの重なり（0〜1）
      if (!a || !b) return 0; let s = 0, ta = 0, tb = 0; const m = new Map(b.map(([k, v]) => [k, v]));
      for (const [k, v] of a) { ta += v; if (m.has(k)) s += Math.min(v, m.get(k)); } for (const [, v] of b) tb += v;
      return ta && tb ? s / Math.min(ta, tb) : 0;
    }

    function step(img) {
      const t0 = now(); f++;
      if (img.width !== W || img.height !== H) init(img.width, img.height);
      const d = img.data, c2 = o.cell >> 1;
      // ①② 読む・背景
      let nfg = 0;
      for (let gy = 0, k = 0; gy < gh; gy++) for (let gx = 0; gx < gw; gx++, k++) {
        const c = rgb(d, gx * o.cell + c2, gy * o.cell + c2);
        if (c === last[k]) { if (stable[k] < 65535) stable[k]++; } else stable[k] = 0;
        last[k] = c;
        if (stable[k] >= o.stableF && !occ[k]) { bg[k] = c; bgOk[k] = 1; }
        const isFg = bgOk[k] ? dist(c, bg[k]) > o.diff : (f > o.stableF ? stable[k] < o.stableF : stable[k] < 2 && f > 2); // 背景をまだ覚えていないセルは、最近変わったら前景
        fg[k] = isFg ? 1 : 0; nfg += fg[k];
      }
      const fgFrac = nfg / (gw * gh);
      if (fgFrac > o.shiftFrac) { // 場面が動いた：背景を忘れて、動いたセルだけで見る
        for (let k = 0; k < gw * gh; k++) { if (dist(last[k], bg[k]) > o.diff) bgOk[k] = 0; fg[k] = stable[k] < 2 ? 1 : 0; }
      }
      // ③ かたまり
      lab.fill(0); const blobs = []; const stack = [];
      for (let k = 0; k < gw * gh; k++) {
        if (!fg[k] || lab[k]) continue;
        const id = blobs.length + 1; let x0 = 1e9, y0 = 1e9, x1 = -1, y1 = -1, n = 0, sx = 0, sy = 0; const hist = new Map();
        stack.push(k); lab[k] = id;
        while (stack.length) {
          const p = stack.pop(), px = p % gw, py = (p / gw) | 0; n++; sx += px; sy += py;
          if (px < x0) x0 = px; if (px > x1) x1 = px; if (py < y0) y0 = py; if (py > y1) y1 = py;
          const qc = q4(last[p]); hist.set(qc, (hist.get(qc) || 0) + 1);
          if (px > 0 && fg[p - 1] && !lab[p - 1]) { lab[p - 1] = id; stack.push(p - 1); }
          if (px < gw - 1 && fg[p + 1] && !lab[p + 1]) { lab[p + 1] = id; stack.push(p + 1); }
          if (py > 0 && fg[p - gw] && !lab[p - gw]) { lab[p - gw] = id; stack.push(p - gw); }
          if (py < gh - 1 && fg[p + gw] && !lab[p + gw]) { lab[p + gw] = id; stack.push(p + gw); }
        }
        if (n >= o.minCells) blobs.push({ id, n, x0, y0, x1, y1, cx: sx / n, cy: sy / n, sig: [...hist].sort((a, b) => b[1] - a[1]).slice(0, 8) });
      }
      // ④ 追う：近くて色が似た物から順に対応づける。1 つのかたまりに 2 つの物が入ったら、しるしの色の位置で分ける
      const C = o.cell, used = new Set(), pairs = [];
      for (const t of tracks) for (const b of blobs) {
        const bx = b.cx * C, by = b.cy * C, dd = Math.hypot(bx - (t.x + t.vx), by - (t.y + t.vy));
        if (dd > o.maxJump + Math.max(b.x1 - b.x0, b.y1 - b.y0) * C / 2) continue;
        pairs.push([dd / o.maxJump - sigSim(t.sig, b.sig), t, b]);
      }
      pairs.sort((a, b) => a[0] - b[0]);
      const tUsed = new Set(), bTracks = new Map();
      for (const [, t, b] of pairs) { if (tUsed.has(t)) continue; tUsed.add(t); if (!bTracks.has(b)) bTracks.set(b, []); bTracks.get(b).push(t); }
      for (const [b, ts] of bTracks) {
        used.add(b);
        if (ts.length === 1) { upd(ts[0], b.x0, b.y0, b.x1, b.y1, b.cx, b.cy, b.n, b.sig); continue; }
        for (const t of ts) { // しるしの色に合うセルだけで、その物の位置を出す
          const keys = new Set(t.sig.slice(0, 4).map(a => a[0])); let n = 0, sx = 0, sy = 0, x0 = 1e9, y0 = 1e9, x1 = -1, y1 = -1;
          for (let gy = b.y0; gy <= b.y1; gy++) for (let gx = b.x0; gx <= b.x1; gx++) { const k = gy * gw + gx; if (lab[k] === b.id && keys.has(q4(last[k]))) { n++; sx += gx; sy += gy; if (gx < x0) x0 = gx; if (gx > x1) x1 = gx; if (gy < y0) y0 = gy; if (gy > y1) y1 = gy; } }
          if (n >= 2) upd(t, x0, y0, x1, y1, sx / n, sy / n, n, null); else t.miss++;
        }
      }
      for (const t of tracks) if (!tUsed.has(t)) t.miss++;
      for (const b of blobs) if (!used.has(b)) { const t = { id: nextId++, name: null, x: b.cx * C, y: b.cy * C, vx: 0, vy: 0, miss: 0, age: 0, sig: b.sig, base: null, bh: [] }; upd(t, b.x0, b.y0, b.x1, b.y1, b.cx, b.cy, b.n, b.sig); tracks.push(t); }
      tracks = tracks.filter(t => t.miss <= o.ttl);
      // 二重の番号をまとめる：枠が大きく重なり、しるしも似ていれば、古い方（名前のある方）に残す
      for (let i = 0; i < tracks.length; i++) for (let j = i + 1; j < tracks.length; j++) {
        const a = tracks[i], b = tracks[j]; if (a.dead || b.dead || a.miss || b.miss) continue;
        const ix = Math.max(0, Math.min(a.x + a.w / 2, b.x + b.w / 2) - Math.max(a.x - a.w / 2, b.x - b.w / 2)), iy = Math.max(0, Math.min(a.bottom, b.bottom) - Math.max(a.bottom - a.h, b.bottom - b.h));
        const inter = ix * iy, small = Math.min(a.w * a.h, b.w * b.h);
        if (small > 0 && inter / small > 0.7 && sigSim(a.sig, b.sig) > 0.5) { const keep = (a.name && !b.name) || (!b.name && a.age >= b.age) ? a : b, drop = keep === a ? b : a; if (!keep.name && drop.name) keep.name = drop.name; drop.dead = true; }
      }
      tracks = tracks.filter(t => !t.dead);
      // 物がいる所（少し広げた枠）には、次のコマで背景を覚えない（止まっている人が背景に吸い込まれないように）
      occ.fill(0);
      for (const t of tracks) { if (t.age < 3 || t.miss > 10) continue; const x0 = Math.max(0, Math.floor((t.x - t.w / 2) / C) - 2), x1 = Math.min(gw - 1, Math.ceil((t.x + t.w / 2) / C) + 2), y0 = Math.max(0, Math.floor((t.bottom - t.h) / C) - 2), y1 = Math.min(gh - 1, Math.ceil(t.bottom / C) + 2); for (let gy = y0; gy <= y1; gy++) occ.fill(1, gy * gw + x0, gy * gw + x1 + 1); }
      // ⑤ 遅い道
      if (f % o.slowEvery === 1) { findBars(d); rebind(); }
      readBars(d);
      const ms = now() - t0;
      perf.n++; perf.sum += ms; perf.last = ms; if (ms > perf.max) perf.max = ms; if (ms > o.budgetMs) perf.over++; perf.hist.push(ms); if (perf.hist.length > 300) perf.hist.shift();
      E.map = { f, ms, fg: Math.round(fgFrac * 100), tracks: tracks.filter(t => t.miss === 0).map(out), lost: tracks.filter(t => t.miss > 0 && t.name).map(t => t.name), bars: bars.map(b => ({ id: b.id, name: b.name, value: b.max ? b.len / b.max : 0, len: b.len, max: b.max, y: b.y, x0: b.x0, x1: b.x1, color: b.color, changed: b.changed })) };
      return E.map;
    }
    function upd(t, x0, y0, x1, y1, cx, cy, n, sig) {
      const C = o.cell, nx = cx * C, ny = cy * C;
      if (t.age > 0) { t.vx = t.vx * 0.6 + (nx - t.x) * 0.4; t.vy = t.vy * 0.6 + (ny - t.y) * 0.4; }
      t.x = nx; t.y = ny; t.w = (x1 - x0 + 1) * C; t.h = (y1 - y0 + 1) * C; t.bottom = (y1 + 1) * C; t.size = n; t.miss = 0; t.age++;
      if (sig) t.sig = t.age < 30 || !t.sig ? sig : mergeSig(t.sig, sig);
      // いつもの足もと：最近の足もとのいちばん下（高さの値が大きい方）
      t.bh.push(t.bottom); if (t.bh.length > 120) t.bh.shift();
      t.base = Math.max(...t.bh);
      t.air = t.age > 20 && t.bottom < t.base - o.airPx;
    }
    function mergeSig(a, b) { const m = new Map(a.map(([k, v]) => [k, v * 0.9])); for (const [k, v] of b) m.set(k, (m.get(k) || 0) + v * 0.1); return [...m].sort((x, y) => y[1] - x[1]).slice(0, 8); }
    const out = t => ({ id: t.id, name: t.name, sigKey: t.sig ? t.sig.slice(0, 3).map(a => a[0]).sort().join('.') : '', x: Math.round(t.x), y: Math.round(t.y), w: t.w, h: t.h, bottom: t.bottom, vx: Math.round(t.vx * 10) / 10, vy: Math.round(t.vy * 10) / 10, air: !!t.air, size: t.size, age: t.age });

    // ゲージ：上下の帯で、同じ色が長く続く横の線（2 行続けて同じ）を探す
    function findBars(d) {
      bars = bars.filter(B => B.name || B.changed || f - B.born < 600 || bars.length < 8); // 長さが変わらない候補（空の色の行など）は片付ける
      for (const [a, b] of o.barBands) {
        for (let y = Math.floor(H * a) + 1; y < Math.floor(H * b) - 2; y += 2) {
          let x = 0;
          while (x < W) {
            const c = rgb(d, x, y); let e = x + 1; while (e < W && rgb(d, e, y) === c) e++;
            const len = e - x;
            if (len >= o.barMinLen && len < W * 0.95 && rgb(d, x + (len >> 1), y + 2) === c) {
              if (!bars.some(B => Math.abs(B.y - y) <= 6 && x < B.x1 && e > B.x0)) bars.push({ id: 'b' + (nextBar++), name: null, y, x0: x, x1: e, color: c, len, max: len, born: f, changed: false });
            }
            x = e;
          }
        }
      }
    }
    // ゲージの今の長さ：塗りの色が続く長さ（左右どちらに縮むかは、最初に縮んだ側で決める）
    function readBars(d) {
      for (const B of bars) {
        let n = 0; for (let x = B.x0; x < B.x1; x++) if (dist(rgb(d, x, B.y), B.color) < 30) n++;
        if (Math.abs(n - B.len) > 3) B.changed = true; B.len = n; if (n > B.max) B.max = n;
      }
    }
    // 名前のメモから付け直す：名前の無い物に、同じ名前の物がいまいなければ、しるしが一番似たものを当てる
    function rebind() {
      for (const t of tracks) if (t.name && t.age > 30) { const r = memo.tracks.find(r => r.name === t.name); if (r && sigSim(r.sig, t.sig) < 0.15) t.name = null; } // しるしが離れたら名前を外す
      for (const r of memo.tracks) {
        if (tracks.some(t => t.name === r.name && t.miss === 0)) continue;
        let best = null, bs = 0.35;
        for (const t of tracks) { if (t.name || t.miss || t.age < 5 || (r.size && t.size < r.size * 0.4)) continue; let s = sigSim(r.sig, t.sig); if (r.near) s -= Math.hypot(t.x - r.near[0], t.y - r.near[1]) / (W * 4); if (s > bs) { bs = s; best = t; } }
        if (best) { for (const t of tracks) if (t.name === r.name) t.name = null; best.name = r.name; }
      }
      for (const r of memo.bars) for (const B of bars) if (!B.name && Math.abs(B.y - r.y) <= 6 && Math.abs((B.x0 + B.x1) / 2 - r.cx) < 40) B.name = r.name;
    }
    E.step = step;
    E.name = (id, name, opts) => { // 物かゲージに名前を付けて、メモに残す
      const t = tracks.find(t => t.id === id);
      if (t) { for (const u of tracks) if (u.name === name) u.name = null; t.name = name; memo.tracks = memo.tracks.filter(r => r.name !== name).concat([{ name, sig: t.sig, size: t.size, near: opts && opts.keepPlace ? [t.x, t.y] : null }]); return true; }
      const B = bars.find(b => b.id === id);
      if (B) { B.name = name; memo.bars = memo.bars.filter(r => r.name !== name).concat([{ name, y: B.y, cx: (B.x0 + B.x1) / 2 }]); return true; }
      return false;
    };
    E.byName = n => (E.map && E.map.tracks.find(t => t.name === n)) || null;
    E.bar = n => (E.map && E.map.bars.find(b => b.name === n)) || null;
    E.forget = () => { tracks = []; bars = []; if (bgOk) bgOk.fill(0); };
    E.stats = () => { const h = perf.hist.slice().sort((a, b) => a - b); return { avg: perf.n ? Math.round(perf.sum / perf.n * 100) / 100 : 0, p95: h.length ? Math.round(h[Math.floor(h.length * 0.95)] * 100) / 100 : 0, max: Math.round(perf.max * 100) / 100, over: perf.over, n: perf.n }; };
    E.exportMemo = () => JSON.stringify(memo);
    E.importMemo = s => { const m = typeof s === 'string' ? JSON.parse(s) : s; memo.tracks = m.tracks || []; memo.bars = m.bars || []; };
    return E;
  }
  root.createEye = createEye;
  if (typeof module !== 'undefined') module.exports = { createEye };
})(typeof globalThis !== 'undefined' ? globalThis : this);
