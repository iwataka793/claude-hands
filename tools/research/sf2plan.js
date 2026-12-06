// リュウの作戦 v2→v3（2026-12-06 夜。v3：投げを前＋中K に・近づく相手に足払い・竜巻は board.tatsu で試す。技の数字は ryu-moves.md）：くじ引きで技を選ぶのをやめ、相手の状態で決める（player-sf2.js の SF.decide・SF.act を差し替える）
// 先に：SF（player-sf2.js）・名前の付いた目（sf2live.js。相手の位置・下の高さ）。使い方：SF2PLAN.start()・SF2PLAN.stats()
// 調べたこと（ネットの攻略）：リュウの基本は「飛ばせて落とす」＝遠くは波動拳・中くらいはしゃがみ中K（→波動拳で取り消す）でけん制し、跳んできたら昇龍拳（弱が良い）で落とす。
//   ストII は通常技の出始めの数コマだけ必殺技で取り消せる。CPU は入力を読んで動く（くじ引きの技は読まれて負ける）
// 押し方は記録で確かめた（ゲームの上で 4 回ずつ・12-06 夜）：
//   昇龍拳 dpD（前 4・下 4・下前 6・弱P）＝4 回とも上がった。前の押し方（前 3・下 4・下前 4）は 3 回、もっと短いものは 0 回
//   波動拳 fireA（下 4・下前 4・前 4・中P）＝3 回。しゃがみ中K→波動拳 pfE（下＋中K 5・下前 5・前＋中P）＝3 回（今の pokefire は取り消せず、別々に出ていた）
(function (root) {
  const SEQ = {
    dp: [[0, ['F'], 4], [4, ['D'], 4], [4, ['D', 'F'], 6], [3, ['LP'], 3]],
    fire: [[0, ['D'], 4], [3, ['D', 'F'], 4], [3, ['F'], 4], [1, ['MP'], 4]],
    pokefire: [[0, ['D', 'MK'], 5], [3, ['D', 'F'], 5], [3, ['F', 'MP'], 5]],
    poke: [[0, ['D', 'MK'], 6]],
    sweep: [[0, ['D', 'HK'], 6]],
    farhk: [[0, ['HK'], 5]],              // 遠くの立ち強K（跳び込みの落とし・長い届き）
    throw: [[0, ['F'], 8], [2, ['F', 'MK'], 4]],   // 前＋中K の投げ（48。前＋強P 46・前＋強K 33・前＋中P 12：ryu-moves.md）
    tatsu: [[0, ['D'], 5], [4, ['D', 'B'], 5], [4, ['B'], 6], [3, ['MK'], 4]], // 竜巻旋風脚（50・前へ 200 進む）
    jumpin: [[0, ['U', 'F'], 6], [36, ['HK'], 4]], // 前跳び強K（跳んで 36 コマで押す）
    block: [[0, ['D', 'B'], 14]],         // しゃがんで守る
    walk: [[0, ['F'], 8]],
    back: [[0, ['B'], 8]],
  };
  const P = { board: { aaNear: 150, aaFar: 230, air: 28, throwMax: 58, pokeMax: 130, sweepMax: 133, fireCool: 55, walkFar: 260, dpCool: 40, tatsu: false, tatsuMin: 140, tatsuMax: 190, sweepApp: 0.8 }, hist: [], ev: [], on: false };
  function start(opt) {
    const SF = root.SF; if (!SF) throw new Error('SF が無い');
    Object.assign(P.board, (opt && opt.board) || {});
    P.act0 = P.act0 || SF.act; P.decide0 = P.decide0 || SF.decide;
    SF.act = (a, right) => {
      const s = SEQ[a]; if (!s) return P.act0(a, right);
      const F = right ? 'R' : 'L', B = right ? 'L' : 'R';
      SF.seq(s.map(([dt, keys, hold]) => [dt, keys.map(k => k === 'F' ? F : (k === 'B' ? B : k)), hold]));
    };
    let lastFire = -999, lastDp = -999;
    SF.decide = (s, b) => {
      const B = P.board, H = P.hist, f = s.f;
      H.push([f, s.op.x, s.op.low, s.me]); while (H.length && f - H[0][0] > 90) H.shift();
      const ground = Math.max(...H.map(h => h[2])); // 相手の足もと（最近 1 秒半でいちばん下）
      const air = s.op.low >= 0 && s.op.low < ground - B.air;
      const old = H.find(h => f - h[0] >= 8) || H[0];
      const dOld = Math.abs(old[1] - old[3]), app = (dOld - s.dist) / Math.max(1, f - old[0]); // 正＝近づいてくる（1 コマの px）
      let a = null;
      if (air) {
        if (s.dist < B.aaNear && f - lastDp > B.dpCool) a = 'dp';          // 跳び込み：引きつけて昇龍拳
        else if (s.dist < B.aaFar && app > 0) a = 'block';                 // まだ遠い跳び：待つ（早く出すと空振り）
      } else if (s.dist < B.throwMax) a = app > 1 ? 'block' : 'throw';    // 近い：止まっていれば投げ（いちばん痛い通常の手）
      else if (s.dist < B.sweepMax && app > B.sweepApp) a = 'sweep';      // 歩いて近づいてくる相手に足払い（133 まで届く・転ばせる）
      else if (s.dist < B.pokeMax) a = 'pokefire';                          // しゃがみ中K→波動拳
      else if (B.tatsu && s.dist >= B.tatsuMin && s.dist <= B.tatsuMax && app > 0.3 && f - lastFire > 20) a = 'tatsu'; // 近づいてくる相手を竜巻で迎える（試し）
      else if (f - lastFire > B.fireCool) a = 'fire';                       // 波動拳（跳ばせる）
      else if (s.dist > B.walkFar) a = 'walk';                              // 遠すぎる：少し近づく
      else a = 'block';                                                     // 波動拳の待ちの間：守る
      if (a === 'fire' || a === 'pokefire') lastFire = f;
      if (a === 'dp') lastDp = f;
      return a;
    };
    P.on = true; P.f0 = SF.f; P.log0 = SF.log.length;
    return 'plan v3';
  }
  function stop() { const SF = root.SF; if (P.act0) SF.act = P.act0; if (P.decide0) SF.decide = P.decide0; P.on = false; }
  function stats() { const SF = root.SF, L = SF.log.slice(P.log0 || 0); return { rounds: L.length, wins: L.filter(r => r.win).length, perAct: SF.perAct(P.f0) }; }
  root.SF2PLAN = { start, stop, stats, SEQ, P };
})(typeof window !== 'undefined' ? window : globalThis);
