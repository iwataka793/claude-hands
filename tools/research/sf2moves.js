// リュウの技を 1 つずつ出して測る（2026-12-06 夜）。2P 対戦で 2P（ケン）は何もしない＝立っている相手に当てる
// 先に：SF（player-sf2.js。SF.decide を止め、次へ進む押しも止めておく）・SF2LIVE（名前の付いた目と追い方）
// 測るもの（技ごと）：届いた所（リュウの枠の前の端が、構えのときの真ん中からどこまで出たか・px）・当たったコマ（相手の体力が減ったコマ）・
//   ダメージ（相手の体力の帯の黄色の減り。満タン 176 ほど）・終わるまで（リュウの枠の大きさが構えに戻ったコマ）・高さ（枠の上の端のいちばん上）
// 使い方：await SF2MOVES.run(['sLP', …])（省くと全部）→ SF2MOVES.table
(function (root) {
  // [名前, 相手との間（真ん中どうし px）, 押し方（F＝前・B＝後ろ。[前のコマ, キー, 押すコマ数]）]
  const MV = [
    ['近 立ち弱P', 50, [[0, ['LP'], 4]]], ['近 立ち中P', 50, [[0, ['MP'], 4]]], ['近 立ち強P', 50, [[0, ['HP'], 4]]],
    ['近 立ち弱K', 50, [[0, ['LK'], 4]]], ['近 立ち中K', 50, [[0, ['MK'], 4]]], ['近 立ち強K', 50, [[0, ['HK'], 4]]],
    ['遠 立ち弱P', 110, [[0, ['LP'], 4]]], ['遠 立ち中P', 110, [[0, ['MP'], 4]]], ['遠 立ち強P', 110, [[0, ['HP'], 4]]],
    ['遠 立ち弱K', 110, [[0, ['LK'], 4]]], ['遠 立ち中K', 110, [[0, ['MK'], 4]]], ['遠 立ち強K', 110, [[0, ['HK'], 4]]],
    ['しゃがみ弱P', 80, [[0, ['D', 'LP'], 6]]], ['しゃがみ中P', 80, [[0, ['D', 'MP'], 6]]], ['しゃがみ強P', 80, [[0, ['D', 'HP'], 6]]],
    ['しゃがみ弱K', 80, [[0, ['D', 'LK'], 6]]], ['しゃがみ中K', 80, [[0, ['D', 'MK'], 6]]], ['しゃがみ強K（足払い）', 80, [[0, ['D', 'HK'], 6]]],
    ['前跳び 弱P', 170, [[0, ['U', 'F'], 6], [24, ['LP'], 4]]], ['前跳び 中P', 170, [[0, ['U', 'F'], 6], [24, ['MP'], 4]]], ['前跳び 強P', 170, [[0, ['U', 'F'], 6], [24, ['HP'], 4]]],
    ['前跳び 弱K', 170, [[0, ['U', 'F'], 6], [24, ['LK'], 4]]], ['前跳び 中K', 170, [[0, ['U', 'F'], 6], [24, ['MK'], 4]]], ['前跳び 強K', 170, [[0, ['U', 'F'], 6], [24, ['HK'], 4]]],
    ['垂直跳び 強P', 70, [[0, ['U'], 6], [14, ['HP'], 4]]], ['垂直跳び 強K', 70, [[0, ['U'], 6], [14, ['HK'], 4]]],
    ['投げ 前＋中P', 40, [[0, ['F'], 8], [2, ['F', 'MP'], 4]]], ['投げ 前＋強P', 40, [[0, ['F'], 8], [2, ['F', 'HP'], 4]]],
    ['投げ 前＋中K', 40, [[0, ['F'], 8], [2, ['F', 'MK'], 4]]], ['投げ 前＋強K', 40, [[0, ['F'], 8], [2, ['F', 'HK'], 4]]],
    ['波動拳 弱', 200, [[0, ['D'], 4], [3, ['D', 'F'], 4], [3, ['F'], 4], [1, ['LP'], 4]]], ['波動拳 中', 200, [[0, ['D'], 4], [3, ['D', 'F'], 4], [3, ['F'], 4], [1, ['MP'], 4]]], ['波動拳 強', 200, [[0, ['D'], 4], [3, ['D', 'F'], 4], [3, ['F'], 4], [1, ['HP'], 4]]],
    ['昇龍拳 弱', 50, [[0, ['F'], 4], [4, ['D'], 4], [4, ['D', 'F'], 6], [3, ['LP'], 3]]], ['昇龍拳 中', 50, [[0, ['F'], 4], [4, ['D'], 4], [4, ['D', 'F'], 6], [3, ['MP'], 3]]], ['昇龍拳 強', 50, [[0, ['F'], 4], [4, ['D'], 4], [4, ['D', 'F'], 6], [3, ['HP'], 3]]],
    ['竜巻旋風脚 弱', 110, [[0, ['D'], 5], [4, ['D', 'B'], 5], [4, ['B'], 6], [3, ['LK'], 4]]], ['竜巻旋風脚 中', 110, [[0, ['D'], 5], [4, ['D', 'B'], 5], [4, ['B'], 6], [3, ['MK'], 4]]], ['竜巻旋風脚 強', 110, [[0, ['D'], 5], [4, ['D', 'B'], 5], [4, ['B'], 6], [3, ['HK'], 4]]],
  ];
  const sleep = ms => new Promise(r => setTimeout(r, ms));
  const frame = () => new Promise(r => requestAnimationFrame(r));
  const M = { MV, table: [], log: [] };
  const L = () => root.SF2LIVE_L, SF = () => root.SF;
  const meBox = r => { const bs = r[3].filter(b => b[5] === 0); return bs.sort((a, c) => c[4] - a[4])[0] || null; };
  // 試合の外が 12 秒続いたら（ラウンドの間は 6〜8 秒）（2P 対戦が終わって選ぶ画面）：1P・2P とも今のキャラで決めて、面もそのままで始める
  async function waitFight() {
    const s = SF(), P = root.REC2P; let t0 = performance.now();
    while (!s.fight) {
      await sleep(300);
      if (performance.now() - t0 > 12000 && P) { M.log.push('選び直し'); P.side(1); await sleep(300); await P.press('lp', 150); await sleep(700); P.side(2); await sleep(300); await P.press('lp', 150); await sleep(2500); P.side(1); await sleep(300); await P.press('start', 150); await sleep(6000); t0 = performance.now(); }
    }
    await sleep(1500);
  }
  async function settle(target) { // 相手との間を target に合わせる（歩く）
    for (let n = 0; n < 40; n++) {
      const s = SF(), l = L(); if (!s.fight || s.me === null || !l.op) { await sleep(200); continue; }
      const d = Math.abs(l.op.x - l.me), right = l.op.x > l.me;
      if (Math.abs(d - target) <= 10) return d;
      if (d > target && l.op.x > 470 - 0 && !right) { /* 端 */ }
      const k = d > target ? (right ? 'R' : 'L') : (right ? 'L' : 'R');
      s.seq([[0, [k], Math.min(8, Math.max(2, Math.round(Math.abs(d - target) / 3)))]]);
      while (s.q.length) await frame(); await sleep(250);
    }
    return null;
  }
  async function one(mv) {
    const [name, dist, seq] = mv, s = SF(), l = L();
    await waitFight();
    const d0 = await settle(dist); await sleep(500);
    const right = l.op.x > l.me, F = right ? 'R' : 'L', B = right ? 'L' : 'R', dir = right ? 1 : -1;
    const idleR = l.raw.filter(r => r[0] > s.f - 20).map(meBox).filter(Boolean);
    if (!idleR.length) return { name, err: '構えが見えない' };
    const ib = idleR[idleR.length - 1], icx = ib[0] + ib[2] / 2, iw = ib[2], ih = ib[3], itop = ib[1];
    const life0 = s.life[1], f0 = s.f;
    s.seq(seq.map(([dt, keys, hold]) => [dt, keys.map(k => k === 'F' ? F : (k === 'B' ? B : (k === 'U' ? 'U' : k))), hold]));
    let hitF = null, minLife = life0;
    while (s.f < f0 + 90) { await frame(); if (s.life[1] >= 0 && s.life[1] < minLife) { minLife = s.life[1]; if (hitF === null) hitF = s.f - f0; } }
    const rs = l.raw.filter(r => r[0] > f0 && r[0] <= f0 + 90).map(r => [r[0] - f0, meBox(r)]).filter(x => x[1]);
    let reach = 0, top = itop, back = null;
    for (const [df, b] of rs) { const front = dir > 0 ? b[0] + b[2] - icx : icx - b[0]; reach = Math.max(reach, Math.round(front)); top = Math.min(top, b[1]); }
    // 終わり：最後に動いたあと、構えの大きさに戻って 4 回続いた最初のコマ
    for (let i = 0; i < rs.length; i++) { const ok = k => rs[k] && Math.abs(rs[k][1][2] - iw) < 10 && Math.abs(rs[k][1][3] - ih) < 10; if (rs[i][0] > 6 && ok(i) && ok(i + 1) && ok(i + 2) && ok(i + 3)) { back = rs[i][0]; break; } }
    return { name, dist: Math.round(d0 || -1), hitF, dmg: life0 >= 0 && minLife >= 0 ? life0 - minLife : null, reach, rise: Math.round(itop - top), end: back, idleW: Math.round(iw / 2) };
  }
  // 届く間合いを測る：近い所から 20 px ずつ離して出し、当たった（相手の体力が 100 コマの間に減った）いちばん遠い間を返す。2 回続けて外れたら止める
  async function hitAt(mv, d) {
    const s = SF(), l = L(); await waitFight(); const d0 = await settle(d); await sleep(700);
    const right = l.op.x > l.me, F = right ? 'R' : 'L', B = right ? 'L' : 'R';
    const life0 = s.life[1], f0 = s.f; let hitF = null, mn = life0;
    s.seq(mv[2].map(([dt, keys, hold]) => [dt, keys.map(k => k === 'F' ? F : (k === 'B' ? B : k)), hold]));
    while (s.f < f0 + 100) { await frame(); if (s.life[1] >= 0 && s.life[1] < mn) { mn = s.life[1]; if (hitF === null) hitF = s.f - f0; } if (!s.fight) break; }
    await sleep(1200);
    return { d: Math.round(d0 || -1), hitF, dmg: life0 - mn };
  }
  M.range = async (names, from = 50, step = 20, to = 210) => {
    const out = [];
    for (const mv of MV.filter(m => names.includes(m[0]))) {
      const tr = []; let miss = 0, far = null, dmg = 0, hitF = null;
      for (let d = from; d <= to && miss < 2; d += step) { const r = await hitAt(mv, d); tr.push(r); if (r.hitF !== null && r.dmg > 0) { miss = 0; far = r.d; dmg = Math.max(dmg, r.dmg); if (hitF === null) hitF = r.hitF; } else miss++; }
      const row = { name: mv[0], far, dmg, hitF, tries: tr.map(t => t.d + (t.hitF !== null ? '○' : '×')).join(' ') }; out.push(row); M.ranges.push(row);
    }
    return out;
  };
  M.ranges = [];
  M.run = async (names) => {
    const list = names ? MV.filter(m => names.includes(m[0])) : MV;
    for (const mv of list) { const r = await one(mv); M.table.push(r); M.log.push(r.name); await sleep(400); }
    return M.table;
  };
  root.SF2MOVES = M;
})(typeof window !== 'undefined' ? window : globalThis);
