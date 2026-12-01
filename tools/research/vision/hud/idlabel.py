# 枠ごとに「誰か（キャラ名）」の正解を付ける（2026-12-01 夜）
#  1. 名前の表示を読む（hud/names.py。1P＝左の名前・2P＝右の名前）
#  2. 2 人の色（名札：64 色の割合）を覚える：録画の始め（ラウンドの始め＝1P が左）のはっきり離れた 2 枠から → 自信のあるコマの平均で覚え直す（2 回）
#  3. self.json の正解のコマ（2 人の枠）ごとに、色でどちらが誰かを決める。両方とも「自分の色にはっきり近い」コマだけ使う（迷うコマは使わない＝間違いを覚えさせない）
#  出力：sf2/<rec>/id.json = {"names": [1P, 2P], "frames": {k: [[x,y,w,h,名前], [x,y,w,h,名前]]}, "skipped": n}
import json, os, sys, numpy as np
from PIL import Image
sys.path.insert(0, '/home/claude/work/hud'); import names as NM
os.chdir('/home/claude/work')
def tag(a, b):
    x0, y0 = max(0, int(b[0])), max(0, int(b[1])); x1, y1 = min(a.shape[1], int(b[0] + b[2])), min(a.shape[0], int(b[1] + b[3]))
    p = a[y0:y1, x0:x1].reshape(-1, 3) >> 6; h = np.bincount(p[:, 0] * 16 + p[:, 1] * 4 + p[:, 2], minlength=64).astype(float)
    return h / max(1, h.sum())
td = lambda a, b: np.abs(a - b).sum() / 2
truth = json.load(open('hud/truth.json'))
T = {}
for rec, (l, r) in truth.items():
    im = Image.open(f'sf2/{rec}/f{NM.first_frame(rec):05d}.png')
    T.setdefault(('L', l), NM.mask(im, NM.L)); T.setdefault(('R', r), NM.mask(im, NM.R))
def run(rec, margin=0.08):
    D = json.load(open(f'sf2/{rec}/det_actor5.onnx.json')); ks = sorted(int(k) for k in D)
    reads = [NM.read(rec, T, k) for k in ks[::max(1, len(ks) // 5)][:5]]
    from collections import Counter
    n1 = Counter(x[0][0] for x in reads).most_common(1)[0][0]; n2 = Counter(x[1][0] for x in reads).most_common(1)[0][0]
    L = json.load(open(f'sf2/{rec}/self.json'))['labels']
    if not L: return None, 'labels 無し'
    img = lambda k: np.asarray(Image.open(f'sf2/{rec}/f{int(k):05d}.png').convert('RGB'), dtype=np.int64)
    keys = sorted(L, key=int)
    # 始め：はっきり離れた 2 枠（左＝1P）
    ref = None
    for k in keys[:30]:
        a, b = L[k]['me'], L[k]['opponent']
        if b[0] - (a[0] + a[2]) > 40: A = img(k); ref = [tag(A, a), tag(A, b)]; break
    if ref is None: return None, '始めに離れた 2 人が無い'
    if n1 == n2: return None, '同じキャラ（色違い）'
    for it in range(3):
        out = {}; acc = [[], []]; skip = 0
        for k in keys:
            A = img(k); bs = [L[k]['me'], L[k]['opponent']]; t = [tag(A, b) for b in bs]
            d = [[td(t[i], ref[j]) for j in (0, 1)] for i in (0, 1)]
            s_keep = (d[0][0] + d[1][1]) - (d[0][1] + d[1][0])   # 負なら左の枠が 1P
            if abs(s_keep) < margin: skip += 1; continue
            p1 = 0 if s_keep < 0 else 1
            out[k] = [list(map(round, bs[p1])) + [n1], list(map(round, bs[1 - p1])) + [n2]]
            acc[0].append(t[p1]); acc[1].append(t[1 - p1])
        ref = [np.mean(acc[0], axis=0), np.mean(acc[1], axis=0)]
    sep = td(ref[0], ref[1])
    # 人でない所の枠（正解付けの間違い）を外す：その人の色からの離れが、その人のふつう（中央値）の 2.5 倍以上かつ 0.3 以上
    dist = {k: [td(tag(img(k), out[k][i][:4]), ref[i]) for i in (0, 1)] for k in out}
    med = [float(np.median([v[i] for v in dist.values()])) for i in (0, 1)] if dist else [1, 1]
    odd = [k for k, v in dist.items() if any(v[i] >= 0.3 and v[i] >= 2.5 * med[i] for i in (0, 1))]
    for k in odd: out.pop(k)
    return {'names': [n1, n2], 'frames': out, 'skipped': skip, 'odd': odd, 'sep': round(float(sep), 2), 'ref': [list(map(float, ref[0])), list(map(float, ref[1]))]}, None
if __name__ == '__main__':
    for rec in sys.argv[1:]:
        r, why = run(rec)
        if r is None: print(rec, '使わない：', why); json.dump({'names': [], 'frames': {}, 'why': why}, open(f'sf2/{rec}/id.json', 'w')); continue
        json.dump(r, open(f'sf2/{rec}/id.json', 'w'))
        print(rec, r['names'], '付けた', len(r['frames']), '迷った', r['skipped'], '人でない枠で外した', len(r['odd']), '色の違い', r['sep'], flush=True)
