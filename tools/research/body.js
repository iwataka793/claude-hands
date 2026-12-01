// 選手の体 v2（2026-11-30）。RESEARCH-DESIGN の 13。ブラウザのページの中で動く（eye.js・brain.js を先に読み込む）
// v2：抑制。出している途中の操作の列を、状況が大きく変わったら止めて出し直す（相手が跳んだ・飛び道具が来た・目に自信が無くなった）。
//     目に自信が無いときは守りの役だけ。予測（eye.predict）を頭に渡す
// 毎コマ：絵を読む（目）→ 地図 → 場面 → 役を選ぶ（頭）→ キーの列（手）。損得は頭が数えて自分で覚える
// ゲーム・サイトごとの違いは設定（cfg）に置く：どの canvas か・キー・役をどのキーで出すか・名前の付け方
// 時間の記録：目・頭のミリ秒、コマの間隔（落ちたコマ）。連続写真：数コマごとに小さく写し、あとで 1 枚に並べる（Claude が見る用）
// v3：番号付きシート（markSheet。物ごとに番号の枠を描き、番号と物の表を返す。名前は nameMark(番号, 名前) で付ける。Set-of-Mark の考え方）
//     当たったときの原因分け（hits）：自分の体力が減ったら、その前 hitLook コマの記録から「目（見失い・取り違え・飛び道具の見落とし）」か
//     「手・頭（出している途中・守ったのに・選んだ役）」かを分けて残す。hitSheet(i) でその前後の番号付きシート
// 見覚え（look.js を先に読み込んだときだけ）：B.look.learn(名前, 絵, x, y, w, h) で覚え、設定の looks:[{ name, region, every, min }] を every コマごとに探す。見つけた所は B.last.seen
(function (root) {
  const now = () => performance.now();
  function pct(a, p) { if (!a.length) return 0; const s = a.slice().sort((x, y) => x - y); return Math.round(s[Math.floor(s.length * p)] * 100) / 100; }
  function createBody(cfg) {
    const c = Object.assign({ snapEvery: 15, snaps: 48, idleEvery: 120, budgetEye: 4, budgetBrain: 1, keyTarget: () => document, minConfAct: 0.5, interruptible: ['approach', 'retreat', 'guard', 'poke', 'jab'], commitF: 5, hitLook: 30, hitDrop: 2, hitGap: 30, hitsMax: 50, hitImgs: 20, jumpPx: 60, projBorn: 100 }, cfg);
    const cv = typeof c.canvas === 'string' ? document.querySelector(c.canvas) : c.canvas;
    const cx = cv.getContext('2d', { willReadFrequently: true });
    const eye = (c.makeEye || createEye)(c.eye || {}), // makeEye：ほかの目を使うとき（12-01：合わせた目 eye2.js）
          brain = createBrain(c.brain || {}), look = typeof createLook === 'function' ? createLook(c.look || {}) : null;
    const B = { eye, brain, look, seen: {}, cfg: c, on: true, f: 0, q: [], held: {}, rounds: [], round: null, ev: [], snaps: [], perf: { eye: [], brain: [], gap: [], drops: 0, over: 0 }, last: null };
    // 手：キーの列（[コマ, キー, 押す/離す]）
    B.keyLog = []; // 押したキーの記録 [コマ, キー, 押す 1／離す 0, 試合中 F／それ以外 -]（11-30 本物で原因の分からないポーズがあった）
    const key = (n, down) => { if (!!B.held[n] === down) return; B.held[n] = down; const m = c.keys[n]; if (!m) return; B.keyLog.push([B.f, n, down ? 1 : 0, B.last && B.last.fight ? 'F' : '-']); if (B.keyLog.length > 3000) B.keyLog.shift(); c.keyTarget().dispatchEvent(new KeyboardEvent(down ? 'keydown' : 'keyup', { key: m[0], code: m[1], keyCode: m[2], which: m[2], bubbles: true, cancelable: true })); };
    B.seq = steps => { let t = B.f; for (const [dt, keys, hold] of steps) { t += dt; for (const k of keys) { B.q.push([t, k, true]); B.q.push([t + (hold || 3), k, false]); } } B.q.sort((a, b) => a[0] - b[0]); };
    B.releaseAll = () => Object.keys(B.held).forEach(k => key(k, false));
    B.tap = (n, ms) => { key(n, true); setTimeout(() => key(n, false), ms || 120); };
    let lastT = 0, cool = 0, idle = 0, who = null; B.cur = null; B.stops = 0;
    const hist = [], lifeH = []; let hitOpen = null; B.hits = [];
    function frame(t) {
      if (!B.on) return;
      B.f++;
      if (lastT) { const g = t - lastT; B.perf.gap.push(g); if (g > 25) B.perf.drops++; if (B.perf.gap.length > 600) B.perf.gap.shift(); }
      lastT = t;
      while (B.q.length && B.q[0][0] <= B.f) { const [, k, d] = B.q.shift(); key(k, d); }
      // 目
      const t0 = now();
      const img = cx.getImageData(0, 0, cv.width, cv.height), map = eye.step(img);
      if (look && c.looks) for (const L of c.looks) if (B.f % (L.every || 1) === 0) { const g = look.find(L.name, img, { region: L.region, min: L.min, frame: B.f }); B.seen[L.name] = g[0] ? Object.assign(g[0], { f: B.f }) : null; }
      B.img = img;
      const te = now() - t0; B.perf.eye.push(te); if (B.perf.eye.length > 600) B.perf.eye.shift();
      if (c.autoName) c.autoName(B, map); // 名前の付け方（ゲームごと）。Claude が付けた名前はメモから付け直る
      const me = eye.byName('me'), op = eye.byName('opponent'), lb1 = eye.bar('meLife'), lb2 = eye.bar('opLife');
      const fight = !!(me && op && lb1 && lb2 && (c.inPlay ? c.inPlay(B, map) : true));
      const lifeRaw = lb1 && lb2 ? { me: Math.round(lb1.value * 100), op: Math.round(lb2.value * 100) } : null; // 相手を見失っていても体力は読む（当たったかを数えるため）
      const h = { f: B.f, opVis: !!(op && (op.conf === undefined ? 1 : op.conf) >= c.minConfAct), opx: op ? op.x : null, proj: false, chose: null, key: null };
      const life = fight ? { me: Math.round(lb1.value * 100), op: Math.round(lb2.value * 100) } : { me: -1, op: -1 };
      B.last = { f: B.f, map, me, op, life, fight, seen: B.seen };
      // 頭
      const t1 = now();
      brain.tick(B.f, life);
      if (fight) {
        idle = 0;
        if (op.sigKey && op.sigKey !== who) { who = op.sigKey; brain.setWho(who); }
        if (cool > 0) cool--;
        // 飛び道具：名前の無い小さい物がこちらへ飛んでくる。ただし相手から出てきた物だけ（相手の近く 100 ピクセル以内で生まれ、相手の体の高さの範囲にいる）。
        // 11-30 本物の春麗戦で、後ろで自転車に乗る人・スクロールの背景のかけらを飛び道具と見て、守りばかりになった
        const proj = map.tracks.some(t => !t.name && t.w < 60 && t.h < 60 && Math.sign(me.x - t.x) * t.vx > 2 && (t.bornX === undefined || (Math.abs(t.bornX - op.x) < c.projBorn && t.y > op.bottom - op.h - 20 && t.y < op.bottom + 10))); h.proj = proj;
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
            B.cur = { role: r, f0: B.f, air: !!op.air, airS: s.air, proj }; h.chose = r; h.key = s.key;
            B.ev.push([B.f, r, s.key]); if (B.ev.length > (c.evMax || 400)) B.ev.shift();
          }
        }
        // ラウンド：どちらかの体力が 0 になったら記録
        if (!B.round && life.me > 90 && life.op > 90) B.round = { f0: B.f };
        if (B.round && (life.me === 0 || life.op === 0)) { B.round.win = life.op === 0 && life.me > 0; B.round.me = life.me; B.round.op = life.op; B.round.sec = Math.round((B.f - B.round.f0) / 60); B.rounds.push(B.round); B.round = null; B.releaseAll(); B.q = []; }
      } else if (c.idleKeys && c.idleKeys.length && (c.inMenu ? c.inMenu(B, map) : true)) { // 試合の外（設定の inMenu で確かめる）：決まったキーを順に押して進める
        idle++; if (idle % c.idleEvery === 0) { const k = c.idleKeys[(idle / c.idleEvery) % c.idleKeys.length]; if (!(c.idleLate && c.idleLate.includes(k) && idle < (c.idleLateF || 600))) { B.tap(k); B.ev.push([B.f, '!idle', k]); } } // idleLate のキー（ストII のスタート＝試合中はポーズ）は、止まってから idleLateF コマたつまで押さない
      }
      if (lifeRaw && (B.round || fight)) { hist.push(h); if (hist.length > c.hitLook + 5) hist.shift(); hitCheck(lifeRaw, map, me); } else { lifeH.length = 0; hitOpen = null; }
      const tb = now() - t1; B.perf.brain.push(tb); if (B.perf.brain.length > 600) B.perf.brain.shift();
      if (te > c.budgetEye || tb > c.budgetBrain) B.perf.over++;
      // 連続写真（小さく写すだけ。並べるのはあとで）
      if (B.f % c.snapEvery === 0) snap(map);
      requestAnimationFrame(frame);
    }
    // 当たったか：自分の体力が 4 コマ前より hitDrop 点以上減ったら「当たった」。hitGap コマ続けて減る間は同じ 1 回（連続技）
    function hitCheck(life, map, me) {
      lifeH.push(life.me); if (lifeH.length > 5) lifeH.shift();
      if (hitOpen && B.f - hitOpen.last > c.hitGap) hitOpen = null;
      const base = lifeH[0];
      if (lifeH.length < 5 || base - life.me < c.hitDrop || life.me > base) { if (hitOpen && life.me < hitOpen.low) { hitOpen.dmg += hitOpen.low - life.me; hitOpen.low = life.me; hitOpen.last = B.f; } return; }
      if (hitOpen) { if (life.me < hitOpen.low) { hitOpen.dmg += hitOpen.low - life.me; hitOpen.low = life.me; hitOpen.last = B.f; } return; }
      const look = hist.length > 2 ? hist.slice(-c.hitLook - 1, -1) : hist.slice(); // 減ったと気づいたコマの前までの hitLook コマを見る（気づいたコマに選んだ役は数えない）
      const hit = { f: B.f, dmg: base - life.me, low: life.me, last: B.f, life: [life.me, life.op] };
      Object.assign(hit, why(look, map, me));
      B.hits.push(hit); if (B.hits.length > c.hitsMax) B.hits.shift();
      if (c.hitImgs > 0) { hit.snaps = B.snaps.slice(-3).map(copySnap).concat([makeSnap(map, { cv: document.createElement('canvas') })]); const withImg = B.hits.filter(x => x.snaps); if (withImg.length > c.hitImgs) withImg[0].snaps = null; }
      hitOpen = hit; B.ev.push([B.f, '!hit', hit.cause + ':' + (hit.role || '-')]);
    }
    // 原因分け。目：取り違え（直前 5 コマ相手が見えず、同じくらいの大きさの名前の無い物がいる。または相手が 1 コマで jumpPx 以上飛んだ）・
    // 見失い（直前 5 コマ相手が見えず、代わりの物もいない。または見えていたコマが 6 割未満）・飛び道具の見落とし
    // （当たったとき、名前の無い小さい物が自分に重なっていて、その前に飛び道具と気づいていない）
    // 手・頭：出している途中（その間に役を選んでいない）・守ったのに（最後に選んだのが守りの役）・選んだ役（それ以外）
    function why(look, map, me) {
      const n = look.length || 1, vis = look.filter(x => x.opVis).length / n;
      let jump = 0; for (let i = 1; i < look.length; i++) if (look[i].opVis && look[i - 1].opVis && look[i].opx !== null && look[i - 1].opx !== null) jump = Math.max(jump, Math.abs(look[i].opx - look[i - 1].opx));
      const chose = look.filter(x => x.chose), lastC = chose[chose.length - 1], sawProj = look.some(x => x.proj);
      const near = me ? map.tracks.filter(t => !t.name && t.w < 60 && t.h < 60 && Math.abs(t.x - me.x) < (t.w + me.w) / 2 + 10) : [];
      const base = { vis: Math.round(vis * 100), jump: Math.round(jump), role: lastC ? lastC.chose : (B.cur ? B.cur.role : null), key: lastC ? lastC.key : null, ago: lastC ? B.f - lastC.f : null };
      if (look.slice(-5).every(x => !x.opVis)) { // 直前に相手が見えていない：目に見えている代わりの物がいるか
        const o = eye.find('opponent'), alt = o ? map.tracks.filter(t => !t.name && Math.abs(t.w - o.w) < o.w * 0.5 && Math.abs(t.h - o.h) < o.h * 0.5) : [];
        if (alt.length) return Object.assign(base, { cause: 'eye:swap', alt: alt.map(t => t.id) });
        return Object.assign(base, { cause: 'eye:lost' });
      }
      if (vis < 0.6) return Object.assign(base, { cause: 'eye:lost' });
      if (jump > c.jumpPx) return Object.assign(base, { cause: 'eye:swap' });
      if (near.length && !sawProj) return Object.assign(base, { cause: 'eye:projMiss' });
      if (!lastC) return Object.assign(base, { cause: 'act:busy' });
      if (brain.SAFE.includes(lastC.chose)) return Object.assign(base, { cause: 'act:guard' });
      return Object.assign(base, { cause: 'act:choice' });
    }
    function makeSnap(map, s) {
      s.cv.width = 160; s.cv.height = Math.round(160 * cv.height / cv.width);
      s.cv.getContext('2d').drawImage(cv, 0, 0, s.cv.width, s.cv.height);
      s.f = B.f; s.tracks = map.tracks.map(t => [t.name || t.id, t.x, t.y, t.w, t.h, t.bottom, t.air, t.id, t.conf === undefined ? 1 : t.conf]); s.act = B.ev.length ? B.ev[B.ev.length - 1] : null; s.life = B.last && B.last.life;
      return s;
    }
    function copySnap(s) { const d = { cv: document.createElement('canvas') }; d.cv.width = s.cv.width; d.cv.height = s.cv.height; d.cv.getContext('2d').drawImage(s.cv, 0, 0); return Object.assign(d, { f: s.f, tracks: s.tracks, act: s.act, life: s.life }); }
    function snap(map) {
      const s = B.snaps.length >= c.snaps ? B.snaps.shift() : { cv: document.createElement('canvas') };
      B.snaps.push(makeSnap(map, s));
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
    // 番号付きシート：物ごとに番号の枠と番号を描く。番号はこのシートの中で同じ物なら同じ（目の id ごと）。
    // 返すのは { img, marks:[{ no, id, name, x, y, w, h, air, conf, frames }], frames:[{ i, f, act, life }] }。Haiku・Claude には番号で答えてもらう
    function markSheet(list, cols) {
      cols = cols || 4; const n = list.length, w = 160, h = n ? list[0].cv.height : 120, rows = Math.ceil(n / cols) || 1;
      const out = document.createElement('canvas'); out.width = w * cols; out.height = (h + 14) * rows; const o = out.getContext('2d'); o.fillStyle = '#000'; o.fillRect(0, 0, out.width, out.height);
      const k = w / cv.width, nos = new Map(), marks = [], frames = [];
      list.forEach((s, i) => {
        const x = (i % cols) * w, y = Math.floor(i / cols) * (h + 14);
        o.drawImage(s.cv, x, y); o.lineWidth = 1;
        for (const [nm, tx, ty, tw, th, bot, air, id, conf] of s.tracks) {
          const key = id === undefined ? nm : id;
          let m = nos.get(key); if (!m) { m = { no: nos.size + 1, id: key, frames: 0 }; nos.set(key, m); marks.push(m); }
          Object.assign(m, { name: typeof nm === 'string' ? nm : null, x: Math.round(tx), y: Math.round(ty), w: Math.round(tw), h: Math.round(th), air: !!air, conf: Math.round((conf === undefined ? 1 : conf) * 100) }); m.frames++;
          const col = nm === 'me' ? '#0f0' : nm === 'opponent' ? (air ? '#f0f' : '#f00') : '#ff0', bx = x + (tx - tw / 2) * k, by = y + (bot - th) * k;
          o.strokeStyle = col; o.strokeRect(bx, by, tw * k, th * k);
          const lab = String(m.no); o.font = 'bold 10px sans-serif'; o.fillStyle = '#000'; o.fillRect(bx, by, 7 * lab.length + 2, 11); o.fillStyle = col; o.fillText(lab, bx + 1, by + 9);
        }
        o.fillStyle = '#fff'; o.font = '10px sans-serif'; o.fillText((i + 1) + ') ' + s.f + ' ' + (s.act ? s.act[1] : '') + ' ' + (s.life ? s.life.me + '/' + s.life.op : ''), x + 2, y + h + 11);
        frames.push({ i: i + 1, f: s.f, act: s.act ? s.act[1] : null, life: s.life || null });
      });
      return { img: out.toDataURL('image/jpeg', 0.7), marks, frames };
    }
    B.markSheet = (n, cols) => markSheet(B.snaps.slice(-Math.min(n || 16, B.snaps.length)), cols);
    B.hitSheet = (i, cols) => { const ht = B.hits[i < 0 ? B.hits.length + i : i]; return ht && ht.snaps ? Object.assign(markSheet(ht.snaps, cols || 4), { hit: Object.assign({}, ht, { snaps: undefined }) }) : null; };
    B.nameMark = (sheet, no, name) => { const m = sheet && sheet.marks.find(x => x.no === no); return m && typeof m.id === 'number' ? eye.name(m.id, name) : false; }; // シートの番号で名前を付ける
    B.hitReport = () => { const o = {}; for (const ht of B.hits) { const k = ht.cause; o[k] = o[k] || { n: 0, dmg: 0 }; o[k].n++; o[k].dmg += ht.dmg; } return o; };
    B.stats = () => ({ f: B.f, eye: { avg: pct(B.perf.eye, 0.5), p95: pct(B.perf.eye, 0.95), max: pct(B.perf.eye, 1 - 1e-9) }, brain: { p95: pct(B.perf.brain, 0.95) }, gapP95: pct(B.perf.gap, 0.95), drops: B.perf.drops, over: B.perf.over, stops: B.stops, rounds: B.rounds.map(r => (r.win ? 'W' : 'L') + r.me + '-' + r.op + '/' + r.sec + 's'), tracks: B.last && B.last.map.tracks.length, hits: B.hitReport(), named: B.last && [!!B.last.me, !!B.last.op, !!eye.bar('meLife'), !!eye.bar('opLife')] });
    B.stop = () => { B.on = false; B.releaseAll(); };
    B.start = () => { B.on = true; requestAnimationFrame(frame); return B; };
    return B;
  }
  root.createBody = createBody;
})(typeof globalThis !== 'undefined' ? globalThis : this);
