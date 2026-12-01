# ラベルの見本シート：python labsheet.py rec out.png k1 k2 ...（緑=me 赤紫=opponent）
import sys, json
from PIL import Image, ImageDraw
rec, out, ks = sys.argv[1], sys.argv[2], sys.argv[3:]
L = json.load(open(f'sf2/{rec}/self.json'))['labels']
W, H = 256, 224; sh = Image.new('RGB', (W*4, H*((len(ks)+3)//4)))
for i, k in enumerate(ks):
    im = Image.open(f'sf2/{rec}/f{int(k):05d}.png').convert('RGB'); dr = ImageDraw.Draw(im)
    for n, c in (('me', (0, 255, 0)), ('opponent', (255, 0, 255))):
        if k in L: x, y, w, h = L[k][n]; dr.rectangle([x, y, x+w, y+h], outline=c, width=3)
    dr.text((4, 430), f'{rec} {k}', fill=(255, 255, 0))
    sh.paste(im.resize((W, H)), ((i % 4)*W, (i//4)*H))
sh.save(out)
