// 見覚え（型合わせ）v1（2026-11-30）。RESEARCH-DESIGN の 13・15。目（eye.js）と並べて使う
// 一度見せた形（ボタン・アイコン・文字・キャラクターの顔など）を覚え、画面のどこにあるかを探す。色が同じで形が違う物も見分ける
// 作り：①覚える：形を小さく（最大 16×16 点）写して覚える ②探す：画面を 1/4 に縮めた絵で粗く全部の位置を比べ、良い 3 つの近くを元の大きさで 1 ピクセルずつ比べる
//       比べ方は色の差の平均（RGB）。点（0〜100）＝ 100 − 差の平均を 0〜100 にしたもの
// 使い方：L = createLook(); L.learn('再生', img, x, y, w, h); L.find('再生', img, { region:[x,y,w,h], min: 90 }) → [{ x, y, w, h, score }]
(function (root) {
  const now = (typeof performance !== 'undefined' && performance.now) ? () => performance.now() : () => Date.now();
  function createLook(opt) {
    const o = Object.assign({ pts: 16, down: 4, top: 3, refine: 3, min: 90, coarseX: 3 }, opt || {}); // coarseX：粗く比べるときに許す差（細かく比べるときの何倍まで）
    const mem = {}, perf = { n: 0, sum: 0, max: 0 };
    let small = null, sw = 0, sh = 0, smallF = null;
    // 画面を 1/down に縮める（down×down の真ん中の 1 点を読むだけ。速さ優先）。同じコマで何度も探すときは f.frame を渡すと 1 回だけ
    function shrink(img, fr) {
      if (fr !== undefined && smallF === fr && small) return;
      const D = o.down, W = img.width; sw = Math.floor(img.width / D); sh = Math.floor(img.height / D);
      if (!small || small.length !== sw * sh * 3) small = new Uint8Array(sw * sh * 3);
      const d = img.data;
      for (let y = 0, k = 0; y < sh; y++) for (let x = 0; x < sw; x++, k += 3) { const i = ((y * D + (D >> 1)) * W + x * D + (D >> 1)) * 4; small[k] = d[i]; small[k + 1] = d[i + 1]; small[k + 2] = d[i + 2]; }
      smallF = fr;
    }
    // 覚える：w×h の範囲を最大 pts×pts 点で写す（元の大きさ用）＋縮めた絵の大きさ用
    function learn(name, img, x, y, w, h) {
      const d = img.data, W = img.width, nx = Math.min(o.pts, w), ny = Math.min(o.pts, h), full = [], D = o.down, sm = [];
      for (let j = 0; j < ny; j++) for (let i = 0; i < nx; i++) { const px = Math.floor(i * w / nx), py = Math.floor(j * h / ny), q = ((y + py) * W + x + px) * 4; full.push(px, py, d[q], d[q + 1], d[q + 2]); }
      const snx = Math.max(1, Math.floor(w / D)), sny = Math.max(1, Math.floor(h / D));
      for (let j = 0; j < sny; j++) for (let i = 0; i < snx; i++) { const q = ((y + j * D + (D >> 1)) * W + x + i * D + (D >> 1)) * 4; sm.push(i, j, d[q], d[q + 1], d[q + 2]); }
      // 目立つ点（平均の色から遠い点）を先に比べると、違う所を早く見切れる
      const order = a => { const n = a.length / 5; let r = 0, g = 0, b = 0; for (let p = 0; p < a.length; p += 5) { r += a[p + 2]; g += a[p + 3]; b += a[p + 4]; } r /= n; g /= n; b /= n; const idx = [...Array(n).keys()].sort((i, j) => (Math.abs(a[j * 5 + 2] - r) + Math.abs(a[j * 5 + 3] - g) + Math.abs(a[j * 5 + 4] - b)) - (Math.abs(a[i * 5 + 2] - r) + Math.abs(a[i * 5 + 3] - g) + Math.abs(a[i * 5 + 4] - b))); return Int16Array.from(idx.flatMap(i => [...a.slice(i * 5, i * 5 + 5)])); };
      mem[name] = { w, h, full: order(full), sm: order(sm), snx, sny };
      return true;
    }
    // 探す：返すのは点が min 以上の場所（良い順、重なりは 1 つに）
    function find(name, img, f) {
      const t0 = now(), m = mem[name]; if (!m) return [];
      f = f || {}; shrink(img, f.frame);
      const D = o.down, W = img.width, H = img.height, d = img.data;
      const [rx, ry, rw, rh] = f.region || [0, 0, W, H];
      const sx0 = Math.floor(rx / D), sy0 = Math.floor(ry / D), sx1 = Math.min(sw - m.snx, Math.floor((rx + rw - m.w) / D)), sy1 = Math.min(sh - m.sny, Math.floor((ry + rh - m.h) / D));
      // ① 粗く：縮めた絵の全部の位置。要る点（min）から決まる差の上限を超えたら、その位置はすぐ打ち切る
      const minS = f.min !== undefined ? f.min : o.min, vMax = (100 - minS) * 3 * 255 / 400; // 点 min に当たる差の平均
      const best = []; const K = Math.max(o.top, f.max || 1) + 2; let worst = Infinity;
      const S = m.sm, sn = S.length / 5, cap = vMax * o.coarseX * sn;
      for (let y = sy0; y <= sy1; y++) for (let x = sx0; x <= sx1; x++) {
        let c = 0; const lim = Math.min(cap, best.length < K ? Infinity : worst * sn);
        for (let p = 0; p < S.length; p += 5) { const k = ((y + S[p + 1]) * sw + x + S[p]) * 3; c += Math.abs(small[k] - S[p + 2]) + Math.abs(small[k + 1] - S[p + 3]) + Math.abs(small[k + 2] - S[p + 4]); if (c > lim) break; }
        if (c > lim) continue;
        const v = c / sn;
        best.push([v, x, y]); best.sort((a, b) => a[0] - b[0]); if (best.length > K) best.pop(); worst = best.length < K ? Infinity : best[best.length - 1][0];
      }
      // ② 細かく：良い候補の近くを元の大きさで 1 ピクセルずつ
      const F = m.full, fn = F.length / 5, out = [];
      for (const [, bx, by] of best.slice(0, Math.max(o.top, f.max || 1))) {
        let bv = Infinity, bxx = 0, byy = 0;
        const cx = bx * D, cy = by * D, R = o.refine + (D >> 1);
        for (let y = Math.max(0, cy - R); y <= Math.min(H - m.h, cy + R); y++) for (let x = Math.max(0, cx - R); x <= Math.min(W - m.w, cx + R); x++) {
          let c = 0; const lim = bv * fn;
          for (let p = 0; p < F.length; p += 5) { const i = ((y + F[p + 1]) * W + x + F[p]) * 4; c += Math.abs(d[i] - F[p + 2]) + Math.abs(d[i + 1] - F[p + 3]) + Math.abs(d[i + 2] - F[p + 4]); if (c > lim) break; }
          if (c < lim) { bv = c / fn; bxx = x; byy = y; }
        }
        const score = Math.round(Math.max(0, 100 - bv / 3 / 255 * 100 * 4)); // 差の平均を 4 倍して点に（少しの違いで点が下がるように）
        if (score >= minS && !out.some(q => Math.abs(q.x - bxx) < m.w / 2 && Math.abs(q.y - byy) < m.h / 2)) out.push({ name, x: bxx, y: byy, w: m.w, h: m.h, score });
      }
      out.sort((a, b) => b.score - a.score);
      const ms = now() - t0; perf.n++; perf.sum += ms; if (ms > perf.max) perf.max = ms;
      return out.slice(0, f.max || 1);
    }
    return { learn, find, mem, perf, stats: () => ({ avg: perf.n ? Math.round(perf.sum / perf.n * 100) / 100 : 0, max: Math.round(perf.max * 100) / 100, n: perf.n }), export: () => JSON.stringify(Object.fromEntries(Object.entries(mem).map(([k, v]) => [k, { w: v.w, h: v.h, snx: v.snx, sny: v.sny, full: [...v.full], sm: [...v.sm] }]))), import: s => { const j = typeof s === 'string' ? JSON.parse(s) : s; for (const k in j) mem[k] = { ...j[k], full: Int16Array.from(j[k].full), sm: Int16Array.from(j[k].sm) }; } };
  }
  root.createLook = createLook;
  if (typeof module !== 'undefined') module.exports = { createLook };
})(typeof globalThis !== 'undefined' ? globalThis : this);
