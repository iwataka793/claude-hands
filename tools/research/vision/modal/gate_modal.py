# Modal の受付口（2026-12-06）：作業場（クラウド）から PC なしで Modal を使うための、ふつうの HTTPS の入口
#  なぜ要る：作業場の外への出口は gRPC を通さないので、Modal の道具（CLI・SDK）は作業場から動かない。ふつうの HTTPS は通る
#  守り：Modal の「Proxy tokens」（Modal-Key・Modal-Secret の見出し）が無い頼みは、Modal が受付口に届く前に断る（requires_proxy_auth）
#  できること：Volume（hands-data）のファイルを置く・取る・一覧／置いておいた関数（学習・SAM 2・書き出し）を呼びっぱなしで始める・様子を見る
#  置く（PC で 1 回）：python -m modal deploy gate_modal.py   → 住所は https://iwataka793--hands-gate-web.us-east.modal.run
#  使い方（作業場）：python gate.py ls / put / get / spawn / call（gate.py を見る）
import modal

app = modal.App("hands-gate")
image = modal.Image.debian_slim(python_version="3.11").pip_install("fastapi[standard]")
vol = modal.Volume.from_name("hands-data")
# 呼んでよい関数（置いておいた App と関数の名前）。ここに無いものは呼ばない
ALLOWED = {"hands-eye-train/train", "hands-sam2/track", "hands-eye-export/export", "hands-eye-export/arch_export"}

@app.function(image=image, volumes={"/data": vol}, timeout=900, cpu=1, memory=2048)
@modal.concurrent(max_inputs=8)
@modal.asgi_app(requires_proxy_auth=True)
def web():
    import os, json
    from fastapi import FastAPI, Request, HTTPException, Response
    api = FastAPI()

    def safe(p: str) -> str:
        p = os.path.normpath('/data/' + p.lstrip('/'))
        if not p.startswith('/data'): raise HTTPException(400, '置き場の外')
        return p

    @api.get('/ls')
    def ls(path: str = '/'):
        vol.reload(); p = safe(path)
        if not os.path.exists(p): raise HTTPException(404, '無い')
        if os.path.isfile(p): return [{'name': os.path.basename(p), 'size': os.path.getsize(p)}]
        return [{'name': n + ('/' if os.path.isdir(os.path.join(p, n)) else ''), 'size': os.path.getsize(os.path.join(p, n))} for n in sorted(os.listdir(p))]

    @api.put('/file')
    async def put(path: str, request: Request, offset: int = 0, final: bool = True):
        # 大きいファイルは offset を付けて分けて送る（最後の 1 つだけ final=true で Volume に書き込みを確定）
        p = safe(path); os.makedirs(os.path.dirname(p), exist_ok=True)
        body = await request.body()
        with open(p, 'r+b' if offset and os.path.exists(p) else 'wb') as f:
            f.seek(offset); f.write(body)
        if final: vol.commit()
        return {'path': path, 'wrote': len(body), 'size': os.path.getsize(p)}

    @api.get('/file')
    def get(path: str, offset: int = 0, length: int = 50 * 2**20):
        vol.reload(); p = safe(path)
        if not os.path.isfile(p): raise HTTPException(404, '無い')
        with open(p, 'rb') as f: f.seek(offset); b = f.read(length)
        return Response(b, media_type='application/octet-stream', headers={'X-Size': str(os.path.getsize(p))})

    @api.post('/spawn')
    async def spawn(request: Request):
        j = await request.json(); key = j['app'] + '/' + j['fn']
        if key not in ALLOWED: raise HTTPException(403, '呼んでよい関数ではない：' + key)
        c = modal.Function.from_name(j['app'], j['fn']).spawn(*j.get('args', []), **j.get('kwargs', {}))
        return {'call': c.object_id}

    @api.get('/call')
    def call(id: str):
        c = modal.FunctionCall.from_id(id)
        try: r = c.get(timeout=0)
        except TimeoutError: return {'state': '動いている'}
        except Exception as e: return {'state': '失敗', 'error': f'{type(e).__name__}: {str(e)[:500]}'}
        s = json.dumps(r, default=lambda o: f'<{type(o).__name__} {len(o) if hasattr(o, "__len__") else ""}>')
        return {'state': '終わった', 'result': s[:2000]}

    return api
