# claude-hands：新しい目（人を見つける小さい AI）を Kaggle の GPU で学び直す（2026-12-01）
# 材料：ストIIの記録（sf2-rec・自分だけ）の rec5〜9 の正解（色の目と新しい目が合ったコマ＋跳んでいる所を足したコマ）と、作り物の場面（synth）
# 試験：rec2・rec3（学習には使わない）の正解の枠で、前の目（actor2）と新しい目の「見つけた割合」を比べる
import os, sys, json, tarfile, random, shutil, subprocess, time
subprocess.run([sys.executable, '-m', 'pip', 'install', '-q', 'ultralytics', 'onnx', 'onnxslim'], check=True)
from ultralytics import YOLO
from PIL import Image
IN = '/kaggle/input'; W = '/kaggle/working'; T = '/kaggle/temp' if os.path.isdir('/kaggle/temp') else '/tmp/work'
def find(name):
    for root, dirs, files in os.walk(IN):
        if name in files or name in dirs: return os.path.join(root, name)
    raise FileNotFoundError(name)
L = json.load(open(find('labels.json')))
random.seed(0); os.makedirs(T, exist_ok=True)
D = os.path.join(T, 'ds')
for s in ('train', 'val'):
    os.makedirs(f'{D}/images/{s}', exist_ok=True); os.makedirs(f'{D}/labels/{s}', exist_ok=True)
def put(img_path, boxes, split, name):
    im = Image.open(img_path); w, h = im.size
    shutil.copy(img_path, f'{D}/images/{split}/{name}.png')
    with open(f'{D}/labels/{split}/{name}.txt', 'w') as f:
        for x, y, bw, bh in boxes:
            x0, y0, x1, y1 = max(0, x), max(0, y), min(w, x + bw), min(h, y + bh)
            if x1 - x0 < 4 or y1 - y0 < 4: continue
            f.write(f'0 {(x0+x1)/2/w:.6f} {(y0+y1)/2/h:.6f} {(x1-x0)/w:.6f} {(y1-y0)/h:.6f}\n')
def untar(rec, keys):
    # Kaggle は上げた tar を中で開いてフォルダ（sf2-rec5/f00000.png…）にする。フォルダがあればそのまま使う
    for root, dirs, files in os.walk(IN):
        if f'sf2-{rec}' in dirs and os.path.exists(os.path.join(root, f'sf2-{rec}', 'f00000.png')): return os.path.join(root, f'sf2-{rec}')
    out = os.path.join(T, rec); os.makedirs(out, exist_ok=True)
    want = {f'f{int(k):05d}.png' for k in keys}
    with tarfile.open(find(f'sf2-{rec}.tar')) as tf:
        for m in tf.getmembers():
            if os.path.basename(m.name) in want: m.name = os.path.basename(m.name); tf.extract(m, out)
    return out
n_sf2 = {'train': 0, 'val': 0}
HARD = {(r, k) for r, k in L.get('hard', [])}
for rec in sorted(k for k in L if k.startswith('rec')):
    lab = L[rec]; out = untar(rec, lab.keys())
    for k, r in lab.items():
        p = os.path.join(out, f'f{int(k):05d}.png')
        if not os.path.exists(p): continue
        s = 'val' if random.random() < 0.1 else 'train'; n_sf2[s] += 1
        put(p, [r[nm] for nm in ('me', 'opponent') if nm in r], s, f'sf2-{rec}_{k}')
        if (rec, k) in HARD and s == 'train': put(p, [r[nm] for nm in ('me', 'opponent') if nm in r], s, f'sf2-{rec}_{k}_b'); n_sf2['hard2'] = n_sf2.get('hard2', 0) + 1  # むずかしいコマは 2 回見せる
try: syn = find('synth')
except FileNotFoundError:
    import zipfile; zipfile.ZipFile(find('synth.zip')).extractall(T); syn = os.path.join(T, 'synth')
if not os.path.isdir(os.path.join(syn, 'images')) and os.path.isdir(os.path.join(syn, 'synth')): syn = os.path.join(syn, 'synth')
for s in ('train', 'val'):
    for f in os.listdir(f'{syn}/images/{s}'):
        shutil.copy(f'{syn}/images/{s}/{f}', f'{D}/images/{s}/{f}')
        lb = f'{syn}/labels/{s}/' + os.path.splitext(f)[0] + '.txt'
        if os.path.exists(lb): shutil.copy(lb, f'{D}/labels/{s}/')
open(f'{D}/data.yaml', 'w').write(f'path: {D}\ntrain: images/train\nval: images/val\nnames:\n  0: actor\n')
print('SF2 のコマ', n_sf2, '・合計', {s: len(os.listdir(f"{D}/images/{s}")) for s in ("train", "val")}, flush=True)
# 試験のコマ（rec2・rec3 の正解）
tests = []
for rec in ('rec2', 'rec3'):
    t = L['test'][rec]; keys = [k for k in t['boxes'] if t['boxes'][k]]; out = untar(rec, keys)
    for k in keys: tests.append((os.path.join(out, f'f{int(k):05d}.png'), list(t['boxes'][k].values()), rec))
def iou(a, b):
    ix = max(0, min(a[0]+a[2], b[0]+b[2]) - max(a[0], b[0])); iy = max(0, min(a[1]+a[3], b[1]+b[3]) - max(a[1], b[1])); i = ix*iy
    return i / (a[2]*a[3] + b[2]*b[3] - i + 1e-9)
def recall(model_path):
    m = YOLO(model_path); res = {}
    for rec in ('rec2', 'rec3'):
        hit = n = extra = 0
        for p, gts, r in tests:
            if r != rec or not os.path.exists(p): continue
            det = [[x0, y0, x1-x0, y1-y0] for x0, y0, x1, y1 in m.predict(p, imgsz=416, conf=0.3, verbose=False)[0].boxes.xyxy.tolist()]
            for g in gts: n += 1; hit += any(iou(g, q) > 0.5 for q in det)
            extra += sum(1 for q in det if all(iou(g, q) < 0.3 for g in gts))
        res[rec] = {'見つけた': round(100 * hit / max(n, 1)), '枠の数': n, '余計な枠': extra}
    return res
before = recall(find('actor2.pt')); print('前の目（actor2）', before, flush=True)
EP = int(os.environ.get('EPOCHS', '40'))
t0 = time.time()
m = YOLO(find('actor2.pt'))
m.train(data=f'{D}/data.yaml', epochs=EP, imgsz=416, batch=32, device=0, workers=4, project=W, name='actor4', exist_ok=True,
        hsv_h=0.3, hsv_s=0.7, hsv_v=0.5, mosaic=1.0, fliplr=0.5, degrees=5, scale=0.4, patience=15, verbose=False, plots=False)
mins = round((time.time() - t0) / 60, 1)
best = f'{W}/actor4/weights/best.pt'; after = recall(best); print('新しい目（actor4）', after, flush=True)
YOLO(best).export(format='onnx', imgsz=416, opset=17, simplify=True)
json.dump({'before': before, 'after': after, 'train_min': mins, 'epochs': EP, 'sf2': n_sf2}, open(f'{W}/result.json', 'w'), ensure_ascii=False)
print('学習', mins, '分・できた', os.listdir(f'{W}/actor4/weights'), flush=True)
