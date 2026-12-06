# SAM 2 の切り抜き（マスク）から、決め方のそろった枠で正解を作る（2026-12-06 昼）
#  わけ：今までの正解は、目（actor7id）の枠が SAM 2 の枠とよく重なればそれ、外れれば SAM 2 の枠、と 2 通りの決め方が混ざっていた。
#    目の枠と切り抜きの外枠は、よく重なるコマでも平均の重なり 0.72（上下が 1 割ほど短い）。難しい形の SAM 2 の枠を足した目（micro14）は、
#    同じ人に大きい枠と小さい枠を両方出すようになった → 全部のコマを「切り抜きの外枠」1 通りで決める
#  誰か：今までと同じ（今の正解 id.json と重なるコマの多数決。決まらないときはラウンドの始めから追った切れ目だけ 1 番＝1P・2 番＝2P）
#  使わないコマ：切り抜きの面積がその人のふだん（中央値）の 0.3 倍未満か 3 倍より大きい・高さ 40 未満・上の端が体力の帯（y 40）より上・
#    今の正解と食い違う（同じ名前の枠と 0.3 未満しか重ならない）
#  切り抜きの小さなかけら（全体の 2% 未満のかたまり）は外枠に入れない（遠くに飛んだ切れ端で枠が広がらないように）
#  ソ連の面（2026-12-06 昼）：手前の金網の後ろの人は、SAM 2 の切り抜きが頭だけになる。金網の色 3 つの画素を周りの色で埋めた写し（<rec>_nf）を
#    SAM 2 にかけた結果があれば、そちらを使う（学習の絵は金網のまま。枠だけ金網を消した絵で決める）
#  使い方（作業場で）：python sam2mask.py <SAM 2 の結果のフォルダ> <マスクのフォルダ> rec… [--sheet=<フォルダ>] → sf2/<rec>/s2m.json
import json, os, sys, random, statistics
import numpy as np
from scipy import ndimage
from PIL import Image, ImageDraw
args = [a for a in sys.argv[1:] if not a.startswith('--')]; opt = dict(a[2:].split('=', 1) for a in sys.argv[1:] if a.startswith('--') and '=' in a)
SD, MD, recs, W = args[0], args[1], args[2:], '/home/claude/work'
PR = json.load(open(f'{W}/sam2/prompts.json'))
def iou(a, b):
    ix = max(0, min(a[0] + a[2], b[0] + b[2]) - max(a[0], b[0])); iy = max(0, min(a[1] + a[3], b[1] + b[3]) - max(a[1], b[1])); i = ix * iy
    return i / (a[2] * a[3] + b[2] * b[3] - i + 1e-9)
def mbox(packed):
    m = np.unpackbits(packed)[:448 * 512].reshape(448, 512)
    lab, n = ndimage.label(m)
    if n == 0: return None, 0
    sizes = ndimage.sum(m, lab, range(1, n + 1)); keep = np.isin(lab, [i + 1 for i, s in enumerate(sizes) if s >= 0.02 * sizes.sum()])
    ys, xs = np.nonzero(keep)
    return [int(xs.min()), int(ys.min()), int(xs.max() - xs.min() + 1), int(ys.max() - ys.min() + 1)], int(keep.sum())
tot = {}; samples = []
for rec in recs:
    p = f'{SD}/sam2_{rec}.json'; mp = f'{MD}/{rec}.npz'; nf = os.path.exists(f'{SD}/sam2_{rec}_nf.json') and os.path.exists(f'{MD}/{rec}_nf.npz')
    if nf: p = f'{SD}/sam2_{rec}_nf.json'; mp = f'{MD}/{rec}_nf.npz'
    if not (os.path.exists(p) and os.path.exists(mp)): print(rec, 'SAM 2 の結果か切り抜きが無い'); continue
    S = json.load(open(p)); M = np.load(mp); I = json.load(open(f'{W}/sf2/{rec}/id.json')); D = json.load(open(f'{W}/sf2/{rec}/det_actor7id.onnx.json'))
    if not I.get('names'): print(rec, '名前が無い（id.json）'); continue
    cur = {int(k): {b[4]: b[:4] for b in v} for k, v in I['frames'].items()}
    out = {}; st = dict(mask=0, skip_conflict=0, skip_size=0, skip_lost=0, seg_skip=0, seg_round=0)
    for sg in S['segments']:
        fr = {int(k): v for k, v in sg.get('frames', {}).items()}
        if not fr: continue
        votes = {'1': {}, '2': {}}
        for k, v in fr.items():
            if k not in cur: continue
            for o in ('1', '2'):
                if not v.get(o): continue
                for nm, b in cur[k].items():
                    if iou(v[o][:4], b) >= 0.5: votes[o][nm] = votes[o].get(nm, 0) + 1
        m = {}
        for o in ('1', '2'):
            if not votes[o]: continue
            nm, c = max(votes[o].items(), key=lambda x: x[1])
            if c >= 10 and c >= 0.8 * sum(votes[o].values()): m[o] = nm
        if len(m) < 2 or m['1'] == m['2']:
            ps = [q for q in PR.get(rec, {}).get('segments', []) if q['from'] == sg['from']]
            if ps and ps[0].get('roundStart') and ps[0].get('prompt') and len(I['names']) == 2: m = {'1': I['names'][0], '2': I['names'][1]}; st['seg_round'] += 1
        if len(m) < 2 or m['1'] == m['2']: st['seg_skip'] += 1; continue
        ks = [int(k) for k in D if int(k) in fr]
        boxes = {k: {o: (mbox(M[f'{k}_{o}']) if f'{k}_{o}' in M.files else (None, 0)) for o in ('1', '2')} for k in ks}
        med = {o: statistics.median([boxes[k][o][1] for k in ks if boxes[k][o][0]] or [0]) for o in ('1', '2')}
        for k in ks:
            lab = []
            for o in ('1', '2'):
                b, a = boxes[k][o]
                if not b: st['skip_lost'] += 1; lab = None; break
                if not (0.3 * med[o] <= a <= 3 * med[o]) or b[3] < 40 or b[1] < 40: st['skip_size'] += 1; lab = None; break
                c = cur.get(k, {}).get(m[o])
                if c and iou(c, b) < 0.3: st['skip_conflict'] += 1; lab = None; break
                lab.append(b + [m[o], 'mask'])
            if lab:
                out[str(k)] = lab; st['mask'] += 2
                if opt.get('sheet') and random.random() < 0.02: samples.append((rec, k, lab))
    json.dump({'names': I['names'], 'frames': out}, open(f'{W}/sf2/{rec}/s2m.json', 'w'))
    print(rec, '（金網を消した絵）' if nf else '', f'正解のコマ {len(out)}', st, flush=True)
    for a, b in st.items(): tot[a] = tot.get(a, 0) + b
    tot['frames'] = tot.get('frames', 0) + len(out)
print('合計', tot)
if opt.get('sheet') and samples:
    random.seed(0); samples = random.sample(samples, min(16, len(samples))); w, h = 512, 448; o = Image.new('RGB', (w * 4, h * 4))
    for i, (rec, k, lab) in enumerate(samples):
        im = Image.open(f'{W}/sf2/{rec}/f{k:05d}.png').convert('RGB'); d = ImageDraw.Draw(im)
        for b in lab: d.rectangle([b[0], b[1], b[0] + b[2], b[1] + b[3]], outline=(0, 255, 255), width=3); d.text((b[0] + 3, b[1] + 3), b[4], fill=(255, 255, 255))
        d.text((4, h - 14), f'{rec} {k}', fill=(255, 255, 255)); o.paste(im, ((i % 4) * w, (i // 4) * h))
    os.makedirs(opt['sheet'], exist_ok=True); o.resize((w * 2, h * 2)).save(f"{opt['sheet']}/s2m.png")
