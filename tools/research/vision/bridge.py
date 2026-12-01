# 跳んでいる所の正解を足す：合ったコマ（agree）の間（30 コマ以内）で、色の目の枠（確か 80 以上）が滑らかにつながり、
# 新しい目の弱い答え（確か 0.05 以上）とも重なる（IoU>0.3）コマを足す。2 人とも決まったコマだけ使う
import json, sys, numpy as np
from ultralytics import YOLO
m = YOLO('runs/actor2/weights/best.pt')
def iou(a, b):
    ix = max(0, min(a[0]+a[2], b[0]+b[2]) - max(a[0], b[0])); iy = max(0, min(a[1]+a[3], b[1]+b[3]) - max(a[1], b[1])); i = ix*iy
    return i / (a[2]*a[3] + b[2]*b[3] - i + 1e-9)
ctr = lambda b: (b[0]+b[2]/2, b[1]+b[3]/2)
for n in sys.argv[1:]:
    d = f'sf2/rec{n}'; p = json.load(open(f'{d}/pseudo.json')); a = json.load(open(f'{d}/agree.json'))
    ak = sorted(int(k) for k in a); add = {}; air = 0
    for i0, i1 in zip(ak, ak[1:]):
        if i1 - i0 > 30 or i1 - i0 <= 3: continue
        for k in range(i0 + 3, i1, 3):
            r = p.get(str(k))
            if not r or 'me' not in r or 'opponent' not in r: continue
            ok = True; out = {}
            for nm in ('me', 'opponent'):
                b = r[nm]
                if b[4] < 80: ok = False; break
                # 両端の合ったコマの間をまっすぐ結んだ所から大きく外れない（色の目が別の物に飛んでいない）
                t = (k - i0) / (i1 - i0); c0, c1 = ctr(a[str(i0)][nm]), ctr(a[str(i1)][nm]); c = ctr(b)
                ex, ey = c0[0] + t*(c1[0]-c0[0]), c0[1] + t*(c1[1]-c0[1])
                if abs(c[0]-ex) > 60 or abs(c[1]-ey) > 120: ok = False; break
                out[nm] = b[:4]
            if not ok or iou(out['me'], out['opponent']) > 0.3: continue
            det = [[x0, y0, x1-x0, y1-y0] for x0, y0, x1, y1 in m.predict(f'{d}/f{k:05d}.png', imgsz=416, conf=0.05, verbose=False)[0].boxes.xyxy.tolist()]
            if all(any(iou(out[nm], q) > 0.3 for q in det) for nm in ('me', 'opponent')):
                add[str(k)] = out
                if any(out[nm][1] + out[nm][3] < 389 - 30 for nm in out): air += 1
    json.dump(add, open(f'{d}/bridge.json', 'w')); print(d, '合ったコマ', len(a), '→ 足したコマ', len(add), '（うち空中', air, '）', flush=True)
