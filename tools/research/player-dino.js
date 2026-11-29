// 操作研究のテスト品：恐竜ゲーム（t-rex-runner）の選手（2026-11-29）
// 目：canvas の絵（画素）だけを読む。ゲームの中の数字は使わない
// 手：キー（keydown / keyup）だけ
// 作戦の板：HP.board の数字。Claude が書き換える（選手は止めない）
// 記録：HP.log（1 回ごと：生きた秒数・死んだときの近さと速さ・何をしたか）
(() => {
  if (window.HP && window.HP.stop) window.HP.stop();
  const cv = document.querySelector('canvas'), cx = cv.getContext('2d', { willReadFrequently: true });
  const W = cv.width;
  const HP = window.HP = {
    board: { apex: 16, center: 24, base: 0, duckLead: 8, dinoX: 70, maxRuns: 30, holdJump: 180, air: 34 },
    log: [], run: null, alive: false, on: true, frames: 0, ver: 3, hist: [],
  };
  const key = (code, type) => document.dispatchEvent(new KeyboardEvent(type, { keyCode: code, which: code, code: code === 32 ? 'Space' : 'ArrowDown', bubbles: true }));
  const tap = (code, ms) => { key(code, 'keydown'); setTimeout(() => key(code, 'keyup'), ms); };
  const dark = (d, i) => d[i + 3] > 128 && d[i] < 140;
  // 目：前の方の帯を見て、いちばん近い障害物の列と種類を返す
  function look() {
    const x0 = HP.board.dinoX, w = W - x0;
    const d = cx.getImageData(x0, 70, w, 56).data; // y 70〜125
    for (let x = 0; x < w; x += 2) {
      let low = false, mid = false;
      for (let y = 0; y < 56; y += 2) {
        if (!dark(d, (y * w + x) * 4)) continue;
        const yy = y + 70;
        if (yy >= 116) low = true; else if (yy >= 80) mid = true;
      }
      if (low || mid) {
        let wd = 0; // 障害物の幅（低い帯で続く列）
        for (let x2 = x; x2 < w && x2 < x + 120; x2 += 2) { let any = false; for (let y = 46; y < 56; y += 2) if (dark(d, (y * w + x2) * 4)) any = true; if (any) wd = x2 - x + 2; else if (x2 - x - wd > 8) break; }
        return { dist: x, kind: low ? 'low' : 'mid', wd };
      }
    }
    return null;
  }
  function sig() { const d = cx.getImageData(0, 0, W, 150).data; let s = 0; for (let i = 0; i < d.length; i += 97) s = (s * 31 + d[i]) | 0; return s; }
  let prev = null, speed = 6, still = 0, lastSig = 0, ducking = false, cool = 0;
  function frame() {
    if (!HP.on) return;
    HP.frames++;
    const s = sig();
    still = (s === lastSig) ? still + 1 : 0; lastSig = s;
    if (HP.alive && still >= 12) { // 画面が止まった＝ぶつかった
      HP.alive = false;
      const r = HP.run; r.sec = Math.round((performance.now() - r.t0) / 100) / 10; r.speed = Math.round(speed * 10) / 10;
      r.last = HP.hist.slice(-24, -12);
      HP.log.push(r);
      if (ducking) { key(40, 'keyup'); ducking = false; }
      if (HP.log.length < HP.board.maxRuns) setTimeout(() => { tap(32, 60); }, 1200);
    }
    if (!HP.alive && still === 0 && (!HP.run || HP.run.sec !== undefined)) {
      HP.alive = true; HP.run = { t0: performance.now(), jumps: 0, ducks: 0 };
    }
    if (HP.alive) {
      const o = look();
      if (o && prev && o.dist > 10 && o.dist < prev.dist && prev.dist - o.dist < 30) speed = speed * 0.8 + (prev.dist - o.dist) * 0.2;
      prev = o;
      HP.hist.push(o ? [o.dist, o.kind[0], o.wd, Math.round(speed * 10) / 10] : 0); if (HP.hist.length > 40) HP.hist.shift();
      if (cool > 0) cool--;
      if (o && cool === 0) {
        const a = HP.decide(o, speed, HP.board);
        if (a === 'J') { HP.hist.push('J'); tap(32, HP.board.holdJump); HP.run.jumps++; cool = HP.board.air; }
        else if (a === 'D' && !ducking) { key(40, 'keydown'); ducking = true; HP.run.ducks++; setTimeout(() => { key(40, 'keyup'); ducking = false; }, 400); cool = 10; }
      }
    }
    requestAnimationFrame(frame);
  }
  // 判断：Claude が選手を止めずに差し替えられる（HP.decide = …）
  HP.decide = (o, speed, b) => {
    if (o.kind === 'low' && o.dist <= speed * b.apex - b.center - o.wd / 2 + b.base) return 'J';
    if (o.kind === 'mid' && o.dist <= speed * b.duckLead + b.base) return 'D';
    return null;
  };
  HP.stop = () => { HP.on = false; };
  HP.stats = () => {
    const L = HP.log, n = L.length;
    if (!n) return { runs: 0, alive: HP.alive };
    const secs = L.map(r => r.sec);
    return { runs: n, best: Math.max(...secs), avg: Math.round(secs.reduce((a, b) => a + b, 0) / n * 10) / 10, last5: L.slice(-5), board: HP.board, alive: HP.alive };
  };
  requestAnimationFrame(frame);
  tap(32, 60); // 始める
  return 'player v3 start';
})();
