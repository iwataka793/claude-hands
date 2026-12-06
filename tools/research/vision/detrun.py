# 目（ONNX）を録画にかけて答えを det_<目>.json にとっておく（2026-12-05）。selflabel.py の答え作りと同じ決まり：
#  3 コマに 1 回・体力の帯が見えるコマだけ・目の入力の大きさ（416・256 など）に縮めて灰色で埋める・確信 0.05 以上・重なり 0.5 で 1 つに・高さ 40 以上
#  種類が 2 つ以上の目（「誰か」まで答える actor7id など）は、枠ごとに [x, y, w, h, 確信, 種類の番号] にする（種類をまたいで 1 つにまとめる）
#  使い方（作業場で）：python detrun.py <目.onnx> sf2/rec2 sf2/recv12 …   （もう答えがある録画は飛ばす。--force で作り直す）
import json, os, sys, time, numpy as np, onnxruntime as ort
from PIL import Image
args = [a for a in sys.argv[1:] if not a.startswith('--')]; force = '--force' in sys.argv
# --all（2026-12-06 朝）：体力の帯が見えないコマ（ラウンドの切り替わりの暗転など）にもかける → det_all_<目>.json。ゲームを動かしながらの目は帯に関係なく毎回かけるので、その形で試すため
ALL = '--all' in sys.argv
so = ort.SessionOptions(); so.intra_op_num_threads = os.cpu_count() or 2
S = ort.InferenceSession(args[0], so); NAME = os.path.basename(args[0])
# 準備を中に入れた目（rgbaeye.py・入力 rgba）：コマの RGBA をそのまま渡す（縮め方は PIL の BILINEAR と同じ・埋めは上下 16）
RGBA = S.get_inputs()[0].name == 'rgba'; Z = 256 if RGBA else S.get_inputs()[0].shape[2]  # 入力の大きさ（416・256 など）
def prep(im):
    w, h = im.size; s = min(Z/w, Z/h); nw, nh = round(w*s), round(h*s); c = Image.new('RGB', (Z, Z), (114, 114, 114)); px = (Z-nw)//2; py = (Z-nh)//2
    c.paste(im.resize((nw, nh), Image.BILINEAR), (px, py)); return np.asarray(c, dtype=np.float32).transpose(2, 0, 1)[None]/255., s, px, py
def iou(a, b):
    ix = max(0, min(a[0]+a[2], b[0]+b[2]) - max(a[0], b[0])); iy = max(0, min(a[1]+a[3], b[1]+b[3]) - max(a[1], b[1])); i = ix*iy
    return i / (a[2]*a[3] + b[2]*b[3] - i + 1e-9)
def inside(a, b):  # 小さいほうの枠のうち、もう一方に入っている割合
    ix = max(0, min(a[0] + a[2], b[0] + b[2]) - max(a[0], b[0])); iy = max(0, min(a[1] + a[3], b[1] + b[3]) - max(a[1], b[1]))
    return ix * iy / max(1e-9, min(a[2] * a[3], b[2] * b[3]))
def nms(c):
    c = sorted(c, key=lambda x: -x[4]); k = []
    for b in c:
        if all(iou(b, q) < 0.5 for q in k): k.append(b)
    # 同じ名前の枠の入れ子は 1 つにする（2026-12-06：micro16 がザンギエフの回る技で「体全体」と「足だけ」の 2 つを出した。
    #  正解の枠は足だけになっていないと確かめた（高さがふだんの 6 割未満の正解 16 枚は全部、倒れ・しゃがみ・跳びの正しい枠）。
    #  小さいほうの 7 割以上がもう一方に入っていたら、大きい枠を残す（確かさは高いほう）。名前の無い目（種類が 1 つ）は今までどおり
    out = []
    for b in k:
        if len(b) > 5:
            j = next((i for i, q in enumerate(out) if len(q) > 5 and q[5] == b[5] and inside(q, b) > 0.7), None)
            if j is not None:
                q = out[j]; big = q if q[2] * q[3] >= b[2] * b[3] else b; out[j] = big[:4] + [max(q[4], b[4])] + big[5:]; continue
        out.append(b)
    return out
def bars(a):
    row = a[74]; L = row[70:230]; R = row[290:440]
    ok = lambda r: (((r[:, 0] > 230) & (r[:, 1] > 200) & (r[:, 2] < 60)) | ((r[:, 0] > 230) & (r[:, 1] < 100) & (r[:, 2] < 40))).mean()
    return ok(L) > 0.3 and ok(R) > 0.3
for d in args[1:]:
    cpath = f'{d}/det_{"all_" if ALL else ""}{NAME}.json'
    if os.path.exists(cpath) and not force: print(d, 'もうある'); continue
    n = len([f for f in os.listdir(d) if f.endswith('.png')]); F = {}; t0 = time.time(); runs = 0
    for k in range(0, n, 3):
        im = Image.open(f'{d}/f{k:05d}.png').convert('RGB'); a = np.asarray(im)
        if not ALL and not bars(a.astype(int)): continue
        if RGBA: o = S.run(None, {'rgba': np.asarray(im.convert('RGBA'))})[0][0]; s, px, py = 0.5, 0, (Z - im.size[1] // 2) // 2
        else: x, s, px, py = prep(im); o = S.run(None, {'images': x})[0][0]
        runs += 1
        nc = o.shape[0] - 4; cl = o[4:].argmax(0) if nc > 1 else np.zeros(o.shape[1], int); cf = o[4:].max(0)
        idx = np.where(cf > 0.05)[0]
        bx = nms([[(o[0, i]-o[2, i]/2-px)/s, (o[1, i]-o[3, i]/2-py)/s, o[2, i]/s, o[3, i]/s, float(cf[i])] + ([int(cl[i])] if nc > 1 else []) for i in idx])
        F[k] = [[round(float(v), 4) if j < 5 else int(v) for j, v in enumerate(b)] for b in bx if b[3] >= 40]
    json.dump(F, open(cpath, 'w'))
    print(d, f'コマ {n}・目にかけた {runs}・{round(time.time()-t0)} 秒', flush=True)
