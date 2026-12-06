# SAM 2 と目の良いところを合わせた正解を作る（2026-12-05 夜・カオル「それぞれのメリットをあわせましょう」）
#  誰か・いるかどうか：SAM 2（最初の 1 回の枠から最後まで追う。名前の入れ替わりが 0・空中も追える）
#  枠の大きさ：目（actor7id）の枠。SAM 2 の切り抜きは伸びた手足・電気・相手まで広がって大きくなることがあるので、
#    SAM 2 の枠とよく重なる（0.5 以上）目の枠があればそれを使う。無いとき（空中など目が見落としたコマ）は SAM 2 の枠を、
#    切り抜きが枠を十分に埋めていて（35% 以上）、大きさがその人のふだんの大きさから外れていないときだけ使う
#  名前：SAM 2 の 1・2 番を、今の正解（id.json：名前の表示＋色の名札）と重なるコマの多数決でキャラ名に結ぶ（切れ目ごと）
#  今の正解と食い違う（同じ名前の枠が 0.3 未満しか重ならない）コマは、どちらが正しいか決められないので使わない
#  --cls（2026-12-06 朝）：SAM 2 が見失った・切り抜きが体の一部だけ（ブランカの電気・回る技・転がりなど）で使えないコマも、
#    目（actor7id）にその人の名前の枠がちょうど 1 つ（確信 0.5 以上・高さ 40 以上・もう 1 人の枠と 0.5 未満の重なり）あれば、それを使う（元＝'cls'）。
#    SAM 2 の枠（体の一部）の半分以上が目の枠に入っていれば確信 0.5 以上、そうでない（SAM 2 が見失った・別の物を追っている）ときは確信 0.7 以上
#    今まで正解から落ちていた難しい形のコマを学ぶため（落ちていたコマで、目が人を見落とし・別の名前にしていた）
#  名前を今の正解で結べない切れ目（2026-12-06 昼）：ラウンドの始め（2 人とも体力が満タン）から追った切れ目は、ゲームの決まりで
#    1 番（左）＝1P・2 番（右）＝2P なので、名前の表示（id.json の names）で結ぶ（prep.py の roundStart。空軍基地の面など、今の正解が付かない面のため）
#  --loose（2026-12-06 昼）：SAM 2 の枠を使う決まりをゆるめる（埋まり 0.12 以上・ふだんの大きさの 0.4〜3 倍・上の端が体力の帯より下（y 40 以上））。
#    落としていたコマ 16 枚を目で見たら、伸ばした手足（ダルシムの蹴り・埋まり 0.17）・宙返り・転がり・まっすぐ立った形など、正しい枠が多かった
#  使い方（作業場で）：python sam2label.py <sam2 の結果のフォルダ> rec… [--sheet=<フォルダ>]  → sf2/<rec>/s2.json（frames：{コマ: [[x,y,w,h,名前,元], …]}）
import json, os, sys, random, statistics
from PIL import Image, ImageDraw
args = [a for a in sys.argv[1:] if not a.startswith('--')]; opt = dict(a[2:].split('=', 1) for a in sys.argv[1:] if a.startswith('--') and '=' in a)
SD, recs, W = args[0], args[1:], '/home/claude/work'; CLS = '--cls' in sys.argv; LOOSE = '--loose' in sys.argv
NAMES = ['RYU', 'E.HONDA', 'BLANKA', 'GUILE', 'KEN', 'CHUN LI', 'ZANGIEF', 'DHALSIM']
def iou(a, b):
    ix = max(0, min(a[0] + a[2], b[0] + b[2]) - max(a[0], b[0])); iy = max(0, min(a[1] + a[3], b[1] + b[3]) - max(a[1], b[1])); i = ix * iy
    return i / (a[2] * a[3] + b[2] * b[3] - i + 1e-9)
def inside(a, b):  # a（SAM 2 の切り抜きの枠）のうち b（目の枠）に入っている割合
    ix = max(0, min(a[0] + a[2], b[0] + b[2]) - max(a[0], b[0])); iy = max(0, min(a[1] + a[3], b[1] + b[3]) - max(a[1], b[1])); return ix * iy / max(1, a[2] * a[3])
PR = json.load(open(f'{W}/sam2/prompts.json')) if os.path.exists(f'{W}/sam2/prompts.json') else {}
tot = {}; samples = []
for rec in recs:
    S = json.load(open(f'{SD}/sam2_{rec}.json')); I = json.load(open(f'{W}/sf2/{rec}/id.json')); D = json.load(open(f'{W}/sf2/{rec}/det_actor7id.onnx.json'))
    if not I.get('names'): print(rec, '名前が無い（id.json）'); continue
    cur = {int(k): {b[4]: b[:4] for b in v} for k, v in I['frames'].items()}
    out = {}; st = dict(det=0, sam=0, cls=0, loose=0, skip_conflict=0, skip_box=0, skip_lost=0, seg_skip=0)
    for sg in S['segments']:
        fr = {int(k): v for k, v in sg.get('frames', {}).items()}
        if not fr: continue
        # 1. SAM 2 の 1・2 番をキャラ名に結ぶ（今の正解と重なるコマの多数決）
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
            if ps and ps[0].get('roundStart') and ps[0].get('prompt') and len(I['names']) == 2: m = {'1': I['names'][0], '2': I['names'][1]}; st['seg_round'] = st.get('seg_round', 0) + 1
        if len(m) < 2 or m['1'] == m['2']: st['seg_skip'] += 1; print(rec, '切れ目', sg['from'], '名前を結べない', votes); continue
        # その人のふだんの大きさ（目の枠と合ったコマの中央値）
        size = {o: [] for o in ('1', '2')}
        for k, v in fr.items():
            if str(k) not in D: continue
            for o in ('1', '2'):
                if v.get(o):
                    best = max(D[str(k)], key=lambda b: iou(b, v[o][:4]), default=None)
                    if best and iou(best, v[o][:4]) >= 0.5: size[o].append(best[2] * best[3])
        med = {o: statistics.median(size[o]) if size[o] else None for o in size}
        # 2. コマごとに枠を決める（目の答えのあるコマ＝3 コマに 1 回・試合中）
        for ks in D:
            k = int(ks)
            if k not in fr: continue
            v = fr[k]; dets = [b for b in D[ks] if b[4] >= 0.3]; lab = []
            for o in ('1', '2'):
                sb = v.get(o)
                one = [b for b in dets if b[5] == NAMES.index(m[o]) and b[4] >= (0.5 if sb and inside(sb, b) >= 0.5 else 0.7) and b[3] >= 40] if CLS else []
                one = [round(x) for x in one[0][:4]] if len(one) == 1 and all(iou(one[0], q[:4]) < 0.5 for q in lab) else None
                if not sb and one: box, src = one, 'cls'
                elif not sb: st['skip_lost'] += 1; lab = None; break
                else: best = max(dets, key=lambda b: iou(b, sb[:4]), default=None)
                if not sb: pass
                elif best and iou(best, sb[:4]) >= 0.5: box, src = [round(x) for x in best[:4]], 'det'
                else:
                    fill = sb[4] / max(1, sb[2] * sb[3]); ar = sb[2] * sb[3]
                    if fill >= 0.35 and sb[3] >= 40 and med[o] and 0.4 * med[o] <= ar <= 1.8 * med[o]: box, src = sb[:4], 'sam'
                    elif LOOSE and fill >= 0.12 and sb[3] >= 40 and sb[1] >= 40 and med[o] and 0.4 * med[o] <= ar <= 3 * med[o]: box, src = sb[:4], 'loose'
                    elif one: box, src = one, 'cls'
                    else: st['skip_box'] += 1; lab = None; break
                c = cur.get(k, {}).get(m[o])
                if c and iou(c, box) < 0.3: st['skip_conflict'] += 1; lab = None; break
                lab.append(box + [m[o], src])
            if lab:
                out[ks] = lab
                for b in lab: st[b[5]] += 1
                if opt.get('sheet') and (any(b[5] == 'loose' for b in lab) and random.random() < 0.05 if LOOSE else random.random() < 0.02 if not CLS else any(b[5] == 'cls' for b in lab) and random.random() < 0.05): samples.append((rec, k, lab, cur.get(k, {})))
    json.dump({'names': I['names'], 'frames': out}, open(f'{W}/sf2/{rec}/s2.json', 'w'))
    n_old = len(I['frames']); print(rec, f'正解のコマ {len(out)}（今の正解 {n_old}）', st, flush=True)
    for a, b in st.items(): tot[a] = tot.get(a, 0) + b
    tot['frames'] = tot.get('frames', 0) + len(out); tot['old'] = tot.get('old', 0) + n_old
print('合計', tot)
if opt.get('sheet') and samples:  # 見本：目の枠＝緑・SAM 2 の枠＝黄・今の正解＝細い紫
    random.seed(0); samples = random.sample(samples, min(16, len(samples))); w, h = 512, 448; o = Image.new('RGB', (w * 4, h * 4))
    for i, (rec, k, lab, c) in enumerate(samples):
        im = Image.open(f'{W}/sf2/{rec}/f{k:05d}.png').convert('RGB'); d = ImageDraw.Draw(im)
        for b in c.values(): d.rectangle([b[0], b[1], b[0] + b[2], b[1] + b[3]], outline=(255, 0, 255), width=1)
        for b in lab: d.rectangle([b[0], b[1], b[0] + b[2], b[1] + b[3]], outline={'det': (0, 255, 0), 'sam': (255, 255, 0), 'cls': (0, 200, 255), 'loose': (255, 0, 255)}[b[5]], width=3); d.text((b[0] + 3, b[1] + 3), b[4], fill=(255, 255, 255))
        d.text((4, h - 14), f'{rec} {k}', fill=(255, 255, 255)); o.paste(im, ((i % 4) * w, (i // 4) * h))
    os.makedirs(opt['sheet'], exist_ok=True); o.resize((w * 2, h * 2)).save(f"{opt['sheet']}/s2.png")
