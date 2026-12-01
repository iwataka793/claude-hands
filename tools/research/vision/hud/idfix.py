# 録画ごとの「始めの左＝1P」が外れていた（録画がラウンドの途中から始まり、2 人が入れ替わっていた：rec11 で見つけた）ときに直す
# キャラごとの色（名札）を全部の録画から平均し、各録画の 2 人の色が「名前どおり」と「逆」のどちらに近いかで向きを決める（くり返して落ち着かせる）
import json, os, numpy as np
os.chdir('/home/claude/work')
td = lambda a, b: np.abs(np.array(a) - np.array(b)).sum() / 2
R = {}
for r in sorted(os.listdir('sf2')):
    p = f'sf2/{r}/id.json'
    if os.path.exists(p):
        J = json.load(open(p))
        if J.get('ref'): R[r] = J
flip = {r: False for r in R}
for it in range(10):
    acc = {}
    for r, J in R.items():
        a, b = J['ref'] if not flip[r] else J['ref'][::-1]
        acc.setdefault(J['names'][0], []).append(a); acc.setdefault(J['names'][1], []).append(b)
    C = {n: np.mean(v, axis=0) for n, v in acc.items()}
    ch = 0
    for r, J in R.items():
        n1, n2 = J['names']; a, b = J['ref']
        keep = td(a, C[n1]) + td(b, C[n2]); swap = td(a, C[n2]) + td(b, C[n1])
        f = swap < keep
        if f != flip[r]: flip[r] = f; ch += 1
    if not ch: break
for r, J in R.items():
    n1, n2 = J['names']; a, b = J['ref']; keep = td(a, C[n1]) + td(b, C[n2]); swap = td(a, C[n2]) + td(b, C[n1])
    mark = '逆にする' if flip[r] else ''
    if flip[r] or abs(keep - swap) < 0.1: print(r, J['names'], '名前どおり', round(keep, 2), '逆', round(swap, 2), mark)
    if flip[r]:
        for k, v in J['frames'].items(): v[0][4], v[1][4] = v[1][4], v[0][4]
        J['ref'] = J['ref'][::-1]; J['flipped'] = True
        json.dump(J, open(f'sf2/{r}/id.json', 'w'))
print('逆にした録画', [r for r in R if flip[r]])
