// 汎用の目（画像の目）v2（2026-11-29）。RESEARCH-DESIGN の 13
// v2：⑥ 確信度・最後に見えたコマ・見えている／隠れている ⑦ 画面のずれ（帯ごと・奥と手前で速さが違っても）を測って背景もずらす
//     ② 隠れている間も位置を見積もって覚え、出てきたら同じ番号で拾う ③ 何コマ先の位置の予測（横はまっすぐ・縦は放物線）
// v3（11-30）：ByteTrack 風の追いかけ（byte）。小さいかたまりは見失った物の続きにだけ使う・見失った名前付きの物を色のしるしで拾い直す（遠くへ動いても・出直しても同じ番号）
//     名前付きの物と同じかたまりでは、同じ色の切れはしと残像を外す（違う色の物＝重なった飛び道具は残す）・切れはしは背景を覚えるのを止めない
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
      bands: 16,          // 画面のずれを測る横の帯の数（奥と手前で流れる速さが違ってもよいように。細かいほど層の境目に強い）
      maxShift: 10,       // 1 コマで測るずれの最大（ピクセル）
      minSig: 0.2,        // しるしの重なりがこれより低いものは、同じ物と見なさない（⑥）
      minConf: 0.3,       // 確信度がこれより低い物は「見えている」と言わない
      staticF: 30,        // かたまりの中身がこのコマ数まったく変わらなければ背景（残像）として外す。0 で外さない
      byte: true,         // ByteTrack 風の追いかけ（11-30 採用。false で前の追いかけ）：小さいかたまりは見失った物にだけ当てる・新しい物は birthF コマ続いてから・見失った名前付きの物を色のしるしで拾い直す
      lowCells: 2,        // byte：この数以上 minCells 未満のかたまりを「弱い手がかり」として残す
      birthF: 1,          // byte：新しい物を地図に出すまでのコマ数（2 にしても切れはしはほぼ減らず、飛び道具が 1 コマ遅れるので 1）
      reidSim: 0.6,       // byte：見失った名前付きの物と、新しいかたまりのしるしがこれ以上似ていれば同じ物として拾い直す
      ttlNamed: 600,      // byte：名前付きの物を見えなくなってから覚えておくコマ数
      weakUnk: 0.5,       // byte：中身の中で背景を覚えていないセルがこの割合を超えたら「自信の低い手がかり」（名前付きの物と一緒のかたまりでは外す・背景を覚えるのを止めない）
      warmF: 120,         // byte：始まってこのコマまでは、自信の低い手がかりの決まりを使わない
      shareSim: 0.3,      // byte：1 つのかたまりを分け合える物どうしの、しるしの似かたの上限
      alive: false,       // （試したが合成・本物とも悪くなったので既定は切り。11-30）かたまり・物ごとに決める（11-30 本物の画面で、立っている人物が背景に溶けた）：最近変わった点があるかたまりは残像にしない・
                          // しばらく追った物は、枠の中の「その物の色」の点を止まっていても前景のままにし、背景として覚えない
      aliveF: 30,         // alive：このコマ数の中で変わった点を「動いている点」と数える
      aliveFrac: 0.02,    // alive：かたまりの中の動いている点がこの割合（か 2 点）以上なら生きている
      keepAge: 10,        // alive：このコマ数以上追った物の色を守る
      liveF: 0,           // 色で追うとき、窓の中で最近（このコマ数の間に）変わった点の割合を見る。ほとんど変わっていない窓（動かない置物・象）は点を下げる。人は立っていても体の縁が揺れる。0 で切り
      liveFrac: 0.05,     // 窓の点のこの割合が最近変わっていれば「生きている」（満点）
      liveW: 0.3,         // まったく変わっていない窓の点の倍率
      claim: false,       // 色で追うとき、ほかの教わった物がこのコマで取った枠の中は探さない（同じ見た目の 2 人で同じ所を取り合わない）
      colorTrack: true,   // 説明で教わった物は、背景の引き算を使わず「その物にだけ多い色」で追う（CamShift の考え。11-30 本物の画面でスクロールのたびに背景がずれて人物が消えた）
      cMin: 0.25,         // colorTrack：教わったときの色の点の数のこの割合以上が見つかれば「見えている」
      depth: true,        // 遠くと近く（11-30 カオル「画面の見た目として遠くと近くをわかるようにできない？」）：スクロールしたとき、背景と一緒に流れた点は遠く（背景）。
                          // その場で背景として覚え直し、その色を教わった物の色から外す（後ろの人・背景の絵に貼り付かないように）
      reweightEvery: 0,   // （試したが中国の面の記録で春麗 7/8→5/8 に悪くなったので既定は 0＝しない。11-30）colorTrack：このコマ数ごとに、教わった物の色の重みを今の画面で付け直す（画面にありふれてきた色は外す。11-30 本物で大きくスクロールしたあと、じゅうたんの色に貼り付いた）
      camComp: true,      // 物の前の位置を、足もとの帯が流れた分だけずらしてから探す（カメラが動いたとき）
      farRatio: 3,        // depth：遠くで見た回数が、教わったときの枠の中の数のこの倍を超えた色は、教わった物の色から外す
    }, opt || {});
    let W = 0, H = 0, gw = 0, gh = 0, bg, bgOk, stable, last, fg, lab;
    let tracks = [], nextId = 1, f = 0, bars = [], nextBar = 1, occ = null, keep = null, ign = null, floorY = null, prevD = null, prevW = 0, reuse = false, farF = null; const farHist = new Map();
    let prevRows = null, acc = [], moving = [], cam = [], lastShift = [];
    const memo = { tracks: [], bars: [] }; // 名前のメモ
    const perf = { n: 0, sum: 0, max: 0, over: 0, last: 0, hist: [] };
    const E = { map: null, perf, memo, opt: o };

    function init(w, h) {
      W = w; H = h; gw = Math.floor(w / o.cell); gh = Math.floor(h / o.cell);
      const n = gw * gh;
      bg = new Int32Array(n); bgOk = new Uint8Array(n); stable = new Uint16Array(n); last = new Int32Array(n).fill(-1);
      fg = new Uint8Array(n); lab = new Int32Array(n); occ = new Uint8Array(n); keep = new Uint8Array(n); ign = new Uint8Array(n); farF = new Int32Array(n); prevD = null;
      prevRows = null; acc = new Array(o.bands).fill(0); moving = new Array(o.bands).fill(0); cam = new Array(o.bands).fill(0); lastShift = new Array(o.bands).fill(0);
    }
    const rgb = (d, x, y) => { const i = (y * W + x) * 4; return (d[i] << 16) | (d[i + 1] << 8) | d[i + 2]; };
    const dist = (a, b) => Math.abs((a >> 16) - (b >> 16)) + Math.abs(((a >> 8) & 255) - ((b >> 8) & 255)) + Math.abs((a & 255) - (b & 255));
    const q4 = c => (((c >> 20) & 15) << 8) | (((c >> 12) & 15) << 4) | ((c >> 4) & 15); // しるし用に 4 ビットずつ
    function sigSim(a, b) { // しるしの重なり（0〜1）
      if (!a || !b) return 0; let s = 0, ta = 0, tb = 0; const m = new Map(b.map(([k, v]) => [k, v]));
      for (const [k, v] of a) { ta += v; if (m.has(k)) s += Math.min(v, m.get(k)); } for (const [, v] of b) tb += v;
      return ta && tb ? s / Math.min(ta, tb) : 0;
    }

    // ⑦ 帯ごとの画面のずれ：帯の中の 3 行を 1 ピクセルずつ読み、前のコマと一番よく重なるずれを探す
    const bandOf = gy => Math.min(o.bands - 1, Math.floor(gy * o.bands / gh));
    function measureShift(d) {
      const rows = [];
      for (let b = 0; b < o.bands; b++) {
        const gy0 = Math.ceil(b * gh / o.bands), gy1 = Math.ceil((b + 1) * gh / o.bands), gys = [gy0 + 1, Math.max(gy0, gy1 - 2)];
        rows.push(gys.map(g => { const y = Math.min(H - 1, g * o.cell + (o.cell >> 1)), a = new Int16Array(W); for (let x = 0; x < W; x++) { const i = (y * W + x) * 4; a[x] = d[i] + d[i + 1] + d[i + 2]; } a.gy = g; return a; }));
      }
      const out = new Array(o.bands).fill(0), M = o.maxShift;
      if (prevRows) for (let b = 0; b < o.bands; b++) {
        const cost = (dx, st) => { let c = 0, n = 0; for (let r = 0; r < rows[b].length; r++) { const cur = rows[b][r], pre = prevRows[b][r], ro = Math.min(gh - 1, cur.gy) * gw; for (let x = M; x < W - M; x += st || 1) { if (occ[ro + ((x / o.cell) | 0)]) continue; c += Math.min(90, Math.abs(cur[x] - pre[x + dx])); n++; } } return n ? c / n : Infinity; }; // 物がいる所は数えない・大きな差は頭打ち
        const c0q = cost(0);
        if (c0q <= 1) { lastShift[b] = 0; continue; } // 止まっている帯は探さない（時間を使わない）
        // 粗く（4 ピクセルおき）全部の候補を比べて良い 3 つに絞り、その近くだけ 1 ピクセルずつ比べて決める
        const coarse = []; for (let dx = -M; dx <= M; dx++) coarse.push([cost(dx, 4), dx]);
        coarse.sort((a, c) => a[0] - c[0]);
        const cs = new Array(2 * M + 1).fill(Infinity); cs[M] = c0q;
        for (const [, cdx] of coarse.slice(0, 3)) for (let dx = Math.max(-M, cdx - 1); dx <= Math.min(M, cdx + 1); dx++) if (cs[dx + M] === Infinity) cs[dx + M] = cost(dx);
        const c0 = cs[M], bc = Math.min(...cs);
        if (E.debugShift) E.debugShift(b, cs, f);
        // 同じくらい合う候補（くり返し模様）が並んだら、前のコマのずれに近い方 → 0 に近い方
        let best = 0, bk = Infinity;
        for (let i = 0; i < cs.length; i++) if (cs[i] <= bc * 1.05 + 0.2) { const dx = i - M, key = Math.abs(dx - lastShift[b]) * 2 + Math.abs(dx) * 0.1; if (key < bk) { bk = key; best = dx; } }
        if (best !== 0 && c0 > 1 && bc < c0 * 0.5) out[b] = best; // 画面が best ピクセル左へ流れた（カメラは右へ）
        lastShift[b] = out[b];
      }
      prevRows = rows;
      return out;
    }
    // 帯の行を、セル 1 つ分ずらす（s=+1：中身が左へ 1 セル）
    function rollBand(b, s) {
      const gy0 = Math.ceil(b * gh / o.bands), gy1 = Math.ceil((b + 1) * gh / o.bands);
      for (let gy = gy0; gy < gy1; gy++) {
        const r = gy * gw;
        if (s > 0) { for (let gx = 0; gx < gw - 1; gx++) { const k = r + gx; bg[k] = bg[k + 1]; bgOk[k] = bgOk[k + 1]; } bgOk[r + gw - 1] = 0; }
        else { for (let gx = gw - 1; gx > 0; gx--) { const k = r + gx; bg[k] = bg[k - 1]; bgOk[k] = bgOk[k - 1]; } bgOk[r] = 0; }
      }
    }

    // 教わった色で探す：前の位置の周り（広め）で色の重心を出し、そこを中心に教わった大きさの 1.2 倍の窓で、色の点の広がり（上下 3% を除く）を枠にする
    function colorFind(t, taken) {
      const C = o.cell, mj = o.maxJump, rw = Math.max(t.rw || t.w || 16, 16), rh = Math.max(t.rh || t.h || 16, 16), cm = t.cmap;

      const cl = (v, m) => Math.max(0, Math.min(m - 1, v));
      const scan = (x0, x1, y0, y1, keepPts) => { let sw = 0, sx = 0, sy = 0, n = 0; const xs = [], ys = []; for (let gy = cl(Math.floor(y0 / C), gh); gy <= cl(Math.floor(y1 / C), gh); gy++) for (let gx = cl(Math.floor(x0 / C), gw); gx <= cl(Math.floor(x1 / C), gw); gx++) { const k = gy * gw + gx; if (ign[k]) continue; const w = cm.get(q4(last[k])); if (!w) continue; sw += w; sx += w * gx; sy += w * gy; n++; if (keepPts) { xs.push(gx); ys.push(gy); } } return { sw, n, cx: sw ? sx / sw : 0, cy: sw ? sy / sw : 0, xs, ys }; };
      // ① 画面全体で、その物の色がいちばん濃く集まっている窓（教わった大きさの長い方の 7 割の四角）を合計の表で探す。前の位置に近い方を少し優先（速く動いても・近くに似た色があっても本人に戻る）
      const ws = Math.max(2, Math.round(Math.max(rw, rh) * 0.7 / C)), G = gw + 1, I = new Float32Array(G * (gh + 1));
      for (let gy = 0; gy < gh; gy++) { let row = 0; for (let gx = 0; gx < gw; gx++) { const k = gy * gw + gx; row += ign[k] ? 0 : (cm.get(q4(last[k])) || 0); I[(gy + 1) * G + gx + 1] = I[gy * G + gx + 1] + row; } }
      let L = null; if (o.liveF) { L = new Float32Array(G * (gh + 1)); for (let gy = 0; gy < gh; gy++) { let row = 0; for (let gx = 0; gx < gw; gx++) { const k = gy * gw + gx; row += !ign[k] && stable[k] < o.liveF ? 1 : 0; L[(gy + 1) * G + gx + 1] = L[gy * G + gx + 1] + row; } } } // 最近変わった点の数の合計の表
      const px = t.x + (t.vx || 0), py = t.y; let best = -1, bx = 0, by = 0, bsum = 0;
      for (let gy = 0; gy + ws <= gh; gy++) for (let gx = 0; gx + ws <= gw; gx++) {
        const sum = I[(gy + ws) * G + gx + ws] - I[gy * G + gx + ws] - I[(gy + ws) * G + gx] + I[gy * G + gx];
        if (sum <= 0) continue;
        if (taken && taken.some(b => (gx + ws / 2) * C >= b[0] && (gx + ws / 2) * C <= b[2] && (gy + ws / 2) * C >= b[1] && (gy + ws / 2) * C <= b[3])) continue; // ほかの物が取った所
        let live = 1; if (L) { const ch = L[(gy + ws) * G + gx + ws] - L[gy * G + gx + ws] - L[(gy + ws) * G + gx] + L[gy * G + gx]; live = o.liveW + (1 - o.liveW) * Math.min(1, ch / (ws * ws * o.liveFrac)); }
        const d = Math.hypot((gx + ws / 2) * C - px, (gy + ws / 2) * C - py), sc = sum * live * (1 - 0.3 * Math.min(1, d / 256));
        if (sc > best) { best = sc; bx = gx; by = gy; bsum = sum; }
      }
      if (best < 0) return null;
      const a = scan(bx * C, (bx + ws) * C, by * C, (by + ws) * C, false);
      if (a.n < t.cref * o.cMin * 0.5) return null;
      const cx = (a.cx + 0.5) * C, cy = (a.cy + 0.5) * C;
      const b = scan(cx - rw * 0.6, cx + rw * 0.6, cy - rh * 0.6, cy + rh * 0.6, true);
      if (b.n < t.cref * o.cMin) return null;
      const pc = (arr, p) => { const s = arr.slice().sort((u, v) => u - v); return s[Math.min(s.length - 1, Math.floor(s.length * p))]; };
      return { x0: pc(b.xs, 0.03), x1: pc(b.xs, 0.97), y0: pc(b.ys, 0.03), y1: pc(b.ys, 0.97), cx: b.cx, cy: b.cy, n: b.n };
    }

    function step(img) {
      const t0 = now(); f++;
      if (img.width !== W || img.height !== H) init(img.width, img.height);
      const d = img.data, c2 = o.cell >> 1;
      const sh = measureShift(d);
      for (let b = 0; b < o.bands; b++) {
        cam[b] = sh[b]; if (sh[b]) moving[b] = 3; else if (moving[b] > 0) moving[b]--;
        acc[b] += sh[b];
        while (acc[b] >= o.cell) { rollBand(b, 1); acc[b] -= o.cell; }
        while (acc[b] <= -o.cell) { rollBand(b, -1); acc[b] += o.cell; }
      }
      if (o.camComp) for (const t of tracks) { const gyF = Math.min(gh - 1, Math.max(0, Math.floor((t.bottom - 1) / o.cell))), s = sh[bandOf(gyF)]; if (s) { t.x -= s; if (t.bornX !== undefined) t.bornX -= s; } } // 画面が s ピクセル左へ流れた → 世界に止まっている物も s 左へ
      // 遠くと近く：このコマで流れた帯の点が、前のコマの「ずれた先」と同じ色なら背景と一緒に流れた（遠く）。前のコマの同じ所とは違う色のときだけ数える
      if (o.depth && f % 30 === 0) for (const [q, v] of farHist) { if (v * 0.86 < 0.5) farHist.delete(q); else farHist.set(q, v * 0.86); } // 遠くで見た色は直近の分だけ（30 コマで 86%・約 4 秒で半分）。11-30 本物で、メニューや前の面の色まで貯まって人物の色が消えた
      if (o.depth && d === prevD && !reuse) { reuse = true; prevD = null; } // 同じ入れ物を使い回している（試しの仕組み）：次から写しを取る
      if (o.depth && prevD && prevW === W) {
        const taughtBox = tracks.filter(t => t.cmap && !t.miss).map(t => [Math.floor((t.x - t.w / 2) / o.cell) - 1, Math.ceil((t.x + t.w / 2) / o.cell) + 1, Math.floor((t.bottom - t.h) / o.cell) - 1, Math.ceil(t.bottom / o.cell) + 1]);
        for (let gy = 0; gy < gh; gy++) { const s = sh[bandOf(gy)]; if (!s) continue; const y = gy * o.cell + c2;
          for (let gx = 0; gx < gw; gx++) { const k = gy * gw + gx, x = gx * o.cell + c2; if (x + s < 0 || x + s >= W || ign[k] || occ[k] || keep[k]) continue; if (taughtBox.some(b => gx >= b[0] && gx <= b[1] && gy >= b[2] && gy <= b[3])) continue; // 追っている物の枠の中は数えない
            const cur = rgb(d, x, y), was = rgb(prevD, x + s, y), same = rgb(prevD, x, y);
            if (dist(cur, was) < 24 && dist(cur, same) > 40) { farF[k] = f; bg[k] = cur; bgOk[k] = 1; const q = q4(cur); farHist.set(q, (farHist.get(q) || 0) + 1); } } }
        for (const t of tracks) if (t.cmap && t.cin) for (const [q] of t.cmap) { if ((farHist.get(q) || 0) > Math.max(8, o.farRatio * (t.cin.get(q) || 0))) { t.cref -= t.cin.get(q) || 0; t.cmap.delete(q); t.farCut = (t.farCut || 0) + 1; } } // 遠くでよく見る色は外す
      }
      if (o.depth) { prevD = reuse ? Uint8ClampedArray.from(d) : d; prevW = W; } // ブラウザでは毎コマ新しい絵なので、そのまま取っておく（写さない）
      // ①② 読む・背景
      let nfg = 0;
      for (let gy = 0, k = 0; gy < gh; gy++) for (let gx = 0; gx < gw; gx++, k++) {
        const c = rgb(d, gx * o.cell + c2, gy * o.cell + c2);
        if (c === last[k]) { if (stable[k] < 65535) stable[k]++; } else stable[k] = 0;
        last[k] = c;
        if (stable[k] >= o.stableF && !occ[k] && !keep[k]) { bg[k] = c; bgOk[k] = 1; } // 物がいる所では背景を覚えない（体の中の一色の所が背景になって穴が開くので。残像は、かたまりごとの staticF で外す）
        const mv = moving[bandOf(gy)] > 0;
        if (mv && !bgOk[k] && !occ[k] && !keep[k]) { bg[k] = c; bgOk[k] = 1; } // 流れて新しく見えた所は、物がいなければ背景
        let isFg;
        if (ign[k]) isFg = false; // 説明で「無視してよい」と言われた所（点数・ゲージの帯など）
        else if (keep[k]) isFg = true; // 追っている物の色の点（止まっていても物のまま）
        else if (bgOk[k]) { let dd = dist(c, bg[k]); if (mv) { if (gx > 0 && bgOk[k - 1]) dd = Math.min(dd, dist(c, bg[k - 1])); if (gx < gw - 1 && bgOk[k + 1]) dd = Math.min(dd, dist(c, bg[k + 1])); } isFg = dd > o.diff; }
        else isFg = mv ? !!occ[k] : (f > o.stableF ? stable[k] < o.stableF : stable[k] < 2 && f > 2); // 背景をまだ覚えていないセルは、最近変わったら前景（流れている間は、物がいる所だけ前景）
        fg[k] = isFg ? 1 : 0; nfg += fg[k];
      }
      const fgFrac = nfg / (gw * gh);
      if (fgFrac > o.shiftFrac) { // 場面が動いた：背景を忘れて、動いたセルだけで見る
        if (fgFrac > 0.8) farHist.clear(); // 場面が丸ごと変わった（面・メニュー）：遠くで見た色も忘れる
        for (let k = 0; k < gw * gh; k++) { if (dist(last[k], bg[k]) > o.diff) bgOk[k] = 0; fg[k] = stable[k] < 2 ? 1 : 0; }
      }
      // ③ かたまり
      lab.fill(0); const blobs = [], lows = []; const stack = [];
      for (let k = 0; k < gw * gh; k++) {
        if (!fg[k] || lab[k]) continue;
        const id = blobs.length + lows.length + 1; let x0 = 1e9, y0 = 1e9, x1 = -1, y1 = -1, n = 0, sx = 0, sy = 0, unk = 0; const hist = new Map();
        stack.push(k); lab[k] = id;
        while (stack.length) {
          const p = stack.pop(), px = p % gw, py = (p / gw) | 0; n++; sx += px; sy += py; if (!bgOk[p]) unk++;
          if (px < x0) x0 = px; if (px > x1) x1 = px; if (py < y0) y0 = py; if (py > y1) y1 = py;
          const qc = q4(last[p]); hist.set(qc, (hist.get(qc) || 0) + 1);
          if (px > 0 && fg[p - 1] && !lab[p - 1]) { lab[p - 1] = id; stack.push(p - 1); }
          if (px < gw - 1 && fg[p + 1] && !lab[p + 1]) { lab[p + 1] = id; stack.push(p + 1); }
          if (py > 0 && fg[p - gw] && !lab[p - gw]) { lab[p - gw] = id; stack.push(p - gw); }
          if (py < gh - 1 && fg[p + gw] && !lab[p + gw]) { lab[p + gw] = id; stack.push(p + gw); }
        }
        if (n < o.minCells) { if (o.byte && n >= o.lowCells) lows.push({ id, n, x0, y0, x1, y1, cx: sx / n, cy: sy / n, sig: [...hist].sort((a, b) => b[1] - a[1]).slice(0, 8) }); continue; }
        let blobAlive = false;
        if (o.staticF) { // 残像：中身の 9 割以上が staticF コマ変わらない → 背景として覚えて、物にしない（alive：最近変わった点が少しでもあれば生きている物なので外さない）
          let st = 0, mvd = 0; for (let gy = y0; gy <= y1; gy++) for (let gx = x0; gx <= x1; gx++) { const q = gy * gw + gx; if (lab[q] === id) { if (stable[q] >= o.staticF) st++; if (stable[q] < o.aliveF) mvd++; } }
          const alive = o.alive && mvd >= Math.max(2, n * o.aliveFrac); blobAlive = alive;
          if (st >= n * 0.9 && !alive) { for (let gy = y0; gy <= y1; gy++) for (let gx = x0; gx <= x1; gx++) { const q = gy * gw + gx; if (lab[q] === id) { bg[q] = last[q]; bgOk[q] = 1; fg[q] = 0; } } continue; }
        }
        const bl = { id, n, x0, y0, x1, y1, cx: sx / n, cy: sy / n, sig: [...hist].sort((a, b) => b[1] - a[1]).slice(0, 8), weak: o.byte && f > o.warmF && unk > n * o.weakUnk, unkHi: unk > n * o.weakUnk, alive: blobAlive }; // weak：背景を覚えていない所が多い（自信の低い手がかり）
        blobs.push(bl);
      }
      if (E.debugBlobs) E.debugBlobs(blobs, lows, f, { bgOk, gw });
      // ④ 追う：近くて色が似た物から順に対応づける。1 つのかたまりに 2 つの物が入ったら、しるしの色の位置で分ける
      const C = o.cell, used = new Set(), pairs = [], cUsed = new Set();
      if (o.colorTrack && o.reweightEvery && f % o.reweightEvery === 0 && tracks.some(t => t.cmap)) { // 色の重みの付け直し：画面の残り（教わった物の窓と無視する所を除く）での割合 g で a/(a+g)
        const T = tracks.filter(t => t.cmap && t.cin), wins = T.map(t => { const rw = Math.max(t.rw || t.w, 16), rh = Math.max(t.rh || t.h, 16); return [Math.floor((t.x - rw * 0.6) / C), Math.ceil((t.x + rw * 0.6) / C), Math.floor((t.bottom - rh * 1.1) / C), Math.ceil(t.bottom / C) + 1]; });
        const gH = new Map(); let gT = 0;
        for (let gy = 0; gy < gh; gy++) for (let gx = 0; gx < gw; gx++) { const k = gy * gw + gx; if (ign[k] || wins.some(w => gx >= w[0] && gx <= w[1] && gy >= w[2] && gy <= w[3])) continue; const q = q4(last[k]); gH.set(q, (gH.get(q) || 0) + 1); gT++; }
        for (const t of T) { let aT = 0; for (const [, n] of t.cin) aT += n; let cref = 0;
          for (const [q, n] of t.cin) { const aa = n / (aT || 1), gg = (gH.get(q) || 0) / (gT || 1), w = aa / (aa + gg); if (w >= 0.5) { t.cmap.set(q, w); cref += n; } else t.cmap.delete(q); }
          if (t.cmap.size) t.cref = cref; else for (const [q, n] of t.cin) { t.cmap.set(q, 0.5); cref += n; t.cref = cref; } } // 全部消えたら元に戻す（何も追えなくなるよりは）
      }
      const taken = [];
      if (o.colorTrack) for (const t of tracks) { // 教わった物は色で追う。その枠にほぼ入るかたまりは、その物の一部として使い済みにする（名前の無い写しを作らない）
        if (!t.cmap) continue;
        const r = colorFind(t, o.claim ? taken : null); if (!r) continue;
        if (o.claim) taken.push([r.x0 * C, r.y0 * C, (r.x1 + 1) * C, (r.y1 + 1) * C]);
        upd(t, r.x0, r.y0, r.x1, r.y1, r.cx, r.cy, r.n, null); t.conf = Math.max(t.conf, Math.min(1, r.n / t.cref)); cUsed.add(t);
        for (const b of blobs) { const ix = Math.max(0, Math.min(b.x1, r.x1 + 1) - Math.max(b.x0, r.x0 - 1) + 1), iy = Math.max(0, Math.min(b.y1, r.y1 + 1) - Math.max(b.y0, r.y0 - 1) + 1); if (ix * iy >= (b.x1 - b.x0 + 1) * (b.y1 - b.y0 + 1) * 0.6) used.add(b); }
      }
      for (const t of tracks) for (const b of blobs) {
        if (cUsed.has(t) || used.has(b)) continue;
        const bx = b.cx * C, by = b.cy * C, dd = Math.hypot(bx - (t.x + t.vx), by - (t.y + t.vy));
        if (dd > o.maxJump + Math.min(t.w || 0, (b.x1 - b.x0 + 1) * C) / 2 + t.miss * 2) continue; // 許す距離は横幅で（背の高さでは広げない）
        const ss = sigSim(t.ref || t.sig, b.sig);
        if (t.age > 10 && ss < o.minSig) continue; // ⑥ 色がまるで違う（背景の絵など）なら同じ物と見なさない
        pairs.push([dd / o.maxJump - ss, t, b]);
      }
      pairs.sort((a, b) => a[0] - b[0]);
      const tUsed = new Set(cUsed), bTracks = new Map();
      for (const [, t, b] of pairs) { if (tUsed.has(t)) continue; tUsed.add(t); if (!bTracks.has(b)) bTracks.set(b, []); bTracks.get(b).push(t); }
      for (const [b, ts0] of bTracks) {
        used.add(b);
        for (const t of ts0) t.live = (t.live || 0) * 0.9 + (b.alive ? 0.1 : 0); // 生きている度合い（かたまりに動く点があったコマの割合）
        let ts = ts0;
        const named = o.byte ? ts.filter(t => t.name) : [];
        if (named.length && ts.length > named.length) { // 名前付きの物がいるかたまりでは、名前の無い物のうち、名前付きの物と色が似たもの（体の切れはし）は分け合えない。
          // 違う色の物（体に重なった飛び道具など）は残る。外れた物はこのコマ当たらなかった扱い
          const keep = ts.filter(t => t.name || named.every(k => sigSim(t.ref || t.sig, k.ref || k.sig) < o.shareSim));
          for (const t of ts0) if (!keep.includes(t)) tUsed.delete(t);
          ts = keep;
        }
        if (ts.length === 1) { upd(ts[0], b.x0, b.y0, b.x1, b.y1, b.cx, b.cy, b.n, b.sig); ts[0].weakF = b.unkHi ? (ts[0].weakF || 0) + 1 : 0; continue; }
        for (const t of ts) { // しるしの色に合うセルだけで、その物の位置を出す
          const keys = new Set(t.sig.slice(0, 4).map(a => a[0])); let n = 0, sx = 0, sy = 0, x0 = 1e9, y0 = 1e9, x1 = -1, y1 = -1, unk = 0;
          for (let gy = b.y0; gy <= b.y1; gy++) for (let gx = b.x0; gx <= b.x1; gx++) { const k = gy * gw + gx; if (lab[k] === b.id && keys.has(q4(last[k]))) { n++; sx += gx; sy += gy; if (!bgOk[k]) unk++; if (gx < x0) x0 = gx; if (gx > x1) x1 = gx; if (gy < y0) y0 = gy; if (gy > y1) y1 = gy; } }
          if (named.length && !t.name && f > o.warmF && unk > n * o.weakUnk) { tUsed.delete(t); continue; } // 名前付きの物と一緒のかたまりで、名前の無い物の中身が背景を覚えていない所ばかり（残像）なら外す
          if (n >= 2) upd(t, x0, y0, x1, y1, sx / n, sy / n, n, null); else t.miss++;
        }
      }
      if (o.byte) { // 2 段目：まだ当たっていない物に、弱い手がかり（小さいかたまり）を当てる（線が切れないように）
        const lp = [];
        for (const t of tracks) { if (tUsed.has(t) || t.age < 3) continue; for (const b of lows) { const dd = Math.hypot(b.cx * C - (t.x + t.vx), b.cy * C - (t.y + t.vy)); if (dd > o.maxJump / 2 + (t.w || 0) / 2) continue; const ss = sigSim(t.ref || t.sig, b.sig); if (ss < o.minSig) continue; lp.push([dd / o.maxJump - ss, t, b]); } }
        lp.sort((a, b) => a[0] - b[0]); const lUsed = new Set();
        for (const [, t, b] of lp) { if (tUsed.has(t) || lUsed.has(b)) continue; tUsed.add(t); lUsed.add(b); t.x = b.cx * C; t.y = b.cy * C; t.miss = 0; t.seenF = f; t.conf = t.conf * 0.9 + 0.03; t.age++; } // 位置だけ直す（大きさ・しるしは前のまま）
        // 3 段目：見失った名前付きの物を、新しいかたまりのしるしで拾い直す（遠くへ動いても・出直しても同じ番号）
        for (const b of blobs) { if (used.has(b)) continue; let best = null, bs = o.reidSim;
          for (const t of tracks) { if (!t.name || tUsed.has(t)) continue; const sz = b.n / (t.size || b.n); if (sz < 0.5 || sz > 2) continue; const ss = sigSim(t.ref || t.sig, b.sig); if (ss > bs) { bs = ss; best = t; } }
          if (best) { used.add(b); tUsed.add(best); best.vx = 0; best.vy = 0; best.ph = []; best.age = Math.max(best.age, 31); upd(best, b.x0, b.y0, b.x1, b.y1, b.cx, b.cy, b.n, b.sig); }
        }
      }
      for (const t of tracks) if (!tUsed.has(t) || t.miss > 0) { if (t.miss > 0 || !tUsed.has(t)) { if (!tUsed.has(t)) t.miss++; t.x += t.vx; t.vx *= 0.995; t.conf *= 0.9; } }
      for (const b of blobs) if (!used.has(b)) { const t = { id: nextId++, name: null, bornX: b.cx * C, bornY: b.cy * C, x: b.cx * C, y: b.cy * C, vx: 0, vy: 0, miss: 0, age: 0, sig: b.sig, ref: null, base: null, bh: [], ph: [], conf: 0.5, seenF: f }; upd(t, b.x0, b.y0, b.x1, b.y1, b.cx, b.cy, b.n, b.sig); tracks.push(t); }
      tracks = tracks.filter(t => t.miss <= (o.byte && t.name ? o.ttlNamed : o.ttl));
      // 二重の番号をまとめる：枠が大きく重なり、しるしも似ていれば、古い方（名前のある方）に残す
      for (let i = 0; i < tracks.length; i++) for (let j = i + 1; j < tracks.length; j++) {
        const a = tracks[i], b = tracks[j]; if (a.dead || b.dead || a.miss || b.miss) continue;
        const ix = Math.max(0, Math.min(a.x + a.w / 2, b.x + b.w / 2) - Math.max(a.x - a.w / 2, b.x - b.w / 2)), iy = Math.max(0, Math.min(a.bottom, b.bottom) - Math.max(a.bottom - a.h, b.bottom - b.h));
        const inter = ix * iy, small = Math.min(a.w * a.h, b.w * b.h);
        if (small > 0 && inter / small > 0.7 && sigSim(a.sig, b.sig) > 0.5) { const keep = (a.name && !b.name) || (!b.name && a.age >= b.age) ? a : b, drop = keep === a ? b : a; if (!keep.name && drop.name) keep.name = drop.name; drop.dead = true; }
      }
      tracks = tracks.filter(t => !t.dead);
      // 物がいる所（少し広げた枠）には、次のコマで背景を覚えない（止まっている人が背景に吸い込まれないように）
      occ.fill(0); keep.fill(0);
      if (o.alive) for (const t of tracks) { // 物の色を守る：枠（＋1 セル）の中で、その物のしるしの上位 6 色の点
        if (t.age < o.keepAge || t.miss > 10 || !(t.ref || t.sig) || !(t.name || (t.live || 0) > 0.5)) continue; // 名前の付いた物か、生きている物だけ
        const cols = new Set((t.ref || t.sig).slice(0, 6).map(a => a[0]));
        const kw = Math.max(t.w, t.rw || 0), kh = Math.max(t.h, t.rh || 0); // 説明で教わった大きさより縮めない（止まっている所が抜けて枠が縮むのを防ぐ）
        const x0 = Math.max(0, Math.floor((t.x - kw / 2) / C) - 1), x1 = Math.min(gw - 1, Math.ceil((t.x + kw / 2) / C) + 1), y0 = Math.max(0, Math.floor((t.bottom - kh) / C) - 1), y1 = Math.min(gh - 1, Math.ceil(t.bottom / C) + 1);
        for (let gy = y0; gy <= y1; gy++) for (let gx = x0; gx <= x1; gx++) { const k = gy * gw + gx; if (cols.has(q4(last[k]))) keep[k] = 1; }
      }
      // 名前が無く、ずっと背景を覚えていない所だけでできている物（切れはし）は、背景を覚えるのを止めない（byte）
      for (const t of tracks) { if (t.age < 3 || t.miss > 10) continue; if (o.byte && !t.name && (t.weakF || 0) > o.stableF) continue; const x0 = Math.max(0, Math.floor((t.x - t.w / 2) / C) - 2), x1 = Math.min(gw - 1, Math.ceil((t.x + t.w / 2) / C) + 2), y0 = Math.max(0, Math.floor((t.bottom - t.h) / C) - 2), y1 = Math.min(gh - 1, Math.ceil(t.bottom / C) + 2); for (let gy = y0; gy <= y1; gy++) occ.fill(1, gy * gw + x0, gy * gw + x1 + 1); }
      // ⑤ 遅い道
      if (f % o.slowEvery === 1) { findBars(d); rebind(); }
      readBars(d);
      const ms = now() - t0;
      perf.n++; perf.sum += ms; perf.last = ms; if (ms > perf.max) perf.max = ms; if (ms > o.budgetMs) perf.over++; perf.hist.push(ms); if (perf.hist.length > 300) perf.hist.shift();
      E.map = { f, ms, fg: Math.round(fgFrac * 100), tracks: tracks.filter(t => t.miss === 0 && t.conf >= o.minConf && (!o.byte || t.age >= o.birthF || t.name)).map(out), hidden: tracks.filter(t => t.miss > 0 || t.conf < o.minConf).filter(t => t.name || t.age > 20).map(out), lost: tracks.filter(t => t.miss > 0 && t.name).map(t => t.name), cam: cam.slice(), unsure: tracks.filter(t => t.name && t.conf < 0.5).map(t => t.name), bars: bars.map(b => ({ id: b.id, name: b.name, value: b.max ? b.len / b.max : 0, len: b.len, max: b.max, y: b.y, x0: b.x0, x1: b.x1, color: b.color, changed: b.changed })) };
      return E.map;
    }
    function upd(t, x0, y0, x1, y1, cx, cy, n, sig) {
      const C = o.cell, nx = cx * C, ny = cy * C;
      if (t.age > 0) { t.vx = t.vx * 0.6 + (nx - t.x) * 0.4; t.vy = t.vy * 0.6 + (ny - t.y) * 0.4; }
      const prevSize = t.size || n;
      if (sig) { const q = Math.min(1, sigSim(t.ref || t.sig, sig) + 0.2), sr = Math.min(n / prevSize, prevSize / n); t.conf = (t.conf || 0.5) * 0.6 + (0.6 * q + 0.4 * sr) * 0.4; } else t.conf = (t.conf || 0.5) * 0.8 + 0.1; // 分けて見つけた（くっついている）ときは少し下げる
      t.x = nx; t.y = ny; t.w = (x1 - x0 + 1) * C; t.h = (y1 - y0 + 1) * C; t.bottom = (y1 + 1) * C; t.size = n; t.miss = 0; t.age++; t.seenF = f;
      t.ph.push([f, nx, ny]); if (t.ph.length > 8) t.ph.shift();
      if (sig) t.sig = t.age < 30 || !t.sig ? sig : mergeSig(t.sig, sig);
      if (t.age === 30 && !t.ref) t.ref = t.sig; // 長く使うしるし（名前が付いたらメモのしるし）
      // いつもの足もと：最近の足もとのいちばん下（高さの値が大きい方）
      t.bh.push(t.bottom); if (t.bh.length > 120) t.bh.shift();
      t.base = t.name && floorY !== null ? floorY : Math.max(...t.bh); // 説明で床の高さを教わったら、名前の付いた物はそれを足もとの基準にする
      t.air = t.age > 20 && t.bottom < t.base - o.airPx;
    }
    function mergeSig(a, b) { const m = new Map(a.map(([k, v]) => [k, v * 0.9])); for (const [k, v] of b) m.set(k, (m.get(k) || 0) + v * 0.1); return [...m].sort((x, y) => y[1] - x[1]).slice(0, 8); }
    const out = t => ({ conf: Math.round(t.conf * 100) / 100, seenAgo: f - t.seenF, state: t.miss ? 'hidden' : 'visible', id: t.id, name: t.name, sigKey: t.sig ? t.sig.slice(0, 3).map(a => a[0]).sort().join('.') : '', x: Math.round(t.x), y: Math.round(t.y), w: t.w, h: t.h, bottom: t.bottom, vx: Math.round(t.vx * 10) / 10, vy: Math.round(t.vy * 10) / 10, air: !!t.air, size: t.size, age: t.age, taught: !!t.cmap, bornX: Math.round(t.bornX === undefined ? t.x : t.bornX), bornY: Math.round(t.bornY === undefined ? t.y : t.bornY) });

    // ゲージ：上下の帯で、同じ色が長く続く横の線（2 行続けて同じ）を探す
    function findBars(d) {
      bars = bars.filter(B => B.name || ((B.changed || f - B.born < 600 || bars.length < 8) && !(B.lowSince && f - B.lowSince > 60))); // 長さが変わらない候補（空の色の行など）と、短いまま 60 コマたった名前の無い候補（暗い画面の黒い線など）は片付ける（11-30 本物の画面で、残った黒い候補が本物のゲージをふさいでいた）
      for (const [a, b] of o.barBands) {
        for (let y = Math.floor(H * a) + 1; y < Math.floor(H * b) - 2; y += 2) {
          let x = 0;
          while (x < W) {
            const c = rgb(d, x, y); let e = x + 1; while (e < W && rgb(d, e, y) === c) e++;
            const len = e - x;
            if (len >= o.barMinLen && len < W * 0.95 && rgb(d, x + (len >> 1), y + 2) === c) {
              const same = bars.find(B => Math.abs(B.y - y) <= 12 && x < B.x1 && e > B.x0 && dist(B.color, c) < 30); // 同じ色で 12 ピクセル以内の重なる行＝同じゲージの別の段
              const faded = !same && bars.find(B => B.name && Math.abs(B.y - y) <= 12 && x < B.x1 && e > B.x0 && B.len < B.max * 0.1 && dist(B.color, c) < 150 && len >= o.barMinLen);
              if (faded) { faded.color = c; faded.changed = true; } // 名前の付いたゲージがほぼ 0 で、同じ所に似た色の長い線 → 色が変わった（画面が明るくなる途中で覚えた色など。11-30 本物でずっと 0 と読んだ）
              else if (same) { if (x < same.x0 || e > same.x1) { same.x0 = Math.min(same.x0, x); same.x1 = Math.max(same.x1, e); same.max = Math.max(same.max, same.x1 - same.x0); } } // 減った途中で見つけたゲージも、満タンの画面で本当の長さに広げる
              else if (!bars.some(B => Math.abs(B.y - y) <= 6 && x < B.x1 && e > B.x0)) bars.push({ id: 'b' + (nextBar++), name: null, y, x0: x, x1: e, color: c, len, max: len, born: f, changed: false });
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
        if (n < o.barMinLen / 2) { if (!B.lowSince) B.lowSince = f; } else B.lowSince = 0;
      }
    }
    // 名前のメモから付け直す：名前の無い物に、同じ名前の物がいまいなければ、しるしが一番似たものを当てる
    function rebind() {
      for (const t of tracks) if (t.name && t.age > 30 && !t.cmap) { const r = memo.tracks.find(r => r.name === t.name); if (r && sigSim(r.sig, t.sig) < 0.15) t.name = null; } // しるしが離れたら名前を外す（説明で教わった物は外さない）
      for (const r of memo.tracks) {
        if (tracks.some(t => t.name === r.name && (t.miss === 0 || t.cmap))) continue; // 説明で教わった物は、隠れていても名前を他へ移さない
        let best = null, bs = 0.35;
        for (const t of tracks) { if (t.name || t.miss || t.age < 5 || (r.size && t.size < r.size * 0.4)) continue; let s = sigSim(r.sig, t.sig); if (r.near) s -= Math.hypot(t.x - r.near[0], t.y - r.near[1]) / (W * 4); if (s > bs) { bs = s; best = t; } }
        if (best) { for (const t of tracks) if (t.name === r.name) t.name = null; best.name = r.name; best.ref = r.sig; }
      }
      for (const r of memo.bars) for (const B of bars) if (!B.name && Math.abs(B.y - r.y) <= 6 && Math.abs((B.x0 + B.x1) / 2 - r.cx) < 40) B.name = r.name;
    }
    E.step = step;
    E.name = (id, name, opts) => { // 物かゲージに名前を付けて、メモに残す
      const t = tracks.find(t => t.id === id);
      if (t) { for (const u of tracks) if (u.name === name) u.name = null; t.name = name; t.ref = t.sig; memo.tracks = memo.tracks.filter(r => r.name !== name).concat([{ name, sig: t.sig, size: t.size, near: opts && opts.keepPlace ? [t.x, t.y] : null }]); return true; }
      const B = bars.find(b => b.id === id);
      if (B) { B.name = name; memo.bars = memo.bars.filter(r => r.name !== name).concat([{ name, y: B.y, cx: (B.x0 + B.x1) / 2 }]); return true; }
      return false;
    };
    // 最初の説明（11-30 カオル「最初に画面のキャラとかの基本情報を教えてあげれば？」）：誰が説明しても（Claude・Haiku・設定）同じ入口
    // b = { actors:[{ name, id か box:[x,y,w,h] }], ignore:[[x,y,w,h]…], floor: y }
    // 物の色：枠の中にあって、枠のすぐ外（3 セルの輪）にはあまり無い色＝その物の色。名前・色・大きさを覚え、止まっていても物のまま（alive の守り）
    E.brief = b => {
      if (!W) return 'まだ画面を見ていない';
      const out = [], C = o.cell, used = new Set();
      // 物の色の重み：枠の中での割合 a と、画面の残り（どの枠にも・無視する所にも入らない所）での割合 g から a/(a+g)。その物にだけ多い色ほど 1 に近い
      const boxes = (b.actors || []).map(a => a.box || (() => { const u = a.id !== undefined ? tracks.find(v => v.id === a.id) : null; return u ? [u.x - u.w / 2, u.bottom - u.h, u.w, u.h] : null; })());
      const inAny = (gx, gy) => boxes.some(bx => bx && gx * C + C / 2 >= bx[0] && gx * C + C / 2 <= bx[0] + bx[2] && gy * C + C / 2 >= bx[1] && gy * C + C / 2 <= bx[1] + bx[3]);
      const gH = new Map(); let gT = 0;
      for (let gy = 0; gy < gh; gy++) for (let gx = 0; gx < gw; gx++) { const k = gy * gw + gx; if (inAny(gx, gy) || (b.ignore && ign[k])) continue; const q = q4(last[k]); gH.set(q, (gH.get(q) || 0) + 1); gT++; }
      if (b.ignore) { ign.fill(0); for (const [x, y, w, h] of b.ignore) for (let gy = Math.max(0, Math.floor(y / C)); gy <= Math.min(gh - 1, Math.floor((y + h) / C)); gy++) for (let gx = Math.max(0, Math.floor(x / C)); gx <= Math.min(gw - 1, Math.floor((x + w) / C)); gx++) ign[gy * gw + gx] = 1; out.push('無視する所 ' + b.ignore.length); }
      if (b.floor !== undefined) { floorY = b.floor; out.push('床 ' + b.floor); }
      for (const a of b.actors || []) {
        let t = a.id !== undefined ? tracks.find(u => u.id === a.id) : null;
        const box = a.box || (t ? [t.x - t.w / 2, t.bottom - t.h, t.w, t.h] : null); if (!box) { out.push(a.name + '：枠が無い'); continue; }
        const gx0 = Math.max(0, Math.floor(box[0] / C)), gx1 = Math.min(gw - 1, Math.floor((box[0] + box[2]) / C)), gy0 = Math.max(0, Math.floor(box[1] / C)), gy1 = Math.min(gh - 1, Math.floor((box[1] + box[3]) / C));
        const inH = new Map(), ring = new Map();
        for (let gy = Math.max(0, gy0 - 3); gy <= Math.min(gh - 1, gy1 + 3); gy++) for (let gx = Math.max(0, gx0 - 3); gx <= Math.min(gw - 1, gx1 + 3); gx++) { const q = q4(last[gy * gw + gx]), inside = gx >= gx0 && gx <= gx1 && gy >= gy0 && gy <= gy1, m = inside ? inH : ring; m.set(q, (m.get(q) || 0) + 1); }
        const sig = [...inH].filter(([q, n]) => n >= 3 && (ring.get(q) || 0) < n / 4).sort((x, y) => y[1] - x[1]).slice(0, 8);
        let aT = 0; for (const [, n] of inH) aT += n;
        const cmap = new Map(); let cref = 0;
        for (const [q, n, w] of [...inH].filter(([q, n]) => n >= 3 && !(o.depth && (farHist.get(q) || 0) > Math.max(8, o.farRatio * n))).map(([q, n]) => { const aa = n / aT, gg = (gH.get(q) || 0) / (gT || 1); return [q, n, aa / (aa + gg)]; }).filter(x => x[2] >= 0.5).sort((x, y) => y[1] * y[2] - x[1] * x[2]).slice(0, 12)) { cmap.set(q, w); cref += n; }
        if (!t) { let bo = 0; for (const u of tracks) { if (used.has(u) || u.miss) continue; const ix = Math.max(0, Math.min(u.x + u.w / 2, box[0] + box[2]) - Math.max(u.x - u.w / 2, box[0])), iy = Math.max(0, Math.min(u.bottom, box[1] + box[3]) - Math.max(u.bottom - u.h, box[1])), ov = ix * iy; if (ov < box[2] * box[3] * 0.4 || ov < u.w * u.h * 0.4) continue; if (ov > bo) { bo = ov; t = u; } } } // 枠と大きく重なり、枠よりずっと大きくない物だけ使う（2 人を包む大きな物は使わない）
        if (!t) { t = { id: nextId++, name: null, x: box[0] + box[2] / 2, y: box[1] + box[3] / 2, vx: 0, vy: 0, miss: 0, age: o.keepAge, sig, ref: null, base: null, bh: [], ph: [], conf: 0.6, seenF: f, w: box[2], h: box[3], bottom: box[1] + box[3], size: sig.reduce((s, x) => s + x[1], 0) }; tracks.push(t); }
        for (const u of tracks) if (u.name === a.name && u !== t) u.name = null;
        used.add(t);
        if (o.colorTrack && cmap.size) { t.cmap = cmap; t.cref = cref; t.cin = new Map([...inH].filter(([q, n]) => n >= 3 && cmap.has(q))); }
        Object.assign(t, { name: a.name, ref: sig.length ? sig : t.sig, live: 1, rw: box[2], rh: box[3], briefed: f, age: Math.max(t.age, o.keepAge), x: box[0] + box[2] / 2, bottom: box[1] + box[3], w: Math.max(t.w, box[2]), h: Math.max(t.h, box[3]) });
        memo.tracks = memo.tracks.filter(r => r.name !== a.name).concat([{ name: a.name, sig: t.ref, size: t.size, near: null }]);
        out.push(a.name + '＝' + t.id + '（色 ' + sig.length + '・追う色 ' + cmap.size + '）');
      }
      return out.join('・');
    };
    E.byName = n => (E.map && E.map.tracks.find(t => t.name === n)) || null;           // 見えている物だけ
    E.find = n => (E.map && (E.map.tracks.find(t => t.name === n) || E.map.hidden.find(t => t.name === n))) || null; // 隠れている物も（state・conf・見積もった位置）
    // ③ n コマ先の位置：最近 8 コマの位置から、横はまっすぐ、縦は放物線（重さで落ちる）で延ばす
    E.predict = (n, ahead) => {
      const t = tracks.find(t => t.name === n || t.id === n); if (!t || t.ph.length < 3) return t ? { x: t.x, y: t.y } : null;
      const P = t.ph, f0 = P[P.length - 1][0], ts = P.map(p => p[0] - f0), T = f + (ahead || 1) - f0;
      const fit = (vals, deg) => { // 最小二乗（1 次か 2 次）
        const m = ts.length; let s0 = m, s1 = 0, s2 = 0, s3 = 0, s4 = 0, y0 = 0, y1 = 0, y2 = 0;
        for (let i = 0; i < m; i++) { const x = ts[i], y = vals[i]; s1 += x; s2 += x * x; s3 += x * x * x; s4 += x * x * x * x; y0 += y; y1 += x * y; y2 += x * x * y; }
        if (deg === 1) { const den = s0 * s2 - s1 * s1 || 1; const b = (s0 * y1 - s1 * y0) / den, a = (y0 - b * s1) / s0; return a + b * T; }
        const A = [[s0, s1, s2], [s1, s2, s3], [s2, s3, s4]], Y = [y0, y1, y2];
        const det = M => M[0][0] * (M[1][1] * M[2][2] - M[1][2] * M[2][1]) - M[0][1] * (M[1][0] * M[2][2] - M[1][2] * M[2][0]) + M[0][2] * (M[1][0] * M[2][1] - M[1][1] * M[2][0]);
        const D = det(A); if (Math.abs(D) < 1e-9) return vals[vals.length - 1];
        const c = [0, 1, 2].map(j => det(A.map((row, i) => row.map((v, k) => k === j ? Y[i] : v))) / D);
        return c[0] + c[1] * T + c[2] * T * T;
      };
      return { x: Math.round(fit(P.map(p => p[1]), 1)), y: Math.round(fit(P.map(p => p[2]), P.length >= 5 ? 2 : 1)), conf: Math.round(t.conf * 100) / 100 };
    };
    E.bar = n => (E.map && E.map.bars.find(b => b.name === n)) || null;
    E.forget = () => { tracks = []; bars = []; if (bgOk) bgOk.fill(0); if (ign) ign.fill(0); floorY = null; };
    E.stats = () => { const h = perf.hist.slice().sort((a, b) => a - b); return { avg: perf.n ? Math.round(perf.sum / perf.n * 100) / 100 : 0, p95: h.length ? Math.round(h[Math.floor(h.length * 0.95)] * 100) / 100 : 0, max: Math.round(perf.max * 100) / 100, over: perf.over, n: perf.n }; };
    E.exportMemo = () => JSON.stringify(memo);
    E.importMemo = s => { const m = typeof s === 'string' ? JSON.parse(s) : s; memo.tracks = m.tracks || []; memo.bars = m.bars || []; };
    return E;
  }
  root.createEye = createEye;
  if (typeof module !== 'undefined') module.exports = { createEye };
})(typeof globalThis !== 'undefined' ? globalThis : this);
