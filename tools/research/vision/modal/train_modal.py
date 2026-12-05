# claude-hands：新しい目を Modal の GPU で学び直す（2026-12-01）。材料は自分だけの Volume「hands-data」の ds.zip と actor2.pt
# 使い方（PC）：python -m modal run train_modal.py --epochs 40 --base actor4.pt --out actor5 → actor5.onnx・actor5.pt・actor5.csv がここにできる
#  base は Volume の中の重み（前の目から続きで学ぶ）。ds.zip も Volume に置く
#  「誰か」まで答える目：--names 'RYU,E.HONDA,BLANKA,GUILE,KEN,CHUN LI,ZANGIEF,DHALSIM'（種類が変わると最後の出口だけ作り直して学ぶ）
#  --ds：Volume の中の材料の場所（既定 ds.zip）。できたものは Volume の runs/<out>/ にも残す（2026-12-05）
#   → PC を切っても学習が続くように `python -m modal run --detach train_modal.py …` で始め、あとで
#     `python -m modal volume get hands-data runs/<out> .` で取り出す
import modal
app = modal.App("hands-eye-train")
image = (modal.Image.debian_slim(python_version="3.11")
         .apt_install("libgl1", "libglib2.0-0")
         .pip_install("ultralytics", "onnx", "onnxslim", "onnxruntime"))
vol = modal.Volume.from_name("hands-data", create_if_missing=True)

@app.function(gpu="T4", image=image, volumes={"/data": vol}, timeout=3600)
def train(epochs: int = 40, base: str = 'actor2.pt', out: str = 'actor4', names: str = 'actor', ds: str = 'ds.zip'):
    import zipfile, os, time
    from ultralytics import YOLO
    if not os.path.exists('/tmp/ds'):
        zipfile.ZipFile('/data/' + ds).extractall('/tmp')
    nm = names.split(','); open('/tmp/ds/data.yaml', 'w').write('path: /tmp/ds\ntrain: images/train\nval: images/val\nnames:\n' + ''.join(f'  {i}: {n}\n' for i, n in enumerate(nm)))
    t0 = time.time()
    m = YOLO('/data/' + base)
    m.train(data='/tmp/ds/data.yaml', epochs=epochs, imgsz=416, batch=32, device=0, workers=4, project='/tmp/runs', name=out, exist_ok=True,
            hsv_h=0.3, hsv_s=0.7, hsv_v=0.5, mosaic=1.0, fliplr=0.5, degrees=5, scale=0.4, patience=15, verbose=False, plots=False)
    best = f'/tmp/runs/{out}/weights/best.pt'
    p = YOLO(best).export(format='onnx', imgsz=416, opset=17, simplify=True)
    r = {'onnx': open(p, 'rb').read(), 'pt': open(best, 'rb').read(), 'csv': open(f'/tmp/runs/{out}/results.csv').read(), 'min': round((time.time() - t0) / 60, 1)}
    d = f'/data/runs/{out}'; os.makedirs(d, exist_ok=True)
    open(f'{d}/{out}.onnx', 'wb').write(r['onnx']); open(f'{d}/{out}.pt', 'wb').write(r['pt']); open(f'{d}/{out}.csv', 'w').write(r['csv'])
    open(f'{d}/done.txt', 'w').write(f"学習 {r['min']} 分\n"); vol.commit()
    return r

@app.local_entrypoint()
def main(epochs: int = 40, base: str = 'actor2.pt', out: str = 'actor4', names: str = 'actor', ds: str = 'ds.zip'):
    r = train.remote(epochs, base, out, names, ds)
    open(out + '.onnx', 'wb').write(r['onnx']); open(out + '.pt', 'wb').write(r['pt']); open(out + '.csv', 'w').write(r['csv'])
    print('学習', r['min'], '分')
