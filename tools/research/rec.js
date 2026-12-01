// 画面の記録（目の試し用）v1（2026-11-30）。canvas のコマを PNG（色が変わらない形式）で直近 max コマ持つ
// PNG にするのは別の作業者（Web Worker）なので、ゲームを遅くしにくい。記録はカオルの PC と Claude の作業場の中だけに置き、公開の repo には入れない
// 使い方：REC = createRec('#canvas', 900); REC.start(); … REC.stop(); REC.list() → [{ i, t }]; await REC.pull(from, n) → [{ i, t, png: base64 }]
(function (root) {
  function createRec(sel, max, every) {   // every：何コマに 1 回写すか（既定 1。4 つの窓で同時に撮るときは 2）
    const cv = typeof sel === 'string' ? document.querySelector(sel) : sel;
    const code = 'onmessage=async e=>{const{bmp,i,t}=e.data;const oc=new OffscreenCanvas(bmp.width,bmp.height);oc.getContext("2d").drawImage(bmp,0,0);bmp.close();const b=await oc.convertToBlob({type:"image/png"});postMessage({i,t,b});}';
    const w = new Worker(URL.createObjectURL(new Blob([code], { type: 'text/javascript' })));
    const R = { on: false, max: max || 900, n: 0, f: 0, every: every || 1, pending: 0, skipped: 0, buf: new Map() };
    w.onmessage = e => { R.pending--; const { i, t, b } = e.data; R.buf.set(i, { i, t, b }); for (const k of R.buf.keys()) { if (k <= i - R.max) R.buf.delete(k); else break; } };
    function tick() {
      if (!R.on) return;
      if ((R.f++ % R.every) === 0) { if (R.pending < 40) { const i = R.n++, t = Math.round(performance.now()); R.pending++; createImageBitmap(cv).then(bmp => w.postMessage({ bmp, i, t }, [bmp])); } else R.skipped++; }
      requestAnimationFrame(tick);
    }
    R.start = () => { if (!R.on) { R.on = true; requestAnimationFrame(tick); } return 'rec on'; };
    R.stop = () => { R.on = false; return 'rec off'; };
    R.list = () => [...R.buf.values()].sort((a, b) => a.i - b.i).map(x => ({ i: x.i, t: x.t, kb: Math.round(x.b.size / 1024) }));
    const b64 = b => new Promise(res => { const fr = new FileReader(); fr.onload = () => res(String(fr.result).split(',')[1]); fr.readAsDataURL(b); });
    R.pull = async (from, n) => { const out = []; for (const x of [...R.buf.values()].sort((a, b) => a.i - b.i)) { if (x.i < from) continue; if (out.length >= n) break; out.push({ i: x.i, t: x.t, png: await b64(x.b) }); } return out; };
    return R;
  }
  root.createRec = createRec;
})(typeof globalThis !== 'undefined' ? globalThis : this);
