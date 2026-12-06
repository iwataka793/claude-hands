// ゲームの上で目（micro16_rgba など・RGBA 448×512 をそのまま入れる形）を毎コマ動かす（2026-12-06）
// 目は Worker の中の CPU（onnxruntime-web の wasm・1 本ずつ）で動かす。GPU はゲームの絵だけに使う
//   わけ：Worker の WebGPU 3 つだと GPU を 30〜85% 使い、GPU が遅くなると 1 回 300 ミリ秒・答え 9 回/秒まで落ちた（LOG 12-06 夜）
// 使い方：ゲームのタブで window.EYEBUF（目の onnx の中身・送り役のページから postMessage でもらう）を用意してから
//   const E = await EYEC.start({ n: 4 })  … n 個の Worker に順番に 1 コマずつ渡す（空いている Worker が無いコマは飛ばして数える）
//   E.sec（1 秒ごと：[ゲームのコマ, 答え, 飛ばしたコマ, 1 回のミリ秒の中央, 遅れのコマの中央]）・E.last（最新の答え：f・枠 [x,y,w,h,確かさ,名前の番号]）
//   E.names（1 秒ごとの名前の並び）・E.stop()
(function (root) {
  const NAMES = ['RYU', 'E.HONDA', 'BLANKA', 'GUILE', 'KEN', 'CHUN LI', 'ZANGIEF', 'DHALSIM'];
  const CDN = 'https://cdn.jsdelivr.net/npm/onnxruntime-web@1.31.1/dist/';
  // Worker：目を動かして、答え [1,12,256] を枠にする（後片付けは detrun.py の nms と同じ：重なり 0.5・同じ名前の入れ子 0.7 は大きいほう）
  const WSRC = `
let s;
const iou=(a,b)=>{const ix=Math.max(0,Math.min(a[0]+a[2],b[0]+b[2])-Math.max(a[0],b[0])),iy=Math.max(0,Math.min(a[1]+a[3],b[1]+b[3])-Math.max(a[1],b[1])),i=ix*iy;return i/(a[2]*a[3]+b[2]*b[3]-i+1e-9)};
const inside=(a,b)=>{const ix=Math.max(0,Math.min(a[0]+a[2],b[0]+b[2])-Math.max(a[0],b[0])),iy=Math.max(0,Math.min(a[1]+a[3],b[1]+b[3])-Math.max(a[1],b[1]));return ix*iy/Math.max(1e-9,Math.min(a[2]*a[3],b[2]*b[3]))};
function decode(d,N,minConf){const c=[];
 for(let i=0;i<N;i++){let bc=-1,bs=0;for(let k=0;k<8;k++){const v=d[(4+k)*N+i];if(v>bs){bs=v;bc=k}}
  if(bs>minConf){const w=d[2*N+i]*2,h=d[3*N+i]*2,x=d[i]*2-w/2,y=(d[N+i]-16)*2-h/2;if(h>=20)c.push([x,y,w,h,bs,bc])}}
 c.sort((a,b)=>b[4]-a[4]);const k=[];for(const b of c)if(k.every(q=>iou(b,q)<0.5))k.push(b);
 const out=[];for(const b of k){const j=out.findIndex(q=>q[5]===b[5]&&inside(q,b)>0.7);
  if(j>=0){const q=out[j],big=q[2]*q[3]>=b[2]*b[3]?q:b;out[j]=big.slice(0,4).concat([Math.max(q[4],b[4]),big[5]]);continue}out.push(b)}
 return out}
onmessage=async e=>{const m=e.data;
 if(m.init){importScripts('${CDN}ort.wasm.min.js');ort.env.wasm.wasmPaths='${CDN}';ort.env.wasm.numThreads=1;
  try{s=await ort.InferenceSession.create(new Uint8Array(m.buf),{executionProviders:['wasm']});postMessage({ok:1})}catch(err){postMessage({err:String(err)})}return}
 const t0=performance.now();const r=await s.run({rgba:new ort.Tensor('uint8',new Uint8Array(m.px),[448,512,4])});const ms=performance.now()-t0;
 const o=r.output0;postMessage({f:m.f,ms,boxes:decode(o.data,o.dims[2],m.minConf||0.3),raw:m.raw?Array.from(o.data):null})}`;

  async function start(opt) {
    opt = opt || {};
    const n = opt.n || 4, minConf = opt.minConf || 0.3;
    const buf = opt.buf || root.EYEBUF;
    if (!buf) throw new Error('EYEBUF が無い（送り役のページから目をもらう）');
    const canvas = opt.canvas || document.querySelector('canvas');
    const url = URL.createObjectURL(new Blob([WSRC], { type: 'text/javascript' }));
    const W = [];
    for (let i = 0; i < n; i++) {
      const w = new Worker(url);
      const ok = await new Promise(r => { w.onmessage = e => r(e.data); w.postMessage({ init: 1, buf: buf.slice(0) }); });
      if (!ok.ok) { W.forEach(x => x.terminate()); w.terminate(); throw new Error('目を読めない：' + ok.err); }
      W.push({ w, busy: false });
    }
    const g = document.createElement('canvas'); g.width = 512; g.height = 448;
    const ctx = g.getContext('2d', { willReadFrequently: true });
    const E = { on: true, f: 0, last: null, sec: [], names: [], errs: [], W };
    let cur = { frames: 0, ans: 0, skip: 0, ms: [], lag: [], nm: {} }, tSec = performance.now();
    const med = a => a.length ? Math.round(a.slice().sort((x, y) => x - y)[a.length >> 1]) : 0;
    W.forEach(o => {
      o.w.onmessage = e => {
        o.busy = false; const m = e.data;
        if (m.err) { E.errs.push(m.err); return; }
        cur.ans++; cur.ms.push(m.ms); cur.lag.push(E.f - m.f);
        E.last = { f: m.f, boxes: m.boxes };
        const nm = m.boxes.filter(b => b[4] >= 0.3).map(b => b[5]).sort().join(',');
        cur.nm[nm] = (cur.nm[nm] || 0) + 1;
        if (opt.onAnswer) opt.onAnswer(m);
      };
    });
    function tick() {
      if (!E.on) return;
      E.f++; cur.frames++;
      const o = W.find(x => !x.busy);
      if (o) {
        ctx.drawImage(canvas, 0, 0, 512, 448);
        const px = ctx.getImageData(0, 0, 512, 448).data;
        o.busy = true; o.w.postMessage({ f: E.f, px: px.buffer, minConf }, [px.buffer]);
      } else cur.skip++;
      const now = performance.now();
      if (now - tSec >= 1000) {
        E.sec.push([cur.frames, cur.ans, cur.skip, med(cur.ms), med(cur.lag)]);
        const top = Object.entries(cur.nm).sort((a, b) => b[1] - a[1])[0];
        E.names.push(top ? top[0] : '');
        if (E.sec.length > 3600) { E.sec.shift(); E.names.shift(); }
        cur = { frames: 0, ans: 0, skip: 0, ms: [], lag: [], nm: {} }; tSec = now;
      }
      requestAnimationFrame(tick);
    }
    E.stop = () => { E.on = false; W.forEach(o => o.w.terminate()); };
    E.NAMES = NAMES;
    requestAnimationFrame(tick);
    return E;
  }
  root.EYEC = { start, NAMES };
})(typeof window !== 'undefined' ? window : globalThis);
