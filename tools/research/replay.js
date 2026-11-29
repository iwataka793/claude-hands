// 記録（rec.js）のコマを目に流して測る v1（2026-11-30）。ページの中で動かす（記録を外に出さない・本物のブラウザの速さで測る）
// 使い方：await EYEOF('<コミット>') → createEye（グローバルを書き換えない）。await replayEye(REC, mk, { cfg: SF2_RYU, from: <採点を始める記録の番号>, sheetAt: [番号…] })
// 返すもの：自分・相手が名前付きで見えた割合（点）・その大きさ（高さの中央値）・名前の無い物の数・目の時間・確かめ用のシート（番号の枠）
(function (root) {
  root.EYEOF = async ref => { const t = await (await fetch('https://raw.githubusercontent.com/iwataka793/claude-hands/' + ref + '/tools/research/eye.js', { cache: 'no-store' })).text(); const box = {}; new Function('globalThis', 'module', t)(box, undefined); return box.createEye; };
  const med = a => { if (!a.length) return null; const s = a.slice().sort((x, y) => x - y); return Math.round(s[s.length >> 1]); };
  const p95 = a => { if (!a.length) return null; const s = a.slice().sort((x, y) => x - y); return Math.round(s[Math.floor(s.length * 0.95)] * 10) / 10; };
  root.replayEye = async (R, mkEye, opt) => {
    opt = opt || {};
    const list = [...R.buf.values()].sort((a, b) => a.i - b.i);
    const cv = document.createElement('canvas'); cv.width = 512; cv.height = 448; const cx = cv.getContext('2d', { willReadFrequently: true });
    const eye = mkEye(Object.assign({}, (opt.cfg && opt.cfg.eye) || {}, opt.eyeOpt || {})), B = { eye, f: 0 };
    const st = { n: 0, me: 0, op: 0, both: 0, unnamed: [], ms: [], meH: [], opH: [], swapMe: 0 }, sheets = [];
    const sheetAt = new Set(opt.sheetAt || []); let lastMe = null;
    for (const x of list) {
      const bmp = await createImageBitmap(x.b); cx.drawImage(bmp, 0, 0); bmp.close();
      const img = cx.getImageData(0, 0, 512, 448);
      const t0 = performance.now(); const map = eye.step(img); st.ms.push(performance.now() - t0);
      B.f++; if (opt.cfg && opt.cfg.autoName && !opt.noAutoName) opt.cfg.autoName(B, map);
      if (opt.brief && x.i === opt.brief.at) st.briefed = eye.brief(opt.brief.info); // 最初の説明
      if (opt.gridAt === x.i) { const g = document.createElement('canvas'); g.width = 512; g.height = 448; const gc = g.getContext('2d'); gc.drawImage(cv, 0, 0); gc.strokeStyle = 'rgba(0,255,255,0.6)'; gc.fillStyle = '#0ff'; gc.font = '10px sans-serif'; for (let v = 0; v <= 512; v += 32) { gc.beginPath(); gc.moveTo(v, 0); gc.lineTo(v, 448); gc.stroke(); gc.fillText(String(v), v + 1, 10); } for (let v = 0; v <= 448; v += 32) { gc.beginPath(); gc.moveTo(0, v); gc.lineTo(512, v); gc.stroke(); gc.fillText(String(v), 1, v - 1); } st.grid = g.toDataURL('image/png'); }
      if (sheetAt.has(x.i)) { const th = document.createElement('canvas'); th.width = 256; th.height = 224; const tc = th.getContext('2d'); tc.drawImage(cv, 0, 0, 256, 224); tc.lineWidth = 1; for (const t of map.tracks) { tc.strokeStyle = t.name === 'me' ? '#0f0' : t.name === 'opponent' ? '#f0f' : '#ff0'; tc.strokeRect((t.x - t.w / 2) / 2, (t.bottom - t.h) / 2, t.w / 2, t.h / 2); } tc.fillStyle = '#fff'; tc.font = '10px sans-serif'; tc.fillText(x.i + ' 物' + map.tracks.length, 2, 220); sheets.push(th); }
      if (x.i < (opt.from || 0)) continue;
      st.n++;
      const me = eye.byName('me'), op = eye.byName('opponent');
      if (me) { st.me++; st.meH.push(me.h); if (lastMe && Math.abs(me.x - lastMe) > 60) st.swapMe++; lastMe = me.x; }
      if (op) { st.op++; st.opH.push(op.h); }
      if (me && op) st.both++;
      st.unnamed.push(map.tracks.filter(t => !t.name).length);
    }
    let sheet = null;
    if (sheets.length) { const cols = Math.min(4, sheets.length), rows = Math.ceil(sheets.length / cols), o = document.createElement('canvas'); o.width = 256 * cols; o.height = 224 * rows; const oc = o.getContext('2d'); sheets.forEach((s, k) => oc.drawImage(s, (k % cols) * 256, Math.floor(k / cols) * 224)); sheet = o.toDataURL('image/jpeg', 0.8); }
    const pct = v => st.n ? Math.round(v / st.n * 100) : null;
    return { grid: st.grid || null, '説明': st.briefed || null, '採点したコマ': st.n, '自分が見えた（点）': pct(st.me), '相手が見えた（点）': pct(st.op), '両方（点）': pct(st.both), '自分の高さ（中央値）': med(st.meH), '相手の高さ（中央値）': med(st.opH), '自分が 1 コマで 60 以上飛んだ回数': st.swapMe, '名前の無い物（平均）': Math.round(st.unnamed.reduce((a, b) => a + b, 0) / (st.unnamed.length || 1)), '目（ミリ秒 平均／95%）': (Math.round(st.ms.reduce((a, b) => a + b, 0) / st.ms.length * 10) / 10) + '／' + p95(st.ms), sheet };
  };
})(typeof globalThis !== 'undefined' ? globalThis : this);
