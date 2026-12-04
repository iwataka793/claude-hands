# SAM 2 の正解と、今の正解（selflabel＋idlabel＋idfix → sf2/<rec>/id.json）を、コマごとに比べる（2026-12-04）
# 使い方（作業場で）：python compare.py <sam2_の結果のフォルダ> rec11 recv04 recv14 recv12 [--sheet=/tmp/cmp]
# 分け方（今の正解があるコマ＝3 コマに 1 回）：
#   一致：1P どうし・2P どうしの枠がどちらも重なる（IoU 0.5 以上）
#   名前の入れ替わり：今の 1P が SAM 2 の 2P に、今の 2P が SAM 2 の 1P に重なる
#   片方が違う：1 人は一致、もう 1 人の枠がどちらの SAM 2 の枠ともほぼ重ならない（観客など人でない物を今の正解が人とした／SAM 2 が外れた。見本で決める）
#   SAM 2 が見失い：SAM 2 の切り抜きが空
# 今の正解が無いコマ（試合中・3 コマに 1 回）：SAM 2 が 2 人とも出したコマを「今は使えていないコマ」として数え、空中（床の線より上）かどうかで分ける
import json, os, sys, random
from PIL import Image, ImageDraw
args = [a for a in sys.argv[1:] if not a.startswith('--')]; opt = dict(a[2:].split('=', 1) for a in sys.argv[1:] if a.startswith('--'))
SD, recs = args[0], args[1:]
W = '/home/claude/work'
def iou(a, b):
    ix = max(0, min(a[0] + a[2], b[0] + b[2]) - max(a[0], b[0])); iy = max(0, min(a[1] + a[3], b[1] + b[3]) - max(a[1], b[1])); i = ix * iy
    return i / (a[2] * a[3] + b[2] * b[3] - i + 1e-9)
rows = []; samples = {}
for rec in recs:
    S = json.load(open(f'{SD}/sam2_{rec}.json')); I = json.load(open(f'{W}/sf2/{rec}/id.json'))
    D = json.load(open(f'{W}/sf2/{rec}/det_actor5.onnx.json'))
    sam = {}
    for sg in S['segments']:
        for k, v in sg.get('frames', {}).items(): sam[int(k)] = v
    cur = {int(k): v for k, v in I.get('frames', {}).items()}
    n1 = I['names'][0] if I.get('names') else 'P1'
    bots = sorted(b[1] + b[3] for v in cur.values() for b in v); floor = bots[int(len(bots) * 0.9)] if bots else 400
    c = {'一致': 0, '名前の入れ替わり': 0, '片方が違う': 0, 'SAM2 が見失い': 0, '両方とも違う': 0}
    extra = {'今は使えていない・空中': 0, '今は使えていない・床': 0}
    for k in sorted(int(x) for x in D):   # 試合中の 3 コマに 1 回
        s = sam.get(k)
        if s is None: continue
        s1, s2 = s.get('1'), s.get('2')
        if k not in cur:
            if s1 and s2: extra['今は使えていない・空中' if min(s1[1] + s1[3], s2[1] + s2[3]) < floor - 30 else '今は使えていない・床'] += 1
            continue
        a, b = cur[k]; c1, c2 = (a, b) if a[4] == n1 else (b, a)   # 今の 1P・2P（名前で）
        if not s1 or not s2: cat = 'SAM2 が見失い'
        else:
            m11, m22, m12, m21 = iou(c1, s1), iou(c2, s2), iou(c1, s2), iou(c2, s1)
            if m11 >= 0.5 and m22 >= 0.5: cat = '一致'
            elif m12 >= 0.5 and m21 >= 0.5: cat = '名前の入れ替わり'
            elif (m11 >= 0.5) != (m22 >= 0.5): cat = '片方が違う'
            else: cat = '両方とも違う'
        c[cat] += 1
        if cat != '一致': samples.setdefault(cat, []).append((rec, k, c1, c2, s1, s2))
        else: samples.setdefault('一致（無作為の確かめ）', []).append((rec, k, c1, c2, s1, s2))
    tot = sum(c.values()); pct = lambda x: round(100 * x / max(1, tot))
    sec = sum(sg.get('sec', 0) for sg in S['segments']); nf = sum(sg.get('n', 0) for sg in S['segments'])
    print(f'{rec}（{"・".join(I.get("names", []))}）今の正解のあるコマ {tot}：' + '・'.join(f'{k} {v}（{pct(v)}%）' for k, v in c.items())
          + f'／今は使えていないが SAM 2 は 2 人とも出したコマ：空中 {extra["今は使えていない・空中"]}・床 {extra["今は使えていない・床"]}'
          + f'／SAM 2 の時間 {round(sec)} 秒・{nf} コマ（{S.get("model")}）')
    rows.append((rec, c, extra, sec, nf))
if 'sheet' in opt:   # 食い違いの見本（種類ごとに 8 枚まで）：今の正解＝太い線（1P 緑・2P 赤紫）、SAM 2＝細い線（1P 水色・2P 黄）
    os.makedirs(opt['sheet'], exist_ok=True); random.seed(0)
    for cat, L in samples.items():
        pick = random.sample(L, min(8, len(L))); sh = Image.new('RGB', (1024, 224 * ((len(pick) + 3) // 4)))
        for i, (rec, k, c1, c2, s1, s2) in enumerate(pick):
            im = Image.open(f'{W}/sf2/{rec}/f{k:05d}.png').convert('RGB'); d = ImageDraw.Draw(im)
            for b, col, w in ((c1, (0, 255, 0), 5), (c2, (255, 0, 255), 5), (s1, (0, 255, 255), 2), (s2, (255, 255, 0), 2)):
                if b: d.rectangle([b[0], b[1], b[0] + b[2], b[1] + b[3]], outline=col, width=w)
            d.text((4, 430), f'{rec} {k}', fill=(255, 255, 255)); sh.paste(im.resize((256, 224)), ((i % 4) * 256, (i // 4) * 224))
        sh.save(f'{opt["sheet"]}/{cat}.png')
    print('見本：', opt['sheet'], sorted(samples))
