# 使い方：MODEL=<鍛え直した重み> EVERY=<何コマに 1 回見るか> python neweye.py <試しのコマのフォルダ>（ultralytics・pillow・numpy。重みと試しのコマは公開 repo に入れない）
# 新しい目の試作 v0（作業場の Python）：借りて鍛え直した目（検出）＋追う＋名札（色は名前を決めるだけ）＋確かさを少しずつためる
# EVERY=k：検出を k コマに 1 回だけ使い、その間は前の動きで位置をのばす（ちゃんと見る目は数コマに 1 回の形を試す）
# 採点は hard_test.js と同じ決まり（真ん中が正解の枠＋8 ピクセルに入れば当たり・自信あり＝確かさ 0.8 以上の外れ）
import sys, os, json, time
import numpy as np
from PIL import Image
from ultralytics import YOLO
d = sys.argv[1]; EVERY = int(os.environ.get('EVERY', '1'))
m = YOLO(os.environ.get('MODEL', '/home/claude/work/runs/actor/weights/best.pt'))
t = json.load(open(os.path.join(d, 'truth.json'))); B = t['brief']['at']
files = sorted(f for f in os.listdir(d) if f.startswith('f') and f.endswith('.png'))
def tag(im, b):  # 名札：枠の中の色の割合（粗く 4 段×3 色＝64 色）
    x, y, w, h = [int(v) for v in b]; a = np.asarray(im)[max(0, y):y + h, max(0, x):x + w, :3] // 64
    k = (a[..., 0] * 16 + a[..., 1] * 4 + a[..., 2]).ravel(); hst = np.bincount(k, minlength=64).astype(float); return hst / (hst.sum() or 1)
def iou(a, b):
    ix = max(0, min(a[0] + a[2], b[0] + b[2]) - max(a[0], b[0])); iy = max(0, min(a[1] + a[3], b[1] + b[3]) - max(a[1], b[1])); i = ix * iy
    return i / (a[2] * a[3] + b[2] * b[3] - i + 1e-9)
tr = {}; sc = {n: dict(hit=0, none=0, miss=0, sure=0, n=0, abs=0, ghost=0) for n in ('me', 'opponent')}; ms = []
for idx, fn in enumerate(files):
    im = Image.open(os.path.join(d, fn)).convert('RGB')
    det = []
    if idx % EVERY == 0 or idx == B:
        t0 = time.time(); r = m.predict(im, imgsz=416, conf=0.3, verbose=False)[0]; ms.append((time.time() - t0) * 1000)
        det = [[x0, y0, x1 - x0, y1 - y0] for x0, y0, x1, y1 in (b.xyxy[0].tolist() for b in r.boxes)]
    if idx == B:  # 最初の説明：名前と枠だけ教わる
        for n, g in t['boxes'][str(B)].items():
            best = max(det, key=lambda q: iou(q, g), default=None); b0 = best if best and iou(best, g) > 0.3 else g
            tr[n] = dict(b=list(b0), v=[0, 0], conf=1.0, tag=tag(im, b0))
        continue
    if not tr: continue
    for n, s in tr.items(): s['b'][0] += s['v'][0]; s['b'][1] += s['v'][1]  # 前の動きでのばす
    if det:
        cand = []
        for n, s in tr.items():
            for j, q in enumerate(det):
                cx, cy = s['b'][0] + s['b'][2] / 2, s['b'][1] + s['b'][3] / 2; qx, qy = q[0] + q[2] / 2, q[1] + q[3] / 2
                px = np.hypot(cx - qx, cy - qy); W0 = max(s['b'][2], 40)
                if px > 0.6 * W0 + 12 * EVERY * (1 + (1 - s['conf'])): continue  # 人は瞬間移動しない（見失っている間だけ少し広げる）
                dist = px / W0
                col = 0.5 * np.abs(tag(im, q) - s['tag']).sum()  # 0（同じ色）〜1（違う色）
                cand.append((dist + 2.0 * col, n, j))  # 名札（色）は「どっちが誰か」を決めるのに強く効かせる
        cand.sort(); usedN, usedJ = set(), set()
        for c, n, j in cand:
            if n in usedN or j in usedJ: continue
            usedN.add(n); usedJ.add(j); s = tr[n]; q = det[j]
            s['v'] = [0.6 * s['v'][0] + 0.4 * (q[0] - (s['b'][0] - s['v'][0])) / EVERY, 0.6 * s['v'][1] + 0.4 * (q[1] - (s['b'][1] - s['v'][1])) / EVERY]
            s['b'] = list(q); s['conf'] = min(1.0, s['conf'] + 0.25); s['tag'] = s['tag'] if any(k != n and iou(q, o['b']) > 0.1 for k, o in tr.items()) else 0.9 * s['tag'] + 0.1 * tag(im, q)  # 重なっている枠では名札を覚え直さない
        for n, s in tr.items():  # 見失っている物は、名札が合う枠を画面のどこからでも拾い直す（ゲームの仕切り直しで人が飛ぶ・カメラが大きく回る）
            if n in usedN or s['conf'] >= 0.5: continue
            cs = sorted((0.5 * np.abs(tag(im, q) - s['tag']).sum(), j) for j, q in enumerate(det) if j not in usedJ); best = cs[0] if cs else None
            # 名札が合う物が 1 つだけのときに限る（同じ見た目の物・置物があるときは拾わない）
            # ほかの物の名札にも同じくらい合うなら拾わない（2 人が同じ見た目）
            other = min((0.5 * np.abs(tag(im, det[best[1]]) - o['tag']).sum() for k, o in tr.items() if k != n), default=9) if best else 9
            if best and best[0] < 0.35 and (len(cs) == 1 or cs[1][0] - best[0] > 0.15) and other - best[0] > 0.1: usedN.add(n); usedJ.add(best[1]); s['b'] = list(det[best[1]]); s['v'] = [0, 0]; s['conf'] = 0.6
        for n, s in tr.items():
            if n in usedN: continue
            over = any(iou(s['b'], q) > 0.2 for q in det)  # 重なっている（2 人が 1 つの枠になった・手前に何かある）：消えたのではない
            s['conf'] *= 0.97 if over else 0.7; s['v'] = [s['v'][0] * 0.8, s['v'][1] * 0.8]  # 見つからない：確かさを少しずつ下げる
    gt = t['boxes'].get(str(idx))
    if gt is None: continue
    for n, s in tr.items():
        st = sc[n]; g = gt.get(n); vis = s['conf'] >= 0.5
        if g is None:
            if gt: st['abs'] += 1; st['ghost'] += int(vis)
            continue
        st['n'] += 1
        if not vis: st['none'] += 1; continue
        cx, cy = s['b'][0] + s['b'][2] / 2, s['b'][1] + s['b'][3] / 2
        if g[0] - 8 <= cx <= g[0] + g[2] + 8 and g[1] - 8 <= cy <= g[1] + g[3] + 8: st['hit'] += 1
        else: st['miss'] += 1; st['sure'] += int(s['conf'] >= 0.8)
pt = lambda s: round(s['hit'] / s['n'] * 100) if s['n'] else None
ms.sort(); md = round(ms[len(ms) // 2]) if ms else 0
f = lambda s: f"当たり {s['hit']}・見えない {s['none']}・外れ {s['miss']}（自信あり {s['sure']}）／{s['n']}" + (f"・幻 {s['ghost']}／{s['abs']}" if s['abs'] else '')
print(f"{os.path.basename(d)}（{EVERY} コマに 1 回見る）自分 {pt(sc['me'])} 点・相手 {pt(sc['opponent'])} 点・見る時間 {md} ミリ秒\n  自分：{f(sc['me'])}\n  相手：{f(sc['opponent'])}")
