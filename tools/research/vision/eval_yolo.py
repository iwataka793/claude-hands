# 使い方：MODEL=<重み> python eval_yolo.py <試しのコマのフォルダ> [imgsz]
# 借りた目（YOLO11n・COCO で鍛え済み）が、試しのコマで人（物）を見つけられるかを測る。名前（どっちが自分か）は見ない＝見つける力だけ
import sys, json, os, time
from ultralytics import YOLO
d, imgsz = sys.argv[1], int(sys.argv[2]) if len(sys.argv) > 2 else 640
m = YOLO(os.environ.get('MODEL', '/home/claude/work/yolo11n.pt'))
t = json.load(open(os.path.join(d, 'truth.json')))
fr = sorted(int(k) for k in t['boxes'] if int(k) > t['brief']['at'])
res = {'person': [0, 0, 0], 'any': [0, 0, 0]}  # 見つけた・正解の数・余計な枠
ms = []
for i in fr:
    p = os.path.join(d, f'f{i:05d}.png')
    t0 = time.time(); r = m.predict(p, imgsz=imgsz, conf=0.25, verbose=False)[0]; ms.append((time.time() - t0) * 1000)
    det = [(b.xyxy[0].tolist(), int(b.cls[0])) for b in r.boxes]
    gts = [g for g in t['boxes'][str(i)].values()]
    for kind in res:
        ds = [x for x, c in det if kind == 'any' or c == 0]
        used = set()
        for g in gts:
            res[kind][1] += 1
            for j, (x0, y0, x1, y1) in enumerate(ds):
                cx, cy = (x0 + x1) / 2, (y0 + y1) / 2
                if g[0] - 8 <= cx <= g[0] + g[2] + 8 and g[1] - 8 <= cy <= g[1] + g[3] + 8 and j not in used: used.add(j); res[kind][0] += 1; break
        res[kind][2] += len(ds) - len(used)
ms.sort()
pt = lambda a: round(a[0] / a[1] * 100) if a[1] else None
print(f"{os.path.basename(d)}  人として見つけた {pt(res['person'])} 点（余計な枠 {res['person'][2]}）・何かとして見つけた {pt(res['any'])} 点（余計 {res['any'][2]}）・{len(fr)} コマ・1 コマ {round(ms[len(ms)//2])} ミリ秒（中央）")
