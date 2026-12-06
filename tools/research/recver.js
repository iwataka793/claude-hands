// 2P の記録で、キャラと面を「画面で確かめながら」選ぶ（2026-12-06）。先に rec.js・rec2p.js を読み込む
// わけ（カオルの PC の記録で確かめた）：
//  - 選ぶ画面では 1P と 2P のカーソルは同じ枠に重なれない。もう片方がいる枠へ動かすキーは無視される
//    （新しく開いた窓は 2P が最初からケンの枠にいるので、1P をケンへ動かすと止まり、そこから先がずれた）
//  - 面のカーソルは前の試合の面から始まる（初めての試合はリュウの面）
//  → 名前の文字の形（選ぶ画面の左右の名前・面を選ぶ画面の「〜 STAGE」）を覚えておき、キーを 1 回押すたびに今どこかを読む。
//    動かなければ別の道（横を先に・反対回り）を通る
// 形の覚え方（1 つの窓で 1 回だけ）：VER.learnNames()・VER.learnStages() で順に動かしながら形をとり、見本の絵（#vsheet）を
//  Claude が目で見て、取りこぼした所（重なれない枠など）だけ撮り直す。ほかの窓へは BroadcastChannel('ver') で渡す（保存領域は使わない）
// 使い方：VER.run([[1P, 2P, 面], …], 'sf2-za', 1)。キャラ 0 リュウ 1 本田 2 ブランカ 3 ガイル 4 ケン 5 春麗 6 ザンギエフ 7 ダルシム
//  面 0 日本（リュウ）1 日本（本田）2 ブラジル 3 アメリカ（ガイル）4 アメリカ（ケン）5 中国 6 ソ連 7 インド 8 タイ（ベガ）9 タイ（サガット）10 アメリカ（M.バイソン）11 スペイン
(function (root) {
  const P = root.REC2P, L = root.RECLOOP, V = root.VER = root.VER || {};
  V.grab = (x0, y0, x1, y1, test) => { const cv = document.querySelector('canvas#canvas'); const c = document.createElement('canvas'); c.width = 512; c.height = 448; const g = c.getContext('2d'); g.drawImage(cv, 0, 0); const d = g.getImageData(x0, y0, x1 - x0, y1 - y0).data; let s = ''; for (let k = 0; k < d.length; k += 4) s += test(d[k], d[k + 1], d[k + 2]) ? '1' : '0'; return s; };
  V.yel = (r, g, b) => r > 150 && b < 110; V.blu = (r, g, b) => b > 170 && g > 90 && r < 200;
  V.L = () => V.grab(10, 236, 210, 266, V.yel); V.R = () => V.grab(302, 236, 502, 266, V.yel); V.S = () => V.grab(110, 220, 410, 254, V.blu);
  V.dist = (a, b) => { let n = 0; for (let i = 0; i < a.length; i++) if (a[i] !== b[i]) n++; return n; };
  V.best = (s, T) => { let b = -1, bd = 1e9; T.forEach((t, i) => { const d = V.dist(s, t); if (d < bd) { bd = d; b = i; } }); return [b, bd]; };
  V.who = p => V.best(p === 1 ? V.L() : V.R(), p === 1 ? V.t1 : V.t2);
  V.stage = () => V.best(V.S(), V.ST);
  V.pr = async (p, k, w) => { P.side(p); await P.sleep(350); await P.press(k, 120); await P.sleep(w || 350); };
  V.go = async (p, t) => {
    for (let n = 0; n < 14; n++) {
      const [c] = V.who(p); if (c === t) return true;
      const cr = c >> 2, cc = c & 3, tr = t >> 2, tc = t & 3, keys = [];
      if (cr !== tr) keys.push(tr > cr ? 'down' : 'up');
      if (cc !== tc) { keys.push(tc > cc ? 'right' : 'left'); keys.push(tc > cc ? 'left' : 'right'); }
      if (cr === tr) keys.push('down', 'up');
      let moved = false; for (const k of keys) { await V.pr(p, k); if (V.who(p)[0] !== c) { moved = true; break; } }
      if (!moved) return false;
    }
    return V.who(p)[0] === t;
  };
  V.goStage = async t => { for (let n = 0; n < 14; n++) { const [c] = V.stage(); if (c === t) return true; const r = (t - c + 12) % 12; await V.pr(1, r <= 6 ? 'right' : 'left', 300); } return V.stage()[0] === t; };
  // 形を覚える（選ぶ画面で）：1P・2P を 0〜7 に動かして名前の形をとる。見本の絵 #vsheet を目で見て、違う段は撮り直す
  V.sheet = (w, h) => { let s = document.getElementById('vsheet'); if (!s) { s = document.createElement('canvas'); s.id = 'vsheet'; s.style.cssText = 'position:fixed;left:0;top:0;z-index:99999;background:#000'; document.body.appendChild(s); } s.width = w; s.height = h; return s.getContext('2d'); };
  V.learnNames = async () => { const sg = V.sheet(420, 256), cv = document.querySelector('canvas#canvas'); V.t1 = []; V.t2 = [];
    for (let i = 0; i < 8; i++) { await L.MOVE(1, L.cur.p1, i, 4); L.cur.p1 = i; await P.sleep(400); V.t1[i] = V.L(); sg.drawImage(cv, 10, 236, 200, 30, 0, i * 32, 200, 30); }
    for (let i = 0; i < 8; i++) { await L.MOVE(2, L.cur.p2, i, 4); L.cur.p2 = i; await P.sleep(400); V.t2[i] = V.R(); sg.drawImage(cv, 302, 236, 200, 30, 210, i * 32, 200, 30); } };
  // 面の形を覚える（2 人を選んで面を選ぶ画面に入ってから）：右へ 12 回。start は今の面の番号（見本で目で読む）
  V.learnStages = async start => { const sg = V.sheet(300, 408), cv = document.querySelector('canvas#canvas'), st = [];
    for (let i = 0; i < 12; i++) { st[i] = V.S(); sg.drawImage(cv, 110, 220, 300, 34, 0, i * 34, 300, 34); await V.pr(1, 'right', 450); }
    V.ST = []; for (let i = 0; i < 12; i++) V.ST[i] = st[(i - start + 12) % 12]; };
  V.send = () => new BroadcastChannel('ver').postMessage({ t1: V.t1, t2: V.t2, ST: V.ST });
  V.listen = () => { V.bc = new BroadcastChannel('ver'); V.bc.onmessage = e => { if (e.data && e.data.t1) { V.t1 = e.data.t1; V.t2 = e.data.t2; V.ST = e.data.ST; V.got = true; } }; };
  V.run = async (plan, prefix, first) => {
    for (let i = 0; i < plan.length && !L.stop; i++) {
      const [c1, c2, st] = plan[i], name = prefix + String(i + first).padStart(2, '0') + '.tar';
      const f = await L.FINISH(600); L.log.push([name, 'finish', f]); if (f !== 'select') { L.log.push([name, '止めた']); return; }
      await P.sleep(1500);
      if (!await V.go(1, c1)) { L.log.push([name, '1P を選べない', V.who(1)]); return; }
      await V.pr(1, 'lp', 700);
      if (!await V.go(2, c2)) { L.log.push([name, '2P を選べない', V.who(2)]); return; }
      await V.pr(2, 'lp', 2600);
      await V.pr(1, 'down', 500);
      if (!await V.goStage(st)) { L.log.push([name, '面を選べない', V.stage()]); return; }
      L.thumbs.push([name, P.thumb(200)]); P.side(1); await P.sleep(300); await P.press('start'); await P.sleep(5000);
      const r = await P.record(name, 40); L.log.push([name, c1, c2, st, r.frames, r.mb]);
    }
    L.log.push(['おわり']);
  };
})(typeof globalThis !== 'undefined' ? globalThis : this);
