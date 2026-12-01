# 画面の上の名前の表示（BLANKA・CHUN LI など）を読む。AI は使わず、決まった場所の文字の形を見本と比べる
# 見本：カオルと決めた試し用に、Claude が見本シートを目で読んだ表（作業場の hud/truth.json）から、名前ごとに 1 つずつ形を取る
import json, os, sys, numpy as np
from PIL import Image
Y0, Y1 = 92, 108
L = (56, 176); R = (320, 456)
def mask(im, box):
    a = np.asarray(im.convert('RGB').crop((box[0], Y0, box[1], Y1)), dtype=int)
    r, g, b = a[..., 0], a[..., 1], a[..., 2]
    return ((r > 200) & (g > 110) & (b < 90)).astype(np.float32)   # 文字の橙〜黄色
def score(m, t):
    # 横に少しずらして一番合う所（文字の左右の位置は名前ごとに違う）
    best = -1
    for dx in range(-6, 7):
        mm = np.roll(m, dx, axis=1); a = mm - mm.mean(); b = t - t.mean()
        s = (a * b).sum() / (np.sqrt((a * a).sum() * (b * b).sum()) + 1e-9); best = max(best, s)
    return best
def first_frame(rec):
    D = json.load(open(f'sf2/{rec}/det_actor5.onnx.json')); return min(int(k) for k in D)
def read(rec, T, k=None):
    im = Image.open(f'sf2/{rec}/f{(k if k is not None else first_frame(rec)):05d}.png')
    out = []
    for side, box in (('L', L), ('R', R)):
        m = mask(im, box); sc = sorted(((score(m, t), n) for (s, n), t in T.items() if s == side), reverse=True)
        out.append((sc[0][1], round(sc[0][0], 2), round(sc[0][0] - sc[1][0], 2)))
    return out
if __name__ == '__main__':
    os.chdir('/home/claude/work')
    truth = json.load(open('hud/truth.json'))
    # 見本：名前・左右ごとに最初に出てきた録画から
    T = {}
    for rec, (l, r) in truth.items():
        im = Image.open(f'sf2/{rec}/f{first_frame(rec):05d}.png')
        if ('L', l) not in T: T[('L', l)] = mask(im, L)
        if ('R', r) not in T: T[('R', r)] = mask(im, R)
    print('見本', len(T), sorted(T))
    ok = bad = 0
    for rec, (l, r) in truth.items():
        # 録画の真ん中のコマで読む（見本と違うコマ・背景）
        D = json.load(open(f'sf2/{rec}/det_actor5.onnx.json')); ks = sorted(int(k) for k in D); k = ks[len(ks) // 2]
        got = read(rec, T, k)
        g = (got[0][0], got[1][0]) == (l, r); ok += g; bad += not g
        if not g or min(got[0][2], got[1][2]) < 0.1: print(rec, '正解', l, r, '読んだ', got)
    print('合った', ok, '違った', bad)
