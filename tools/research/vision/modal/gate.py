# 作業場から Modal の受付口（gate_modal.py）を使う（2026-12-06）。鍵は ~/.hands-gate（1 行目 Modal-Key・2 行目 Modal-Secret）
#  python gate.py ls [場所]
#  python gate.py put <作業場のファイル> <Volume の場所>      （50 MB ずつ送って、最後に大きさを照らし合わせる）
#  python gate.py get <Volume の場所> <作業場のファイル>
#  python gate.py spawn <App> <関数> '<JSON の引数の並び>'     例：spawn hands-eye-train train '[40,"runs/micro8id/micro8id.pt","micro9id","RYU,…","ds9/ds.zip","",256]'
#  python gate.py call <呼び出しの番号>
import json, os, sys, hashlib, urllib.request, urllib.parse
URL = os.environ.get('HANDS_GATE', 'https://iwataka793--hands-gate-web.us-east.modal.run')
K = open(os.path.expanduser('~/.hands-gate')).read().split()
H = {'Modal-Key': K[0], 'Modal-Secret': K[1]}
CH = 50 * 2**20
def req(method, path, q=None, data=None, ctype=None, timeout=600):
    u = URL + path + ('?' + urllib.parse.urlencode(q) if q else '')
    h = dict(H); h.update({'Content-Type': ctype} if ctype else {})
    r = urllib.request.urlopen(urllib.request.Request(u, data=data, method=method, headers=h), timeout=timeout)
    return r.read(), r.headers
def main(a):
    if a[0] == 'ls': print(json.dumps(json.loads(req('GET', '/ls', {'path': a[1] if len(a) > 1 else '/'})[0]), ensure_ascii=False, indent=0))
    elif a[0] == 'put':
        src, dst = a[1], a[2]; n = os.path.getsize(src); off = 0; md = hashlib.md5()
        with open(src, 'rb') as f:
            while True:
                b = f.read(CH); md.update(b); fin = off + len(b) >= n
                r = json.loads(req('PUT', '/file', {'path': dst, 'offset': off, 'final': 'true' if fin else 'false'}, b, 'application/octet-stream')[0]); off += len(b)
                print(f'\r送った {off // 2**20}/{n // 2**20} MB', end='', flush=True)
                if fin: break
        print(); assert r['size'] == n, ('大きさが合わない', r, n); print('合った', n, md.hexdigest())
    elif a[0] == 'get':
        src, dst = a[1], a[2]; off = 0; md = hashlib.md5()
        with open(dst, 'wb') as f:
            while True:
                b, h = req('GET', '/file', {'path': src, 'offset': off, 'length': CH}); f.write(b); md.update(b); off += len(b); n = int(h['X-Size'])
                if off >= n or not b: break
        assert off == n, ('大きさが合わない', off, n); print('受け取った', n, md.hexdigest())
    elif a[0] == 'spawn': print(req('POST', '/spawn', data=json.dumps({'app': a[1], 'fn': a[2], 'args': json.loads(a[3]) if len(a) > 3 else []}).encode(), ctype='application/json')[0].decode())
    elif a[0] == 'call': print(req('GET', '/call', {'id': a[1]})[0].decode())
if __name__ == '__main__': main(sys.argv[1:])
