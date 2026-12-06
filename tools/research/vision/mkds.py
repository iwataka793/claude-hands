# 学習の材料（YOLO の形）を作って ds.zip にする（2026-12-01 夕）。Modal の Volume に上げて train_modal.py で学ぶ
# 使い方：python mkds.py <作業場> <出力フォルダ>
#  作業場/sf2/<rec>/f00000.png… と self.json（selflabel.py の正解）・作業場/labels.json（rec5〜9 の前の正解）・作業場/synth（作り物の場面）
#  rec2・rec3 は試験に取っておくので入れない。むずかしいコマは 2 回入れる
import json, os, random, shutil, sys, zipfile
from PIL import Image
W, OUT = sys.argv[1], sys.argv[2]
# --id：枠ごとに「誰か（キャラ名）」の種類を付ける（sf2/<rec>/id.json を使う・作り物の場面は入れない）。種類の順は NAMES
ID = '--id' in sys.argv
# --lab=s2.json（2026-12-05 夜）：--id の正解を、SAM 2 と目を合わせた正解（sam2/sam2label.py）にする。SAM 2 の枠を使ったコマ（目が見落としたコマ）は 2 回入れる
LAB = next((a.split('=', 1)[1] for a in sys.argv if a.startswith('--lab=')), 'id.json')
# --dim=0.15（2026-12-06 朝）：学ぶコマのうちこの割合に、画面全体を暗くした写しも足す（ラウンドの切り替わりの暗転は全体を同じ割合で暗くするだけ
#  ＝赤・緑・青が同じ割合で下がる と rec3・rec12 で確かめた。暗さは明るさ 8〜60%）。暗転の本物のコマは録画に 1 試合 1 回ほどしか無いので
DIM = float(next((a.split('=', 1)[1] for a in sys.argv if a.startswith('--dim=')), 0))
# --fence=0.1（2026-12-06 朝）：学ぶコマのうちこの割合に、ソ連の面の手前の金網（作業場の fence_tile.npy：本物のコマ recx06 から取った 16×16 の模様・色 3 つ）を
#  横の一部（160 ドット以上）に重ねた写しも足す。ソ連の面で金網の後ろにいる人を、学習で金網の後ろにいた春麗・ガイルの名前にしていた（recy08）
FENCE = float(next((a.split('=', 1)[1] for a in sys.argv if a.startswith('--fence=')), 0))
FT = __import__('numpy').load(f'{W}/fence_tile.npy') if FENCE else None
def fence(im):
    import numpy as np
    a = np.asarray(im.convert('RGB')).copy(); h, w = a.shape[:2]; x0 = random.randint(-100, w - 160); x1 = min(w, x0 + random.randint(160, w)); x0 = max(0, x0)
    y0 = random.randint(230, 330); oy, ox = random.randint(0, 15), random.randint(0, 15); P = np.array([(49, 66, 82), (82, 103, 119), (115, 140, 156)], np.uint8)
    yy, xx = np.mgrid[y0:h, x0:x1]; t = FT[(yy + oy) % 16, (xx + ox) % 16]; sub = a[y0:h, x0:x1]; sub[t >= 0] = P[t[t >= 0]]
    a[y0:y0 + 3, x0:x1] = (189, 189, 189); a[y0 + 3:y0 + 5, x0:x1] = (115, 115, 115)  # 上の枠
    return Image.fromarray(a)
NAMES = ['RYU', 'E.HONDA', 'BLANKA', 'GUILE', 'KEN', 'CHUN LI', 'ZANGIEF', 'DHALSIM']
TEST = {'rec2', 'rec3'}
# インドの面（試験の rec2・rec3 と同じ面）で撮れてしまった記録など、学習に入れないもの：作業場の exclude.txt（1 行 1 つ・# のあとは説明）
if os.path.exists(f'{W}/exclude.txt'): TEST |= {l.split('#')[0].strip() for l in open(f'{W}/exclude.txt') if l.split('#')[0].strip()}
random.seed(0); D = os.path.join(OUT, 'ds'); shutil.rmtree(D, ignore_errors=True)
for s in ('train', 'val'):
    os.makedirs(f'{D}/images/{s}'); os.makedirs(f'{D}/labels/{s}')
def put(p, boxes, s, name, cls=None, dim=None, fen=False):
    im = Image.open(p); w, h = im.size
    if fen: fence(im).save(f'{D}/images/{s}/{name}.png')
    elif dim: Image.eval(im.convert('RGB'), lambda v: int(v * dim)).save(f'{D}/images/{s}/{name}.png')
    else: shutil.copy(p, f'{D}/images/{s}/{name}.png')
    with open(f'{D}/labels/{s}/{name}.txt', 'w') as f:
        for bi, (x, y, bw, bh) in enumerate(boxes):
            x0, y0, x1, y1 = max(0, x), max(0, y), min(w, x + bw), min(h, y + bh)
            if x1 - x0 < 4 or y1 - y0 < 4: continue
            f.write(f'{cls[bi] if cls else 0} {(x0+x1)/2/w:.6f} {(y0+y1)/2/h:.6f} {(x1-x0)/w:.6f} {(y1-y0)/h:.6f}\n')
# 正解：self.json があればそれ（新しいやり方）、無ければ labels.json の前の正解
old = json.load(open(f'{W}/labels.json')) if os.path.exists(f'{W}/labels.json') else {}
oldhard = {(r, k) for r, k in old.get('hard', [])}
cnt = {}
for rec in sorted(os.listdir(f'{W}/sf2')):
    if rec in TEST: continue
    sj = f'{W}/sf2/{rec}/self.json'
    if ID:
        ij = f'{W}/sf2/{rec}/{LAB}'
        if not os.path.exists(ij): continue
        J = json.load(open(ij)); n = 0
        for k, v in J.get('frames', {}).items():
            p = f'{W}/sf2/{rec}/f{int(k):05d}.png'
            if not os.path.exists(p): continue
            s = 'val' if random.random() < 0.1 else 'train'
            put(p, [b[:4] for b in v], s, f'sf2-{rec}_{k}', [NAMES.index(b[4]) for b in v]); n += 1
            if s == 'train' and any(len(b) > 5 and b[5] in ('sam', 'dark', 'loose') for b in v): put(p, [b[:4] for b in v], s, f'sf2-{rec}_{k}_b', [NAMES.index(b[4]) for b in v])
            if s == 'train' and DIM and random.random() < DIM: put(p, [b[:4] for b in v], s, f'sf2-{rec}_{k}_d', [NAMES.index(b[4]) for b in v], dim=random.uniform(0.08, 0.6))
            if s == 'train' and FENCE and random.random() < FENCE: put(p, [b[:4] for b in v], s, f'sf2-{rec}_{k}_f', [NAMES.index(b[4]) for b in v], fen=True)
        cnt[rec] = n; continue
    if os.path.exists(sj):
        J = json.load(open(sj)); lab = J['labels']; hard = set(J.get('hard', []))
    elif rec in old:
        lab = old[rec]; hard = {k for r, k in oldhard if r == rec}
    else: continue
    n = 0
    for k, r in lab.items():
        p = f'{W}/sf2/{rec}/f{int(k):05d}.png'
        if not os.path.exists(p): continue
        s = 'val' if random.random() < 0.1 else 'train'; b = [r[nm] for nm in ('me', 'opponent') if nm in r]
        put(p, b, s, f'sf2-{rec}_{k}'); n += 1
        if k in hard and s == 'train': put(p, b, s, f'sf2-{rec}_{k}_b')
    cnt[rec] = n
syn = f'{W}/synth'
if os.path.isdir(syn) and not ID:
    for s in ('train', 'val'):
        for f in os.listdir(f'{syn}/images/{s}'):
            shutil.copy(f'{syn}/images/{s}/{f}', f'{D}/images/{s}/{f}')
            lb = f'{syn}/labels/{s}/' + os.path.splitext(f)[0] + '.txt'
            if os.path.exists(lb): shutil.copy(lb, f'{D}/labels/{s}/')
print('記録ごとのコマ', cnt, '合計', {s: len(os.listdir(f'{D}/images/{s}')) for s in ('train', 'val')}, flush=True)
with zipfile.ZipFile(f'{OUT}/ds.zip', 'w', zipfile.ZIP_STORED) as z:
    for root, _, files in os.walk(D):
        for f in files: z.write(os.path.join(root, f), os.path.relpath(os.path.join(root, f), OUT))
print('ds.zip', os.path.getsize(f'{OUT}/ds.zip') // 2**20, 'MB')
