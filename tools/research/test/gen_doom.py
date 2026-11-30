# 使い方：python gen_doom.py <defend_the_center|deadly_corridor> <コマ数> <seed>（pip で vizdoom・pillow）。出力は HARD_DATA（既定 /home/claude/work/data）。死なないように god を使う
# 研究用の Doom（ViZDoom・自由な素材 freedoom）で、コマと正解の枠を作る。1 人称なので「自分」は写らない → 写っている怪物 2 体に me・opponent の名前を付けて追う
# カメラは左右に回り続ける（＝背景が流れる）。怪物は近づくと大きくなる（遠い・近い）。撃たない
import sys, os, json, random
import vizdoom as vzd
from PIL import Image
scen, n, seed = sys.argv[1], int(sys.argv[2]), int(sys.argv[3])
out = os.path.join(os.environ.get('HARD_DATA', '/home/claude/work/data'), f'doom-{scen}'); os.makedirs(out, exist_ok=True)
for f in os.listdir(out): os.remove(os.path.join(out, f))
g = vzd.DoomGame(); g.load_config(os.path.join(vzd.scenarios_path, scen + '.cfg'))
g.set_screen_resolution(vzd.ScreenResolution.RES_640X480); g.set_screen_format(vzd.ScreenFormat.RGB24)
g.set_labels_buffer_enabled(True); g.set_window_visible(False); g.set_render_hud(True); g.set_seed(seed)
g.set_available_buttons([vzd.Button.TURN_LEFT, vzd.Button.TURN_RIGHT, vzd.Button.MOVE_FORWARD, vzd.Button.MOVE_BACKWARD])
g.set_episode_timeout(100000); g.add_game_args("+sv_cheats 1"); g.init(); g.new_episode(); g.send_game_command("god"); random.seed(seed)
boxes, allb, ids, brief, act = {}, {}, None, None, [0, 0, 0, 0]
for i in range(n):
    if g.is_episode_finished(): break
    if i % 20 == 0: k = random.choice([0, 1, 2, 3, 0, 1]); act = [int(j == k) for j in range(4)]
    g.make_action(act, 1)
    st = g.get_state()
    if st is None: break
    Image.fromarray(st.screen_buffer).save(f'{out}/f{i:05d}.png')
    mons = [l for l in st.labels if l.object_name not in ('DoomPlayer',) and l.width > 6 and l.height > 6 and 'Clip' not in l.object_name and 'Medikit' not in l.object_name and 'Bonus' not in l.object_name]
    if ids is None and i >= 40 and len(mons) >= 2:
        two = sorted(mons, key=lambda l: -l.width * l.height)[:2]; ids = {'me': two[0].object_id, 'opponent': two[1].object_id}; brief = i
    if ids and (i % 5 == 0 or i == brief):
        b = {}
        for nm, oid in ids.items():
            m = [l for l in st.labels if l.object_id == oid]
            if m: b[nm] = [int(m[0].x), int(m[0].y), int(m[0].width), int(m[0].height)]
        boxes[str(i)] = b
        allb[str(i)] = [[int(l.x), int(l.y), int(l.width), int(l.height)] for l in mons]  # 学習用：写っている怪物を全部
nm = [l.object_name for l in st.labels] if st else []
json.dump({'brief': {'at': brief, 'ignore': [[0, 410, 640, 70]]}, 'boxes': boxes, 'all': allb, 'source': f'ViZDoom {scen} seed {seed}'}, open(f'{out}/truth.json', 'w'))
print(scen, i + 1, 'frames, brief', brief, 'labels', len(boxes), set(nm))
