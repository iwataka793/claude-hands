# 使い方：python build_yolo.py <試し場のフォルダ（arena-L*・atari-*・doom-* が並ぶ）> <出力>。学習は ultralytics の YOLO11n を imgsz 416・20 回（作業場の 2 コアで 40 分）
# 試し場のコマと正解から、YOLO の学習用の形（画像＋1 行 1 枠の txt）を作る。クラスは 1 つ「actor（主な人・物）」
import json, os, random, shutil, sys
from PIL import Image
src, dst = sys.argv[1], sys.argv[2]
random.seed(0); shutil.rmtree(dst, ignore_errors=True)
for s in ('train', 'val'): os.makedirs(f'{dst}/images/{s}'); os.makedirs(f'{dst}/labels/{s}')
n = 0
for ds in sorted(os.listdir(src)):
    t = json.load(open(f'{src}/{ds}/truth.json')); allb = t.get('all')
    for k, b in t['boxes'].items():
        i = int(k)
        if ds.endswith('L3') and i % 2 == 1: continue  # 点滅で消えているコマは入れない
        boxes = allb.get(k, []) if allb else list(b.values())
        im = Image.open(f'{src}/{ds}/f{i:05d}.png'); W, H = im.size
        split = 'val' if random.random() < 0.1 else 'train'
        name = f'{ds}_{i:05d}'; im.save(f'{dst}/images/{split}/{name}.png')
        with open(f'{dst}/labels/{split}/{name}.txt', 'w') as f:
            for x, y, w, h in boxes:
                x0, y0, x1, y1 = max(0, x), max(0, y), min(W, x + w), min(H, y + h)
                if x1 - x0 < 3 or y1 - y0 < 3: continue
                f.write(f'0 {(x0 + x1) / 2 / W:.5f} {(y0 + y1) / 2 / H:.5f} {(x1 - x0) / W:.5f} {(y1 - y0) / H:.5f}\n')
        n += 1
open(f'{dst}/data.yaml', 'w').write(f'path: {dst}\ntrain: images/train\nval: images/val\nnames:\n  0: actor\n')
print(n, 'images')
