// 本物の CPU 戦（完成の基準③）：名前の付いた目（EYEC・vision/eyebench/ingamecpu.js）で選手（player-sf2.js）の 2 人の位置を決める（2026-12-06）
// 先に：window.EYEBUF・EYEC（ingamecpu.js）・SF（player-sf2.js）。使い方：const L = await SF2LIVE.start({ me: 0 })（0＝RYU）
// 基準③：名前の取り違えの間に受けたダメージがほぼ 0
//   取り違えの見つけ方（RESEARCH-DESIGN「ラウンドの始めの色で数える」）：ラウンドの始め（体力が 2 本とも満タン・枠が 2 つ・離れている）に、
//   左＝1P＝自分・右＝相手の名札（枠の中の色の割合 64 色。eye2.js の tagOf と同じ）を覚える。以後、2 つの枠が離れているコマで、
//   自分の名の枠の色が相手の名札の方に近い（または相手の名の枠が自分の名札に近い）＝取り違えの疑い（見本の絵を残して目で確かめる）
//   （白の割合で見る形は、ブランカの明るい肌を白と数えて疑いが 9% も出たのでやめた）
// 記録：L.rows（答えごと：[SF のコマ, 自分 x, 自分の下, 相手 x, 相手の下, 名前の並び, 自分の体力, 相手の体力, 白(自分), 白(相手)]）
//   （白(自分)・白(相手) の所は、名札の差×100：自分の名の枠が「相手の名札までの近さ − 自分の名札までの近さ」・相手の名の枠はその逆。負＝取り違えの疑い。測れないコマは null）
//   L.differ（追い方と名前だけの形で自分・相手が違ったコマ。絵の上の白い点＝追い方の自分・黄色い点＝追い方の相手）
//   L.raw（答えごとの枠そのもの：[SF のコマ, 自分の体力, 相手の体力, [[x,y,w,h,確かさ×100,名前の番号]…]]。追い方を作業場で比べ直すため）
//   L.starts（ラウンドの始め：[コマ, 左の名前, 右の名前]）・L.sus（疑いのコマの番号）・L.shots（疑いのコマの絵：256×224 の JPEG・10 コマおき・最大 400 枚）・L.report()
(function (root) {
  const Y0 = 150; // player-sf2.js の帯の上（op.low・op.top はここからの高さ）
  function tagOf(ctx, b) {
    const x0 = Math.max(0, b[0] | 0), y0 = Math.max(0, b[1] | 0), w = Math.min(512 - x0, b[2] | 0), h = Math.min(448 - y0, b[3] | 0), t = new Float64Array(64);
    if (w < 4 || h < 4) return null;
    const d = ctx.getImageData(x0, y0, w, h).data; let n = 0;
    for (let i = 0; i < d.length; i += 4) { t[(d[i] >> 6) * 16 + (d[i + 1] >> 6) * 4 + (d[i + 2] >> 6)]++; n++; }
    for (let i = 0; i < 64; i++) t[i] /= n; return t;
  }
  const tdist = (a, b) => { let s = 0; for (let i = 0; i < 64; i++) s += Math.abs(a[i] - b[i]); return s / 2; };
  const iou = (a, b) => { const ix = Math.max(0, Math.min(a[0] + a[2], b[0] + b[2]) - Math.max(a[0], b[0])), iy = Math.max(0, Math.min(a[1] + a[3], b[1] + b[3]) - Math.max(a[1], b[1])), i = ix * iy; return i / (a[2] * a[3] + b[2] * b[3] - i + 1e-9); };
  function whiteFrac(ctx, b) {
    const x0 = Math.max(0, b[0] | 0), y0 = Math.max(0, b[1] | 0), w = Math.min(512 - x0, b[2] | 0), h = Math.min(448 - y0, b[3] | 0);
    if (w < 4 || h < 4) return 0;
    const d = ctx.getImageData(x0, y0, w, h).data; let n = 0, t = 0;
    for (let i = 0; i < d.length; i += 8) { t++; if (d[i] > 200 && d[i + 1] > 200 && d[i + 2] > 190) n++; }
    return n / t;
  }
  // 2 人を追う（自分・相手）：名前と「人は瞬間移動しない」を合わせて、答えの枠を自分・相手に割り当てる（2026-12-06 夜）
  //   わけ：名前だけ（RYU の名の枠＝自分）だと、ケンにだけ枠が出てその名前が RYU のコマ（ケン戦）・リュウの枠の名前が KEN のコマ（ダルシム戦）で、
  //   自分と相手が入れ替わった（受けたダメージが入る間に 4〜17 コマ）
  //   費用：位置（前の位置と速さから見積もった所との差 ÷ posScale。新しい追いが無いときは 0）＋名前（自分なら RYU で 0・相手の名で wrong・ほかの名で other）。
  //   相手の名はラウンドの始めの答えで多い方（ME 以外）。割り当てない（none）も選べる。費用の合計がいちばん小さい組を選ぶ
  function makeTracker(ME, o) {
    o = Object.assign({ posScale: 30, posCap: 1.8, none: 2.5, other: 0.5, otherHas: 2.0, wrong: 1.0, fresh: 20, vMax: 10 }, o || {});
    // 位置の費用は posCap で頭打ち（構えで枠の真ん中が動いても、名前の合う枠は必ず割り当てる：none ＞ posCap）。
    //   名前の合わない枠だけ、位置の近い方の人に割り当てる（ケンにだけ出た RYU の枠は、相手のいた所に近いので相手）。12-06 夜：none 1.2 だと名前の合う枠も 12% のコマで捨てていた
    //   none 2.5（＞ other＋posCap）：ほかの名の枠しか無いときは離れていても割り当てる（転がるブランカを DHALSIM と見たコマで、相手を見失っていた。none 2.0 のとき）
    const T = { o };
    T.reset = () => { T.me = null; T.op = null; T.opCls = null; T.cnt = {}; };
    T.reset();
    const cx = b => b[0] + b[2] / 2, cy = b => b[1] + b[3] / 2;
    const pos = (t, b, f) => { if (!t || f - t.f > o.fresh) return 0; const px = t.x + t.vx * (f - t.f); return Math.min(o.posCap, Math.hypot(cx(b) - px, (cy(b) - t.y) * 0.5) / o.posScale); };
    const upd = (t, b, f) => { const x = cx(b), y = cy(b); if (!t || f - t.f > o.fresh) return { x, y, vx: 0, f }; const dt = Math.max(1, f - t.f); return { x, y, vx: Math.max(-o.vMax, Math.min(o.vMax, 0.5 * t.vx + 0.5 * (x - t.x) / dt)), f }; };
    T.step = (f, bs) => {
      if (T.opCls === null) { for (const b of bs) if (b[5] !== ME) T.cnt[b[5]] = (T.cnt[b[5]] || 0) + 1; const top = Object.entries(T.cnt).sort((a, c) => c[1] - a[1])[0]; if (top && top[1] >= 10) T.opCls = +top[0]; }
      // ほかの名の枠は、その人の名の枠がほかに無いときだけ安く（燃えているリュウを KEN と見たコマなど）。その人の名の枠があれば、そちらを選ぶ（投げられたリュウが離れて RYU の枠になったコマ）
      const hasMe = bs.some(b => b[5] === ME), hasOp = T.opCls !== null && bs.some(b => b[5] === T.opCls);
      const cMe = c => c === ME ? 0 : (T.opCls === null || c === T.opCls ? o.wrong : (hasMe ? o.otherHas : o.other));
      const cOp = c => c === ME ? o.wrong : (T.opCls === null || c === T.opCls ? 0 : (hasOp ? o.otherHas : o.other));
      let best = [Infinity, -1, -1];
      for (let i = -1; i < bs.length; i++) for (let j = -1; j < bs.length; j++) {
        if (i >= 0 && i === j) continue;
        const c = (i < 0 ? o.none : pos(T.me, bs[i], f) + cMe(bs[i][5])) + (j < 0 ? o.none : pos(T.op, bs[j], f) + cOp(bs[j][5]));
        if (c < best[0]) best = [c, i, j];
      }
      const mb = best[1] >= 0 ? bs[best[1]] : null, ob = best[2] >= 0 ? bs[best[2]] : null;
      if (mb) T.me = upd(T.me, mb, f); if (ob) T.op = upd(T.op, ob, f);
      return [mb, ob];
    };
    return T;
  }
  async function start(opt) {
    opt = opt || {};
    const ME = opt.me === undefined ? 0 : opt.me, SF = root.SF;
    if (!SF) throw new Error('SF（player-sf2.js）が無い');
    const cv = document.querySelector('canvas');
    const g = document.createElement('canvas'); g.width = 512; g.height = 448;
    const gx = g.getContext('2d', { willReadFrequently: true });
    const th = document.createElement('canvas'); th.width = 256; th.height = 224; const tx = th.getContext('2d');
    const L = { rows: [], raw: [], sus: [], differ: [], shots: [], starts: [], me: null, op: null, at: -1 };
    // 名前だけで選ぶ形（前の形。opt.track === false のとき）
    const pickByName = bs => { const m = bs.filter(b => b[5] === ME).sort((a, c) => c[4] - a[4])[0] || null; const o = bs.filter(b => b[5] !== ME).sort((a, c) => c[4] - a[4])[0] || null; return [m, o]; };
    const T = L.T = makeTracker(ME, opt.trackOpt);
    let roundF0 = null;
    const pick = bs => { if (opt.track === false) return pickByName(bs); const r0 = SF.round ? SF.round.f0 : null; if (r0 !== roundF0) { roundF0 = r0; T.reset(); } return T.step(SF.f, bs); };
    L.E = await root.EYEC.start({
      n: opt.n || 4,
      onAnswer: m => {
        const bs = m.boxes.filter(b => b[4] >= 0.3), [mb, ob] = pick(bs), [nm, no] = pickByName(bs);
        const differ = opt.track !== false && (mb !== nm || ob !== no); // 追い方が名前だけの形と違う答えを出したコマ（絵を残して、どちらが正しいか目で確かめる）
        if (mb) L.me = Math.round(mb[0] + mb[2] / 2);
        if (ob) L.op = { x: Math.round(ob[0] + ob[2] / 2), low: Math.round(ob[1] + ob[3] - Y0), top: Math.round(ob[1] - Y0), f: SF.f, w: Math.round(ob[2]), name: ob[5] };
        if (mb || ob) L.at = SF.f;
        if (!SF.fight) return;
        L.raw.push([SF.f, SF.life[0], SF.life[1], bs.map(b => [Math.round(b[0]), Math.round(b[1]), Math.round(b[2]), Math.round(b[3]), Math.round(b[4] * 100), b[5]])]);
        if (L.raw.length > 200000) L.raw.shift();
        gx.drawImage(cv, 0, 0);
        // ラウンドの始めの名札（左＝自分。目の名前は使わない）
        if (SF.round && L.tagF0 !== SF.round.f0 && SF.life[0] >= 170 && SF.life[1] >= 170 && bs.length === 2 && iou(bs[0], bs[1]) < 0.01) {
          const s2 = bs.slice().sort((a, c) => a[0] - c[0]); L.tagMe = tagOf(gx, s2[0]); L.tagOp = tagOf(gx, s2[1]); L.tagF0 = SF.round.f0; L.leftName = s2[0][5];
          L.starts.push([SF.f, s2[0][5], s2[1][5]]);
        }
        let wm = null, wo = null;
        if (mb && ob && L.tagMe && iou(mb, ob) < 0.05) { const a = tagOf(gx, mb), c = tagOf(gx, ob); if (a && c) { wm = Math.round((tdist(a, L.tagOp) - tdist(a, L.tagMe)) * 100); wo = Math.round((tdist(c, L.tagMe) - tdist(c, L.tagOp)) * 100); } }
        L.rows.push([SF.f, mb ? L.me : -1, mb ? Math.round(mb[1] + mb[3]) : -1, ob ? L.op.x : -1, ob ? Math.round(ob[1] + ob[3]) : -1, bs.map(b => b[5]).sort().join(','), SF.life[0], SF.life[1], wm, wo]);
        if (L.rows.length > 200000) L.rows.shift();
        // 疑い：入れ替えた方が名札に合う（自分の名の枠と相手の名の枠を入れ替えたときの色の違いの合計が小さい。どちらも離れて見えているコマ）・RYU が 2 つ
        //   （片方だけで見る形は、相手の構えが変わるだけで 15% のコマに出たのでやめた）
        const two = bs.filter(b => b[5] === ME).length >= 2;
        if (differ) L.differ.push(SF.f);
        if ((wm !== null && wm + wo < 0) || two || differ) {
          if ((wm !== null && wm + wo < 0) || two) L.sus.push(SF.f);
          if (L.shots.length < 400 && (!L.lastShot || SF.f - L.lastShot > 10)) {
            L.lastShot = SF.f; tx.drawImage(cv, 0, 0, 256, 224); tx.lineWidth = 2;
            for (const b of bs) { tx.strokeStyle = b[5] === ME ? '#0f0' : '#f0f'; tx.strokeRect(b[0] / 2, b[1] / 2, b[2] / 2, b[3] / 2); }
            // 追い方が選んだ自分＝白い点・相手＝黄色い点（枠の上）
            tx.fillStyle = '#fff'; if (mb) tx.fillRect((mb[0] + mb[2] / 2) / 2 - 3, mb[1] / 2 - 8, 6, 6);
            tx.fillStyle = '#ff0'; if (ob) tx.fillRect((ob[0] + ob[2] / 2) / 2 - 3, ob[1] / 2 - 8, 6, 6);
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
  root.SF2LIVE = { start, whiteFrac, tagOf, tdist, makeTracker };
})(typeof window !== 'undefined' ? window : globalThis);
