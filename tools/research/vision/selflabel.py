# 新しい目で記録に正解を付ける（2026-12-01）。3 コマに 1 回。使い方：python selflabel.py actor5.onnx recv05 …（作業場の sf2/<rec> で。目の答えは det_<目>.json にとっておく）
#  2 人を追う：床に足がある 2 枠から始めて前後に追う。空中のコマは床に戻ったら正解にする。絵が動かない枠（観客）に乗り移ったら消す
#  観客の多い面は 2 人とも床にいるコマだけ・背景に人の大きさの人がいる面（ガイルの面）は使わない。むずかしいコマ：確かな枠が 1 つのとき弱い枠を足す
import json, sys, numpy as np, onnxruntime as ort
from PIL import Image
S = ort.InferenceSession(sys.argv[1]); recs = sys.argv[2:]
def prep(im):
    w, h = im.size; s = min(416/w, 416/h); nw, nh = round(w*s), round(h*s); c = Image.new('RGB', (416, 416), (114, 114, 114)); px = (416-nw)//2; py = (416-nh)//2
    c.paste(im.resize((nw, nh), Image.BILINEAR), (px, py)); return np.asarray(c, dtype=np.float32).transpose(2, 0, 1)[None]/255., s, px, py
def iou(a, b):
    ix = max(0, min(a[0]+a[2], b[0]+b[2]) - max(a[0], b[0])); iy = max(0, min(a[1]+a[3], b[1]+b[3]) - max(a[1], b[1])); i = ix*iy
    return i / (a[2]*a[3] + b[2]*b[3] - i + 1e-9)
def inside(a, b):
    ix = max(0, min(a[0]+a[2], b[0]+b[2]) - max(a[0], b[0])); iy = max(0, min(a[1]+a[3], b[1]+b[3]) - max(a[1], b[1]))
    return ix*iy / (min(a[2]*a[3], b[2]*b[3]) + 1e-9)
def nms(c):
    c = sorted(c, key=lambda x: -x[4]); k = []
    for b in c:
        if all(iou(b, q) < 0.5 for q in k): k.append(b)
    return k
def bars(a):
    row = a[74]; L = row[70:230]; R = row[290:440]
    ok = lambda r: (((r[:, 0] > 230) & (r[:, 1] > 200) & (r[:, 2] < 60)) | ((r[:, 0] > 230) & (r[:, 1] < 100) & (r[:, 2] < 40))).mean()
    return ok(L) > 0.3 and ok(R) > 0.3
for rec in recs:
    d = f'sf2/{rec}'; import os; n = len([f for f in os.listdir(d) if f.endswith('.png')])
    F = {}; cpath = f'{d}/det_' + os.path.basename(sys.argv[1]) + '.json'
    if os.path.exists(cpath): F = {int(k): v for k, v in json.load(open(cpath)).items()}
    for k in (range(0, n, 3) if not F else []):
        im = Image.open(f'{d}/f{k:05d}.png').convert('RGB'); a = np.asarray(im)
        if not bars(a.astype(int)): continue
        x, s, px, py = prep(im); o = S.run(None, {'images': x})[0][0]
        idx = np.where(o[4] > 0.05)[0]
        bx = nms([[(o[0, i]-o[2, i]/2-px)/s, (o[1, i]-o[3, i]/2-py)/s, o[2, i]/s, o[3, i]/s, float(o[4, i])] for i in idx])
        F[k] = [[float(x) for x in b] for b in bx if b[3] >= 40]
    if not os.path.exists(cpath): json.dump(F, open(cpath, 'w'))
    # 置物：同じ場所に確かな枠が試合中のコマの 25% 以上で出る
    hi = [b for v in F.values() for b in v if b[4] >= 0.3]; static = []
    for b in hi:
        if any(iou(b, z) > 0.7 for z in static): continue
        cnt = sum(1 for v in F.values() if any(q[4] >= 0.3 and iou(b, q) > 0.7 for q in v))
        if cnt > 0.25 * max(1, len(F)): static.append(b)
    isst = lambda b: any(iou(b, z) > 0.6 for z in static)
    # 2 人を追う（2026-12-01 夕・2 回目）：観客などに出た確かな枠を人にしない
    #  床に足がある確かな枠がちょうど 2 つのコマから 2 人を始め、次のコマでは「動きを足した見込みの枠」と
    #  よく重なる枠（0.25 以上）だけを同じ人にする。4 回続けて見失ったらその人は消え、床の枠から始め直す。
    #  2 人とも見つかったコマだけ正解にする。ほかの確かな枠（観客など）は「人ではない」として学ぶ
    # 画面の端に出る細い枠（幅 28 点より細い）は人として使わない（目のくせ。v13 の右端など）
    cf = {k: [b for b in v if b[4] >= 0.3 and not isst(b) and b[2] >= 28] for k, v in F.items()}
    bots = sorted(b[1]+b[3] for v in cf.values() for b in v); floor = bots[int(len(bots)*0.9)] if bots else 0
    # 床の線：下の端がいちばん多く集まる所（6 点ごとに数える）。そこから 8 点上までを「床に足がある」とする（背景の人の足は少し上にある）
    import collections
    hb = collections.Counter(int((b[1]+b[3])//6*6) for v in cf.values() for b in v if b[1]+b[3] >= 300)
    if hb: floor = hb.most_common(1)[0][0]
    grd = lambda b: b[1]+b[3] >= floor-8
    # 動きの点（2026-12-01 夕・3 回目）：枠の中の絵が 6 コマ後・12 コマ後にずらしても合うか。
    #  背景の人（観客・兵士）はほとんど変わらない（点が小さい）。戦っている人は形が変わる（点が大きい）
    G = {}
    def gray(k):
        if k not in G:
            p = f'{d}/f{k:05d}.png'
            G[k] = np.asarray(Image.open(p).convert('L'), dtype=np.float32)[::2, ::2] if os.path.exists(p) else None
        return G[k]
    FZ = {}
    def frozen(k, dk):
        if (k, dk) not in FZ:
            A, B = gray(k), gray(k + dk); FZ[(k, dk)] = A is not None and B is not None and float(np.abs(A[60:] - B[60:]).mean()) < 0.5
        return FZ[(k, dk)]
    MC = {}
    def mot(k, b):
        key = (k, tuple(round(t) for t in b[:4]))
        if key in MC: return MC[key]
        A = gray(k); best = []
        x, y, w, h = [int(round(t / 2)) for t in b[:4]]
        for dk in (6, 12, 18, 24):
            B = gray(k + dk)
            if A is None or B is None or frozen(k, dk): continue   # 技が当たって止まっている間は比べない
            H, W = A.shape; x0, y0, x1, y1 = max(6, x), max(3, y), min(W - 6, x + w), min(H - 3, y + h)
            if x1 - x0 < 5 or y1 - y0 < 5: continue
            a = A[y0:y1, x0:x1]
            if len(best) >= 2: break
            best.append(min(np.abs(a - B[y0+sy:y1+sy, x0+sx:x1+sx]).mean() for sy in (-3, -1, 1, 3) for sx in range(-6, 7)))
        MC[key] = min(best) if best else 99.0
        return MC[key]
    # 面の確かめ：床に足がある確かな枠が 3 つ以上のコマが 2 割を超える面は、背景に人の大きさの人がいる（ガイルの面の兵士など）。
    #  2 人を取り違えやすいので、この面は正解を付けない（いまのやり方では見分けられない）
    g3 = sum(1 for v in cf.values() if sum(1 for b in v if b[1]+b[3] >= floor-60) >= 3) / max(1, len(cf))
    if g3 > 0.2:
        json.dump({'labels': {}, 'hard': [], 'crowd': [], 'static': [], 'skip': f'背景に大きい人（床の枠 3 つ以上のコマ {round(100*g3)}%）'}, open(f'{d}/self.json', 'w'))
        print(rec, '使わない：背景に大きい人', round(100*g3), '%', flush=True); continue
    def track(order):
      # 1 人の追い方の中身：b 枠・v 動き・miss 見失った回数・hist 絵の動きの点・pend 床から離れてからのコマ（着地したら正解にする）
      T = [None, None]; got_at = {}; good = {}; prev = None
      cx = lambda b: (b[0]+b[2]/2, b[1]+b[3]/2)
      for k in order:
          v = cf[k]
          if prev is not None and abs(k - prev) > 3: T = [None, None]   # 試合の外を挟んだら始め直し（床に戻らなかった分は捨てる）
          prev = k; used = set(); got = [None, None]
          for t in (0, 1):
              if T[t] is None: continue
              S = T[t]; bx, vx = S['b'], S['v']; pr = [bx[0]+vx[0], bx[1]+vx[1], bx[2], bx[3]]   # 真ん中の動きを足す
              def sc(q):
                  u = max(iou(pr, q), iou(bx, q))
                  if u >= 0.2: return u
                  (ax, ay), (qx, qy) = cx(pr), cx(q)   # 形が急に変わった（しゃがむ・跳ぶ）：真ん中が近くて背が近い
                  # 3 コマで 100 点近く上下に動くこともある（大きい跳び・記録のコマが 2 つずつ同じ）ので、上下は広く見る
                  if abs(ax-qx) < 0.5*bx[3] and abs(ay-qy) < 1.1*bx[3] and 0.6 < q[3]/max(1, bx[3]) < 1.6: return 0.1 - (abs(ax-qx)+abs(ay-qy))/1e4
                  return 0
              c = [x for x in ((sc(q), j) for j, q in enumerate(v) if j not in used) if x[0] > 0]
              if c:
                  _, j = max(c); q = v[j]; used.add(j)
                  S['hist'] = S['hist'][-3:] + [mot(k, q)]
                  if len(S['hist']) >= 3 and sum(S['hist']) / len(S['hist']) < 12: T[t] = None; continue   # 背景の人に乗り移った（絵が動かない）
                  got[t] = q; got_at.setdefault(k, [None, None])[t] = q
                  S['v'] = [(cx(q)[0]-cx(bx)[0])*0.5+vx[0]*0.5, (cx(q)[1]-cx(bx)[1])*0.5+vx[1]*0.5]; S['b'] = q; S['miss'] = 0
                  # 床から離れている間は保留。床に戻ったら、保留のコマもまとめて正しいことにする（背景の人に乗り移ったら床に戻らない）
                  if grd(q):
                      for kk in S['pend'] + [k]: good.setdefault(kk, [False, False])[t] = True
                      S['pend'] = []
                  else:
                      S['pend'].append(k)
                      if len(S['pend']) > 40: T[t] = None   # 120 コマ以上床に戻らない：人ではない
              else:
                  S['b'] = pr; S['miss'] += 1
                  if S['miss'] > 3: T[t] = None
          free = [j for j, q in enumerate(v) if j not in used and grd(q) and mot(k, q) >= 20]
          for t in (0, 1):
              if T[t] is None and free:
                  oth = T[1-t]['b'] if T[1-t] else None
                  cand = [j for j in free if oth is None or iou(v[j], oth) < 0.3]
                  if (T[1-t] is None and len(free) == 2) or (T[1-t] is not None and len(cand) == 1):
                      j = cand[0]; free.remove(j); T[t] = {'b': v[j], 'v': [0, 0], 'miss': 0, 'hist': [mot(k, v[j])], 'pend': []}
                      got_at.setdefault(k, [None, None])[t] = v[j]; good.setdefault(k, [False, False])[t] = True; used.add(j)
      G = {}
      for k, g in got_at.items():
          for t in (0, 1):
              if g[t] and good.get(k, [False, False])[t]: G.setdefault(k, set()).add(tuple(g[t]))
      return G
    # 前から追ったのと後ろから追ったのを合わせる（跳んでいる途中で見失っても、着地の側から追える）。どちらかで「正しい」となった枠を集める
    G1 = track(sorted(cf)); G2 = track(sorted(cf, reverse=True)); easy = {}; crowd = {}
    for k in set(G1) | set(G2):
        g = [list(x) for x in G1.get(k, set()) | G2.get(k, set())]
        if len(g) == 2 and iou(g[0], g[1]) < 0.3 and inside(g[0], g[1]) < 0.5:   # 片方がもう片方の中に入っている（1 人に 2 枠）は使わない
            easy[k] = sorted(g, key=lambda b: b[0])
            if len(cf[k]) > 2: crowd[k] = easy[k]
    # あとから：床から離れていて、前後 6 コマにもほぼ同じ所に確かな枠がある枠は背景の人 → そのコマは使わない
    def offstill(k, b):
        if grd(b): return False
        same = lambda d: any(abs(q[0]+q[2]/2-b[0]-b[2]/2) < 8 and abs(q[1]+q[3]/2-b[1]-b[3]/2) < 8 for q in cf.get(k+d, []))
        return same(-6) and same(6) and mot(k, b) < 15
    for k in [k for k, v in easy.items() if any(offstill(k, b) or mot(k, b) < 8 for b in v)]: easy.pop(k); crowd.pop(k, None)
    # 観客の多い面（正解のコマの 4 割以上に背景の人の枠が出る）：空中の人を追う途中で背景の人に乗り移りやすいので、2 人とも床に足があるコマだけ使う
    busy = len(crowd) > 0.4 * max(1, len(easy))
    if busy:
        for k in [k for k, v in easy.items() if not all(grd(b) for b in v)]: easy.pop(k); crowd.pop(k, None)
    conn = cf if not busy else {k: [] for k in cf}
    nbad = sum(1 for k in cf if len(cf[k]) >= 2 and k not in easy)
    hard = {}; ek = sorted(easy)
    for k, v in F.items():
        if k in easy: continue
        h = conn[k]
        if len(h) != 1 or len(cf[k]) != 1: continue
        prv = [e for e in ek if 0 < k - e <= 9]; nxt = [e for e in ek if 0 < e - k <= 9]
        if not prv or not nxt: continue
        A, B = easy[prv[-1]], easy[nxt[0]]
        # 見えている 1 人はどちらか（近い方）・もう 1 人の見積もり
        for j in (0, 1):
            other = 1 - j; t = (k - prv[-1]) / (nxt[0] - prv[-1])
            ex = [A[other][i] + t * (B[other][i] - A[other][i]) for i in range(4)]
            mine = [A[j][i] + t * (B[j][i] - A[j][i]) for i in range(4)]
            if iou(h[0], mine) < 0.3: continue
            lo = [b for b in v if 0.05 <= b[4] < 0.3 and not isst(b) and iou(b, h[0]) < 0.3 and abs(b[0]+b[2]/2 - ex[0]-ex[2]/2) < 60 and abs(b[1]+b[3]/2 - ex[1]-ex[3]/2) < 120 and 0.6 < b[3]/max(1, ex[3]) < 1.6]
            if len(lo) == 1: hard[k] = sorted([h[0], lo[0]], key=lambda b: b[0]); break
    out = {str(k): {'me': [round(x) for x in b[0][:4]], 'opponent': [round(x) for x in b[1][:4]]} for k, b in list(easy.items()) + list(hard.items())}
    json.dump({'labels': out, 'hard': [str(k) for k in hard], 'crowd': [str(k) for k in crowd], 'static': [[round(x) for x in z[:4]] for z in static]}, open(f'{d}/self.json', 'w'))
    print(rec, '試合中', len(F), 'やさしい', len(easy) - len(crowd), '観客あり', len(crowd), 'むずかしい', len(hard), '置物', len(static), '床でない2枠を捨てた', nbad, '床', floor, '観客の多い面' if busy else '', flush=True)
