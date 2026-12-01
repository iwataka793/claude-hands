// ストIIの 2P 対戦で目の学習用の記録を撮る道具（カプコンタウン・2026-12-01）。ページの中で使う
// 先に読み込むもの：rec.js（createRec）。キーは初期の割り当て（W/A/S/D・J/I/U・K/L/O・X）
// キーボードは 1P と 2P のどちらか片方にしか付かない → select（player1/2-device-select）を -1（Keyboard）／-2（割り当てなし）に切り替えて交互に動かす
// ゲームのプログラムは読まない・変えない。音は range を 0 にする。動画（広告）と同意はカオル
(function (root) {
  const KEYS = { up: ['w', 'KeyW', 87], down: ['s', 'KeyS', 83], left: ['a', 'KeyA', 65], right: ['d', 'KeyD', 68],
    lp: ['j', 'KeyJ', 74], mp: ['i', 'KeyI', 73], hp: ['u', 'KeyU', 85], lk: ['k', 'KeyK', 75], mk: ['l', 'KeyL', 76], hk: ['o', 'KeyO', 79], start: ['x', 'KeyX', 88] };
  const sleep = ms => new Promise(r => setTimeout(r, ms));
  const held = new Set();
  function unfocus() { const a = document.activeElement; if (a && a !== document.body && a.blur) a.blur(); }
  function kd(n, down) {
    const [key, code, kc] = KEYS[n];
    for (const t of [document.activeElement || document.body, window]) t.dispatchEvent(new KeyboardEvent(down ? 'keydown' : 'keyup', { key, code, keyCode: kc, which: kc, bubbles: true }));
    if (down) held.add(n); else held.delete(n);
  }
  function releaseAll() { for (const n of [...held]) kd(n, false); }
  async function press(n, ms) { kd(n, true); await sleep(ms || 120); kd(n, false); await sleep(100); }
  function mute() { for (const r of document.querySelectorAll('input[type=range]')) { r.value = r.min || 0; r.dispatchEvent(new Event('input', { bubbles: true })); r.dispatchEvent(new Event('change', { bubbles: true })); r.blur(); } }
  let cur = 0;
  function side(p) { // キーボードを 1P か 2P に付ける
    if (cur === p) return; releaseAll();
    const s1 = document.getElementById('player1-device-select'), s2 = document.getElementById('player2-device-select');
    const set = (s, v) => { if (s && s.value !== String(v)) { s.value = String(v); s.dispatchEvent(new Event('change', { bubbles: true })); } };
    if (p === 1) { set(s2, -2); set(s1, -1); } else { set(s1, -2); set(s2, -1); }
    unfocus(); cur = p;
  }
  async function pressAs(p, n, ms) { side(p); await press(n, ms); }
  // 両方をでたらめに動かす（跳ぶ・しゃがむ・歩く・技を混ぜる）。sec 秒
  const MOVES = [['right'], ['left'], ['up'], ['up', 'right'], ['up', 'left'], ['down'], ['down', 'right'], ['lp'], ['mp'], ['hp'], ['lk'], ['mk'], ['hk'], ['down', 'hk'], ['up', 'hk'], ['right', 'hp'], ['down', 'lp']];
  async function choreo(sec, opt) {
    const o = Object.assign({ swap: 160, jump: 0.25 }, opt || {}), end = performance.now() + sec * 1000; let p = 1;
    while (performance.now() < end) {
      side(p); let mv = MOVES[Math.floor(Math.random() * MOVES.length)];
      if (Math.random() < o.jump) mv = Math.random() < 0.5 ? ['up', 'right'] : ['up', 'left'];
      for (const k of mv) kd(k, true);
      await sleep(o.swap * (0.6 + Math.random() * 0.8));
      for (const k of mv) kd(k, false);
      p = p === 1 ? 2 : 1;
    }
    releaseAll();
  }
  // 画面の小さい写し（確かめ用）
  function thumb(w) { const cv = document.querySelector('canvas#canvas') || document.querySelector('canvas'); const c = document.createElement('canvas'); c.width = w || 256; c.height = Math.round((w || 256) * cv.height / cv.width); c.getContext('2d').drawImage(cv, 0, 0, c.width, c.height); return c.toDataURL('image/jpeg', 0.6); }
  // 記録を tar にまとめてダウンロード（f00000.png… と frames.json）
  async function tarrec(R, name) {
    const items = [...R.buf.values()].sort((a, b) => a.i - b.i), enc = new TextEncoder(), parts = [];
    const hdr = (fn, size) => { const h = new Uint8Array(512); const w = (s, o, l) => h.set(enc.encode(s).slice(0, l), o);
      w(fn, 0, 100); w('0000644\0', 100, 8); w('0000000\0', 108, 8); w('0000000\0', 116, 8); w(size.toString(8).padStart(11, '0') + '\0', 124, 12);
      w(Math.floor(Date.now() / 1000).toString(8).padStart(11, '0') + '\0', 136, 12); w('        ', 148, 8); h[156] = 48; w('ustar\0', 257, 6); w('00', 263, 2);
      let s = 0; for (const x of h) s += x; w(s.toString(8).padStart(6, '0') + '\0 ', 148, 8); return h; };
    const add = async (fn, blob) => { const ab = new Uint8Array(await blob.arrayBuffer()); parts.push(hdr(fn, ab.length), ab); const pad = (512 - ab.length % 512) % 512; if (pad) parts.push(new Uint8Array(pad)); };
    const meta = []; let k = 0;
    for (const x of items) { await add('f' + String(k).padStart(5, '0') + '.png', x.b); meta.push({ k, i: x.i, t: x.t }); k++; }
    await add('frames.json', new Blob([JSON.stringify(meta)])); parts.push(new Uint8Array(1024));
    const blob = new Blob(parts, { type: 'application/x-tar' }), a = document.createElement('a');
    a.href = URL.createObjectURL(blob); a.download = name; document.body.appendChild(a); a.click(); setTimeout(() => { URL.revokeObjectURL(a.href); a.remove(); }, 60000);
    return { frames: k, mb: Math.round(blob.size / 1e6) };
  }
  // 対戦中に sec 秒、両方を動かしながら記録して tar で保存
  async function record(name, sec, opt) {
    const R = root.createRec('#canvas', 2600, (opt && opt.every) || root.REC_EVERY || 1); R.start(); await choreo(sec, opt); R.stop();
    for (let i = 0; i < 60 && R.pending > 0; i++) await sleep(200);
    const r = await tarrec(R, name); R.buf.clear(); return r;
  }
  root.REC2P = { KEYS, kd, press, pressAs, side, releaseAll, choreo, mute, unfocus, thumb, tarrec, record, sleep };
})(typeof globalThis !== 'undefined' ? globalThis : this);

// 2P の記録を続けて回す（2026-12-01 夕）。窓を 4 つ並べて同時に回せる（タブだと見えていないゲームは止まる。別の窓にして並べる）。
//  選ぶ画面に入った直後の 1 回目のキーは取りこぼすことがある（キャラ・面がずれる）。面のカーソルの初めの位置も決まっていない → 撮った面は正解付けの見本で確かめる
// オプションで「タイムせいげん なし」にしてから、選ぶ画面（青）で RECLOOP.run(PLAN, 0)
//  PLAN の 1 つ = [1P のキャラ, 2P のキャラ, 面]（キャラは 4×2 の番号 0 リュウ…7 ダルシム・面は 0〜11 を左右で動かす）
//  1 試合の終わらせ方：2P は立っているだけ・1P が左右に歩いて強い技（時間無制限なので、片方だけ攻めないと終わらない）
(function (root) {
  const P = root.REC2P;
  const SCR = () => { const cv = document.querySelector('canvas#canvas'); const c = document.createElement('canvas'); c.width = 64; c.height = 56; const g = c.getContext('2d'); g.drawImage(cv, 0, 0, 64, 56); const d = g.getImageData(0, 0, 64, 56).data; let blue = 0, dark = 0; for (let k = 0; k < d.length; k += 4) { const r = d[k], gg = d[k + 1], b = d[k + 2]; if (b > 90 && b < 170 && r < 60 && gg < 70) blue++; if (r + gg + b < 40) dark++; } return { blue: Math.round(100 * blue / (64 * 56)), dark: Math.round(100 * dark / (64 * 56)) }; };
  const MOVE = async (p, from, to, cols) => { P.side(p); await P.sleep(500); const fr = Math.floor(from / cols), fc = from % cols, tr = Math.floor(to / cols), tc = to % cols; for (let i = 0; i < Math.abs(tr - fr); i++) await P.press(tr > fr ? 'down' : 'up', 90); for (let i = 0; i < Math.abs(tc - fc); i++) await P.press(tc > fc ? 'right' : 'left', 90); };
  // 2P の体力（黄色の帯の長さ・0〜100）。上の帯の 74 行目の右側
  const LIFE2 = () => { const cv = document.querySelector('canvas#canvas'); const c = document.createElement('canvas'); c.width = cv.width; c.height = cv.height; const g = c.getContext('2d'); g.drawImage(cv, 0, 0); const d = g.getImageData(290, 74, 150, 1).data; let y = 0; for (let k = 0; k < d.length; k += 4) if (d[k] > 230 && d[k + 1] > 200 && d[k + 2] < 60) y++; return Math.round(100 * y / 150); };
  // 試合の終わらせ方：2P は立っているだけ。1P は歩きながら強い技。相手の体力が減っている間は同じ向き（そばで攻め続ける）、7 秒減らなければ向きを変える
  //  結果の画面（黒が多い・顔の絵で減るので 45 から・2 回続けて黒いとき）でスタート → 選ぶ画面（青）で終わり
  const FINISH = async (maxSec) => { const end = performance.now() + maxSec * 1000; let dir = 'right', last = LIFE2(), since = performance.now(); P.side(2); P.releaseAll(); P.side(1);
    while (performance.now() < end) {
      for (let i = 0; i < 6; i++) { P.kd(dir, true); await P.sleep(200); P.kd(dir, false); const k = ['hp', 'hk', 'mp'][i % 3]; P.kd(k, true); await P.sleep(90); P.kd(k, false); await P.sleep(100); }
      const s = SCR(); if (s.blue > 45) return 'select';
      if (s.dark > 45) { await P.sleep(800); if (SCR().dark > 45) { await P.press('start'); await P.sleep(2500); if (SCR().blue > 45) return 'select'; } continue; }
      const now = LIFE2(); if (now < last || now > last + 20) since = performance.now(); last = now;
      if (performance.now() - since > 7000) { dir = dir === 'right' ? 'left' : 'right'; since = performance.now(); } }
    return 'timeout'; };
  const L = { SCR, MOVE, FINISH, LIFE2, log: [], stop: false, cur: { p1: 0, p2: 0, stage: 0 }, thumbs: [] };
  L.run = async (plan, start, prefix = 'sf2-v', first = 3) => {
    for (let i = start; i < plan.length && !L.stop; i++) { const [c1, c2, st] = plan[i]; const name = prefix + String(i + first).padStart(2, '0') + '.tar';
      const f = await FINISH(600); L.log.push([name, 'finish', f]); if (f !== 'select') { L.log.push([name, '止めた']); return; }
      await MOVE(1, L.cur.p1, c1, 4); await P.press('lp'); L.cur.p1 = c1; await P.sleep(500);
      await MOVE(2, L.cur.p2, c2, 4); await P.press('lp'); L.cur.p2 = c2; await P.sleep(2500);
      P.side(1); await P.sleep(250); await P.press('down'); await P.sleep(200);
      const d = st - L.cur.stage; for (let k = 0; k < Math.abs(d); k++) await P.press(d > 0 ? 'right' : 'left', 90); L.cur.stage = st; await P.sleep(400); L.thumbs.push([name, P.thumb(200)]);
      await P.press('start'); await P.sleep(5000);
      const r = await P.record(name, 40); L.log.push([name, c1, c2, st, r.frames, r.mb]); }
    L.log.push(['おわり']); };
  root.RECLOOP = L;
})(typeof globalThis !== 'undefined' ? globalThis : this);
