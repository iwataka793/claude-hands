# 使い方：python gen_atari.py <Boxing|Tennis|MsPacman> <コマ数> <seed>（pip で ocatari・gymnasium[atari]・ale-py・pillow）。出力は HARD_DATA（既定 /home/claude/work/data）
# 研究用のアタリ（OCAtari）で、コマ（3 倍に拡大した PNG）と正解の枠（truth.json）を作る。データは作業場だけ（公開 repo に入れない）
import sys, os, json, random
import numpy as np
from PIL import Image
from ocatari.core import OCAtari
game, n, seed = sys.argv[1], int(sys.argv[2]), int(sys.argv[3])
cfg = {'Boxing': dict(me='Player', op=('Enemy', 0), ignore=[[0, 0, 160, 36]]),
       'Tennis': dict(me='Player', op=('Enemy', 0), ignore=[]),
       'MsPacman': dict(me='Player', op=('Ghost', 3), ignore=[[0, 172, 160, 38]])}[game]
S = 3
out = os.path.join(os.environ.get('HARD_DATA', '/home/claude/work/data'), f'atari-{game}'); os.makedirs(out, exist_ok=True)
for f in os.listdir(out): os.remove(os.path.join(out, f))
random.seed(seed)
env = OCAtari(game, mode='ram', hud=False, render_mode='rgb_array')
env.reset(seed=seed)
boxes, allb, a, brief = {}, {}, 0, 60
for i in range(n):
    if i % 8 == 0: a = env.action_space.sample()
    env.step(a)
    fr = env.render()
    Image.fromarray(fr).resize((fr.shape[1] * S, fr.shape[0] * S), Image.NEAREST).save(f'{out}/f{i:05d}.png')
    pl = [o for o in env.objects if o.category == cfg['me']]
    gh = [o for o in env.objects if o.category == cfg['op'][0]]
    b = {}
    def box(o):
        x, y, w, h = o.xywh
        return None if w == 0 or h == 0 else [int(x) * S, int(y) * S, int(w) * S, int(h) * S]
    if pl and box(pl[0]): b['me'] = box(pl[0])
    if len(gh) > cfg['op'][1] and box(gh[cfg['op'][1]]): b['opponent'] = box(gh[cfg['op'][1]])
    if i % 5 == 0 or i == brief:
        boxes[str(i)] = b
        allb[str(i)] = [x for x in (box(o) for o in env.objects if o.category in ('Player', 'Enemy', 'Ghost')) if x]  # 学習用：主な物を全部
json.dump({'brief': {'at': brief, 'ignore': [[v * S for v in g] for g in cfg['ignore']]}, 'boxes': boxes, 'all': allb, 'source': f'OCAtari {game} seed {seed}'}, open(f'{out}/truth.json', 'w'))
print(game, n, 'frames', fr.shape[1] * S, 'x', fr.shape[0] * S)
