// 選手の体 v2（2026-11-30）。RESEARCH-DESIGN の 13。ブラウザのページの中で動く（eye.js・brain.js を先に読み込む）
// v2：抑制。出している途中の操作の列を、状況が大きく変わったら止めて出し直す（相手が跳んだ・飛び道具が来た・目に自信が無くなった）。
//     目に自信が無いときは守りの役だけ。予測（eye.predict）を頭に渡す
// 毎コマ：絵を読む（目）→ 地図 → 場面 → 役を選ぶ（頭）→ キーの列（手）。損得は頭が数えて自分で覚える
// ゲーム・サイトごとの違いは設定（cfg）に置く：どの canvas か・キー・役をどのキーで出すか・名前の付け方
// 時間の記録：目・頭のミリ秒、コマの間隔（落ちたコマ）。連続写真：数コマごとに小さく写し、あとで 1 枚に並べる（Claude が見る用）
(function (root) {
  const now = () => performance.now();
  function pct(a, p) { if (!a.length) return 0; const s = a.slice().sort((x, y) => x - y); return Math.round(s[Math.floor(s.length * p)] * 100) / 100; }
  function createBody(cfg) {
    const c = Object.assign({ snapEvery: 15, snaps: 48, idleEvery: 120, budgetEye: 4, budgetBrain: 1, keyTarget: () => document, minConfAct: 0.5, interruptible: ['approach', 'retreat', 'guard', 'poke', 'jab'], commitF: 5 }, cfg);
    const cv = typeof c.canvas === 'string' ? document.querySelector(c.canvas) : c.canvas;
    const cx = cv.getContext('2d', { willReadFrequently: true });
    const eye = createEye(c.eye || {}), brain = createBrain(c.brain || {});
    const B = { eye, brain, cfg: c, on: true, f: 0, q: [], held: {}, rounds: [], round: null, ev: [], snaps: [], perf: { eye: [], brain: [], gap: [], drops: 0, over: 0 }, last: null };
    // 手：キーの列（[コマ, キー, 押す/離す]）
    const key = (n, down) => { if (!!B.held[n] === down) return; B.held[n] = down; const m = c.keys[n]; if (!m) return; c.keyTarget().dispatchEvent(new KeyboardEvent(down ? 'keydown' : 'keyup', { key: m[0], code: m[1], keyCode: m[2], which: m[2], bubbles: true, cancelable: true })); };
    B.seq = steps => { let t = B.f; for (const [dt, keys, hold] of steps) { t += dt; for (const k of keys) { B.q.push([t, k, true]); B.q.push([t + (hold || 3), k, false]); } } B.q.sort((a, b) => a[0] - b[0]); };
    B.releaseAll = () => Object.keys(B.held).forEach(k => key(k, false));
    B.tap = (n, ms) => { key(n, true); setTimeout(() => key(n, false), ms || 120); };
    let lastT = 0, cool = 0, idle = 0, who = null; B.cur = null; B.stops = 0;
    function frame(t) {
      if (!B.on) return;
      B.f++;
      if (lastT) { const g = t - lastT; B.perf.gap.push(g); if (g > 25) B.perf.drops++; if (B.perf.gap.length > 600) B.perf.gap.shift(); }
      lastT = t;
      while (B.q.length && B.q[0][0] <= B.f) { const [, k, d] = B.q.shift(); key(k, d); }
      // 目
      const t0 = now();
      const map = eye.step(cx.getImageData(0, 0, cv.width, cv.height));
      const te = now() - t0; B.perf.eye.push(te); if (B.perf.eye.length > 600) B.perf.eye.shift();
      if (c.autoName) c.autoName(B, map); // 名前の付け方（ゲームごと）。Claude が付けた名前はメモから付け直る
      const me = eye.byName('me'), op = eye.byName('opponent'), lb1 = eye.bar('meLife'), lb2 = eye.bar('opLife');
      const fight = !!(me && op && lb1 && lb2 && (c.inPlay ? c.inPlay(B, map) : true));
      const life = fight ? { me: Math.round(lb1.value * 100), op: Math.round(lb2.value * 100) } : { me: -1, op: -1 };
      B.last = { f: B.f, map, me, op, life, fight };
      // 頭
      const t1 = now();
      brain.tick(B.f, life);
      if (fight) {
        idle = 0;
        if (op.sigKey && op.sigKey !== who) { who = op.sigKey; brain.setWho(who); }
        if (cool > 0) cool--;
        const proj = map.tracks.some(t => !t.name && t.w < 60 && t.h < 60 && Math.sign(me.x - t.x) * t.vx > 2);
        const conf = op.conf === undefined ? 1 : op.conf;
        // 抑制：出している途中の操作の列を、状況が大きく変わったら止める（止められるのは、止めてよい役か、出し始めて commitF コマ以内）
        if (B.q.length && B.cur) {
          let why = null;
          if (op.air && !B.cur.air && B.cur.role !== 'antiAir') why = 'jump';
          else if (op.air && B.cur.airS === 'U' && op.vy > brain.o.riseV && B.cur.role !== 'antiAir') why = 'fall'; // 跳び上がり中に守り始めた → 降り始めたら止めて迎え撃つ
          else if (proj && !B.cur.proj && B.cur.role !== 'guard') why = 'proj';
          else if (conf < c.minConfAct && !brain.SAFE.includes(B.cur.role)) why = 'unsure';
          if (why && (c.interruptible.includes(B.cur.role) || B.f - B.cur.f0 < c.commitF)) {
            B.q = []; B.releaseAll(); cool = 0; B.stops++; B.ev.push([B.f, '!stop', why + ':' + B.cur.role]); B.cur = null;
          }
        }
        if (B.q.length === 0) B.cur = null;
        if (B.q.length === 0 && cool === 0) {
          const pred = eye.predict ? eye.predict('opponent', brain.o.lead) : null;
          const s = brain.situation(me, op, { proj, pred });
          const safeOnly = conf < c.minConfAct; // 目に自信が無いときは守りだけ
          const projOk = r => !s.proj || brain.SAFE.includes(r) || r === 'projectile' || r === 'antiAir'; // 飛び道具が来ている間は攻めない（守る・下がる・撃ち返す・対空）
          const r = brain.choose(s, B.f, r => !!c.roles[r] && (!safeOnly || brain.SAFE.includes(r)) && projOk(r));
          if (r) {
            const right = op.x > me.x; B.seq(c.roles[r](right ? 'R' : 'L', right ? 'L' : 'R'));
            cool = (c.cools && c.cools[r]) || 6;
            brain.did(r, s, B.f, life);
            B.cur = { role: r, f0: B.f, air: !!op.air, airS: s.air, proj };
            B.ev.push([B.f, r, s.key]); if (B.ev.length > (c.evMax || 400)) B.ev.shift();
          }
        }
        // ラウンド：どちらかの体力が 0 になったら記録
        if (!B.round && life.me > 90 && life.op > 90) B.round = { f0: B.f };
        if (B.round && (life.me === 0 || life.op === 0)) { B.round.win = life.op === 0 && life.me > 0; B.round.me = life.me; B.round.op = life.op; B.round.sec = Math.round((B.f - B.round.f0) / 60); B.rounds.push(B.round); B.round = null; B.releaseAll(); B.q = []; }
      } else if (c.idleKeys && c.idleKeys.length && (c.inMenu ? c.inMenu(B, map) : true)) { // 試合の外（設定の inMenu で確かめる）：決まったキーを順に押して進める
        idle++; if (idle % c.idleEvery === 0) B.tap(c.idleKeys[(idle / c.idleEvery) % c.idleKeys.length]);
      }
      const tb = now() - t1; B.perf.brain.push(tb); if (B.perf.brain.length > 600) B.perf.brain.shift();
      if (te > c.budgetEye || tb > c.budgetBrain) B.perf.over++;
      // 連続写真（小さく写すだけ。並べるのはあとで）
      if (B.f % c.snapEvery === 0) snap(map);
      requestAnimationFrame(frame);
    }
    function snap(map) {
      let s = B.snaps.length >= c.snaps ? B.snaps.shift() : { cv: document.createElement('canvas') };
      s.cv.width = 160; s.cv.height = Math.round(160 * cv.height / cv.width);
      s.cv.getContext('2d').drawImage(cv, 0, 0, s.cv.width, s.cv.height);
      s.f = B.f; s.tracks = map.tracks.map(t => [t.name || t.id, t.x, t.y, t.w, t.h, t.bottom, t.air]); s.act = B.ev.length ? B.ev[B.ev.length - 1] : null; s.life = B.last && B.last.life;
      B.snaps.push(s);
    }
    // 連続写真を 1 枚に（目が見た枠・名前・空中・出した役を描き込む）。返すのは画像の dataURL
    B.sheet = (n, cols) => {
      n = Math.min(n || 16, B.snaps.length); cols = cols || 4; const list = B.snaps.slice(-n), w = 160, h = list.length ? list[0].cv.height : 120, rows = Math.ceil(n / cols);
      const out = document.createElement('canvas'); out.width = w * cols; out.height = (h + 14) * rows; const o = out.getContext('2d'); o.fillStyle = '#000'; o.fillRect(0, 0, out.width, out.height);
      const k = w / cv.width;
      list.forEach((s, i) => {
        const x = (i % cols) * w, y = Math.floor(i / cols) * (h + 14);
        o.drawImage(s.cv, x, y); o.lineWidth = 1;
        for (const [nm, tx, ty, tw, th, bot, air] of s.tracks) { o.strokeStyle = nm === 'me' ? '#0f0' : nm === 'opponent' ? (air ? '#f0f' : '#f00') : '#ff0'; o.strokeRect(x + (tx - tw / 2) * k, y + (bot - th) * k, tw * k, th * k); }
        o.fillStyle = '#fff'; o.font = '10px sans-serif'; o.fillText(s.f + ' ' + (s.act && B.f - s.act[0] < c.snapEvery * 2 ? s.act[1] : '') + ' ' + (s.life ? s.life.me + '/' + s.life.op : ''), x + 2, y + h + 11);
      });
      return out.toDataURL('image/jpeg', 0.7);
    };
    B.stats = () => ({ f: B.f, eye: { avg: pct(B.perf.eye, 0.5), p95: pct(B.perf.eye, 0.95), max: pct(B.perf.eye, 1 - 1e-9) }, brain: { p95: pct(B.perf.brain, 0.95) }, gapP95: pct(B.perf.gap, 0.95), drops: B.perf.drops, over: B.perf.over, stops: B.stops, rounds: B.rounds.map(r => (r.win ? 'W' : 'L') + r.me + '-' + r.op + '/' + r.sec + 's'), tracks: B.last && B.last.map.tracks.length, named: B.last && [!!B.last.me, !!B.last.op, !!eye.bar('meLife'), !!eye.bar('opLife')] });
    B.stop = () => { B.on = false; B.releaseAll(); };
    B.start = () => { B.on = true; requestAnimationFrame(frame); return B; };
    return B;
  }
  root.createBody = createBody;
})(typeof globalThis !== 'undefined' ? globalThis : this);
