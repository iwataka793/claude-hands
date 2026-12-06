# 「誰か」まで答える目の数え（2026-12-06 朝）：detrun.py の答え（det_<目>.json）から、録画ごとに
#  2 人ちょうど：確信 0.3 以上の枠がちょうど 2 つで、その名前がその録画の 2 人（stages.json の names）に 1 つずつ合っているコマの割合
#  余計な名前の枠：2 人のどちらでもない名前の枠（確信 0.3 以上）が 1 つでもあるコマの割合
#  使い方（作業場で）：python idcount.py det_micro9id.onnx.json rec2 rec3 recv12 …
import json, sys
W = '/home/claude/work'; NAMES = ['RYU', 'E.HONDA', 'BLANKA', 'GUILE', 'KEN', 'CHUN LI', 'ZANGIEF', 'DHALSIM']
DET, recs = sys.argv[1], sys.argv[2:]; ST = json.load(open(f'{W}/stages.json'))
tot = [0, 0, 0]
for rec in recs:
    D = json.load(open(f'{W}/sf2/{rec}/{DET}')); pair = sorted(ST['names'][rec]); ok = extra = 0
    for k, v in D.items():
        b = [NAMES[x[5]] for x in v if x[4] >= 0.3]
        if len(b) == 2 and sorted(b) == pair: ok += 1
        if any(n not in pair for n in b): extra += 1
    n = len(D); tot = [tot[0] + ok, tot[1] + extra, tot[2] + n]
    print(rec, ST['stage'][rec], '/'.join(pair), f'コマ {n}・2 人ちょうど {round(100 * ok / n)}%・余計な名前の枠 {round(100 * extra / n)}%')
print('合計', f'コマ {tot[2]}・2 人ちょうど {round(100 * tot[0] / tot[2])}%・余計な名前の枠 {round(100 * tot[1] / tot[2])}%')
