// ストリートファイター II（カプコンタウン・SNES 版）でリュウを使う設定 v1（2026-11-29）
// 汎用の体（body.js）に渡す「このゲームだけの違い」：canvas・キー・役をどのキーで出すか・名前の付け方
// 前提：ページの「キー変更」で W・A・S・D の割り当てにしてある（LOG 11-29 夕〜夜）
(function (root) {
  const yellow = c => ((c >> 16) & 255) > 190 && ((c >> 8) & 255) > 160 && (c & 255) < 90;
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
      guard: (F, B) => [[0, ['D', B], 18]],                                               // しゃがみガード
      retreat: (F, B) => [[0, [B], 10]],
      approach: (F) => [[0, [F], 10]],
    },
    cools: { projectile: 20, antiAir: 20 },
    idleKeys: ['LP', 'ST'], // 試合の外：J と X（スタート）を交互に。試合中のスタートはポーズなので inMenu で守る
    eye: { barBands: [[0.1, 0.2]], barMinLen: 60 },
    brain: { dists: [70, 150, 260] },
    // 名前の付け方：ゲージは上の黄色の 2 本（左＝自分・右＝相手）。人物はラウンドの始め（ゲージが 2 本とも満タン）に、背の高い大きい物の左＝自分・右＝相手
    autoName(B, map) {
      const eye = B.eye;
      if (!eye.bar('meLife') || !eye.bar('opLife')) {
        const ys = map.bars.filter(b => yellow(b.color) && b.len > 100).sort((a, b) => a.x0 - b.x0);
        if (ys.length >= 2) { eye.name(ys[0].id, 'meLife'); eye.name(ys[ys.length - 1].id, 'opLife'); }
      }
      const b1 = eye.bar('meLife'), b2 = eye.bar('opLife');
      if (b1 && b2 && b1.value > 0.97 && b2.value > 0.97 && B.f - (B._named || -999) > 240) {
        const big = map.tracks.filter(t => t.h >= 60 && t.age > 10).sort((a, b) => b.size - a.size).slice(0, 2).sort((a, b) => a.x - b.x);
        if (big.length === 2) { eye.name(big[0].id, 'me'); eye.name(big[1].id, 'opponent'); B._named = B.f; }
      }
    },
    inMenu(B) { const b1 = B.eye.bar('meLife'), b2 = B.eye.bar('opLife'); return !b1 || !b2 || (b1.len + b2.len === 0); },
  };
})(typeof globalThis !== 'undefined' ? globalThis : this);
