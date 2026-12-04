# SAM 2 の試しの下ごしらえ（2026-12-04）：録画を「試合中の切れ目（ラウンド）」に分け、各ラウンドの始めに 1P・2P の枠を 1 回だけ決める
# 名前の決め方：ラウンドの始め（2 人とも体力が満タン）は、ゲームの決まりで必ず 1P が左・2P が右。ここだけを名前の拠り所にする（色の推理は使わない）
#   録画がラウンドの途中から始まった切れ目（体力が満タンでない）は、名前が分からないので「名前なし」として印を付ける（rec11 の 1 つ目がこれ）
# 枠：作業場にとってある目の答え（det_actor5.onnx.json・3 コマに 1 回）から、離れて並ぶ背の高い 2 枠
# 使い方（作業場の sf2 の上で）：python prep.py recv04 recv14 rec11 recv12 → sam2/prompts.json
import json, os, sys, numpy as np
from PIL import Image
W = sys.argv[1] if os.path.isdir(sys.argv[1]) else '/home/claude/work'
recs = [a for a in sys.argv[1:] if not os.path.isdir(a)]
def life(a):   # 左右の体力の帯の黄色の割合（74 行目）
    row = a[74]; ok = lambda r: ((r[:, 0] > 230) & (r[:, 1] > 200) & (r[:, 2] < 60)).mean()
    return ok(row[70:230]), ok(row[290:440])
out = {}
for rec in recs:
    d = f'{W}/sf2/{rec}'; D = {int(k): v for k, v in json.load(open(f'{d}/det_actor5.onnx.json')).items()}
    n = len([f for f in os.listdir(d) if f.startswith('f') and f.endswith('.png')])
    ks = sorted(D); segs = []; cur = [ks[0]]
    for k in ks[1:]:
        if k - cur[-1] > 6: segs.append(cur); cur = [k]
        else: cur.append(k)
    segs.append(cur)
    S = []
    for sg in segs:
        if len(sg) < 10: continue   # 短すぎる切れ目（KO の画面の一瞬など）は使わない
        a0 = np.asarray(Image.open(f'{d}/f{sg[0]:05d}.png').convert('RGB')).astype(int); l, r = life(a0)
        start = l > 0.95 and r > 0.95
        p = None
        for k in sg[:20]:
            bs = sorted([b for b in D[k] if b[4] >= 0.5 and b[3] >= 80 and b[2] >= 28], key=lambda b: b[0])
            if len(bs) == 2 and bs[1][0] - (bs[0][0] + bs[0][2]) > 30: p = (k, bs); break
        S.append({'from': sg[0], 'to': min(n - 1, sg[-1] + 2), 'roundStart': bool(start), 'life': [round(l, 2), round(r, 2)],
                  'prompt': None if p is None else {'k': p[0], 'p1': [round(x) for x in p[1][0][:4]], 'p2': [round(x) for x in p[1][1][:4]]}})
    out[rec] = {'frames': n, 'segments': S}
    print(rec, 'コマ', n, '切れ目', len(S), '名前が分かる切れ目', sum(1 for s in S if s['roundStart'] and s['prompt']),
          [(s['from'], s['to'], 'R' if s['roundStart'] else '途中', 'P' if s['prompt'] else '-') for s in S])
os.makedirs(f'{W}/sam2', exist_ok=True); json.dump(out, open(f'{W}/sam2/prompts.json', 'w'), indent=1)
