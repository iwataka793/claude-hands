# 新しい目（actor3）で記録に正解を付ける（2026-12-01）。3 コマに 1 回
#  やさしいコマ：体力の帯が出ている（試合中）・置物でない確かな枠（0.3 以上）がちょうど 2 つで重ならない
#  むずかしいコマ：確かな枠が 1 つだけのとき、前後 9 コマ以内のやさしいコマから、もう 1 人がいそうな所にある弱い枠（0.05〜0.3）を足す（跳んでいる・変な形の人）
import json, sys, numpy as np, onnxruntime as ort
from PIL import Image
S = ort.InferenceSession(sys.argv[1]); recs = sys.argv[2:]
def prep(im):
    w, h = im.size; s = min(416/w, 416/h); nw, nh = round(w*s), round(h*s); c = Image.new('RGB', (416, 416), (114, 114, 114)); px = (416-nw)//2; py = (416-nh)//2
    c.paste(im.resize((nw, nh), Image.BILINEAR), (px, py)); return np.asarray(c, dtype=np.float32).transpose(2, 0, 1)[None]/255., s, px, py
def iou(a, b):
    ix = max(0, min(a[0]+a[2], b[0]+b[2]) - max(a[0], b[0])); iy = max(0, min(a[1]+a[3], b[1]+b[3]) - max(a[1], b[1])); i = ix*iy
    return i / (a[2]*a[3] + b[2]*b[3] - i + 1e-9)
def nms(c):
    c = sorted(c, key=lambda x: -x[4]); k = []
    for b in c:
        if all(iou(b, q) < 0.5 for q in k): k.append(b)
    return k
def bars(a):
    row = a[74]; L = row[70:230]; R = row[290:440]
    ok = lambda r: (((r[:, 0] > 230) & (r[:, 1] > 200) & (r[:, 2] < 60)) | ((r[:, 0] > 230) & (r[:, 1] < 100) & (r[:, 2] < 40))).mean()
    return ok(L) > 0.3 and ok(R) > 0.3
for rec in recs:
    d = f'sf2/{rec}'; import os; n = len([f for f in os.listdir(d) if f.endswith('.png')])
    F = {}
    for k in range(0, n, 3):
        im = Image.open(f'{d}/f{k:05d}.png').convert('RGB'); a = np.asarray(im)
        if not bars(a.astype(int)): continue
        x, s, px, py = prep(im); o = S.run(None, {'images': x})[0][0]
        idx = np.where(o[4] > 0.05)[0]
        bx = nms([[(o[0, i]-o[2, i]/2-px)/s, (o[1, i]-o[3, i]/2-py)/s, o[2, i]/s, o[3, i]/s, float(o[4, i])] for i in idx])
        F[k] = [b for b in bx if b[3] >= 40]
    # 置物：同じ場所に確かな枠が試合中のコマの 25% 以上で出る
    hi = [b for v in F.values() for b in v if b[4] >= 0.3]; static = []
    for b in hi:
        if any(iou(b, z) > 0.7 for z in static): continue
        cnt = sum(1 for v in F.values() if any(q[4] >= 0.3 and iou(b, q) > 0.7 for q in v))
        if cnt > 0.25 * max(1, len(F)): static.append(b)
    isst = lambda b: any(iou(b, z) > 0.6 for z in static)
    easy = {}
    for k, v in F.items():
        h = [b for b in v if b[4] >= 0.3 and not isst(b)]
        if len(h) == 2 and iou(h[0], h[1]) < 0.3: easy[k] = sorted(h, key=lambda b: b[0])
    hard = {}; ek = sorted(easy)
    for k, v in F.items():
        if k in easy: continue
        h = [b for b in v if b[4] >= 0.3 and not isst(b)]
        if len(h) != 1: continue
        prv = [e for e in ek if 0 < k - e <= 9]; nxt = [e for e in ek if 0 < e - k <= 9]
        if not prv or not nxt: continue
        A, B = easy[prv[-1]], easy[nxt[0]]
        # 見えている 1 人はどちらか（近い方）・もう 1 人の見積もり
        for j in (0, 1):
            other = 1 - j; t = (k - prv[-1]) / (nxt[0] - prv[-1])
            ex = [A[other][i] + t * (B[other][i] - A[other][i]) for i in range(4)]
            mine = [A[j][i] + t * (B[j][i] - A[j][i]) for i in range(4)]
            if iou(h[0], mine) < 0.3: continue
            lo = [b for b in v if 0.05 <= b[4] < 0.3 and not isst(b) and iou(b, h[0]) < 0.3 and abs(b[0]+b[2]/2 - ex[0]-ex[2]/2) < 60 and abs(b[1]+b[3]/2 - ex[1]-ex[3]/2) < 120 and 0.6 < b[3]/max(1, ex[3]) < 1.6]
            if len(lo) == 1: hard[k] = sorted([h[0], lo[0]], key=lambda b: b[0]); break
    out = {str(k): {'me': [round(x) for x in b[0][:4]], 'opponent': [round(x) for x in b[1][:4]]} for k, b in list(easy.items()) + list(hard.items())}
    json.dump({'labels': out, 'hard': [str(k) for k in hard], 'static': [[round(x) for x in z[:4]] for z in static]}, open(f'{d}/self.json', 'w'))
    print(rec, '試合中', len(F), 'やさしい', len(easy), 'むずかしい', len(hard), '置物', len(static), flush=True)
