// 新しい目を体につなぐ（ブラウザのページの中。2026-12-01）
// 体（body.js）の目を合わせた目（eye2.js）にして、新しい目（ONNX）は Web Worker の中の WebGPU で動かす（主の流れを止めない＝ゲームは 60 コマのまま）
// every コマに 1 回、canvas の絵を Worker に渡し、答え（見たコマの番号つき）が届いたら eye.feed で渡す。前の答えを待っている間は渡さない
// 先に読み込むもの：onnxruntime-web（ort）・eye.js・eye2.js・brain.js・body.js・ゲームの設定。重み（ONNX）はページの外から ArrayBuffer で渡す（公開の場所に置かない）
(function (root) {
  const ORT = 'https://cdn.jsdelivr.net/npm/onnxruntime-web@1.31.1/dist/';
  function workerCode() {
    return `importScripts('${ORT}ort.all.min.js');ort.env.wasm.wasmPaths='${ORT}';ort.env.wasm.numThreads=1;
const letterbox=${String(root.letterbox)};const decode=${String(root.decode)};const tagOf=${String(root.tagOf)};const iou=${String(root.iou)};
let sess=null,S=416,full=null,fx=null;const oc=new OffscreenCanvas(S,S),cx=oc.getContext('2d',{willReadFrequently:true});
let running=false;
onmessage=async e=>{const m=e.data;if(m.type==='frame'&&running){m.bm.close();postMessage({type:'skip',f:m.f});return;}if(m.type==='frame')running=true;try{
 if(m.type==='init'){S=m.size||416;oc.width=S;oc.height=S;sess=await ort.InferenceSession.create(new Uint8Array(m.buf),{executionProviders:[m.ep||'webgpu']});postMessage({type:'ready'});return;}
 if(m.type==='frame'){const t0=performance.now(),bm=m.bm,W=bm.width,H=bm.height,lb=letterbox(W,H,S);
  if(!full||full.width!==W||full.height!==H){full=new OffscreenCanvas(W,H);fx=full.getContext('2d',{willReadFrequently:true});}
  fx.drawImage(bm,0,0);const img=fx.getImageData(0,0,W,H);
  cx.fillStyle='rgb(114,114,114)';cx.fillRect(0,0,S,S);cx.drawImage(bm,lb.px,lb.py,lb.nw,lb.nh);bm.close();
  const d=cx.getImageData(0,0,S,S).data,N=S*S,f=new Float32Array(3*N);for(let i=0;i<N;i++){f[i]=d[i*4]/255;f[N+i]=d[i*4+1]/255;f[2*N+i]=d[i*4+2]/255;}
  const t1=performance.now(),out=await sess.run({images:new ort.Tensor('float32',f,[1,3,S,S])}),o=out[sess.outputNames[0]],t2=performance.now();
  const dets=decode(o.data,o.dims[2],lb,m.minConf||0.3,8),tags=dets.map(b=>Array.from(tagOf(img.data,W,H,b)));
  postMessage({type:'res',f:m.f,dets,tags,pre:t1-t0,inf:t2-t1});}
}catch(err){postMessage({type:'err',msg:String(err&&err.message||err)});}finally{if(m.type==='frame')running=false;}};`;
  }
  // body：createBody の返り値（start の前）・buf：重み（ArrayBuffer）・opt：{ every, ep, size, canvas }
  async function attach(body, buf, opt) {
    const o = Object.assign({ every: 3, ep: 'webgpu', size: 416 }, opt || {}), eye = body.eye;
    if (!eye.feed) throw new Error('体の目が合わせた目（eye2.js）になっていない（cfg.makeEye）');
    const cv = typeof body.cfg.canvas === 'string' ? document.querySelector(body.cfg.canvas) : body.cfg.canvas;
    const url = URL.createObjectURL(new Blob([workerCode()], { type: 'text/javascript' })), W = new Worker(url);
    const L = { W, busy: false, busyAt: 0, lost: 0, pause: false, sent: 0, got: 0, skipped: 0, errs: [], pre: [], inf: [], lag: [], every: o.every };
    await new Promise((ok, ng) => { W.onmessage = e => e.data.type === 'ready' ? ok() : ng(new Error(e.data.msg)); W.onerror = e => ng(new Error(e.message)); W.postMessage({ type: 'init', buf: buf.slice(0), ep: o.ep, size: o.size }); });
    W.onmessage = e => { const m = e.data; L.busy = false;
      if (m.type === 'res') { L.got++; L.pre.push(m.pre); L.inf.push(m.inf); L.lag.push(eye.f - m.f); for (const a of [L.pre, L.inf, L.lag]) if (a.length > 300) a.shift(); eye.feed(m.f, m.dets, m.tags.map(t => Float64Array.from(t))); L.lastDets = m.dets; }
      else if (m.type === 'skip') { L.skipW = (L.skipW || 0) + 1; }
      else if (m.type === 'err') { L.errs.push(m.msg); if (L.errs.length > 20) L.errs.shift(); } };
    const step0 = eye.step;
    eye.step = img => { const map = step0(img), f = eye.f;
      if (L.busy && performance.now() - L.busyAt > 3000) { L.busy = false; L.lost++; } // 答えが 3 秒来ない：落ちたとみなして次を送る（Worker の中で 1 つずつしか動かさないので、重なっても skip が返るだけ）
      if (!L.pause && f % o.every === 0) { if (L.busy) L.skipped++; else { L.busy = true; L.busyAt = performance.now(); L.sent++; createImageBitmap(cv).then(bm => W.postMessage({ type: 'frame', bm, f }, [bm])).catch(err => { L.busy = false; L.errs.push(String(err)); }); } }
      return map; };
    const med = a => { const s = a.slice().sort((x, y) => x - y); return s.length ? Math.round(s[s.length >> 1] * 10) / 10 : null; };
    L.stats = () => ({ sent: L.sent, got: L.got, lost: L.lost, skipped: L.skipped, preMs: med(L.pre), infMs: med(L.inf), lagF: med(L.lag), errs: L.errs.slice(-3), people: Object.keys(eye.tr) });
    L.stop = () => { eye.step = step0; W.terminate(); };
    body.link = L; return L;
  }
  root.EYELINK = { attach, workerCode };
})(typeof globalThis !== 'undefined' ? globalThis : this);
