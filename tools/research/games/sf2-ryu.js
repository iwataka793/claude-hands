// ストリートファイター II（カプコンタウン・SNES 版）でリュウを使う設定 v1（2026-11-29）
// 汎用の体（body.js）に渡す「このゲームだけの違い」：canvas・キー・役をどのキーで出すか・名前の付け方
// 前提：ページの「キー変更」で W・A・S・D の割り当てにしてある（LOG 11-29 夕〜夜）
// v2（11-30）：前の選手 v13（player-sf2.js。5 人に勝った）の判断を基本の重みに移した。調整する数字は下の V13 にまとめた
(function (root) {
  const yellow = c => ((c >> 16) & 255) > 190 && ((c >> 8) & 255) > 160 && (c & 255) < 90;
  // ── 調整する数字（v13 の板 SF.board から。間合いはピクセル＝リュウと相手の体の真ん中の横の差）──
  // v13 は影の真ん中で測っていた。新しい目は体の真ん中なので、本物の画面でずれていないか確かめる（LOG 11-30）
  const V13 = {
    throwMax: 50,   // これより近い：投げ・しゃがみ弱P→足払い（止まっている相手には投げ 6 割）
    close: 70,      // これより近い：足払いか守り（半々）
    pokeMin: 90,    // 90〜120：下がるか守り（半々）
    tipMin: 120,    // 120〜170：技の先端。しゃがみ中K 6 割・中K→波動拳 1 割半・守り 2 割半
    keepAway: 125,  // これより近いときは下がる 6 割・中K 2 割・守り 2 割（ザンギエフ戦で決めた。0 で使わない）
    pokeMax: 170,   // 近づいてくる相手には pokeMax＋20 まで中K を置く
    aaRange: 150,   // 降りてくる相手がこれより近ければ中昇龍
    walkFar: 0.3,   // 170 より遠くで飛び道具が撃てないとき：歩く 3 割・守り 7 割
    fireWalk: 0.2,  // 撃てるとき：歩く 2 割・波動拳 8 割（ガイル戦のあと 0.25→0.08 にしたのは歩きの割合。ここは v13 の判断の数字）
    comboP: 0.15,
  };
  // v13 の判断（SF.decide v9 と keepAway）を、新しい頭の「基本の重み」で書いた。重み＝v13 で選ぶ割合
  // 違うところ（新しい体の方が良いと試しで確かめたもの）：跳び上がり中は守って待つ（降り始めに中昇龍。体の「降り始めたら止める」と組む）・
  // 飛び道具が来ている間は守る（v13 は飛び道具を見ていなかった）
  function prior(s, base, can) {
    const V = V13, d = s.dx, p = {};
    if (s.air === 'D') { if (d < V.aaRange) p.antiAir = 1; else p.guard = 1; return p; }
    if (s.air === 'U') { p.guard = 0.8; p.retreat = 0.2; return p; }
    if (s.proj) { p.guard = 1; return p; } // 撃ち返すかは、頭がときどき試して覚える（くじに入れると守らない回が出たので入れない。11-30）
    if (V.keepAway && d < V.keepAway) { p.retreat = 0.6; p.poke = 0.2; p.guard = 0.2; return p; }
    if (d < V.throwMax) { if (s.m === 'still') { p.throw = 0.6; p.jab = 0.4; } else { p.jab = 0.5; p.guard = 0.5; } return p; }
    if (d < V.close) { p.sweep = 0.5; p.guard = 0.5; return p; }
    if (d <= V.pokeMax + 20 && s.m === 'in') { p.poke = 1; return p; }
    if (d >= V.tipMin && d <= V.pokeMax) { p.pokefire = V.comboP; p.poke = 0.75 - V.comboP; p.guard = 0.25; return p; }
    if (d >= V.pokeMin && d < V.tipMin) { p.retreat = 0.5; p.guard = 0.5; return p; }
    // 遠く（170 より先）：離れていく相手には撃てれば波動拳・冷まし中は歩いて追う。ほかは撃てれば波動拳 8 割・歩く 2 割、冷まし中は歩く 3 割・守り 7 割
    const fire = can('projectile');
    if (s.m === 'out') { if (fire) p.projectile = 1; else p.approach = 1; return p; }
    if (fire) { p.projectile = 1 - V.fireWalk; p.approach = V.fireWalk; } else { p.approach = V.walkFar; p.guard = 1 - V.walkFar; }
    return p;
  }
  root.SF2_RYU = {
    canvas: '#canvas',
    keys: { U: ['w', 'KeyW', 87], D: ['s', 'KeyS', 83], L: ['a', 'KeyA', 65], R: ['d', 'KeyD', 68], LP: ['j', 'KeyJ', 74], MP: ['i', 'KeyI', 73], HP: ['u', 'KeyU', 85], LK: ['k', 'KeyK', 75], MK: ['l', 'KeyL', 76], HK: ['o', 'KeyO', 79], ST: ['x', 'KeyX', 88] },
    // 役 → キーの列。F＝相手の方・B＝反対（[何コマ後, キー, 押す長さ]）
    roles: {
      antiAir: (F) => [[0, [F], 3], [3, ['D'], 4], [3, ['D', F], 4], [1, ['MP'], 4]],      // 中昇龍拳
      poke: () => [[0, ['D', 'MK'], 5]],                                                  // しゃがみ中K
      projectile: (F) => [[0, ['D'], 4], [3, ['D', F], 4], [3, [F], 4], [1, ['MP'], 4]],  // 波動拳
      sweep: () => [[0, ['D', 'HK'], 5]],                                                 // 足払い
      throw: (F) => [[0, [F], 6], [2, ['HP'], 4]],                                        // 投げ
      jab: () => [[0, ['D', 'LP'], 4], [10, ['D', 'HK'], 5]],                             // しゃがみ弱P→足払い
      pokefire: (F) => [[0, ['D', 'MK'], 5], [5, ['D', F], 3], [3, [F], 3], [1, ['MP'], 4]], // しゃがみ中K→波動拳（v13）
      guard: (F, B) => [[0, ['D', B], 18]],                                               // しゃがみガード
      retreat: (F, B) => [[0, [B], 10]],
      approach: (F) => [[0, [F], 10]],
    },
    cools: { projectile: 50, antiAir: 20, pokefire: 50 }, // 波動拳は 50 コマ空ける（v13 の fireCool）
    idleKeys: ['LP', 'ST'], idleLate: ['ST'], idleLateF: 600, // スタートは、試合が止まって 10 秒たつまで押さない（ラウンドの切り替わりで押すと次のラウンドがポーズになった。11-30） // 試合の外：J と X（スタート）を交互に。試合中のスタートはポーズなので inMenu で守る
    eye: { barBands: [[0.1, 0.2]], barMinLen: 60, airPx: 70 }, // 空中＝足もとが 70 ピクセル上（v13：40 では中昇龍が空振りして 1 回 6.0 受けた → 70）
    brain: {
      dists: [V13.close, V13.keepAway, V13.pokeMax, 260], distNames: ['close', 'near', 'tip', 'far', 'vfar'], // 覚えの表の間合いの区切り（v13 の区切りに合わせた）
      roles: ['antiAir', 'poke', 'pokefire', 'projectile', 'sweep', 'throw', 'jab', 'guard', 'retreat', 'approach'],
      prior, pick: 'sample', approachV: 0.6,
      // 覚えの表の最初の値：v13 の記録の「出した直後に与えた−受けた」（LOG 11-29。ゲージの点 176 を 100 点に直し、頭の単位＝10 点で 1）
      // しゃがみ中K 1.9−0.5・中K→波動拳 1.3−2.1・守り 1.0−1.6・波動拳 0.5−0.3（中昇龍の 2.1−6.0 は跳んだの見分けを直したあとなので入れない）
      seed: { poke: 0.08, pokefire: -0.05, guard: -0.03, projectile: 0.01 },
    },
    V13,
    // 名前の付け方：ゲージは上の黄色の 2 本（左＝自分・右＝相手）。人物はラウンドの始め（ゲージが 2 本とも満タン）に、背の高い大きい物の左＝自分・右＝相手
    autoName(B, map) {
      const eye = B.eye;
      if (!eye.bar('meLife') || !eye.bar('opLife')) {
        // 左半分のいちばん長い黄色＝自分・右半分＝相手（11-30 本物の画面で、左のゲージの上の段と下の段を自分・相手にしていた）
        const W2 = (B.cv ? B.cv.width : 512) / 2, cx = b => (b.x0 + b.x1) / 2, ys = map.bars.filter(b => yellow(b.color) && b.len > 100);
        const L = ys.filter(b => cx(b) < W2).sort((a, b) => b.len - a.len)[0], R = ys.filter(b => cx(b) > W2).sort((a, b) => b.len - a.len)[0];
        if (L && R) { eye.name(L.id, 'meLife'); eye.name(R.id, 'opLife'); }
      }
      const b1 = eye.bar('meLife'), b2 = eye.bar('opLife');
      const taught = (eye.find('me') || {}).taught || (eye.find('opponent') || {}).taught; // 説明で教わった人物がいれば、形からの名前付けはしない
      if (!taught && b1 && b2 && b1.value > 0.97 && b2.value > 0.97 && B.f - (B._named || -999) > 240) {
        const big = map.tracks.filter(t => t.h >= 60 && t.age > 10).sort((a, b) => b.size - a.size).slice(0, 2).sort((a, b) => a.x - b.x);
        if (big.length === 2) { eye.name(big[0].id, 'me'); eye.name(big[1].id, 'opponent'); B._named = B.f; }
      }
    },
    // メニューか：上のゲージの帯に黄色か赤の長い線が見えている間は試合中（名前が付いていなくても）。11-30 本物で、ゲージや人物を見失った体が
    // 「メニュー」と思い込み、試合中にスタートを押してポーズにしていた（押したキーの記録で分かった）
    inMenu(B, map) { const red = c => ((c >> 16) & 255) > 190 && ((c >> 8) & 255) < 110 && (c & 255) < 60; if (map && map.bars.some(b => (yellow(b.color) || red(b.color)) && b.len > 20 && b.y < 120)) return false; const b1 = B.eye.bar('meLife'), b2 = B.eye.bar('opLife'); return !b1 || !b2 || (b1.len + b2.len === 0); },
  };
})(typeof globalThis !== 'undefined' ? globalThis : this);
