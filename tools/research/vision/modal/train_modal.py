# claude-hands：新しい目を Modal の GPU で学び直す（2026-12-01）。材料は自分だけの Volume「hands-data」の ds.zip と actor2.pt
# 使い方（PC）：python -m modal run train_modal.py --epochs 40 → actor4.onnx・actor4.pt・results4.csv がここにできる
import modal
app = modal.App("hands-eye-train")
image = (modal.Image.debian_slim(python_version="3.11")
         .apt_install("libgl1", "libglib2.0-0")
         .pip_install("ultralytics", "onnx", "onnxslim", "onnxruntime"))
vol = modal.Volume.from_name("hands-data", create_if_missing=True)

@app.function(gpu="T4", image=image, volumes={"/data": vol}, timeout=3600)
def train(epochs: int = 40):
    import zipfile, os, time
    from ultralytics import YOLO
    if not os.path.exists('/tmp/ds'):
        zipfile.ZipFile('/data/ds.zip').extractall('/tmp')
    open('/tmp/ds/data.yaml', 'w').write('path: /tmp/ds\ntrain: images/train\nval: images/val\nnames:\n  0: actor\n')
    t0 = time.time()
    m = YOLO('/data/actor2.pt')
    m.train(data='/tmp/ds/data.yaml', epochs=epochs, imgsz=416, batch=32, device=0, workers=4, project='/tmp/runs', name='actor4', exist_ok=True,
            hsv_h=0.3, hsv_s=0.7, hsv_v=0.5, mosaic=1.0, fliplr=0.5, degrees=5, scale=0.4, patience=15, verbose=False, plots=False)
    best = '/tmp/runs/actor4/weights/best.pt'
    p = YOLO(best).export(format='onnx', imgsz=416, opset=17, simplify=True)
    return {'onnx': open(p, 'rb').read(), 'pt': open(best, 'rb').read(), 'csv': open('/tmp/runs/actor4/results.csv').read(), 'min': round((time.time() - t0) / 60, 1)}

@app.local_entrypoint()
def main(epochs: int = 40):
    r = train.remote(epochs)
    open('actor4.onnx', 'wb').write(r['onnx']); open('actor4.pt', 'wb').write(r['pt']); open('results4.csv', 'w').write(r['csv'])
    print('学習', r['min'], '分')
