// 本物の CPU 戦（完成の基準③）：名前の付いた目（EYEC・vision/eyebench/ingamecpu.js）で選手（player-sf2.js）の 2 人の位置を決める（2026-12-06）
// 先に：window.EYEBUF・EYEC（ingamecpu.js）・SF（player-sf2.js）。使い方：const L = await SF2LIVE.start({ me: 0 })（0＝RYU）
// 基準③：名前の取り違えの間に受けたダメージがほぼ 0
//   取り違えの見つけ方：リュウは白い道着。RYU と名の付いた枠の中の白の割合が、相手の枠より低いコマ＝取り違えの疑い（見本の絵を残して目で確かめる）
// 記録：L.rows（答えごと：[SF のコマ, 自分 x, 自分の下, 相手 x, 相手の下, 名前の並び, 自分の体力, 相手の体力, 白(自分), 白(相手)]）
//   L.sus（疑いのコマの番号）・L.shots（疑いのコマの絵：256×224 の JPEG・最大 120 枚）・L.report()
(function (root) {
  const Y0 = 150; // player-sf2.js の帯の上（op.low・op.top はここからの高さ）
  function whiteFrac(ctx, b) {
    const x0 = Math.max(0, b[0] | 0), y0 = Math.max(0, b[1] | 0), w = Math.min(512 - x0, b[2] | 0), h = Math.min(448 - y0, b[3] | 0);
    if (w < 4 || h < 4) return 0;
    const d = ctx.getImageData(x0, y0, w, h).data; let n = 0, t = 0;
    for (let i = 0; i < d.length; i += 8) { t++; if (d[i] > 200 && d[i + 1] > 200 && d[i + 2] > 190) n++; }
    return n / t;
  }
  async function start(opt) {
    opt = opt || {};
    const ME = opt.me === undefined ? 0 : opt.me, SF = root.SF;
    if (!SF) throw new Error('SF（player-sf2.js）が無い');
    const cv = document.querySelector('canvas');
    const g = document.createElement('canvas'); g.width = 512; g.height = 448;
    const gx = g.getContext('2d', { willReadFrequently: true });
    const th = document.createElement('canvas'); th.width = 256; th.height = 224; const tx = th.getContext('2d');
    const L = { rows: [], sus: [], shots: [], me: null, op: null, at: -1 };
    const pick = bs => { const m = bs.filter(b => b[5] === ME).sort((a, c) => c[4] - a[4])[0] || null; const o = bs.filter(b => b[5] !== ME).sort((a, c) => c[4] - a[4])[0] || null; return [m, o]; };
    L.E = await root.EYEC.start({
      n: opt.n || 4,
      onAnswer: m => {
        const bs = m.boxes.filter(b => b[4] >= 0.3), [mb, ob] = pick(bs);
        if (mb) L.me = Math.round(mb[0] + mb[2] / 2);
        if (ob) L.op = { x: Math.round(ob[0] + ob[2] / 2), low: Math.round(ob[1] + ob[3] - Y0), top: Math.round(ob[1] - Y0), f: SF.f, w: Math.round(ob[2]), name: ob[5] };
        if (mb || ob) L.at = SF.f;
        if (!SF.fight) return;
        gx.drawImage(cv, 0, 0);
        const wm = mb ? whiteFrac(gx, mb) : -1, wo = ob ? whiteFrac(gx, ob) : -1;
        L.rows.push([SF.f, mb ? L.me : -1, mb ? Math.round(mb[1] + mb[3]) : -1, ob ? L.op.x : -1, ob ? Math.round(ob[1] + ob[3]) : -1, bs.map(b => b[5]).sort().join(','), SF.life[0], SF.life[1], Math.round(wm * 100), Math.round(wo * 100)]);
        if (L.rows.length > 200000) L.rows.shift();
        // 疑い：RYU の枠が相手より白くない（どちらも見えているコマ）・RYU が 2 つ
        const two = bs.filter(b => b[5] === ME).length >= 2;
        if ((mb && ob && wm + 0.02 < wo) || two) {
          L.sus.push(SF.f);
          if (L.shots.length < 120 && (!L.lastShot || SF.f - L.lastShot > 30)) {
            L.lastShot = SF.f; tx.drawImage(cv, 0, 0, 256, 224); tx.lineWidth = 2;
            for (const b of bs) { tx.strokeStyle = b[5] === ME ? '#0f0' : '#f0f'; tx.strokeRect(b[0] / 2, b[1] / 2, b[2] / 2, b[3] / 2); }
            L.shots.push([SF.f, th.toDataURL('image/jpeg', 0.7)]);
          }
        }
      },
    });
    SF.extEye = () => (L.me !== null && L.op && SF.f - L.at < 10 ? { me: L.me, op: L.op } : { me: null, op: null });
    // まとめ：疑いのコマを 10 コマ以内でつないで区間にし、区間の中で減った自分の体力（受けたダメージ）を数える
    L.report = () => {
      const R = L.rows, fights = R.length; const seg = [];
      for (const f of L.sus) { const s = seg[seg.length - 1]; if (s && f - s[1] <= 10) s[1] = f; else seg.push([f, f]); }
      let dmg = 0, dmgAll = 0;
      for (let i = 1; i < R.length; i++) { const d = R[i - 1][6] - R[i][6]; if (d > 0 && d < 100 && R[i][0] - R[i - 1][0] < 10) { dmgAll += d; if (seg.some(s => R[i][0] >= s[0] && R[i][0] <= s[1] + 30)) dmg += d; } }
      const both = R.filter(r => r[1] >= 0 && r[3] >= 0).length;
      return { answers: fights, bothSeen: Math.round(both / Math.max(1, fights) * 100), susFrames: L.sus.length, segments: seg.length, dmgInSus: dmg, dmgAll, rounds: SF.log.length, wins: SF.log.filter(r => r.win).length };
    };
    L.stop = () => { SF.extEye = null; L.E.stop(); };
    root.SF2LIVE_L = L;
    return L;
  }
  root.SF2LIVE = { start, whiteFrac };
})(typeof window !== 'undefined' ? window : globalThis);
