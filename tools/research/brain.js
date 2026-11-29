// 選手の頭（判断と手探り）v2（2026-11-30）。RESEARCH-DESIGN の 13「選手の 3 段」の 1・2
// v2：予測を判断に使う（数コマ後の間合い・跳び上がり中／降り中を分ける）。攻める役と守る役の区別（確信度が低いときに使う）
// 画面の地図から「場面」を作り、役（対空・置き技・飛び道具・崩し・守り・下がる・近づく など）を選ぶ。
// 1. 基本の動き：場面ごとの初めの重み（prior）。相手が誰でも同じ
// 2. 手探り：役を出してから window コマの間に「与えた・受けた」を数え、場面×役ごとの損得で重みを変える。ときどき試していない役も出す
//    覚えは相手（しるし）ごとに分ける。export / import で次に続きから
// キャラクター・サイト固有のこと（役をどのキーで出すか）は体（body.js）の設定側に置く
// v3（11-30）：設定から渡せるもの（無ければ今までと同じ）：prior（基本の重み。(場面, 汎用の重み, 今使えるか) → 重み）・distNames（間合いの区切りの名前）・
//     pick:'sample'（重みに比べたくじで選ぶ。前の選手 v13 の混ぜ方）・seed（覚えの表の最初の値 { 役: 値 }）。場面に use（いまと数コマ後の近い方の間合い）を足した
(function (root) {
  const ROLES = ['antiAir', 'poke', 'projectile', 'sweep', 'throw', 'jab', 'guard', 'retreat', 'approach'];
  const SAFE = ['guard', 'retreat']; // 目に自信が無いときに出してよい役（守り）
  // 基本の動き（初めの重み 0〜1）。格闘ゲームの立ち回りの基本：跳んできたら対空・近づく相手には置き技・
  // 遠ければ飛び道具・近くで止まれば崩し・分からなければ守る・近すぎたら下がる
  function prior(s) {
    const p = { antiAir: 0, poke: 0.1, projectile: 0.1, sweep: 0.05, throw: 0, jab: 0.05, guard: 0.3, retreat: 0.1, approach: 0.05 };
    if (s.air === 'D' && (s.d === 'close' || s.d === 'mid')) { p.antiAir = 1; p.guard = 0.4; return p; } // 降りてくる相手：迎え撃つ
    if (s.air === 'U') { p.guard = 0.7; p.antiAir = s.d === 'close' ? 0.3 : 0.05; p.retreat = 0.2; return p; } // 跳び上がり中：まだ早い。守って待つ
    if (s.air === 'D') { p.guard = 0.6; p.projectile = 0.1; return p; }
    if (s.proj) { p.guard = 0.8; p.projectile = 0.3; return p; }
    if (s.d === 'close') { if (s.m === 'still') { p.throw = 0.6; p.jab = 0.5; } p.sweep = 0.4; p.guard = 0.5; p.retreat = 0.3; }
    else if (s.d === 'mid') { if (s.m === 'in') p.poke = 0.8; else p.poke = 0.6; p.retreat = 0.3; p.projectile = s.m === 'out' ? 0.5 : 0.2; }
    else if (s.d === 'far') { p.projectile = 0.8; p.approach = s.m === 'out' ? 0.4 : 0.15; p.poke = s.m === 'in' ? 0.4 : 0.05; }
    else { p.projectile = 0.7; p.approach = 0.4; }
    return p;
  }
  function createBrain(opt) {
    const o = Object.assign({ window: 75, lr: 0.03, explore: 0.12, cools: {}, dists: [70, 150, 260], distNames: null, approachV: 0.5, roles: ROLES, lead: 6, riseV: 0.5, prior: null, pick: 'best', seed: {} }, opt || {});
    const names = o.distNames || (o.dists.length === 3 ? ['close', 'mid', 'far', 'vfar'] : o.dists.map((_, i) => 'd' + i).concat(['d' + o.dists.length]));
    const priorOf = (s, can) => o.prior ? o.prior(s, prior(s), can || (() => true)) : prior(s); // can：その役が今使えるか（冷まし中など）
    const B = { o, mem: {}, pending: [], log: [], who: 'default' };
    const table = () => (B.mem[B.who] || (B.mem[B.who] = {}));
    // 場面：間合い・相手が空中か・近づくか離れるか・飛び道具・体力の差
    // 場面：間合い（いまと lead コマ後の近い方）・近づくか離れるか・空中（U＝跳び上がり中／D＝降り中／G＝地上）・飛び道具
    B.situation = (me, op, extra) => {
      const dd = o.dists, dx = Math.abs(op.x - me.x), pr = extra && extra.pred;
      const dxp = pr ? Math.abs(pr.x - me.x) : dx, use = Math.min(dx, dxp); // 近づいてくる相手は、来る先の間合いで考える
      let di = 0; while (di < dd.length && use >= dd[di]) di++; const d = names[di];
      const toward = Math.sign(me.x - op.x) * op.vx; // 正＝こちらへ
      const m = toward > o.approachV ? 'in' : toward < -o.approachV ? 'out' : 'still';
      const air = op.air ? (op.vy < -o.riseV ? 'U' : 'D') : 'G'; // 画面の縦は下が大きい：vy が負＝上がっている
      const s = { d, m, air, proj: !!(extra && extra.proj), dx: Math.round(dx), dxp: Math.round(dxp), use: Math.round(use) };
      s.key = d + '|' + m + '|' + air + '|' + (s.proj ? 'P' : '-');
      return s;
    };
    // 役を選ぶ：基本の重み＋覚えた損得。使えない役（ない・冷まし中）は外す
    B.choose = (s, f, can) => {
      const p = priorOf(s, can), T = table(), row = T[s.key] || {};
      let best = null, bs = -1e9, list = [];
      for (const r of o.roles) {
        if (can && !can(r)) continue;
        const q = row[r]; const learned = q ? q.v : (o.seed[r] || 0); const n = q ? q.n : 0;
        const score = (p[r] || 0) + learned + (n < 3 ? 0.05 : 0);
        list.push([r, score]);
        if (score > bs) { bs = score; best = r; }
      }
      if (!list.length) return null;
      if (o.pick === 'sample') { // 重みに比べたくじ（重みが 0 以下の役は出さない）
        const pos = list.filter(x => x[1] > 0 && ((p[x[0]] || 0) > 0 || row[x[0]])), tot = pos.reduce((a, x) => a + x[1], 0); // 基本の重みがあるか、覚えのある役だけ
        if (tot > 0) { let u = Math.random() * tot; for (const [r, sc] of pos) { u -= sc; if (u <= 0) { best = r; break; } } }
      }
      if (Math.random() < o.explore) { // ときどき試す：基本で 0 でない役から
        const opts = list.filter(([r]) => (p[r] || 0) > 0 || (row[r] && row[r].n > 0));
        if (opts.length) best = opts[Math.floor(Math.random() * opts.length)][0];
      }
      return best;
    };
    // 出した役を覚えておき、window コマたったら損得を数える（life は 0〜100 の点）
    B.did = (role, s, f, life) => { B.pending.push({ role, key: s.key, f, me: life.me, op: life.op }); };
    B.tick = (f, life) => {
      while (B.pending.length && f - B.pending[0].f >= o.window) {
        const p = B.pending.shift();
        const gave = Math.max(0, p.op - life.op), took = Math.max(0, p.me - life.me);
        if (life.me < 0 || life.op < 0) continue; // 試合の外
        const T = table(), row = T[p.key] || (T[p.key] = {}), q = row[p.role] || (row[p.role] = { n: 0, v: o.seed[p.role] || 0, gave: 0, took: 0 });
        q.n++; q.gave += gave; q.took += took;
        const r = (gave - took) / 10; // 10 点で 1
        q.v += o.lr * (Math.max(-2, Math.min(2, r)) - q.v) * (q.n < 10 ? 3 : 1); // 初めは速く覚える
        B.log.push([p.f, p.role, p.key, gave, took]); if (B.log.length > 500) B.log.shift();
      }
    };
    B.setWho = w => { B.who = w || 'default'; B.pending = []; };
    B.report = (who) => { const T = B.mem[who || B.who] || {}; const out = {}; for (const k in T) { out[k] = {}; for (const r in T[k]) { const q = T[k][r]; out[k][r] = [q.n, Math.round(q.gave / q.n * 10) / 10, Math.round(q.took / q.n * 10) / 10, Math.round(q.v * 100) / 100]; } } return out; };
    B.export = () => JSON.stringify(B.mem);
    B.import = s => { B.mem = typeof s === 'string' ? JSON.parse(s) : s; };
    B.prior = priorOf; B.SAFE = SAFE;
    return B;
  }
  root.createBrain = createBrain;
  if (typeof module !== 'undefined') module.exports = { createBrain, ROLES };
})(typeof globalThis !== 'undefined' ? globalThis : this);
