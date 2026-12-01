# 試験：rec2・rec3（学習に使わない）の正解の枠で「見つけた割合」と「余計な枠」を測る（Kaggle の train.py の recall と同じ数え方・確かさ 0.3）
import json, sys, numpy as np, onnxruntime as ort
from PIL import Image
L = json.load(open('labels.json'))['test']
def prep(im):
    w, h = im.size; s = min(416/w, 416/h); nw, nh = round(w*s), round(h*s); c = Image.new('RGB', (416, 416), (114, 114, 114)); px = (416-nw)//2; py = (416-nh)//2
    c.paste(im.resize((nw, nh), Image.BILINEAR), (px, py)); return np.asarray(c, dtype=np.float32).transpose(2, 0, 1)[None]/255., s, px, py
def iou(a, b):
    ix = max(0, min(a[0]+a[2], b[0]+b[2]) - max(a[0], b[0])); iy = max(0, min(a[1]+a[3], b[1]+b[3]) - max(a[1], b[1])); i = ix*iy
    return i / (a[2]*a[3] + b[2]*b[3] - i + 1e-9)
def nms(c):
    c = sorted(c, key=lambda x: -x[4]); k = []
    for b in c:
        if all(iou(b, q) < 0.7 for q in k): k.append(b)
    return k
for mp in sys.argv[1:]:
    S = ort.InferenceSession(mp); out = []
    for rec in ('rec2', 'rec3'):
        t = L[rec]['boxes']; hit = n = extra = 0
        for k, bb in t.items():
            if not bb: continue
            im = Image.open(f'sf2/{rec}/f{int(k):05d}.png').convert('RGB'); x, s, px, py = prep(im); o = S.run(None, {'images': x})[0][0]
            idx = np.where(o[4] > 0.3)[0]
            det = nms([[(o[0, i]-o[2, i]/2-px)/s, (o[1, i]-o[3, i]/2-py)/s, o[2, i]/s, o[3, i]/s, float(o[4, i])] for i in idx])
            gts = list(bb.values())
            for g in gts: n += 1; hit += any(iou(g, q) > 0.5 for q in det)
            extra += sum(1 for q in det if all(iou(g, q) < 0.3 for g in gts))
        out.append(f'{rec} 見つけた {round(100*hit/max(n,1))}（{n} 枠）余計な枠 {extra}')
    print(mp, '・'.join(out), flush=True)
