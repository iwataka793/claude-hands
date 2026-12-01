# 「誰か」の正解の見本：1P が右にいる（入れ替わった後の）コマを中心に並べる。1P＝緑・2P＝赤紫、名前を書く
import json, os, random, sys
from PIL import Image, ImageDraw
os.chdir('/home/claude/work'); random.seed(int(sys.argv[2]) if len(sys.argv) > 2 else 1)
recs = [r for r in sorted(os.listdir('sf2')) if os.path.exists(f'sf2/{r}/id.json') and json.load(open(f'sf2/{r}/id.json')).get('frames')]
picks = []
for r in recs:
    J = json.load(open(f'sf2/{r}/id.json')); cr = [k for k, v in J['frames'].items() if v[0][0] > v[1][0]]
    if cr: picks.append((r, random.choice(cr)))
random.shuffle(picks); picks = picks[:int(sys.argv[3]) if len(sys.argv) > 3 else 16]
sh = Image.new('RGB', (256 * 4, 224 * ((len(picks) + 3) // 4)))
for i, (r, k) in enumerate(picks):
    J = json.load(open(f'sf2/{r}/id.json')); im = Image.open(f'sf2/{r}/f{int(k):05d}.png').convert('RGB'); dr = ImageDraw.Draw(im)
    for (x, y, w, h, n), c in zip(J['frames'][k], [(0, 255, 0), (255, 0, 255)]):
        dr.rectangle([x, y, x + w, y + h], outline=c, width=3); dr.rectangle([x, y - 14, x + 60, y], fill=c); dr.text((x + 2, y - 13), n, fill=(0, 0, 0))
    dr.text((4, 430), f'{r} {k}', fill=(255, 255, 0))
    sh.paste(im.resize((256, 224)), ((i % 4) * 256, (i // 4) * 224))
sh.save(sys.argv[1]); print(len(picks))
