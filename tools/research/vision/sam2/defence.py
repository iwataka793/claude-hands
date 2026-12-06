# 使い方（作業場で）：python defence.py sf2/<録画> <出す所>（tar にして Modal の rec/<録画>_nf.tar へ・prompts.json に <録画>_nf を同じ中身で足して SAM 2 をかける → sam2mask.py が自動でそちらを使う）
# ソ連の面の手前の金網（色 3 つ）を消した写しを作る（SAM 2 に体全体を見せるため。学習の絵は金網のまま）
import sys, os, numpy as np, cv2
from PIL import Image
P = np.array([(49, 66, 82), (82, 103, 119), (115, 140, 156)])
src, dst = sys.argv[1], sys.argv[2]; os.makedirs(dst, exist_ok=True)
for f in sorted(os.listdir(src)):
    if not (f.startswith('f') and f.endswith('.png')): continue
    a = np.asarray(Image.open(f'{src}/{f}').convert('RGB')); m = np.zeros(a.shape[:2], bool)
    for p in P: m |= (np.abs(a.astype(int) - p).sum(2) <= 6)
    m = cv2.dilate(m.astype(np.uint8), np.ones((2, 2), np.uint8))
    Image.fromarray(cv2.inpaint(np.ascontiguousarray(a[..., ::-1]), m, 3, cv2.INPAINT_TELEA)[..., ::-1]).save(f'{dst}/{f}')
