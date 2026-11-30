# 使い方：python agree.py <記録の番号…>（sf2/rec<n>/pseudo.json と鍛えた目の枠が合うコマだけ agree.json に残す。作業場で使う）
# 今の目（色）の枠と、鍛え直した目（形）の枠が両方とも合うコマだけを、本物の背景で鍛える材料にする（別々のやり方が同じ所を指したら、たぶん正しい）
import json, sys, os
from ultralytics import YOLO
m = YOLO('runs/actor/weights/best.pt')
def iou(a, b):
    ix = max(0, min(a[0]+a[2], b[0]+b[2]) - max(a[0], b[0])); iy = max(0, min(a[1]+a[3], b[1]+b[3]) - max(a[1], b[1])); i = ix*iy
    return i / (a[2]*a[3] + b[2]*b[3] - i + 1e-9)
for n in sys.argv[1:]:
    d = f'sf2/rec{n}'; p = json.load(open(f'{d}/pseudo.json')); ok = {}
    for k, r in p.items():
        if 'me' not in r or 'opponent' not in r: continue
        det = [[x0, y0, x1-x0, y1-y0] for x0, y0, x1, y1 in m.predict(f'{d}/f{int(k):05d}.png', imgsz=416, conf=0.25, verbose=False)[0].boxes.xyxy.tolist()]
        good = all(r[nm][4] >= 80 and any(iou(r[nm][:4], q) > 0.5 for q in det) for nm in ('me', 'opponent'))
        if good and iou(r['me'][:4], r['opponent'][:4]) < 0.3: ok[k] = {nm: r[nm][:4] for nm in ('me', 'opponent')}
    json.dump(ok, open(f'{d}/agree.json', 'w')); print(d, len(p), '→ 合ったコマ', len(ok))
