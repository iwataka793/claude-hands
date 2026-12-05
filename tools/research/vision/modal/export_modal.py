# 学んだ目（Volume の runs/<名前>/<名前>.pt）を、入力の大きさを変えた ONNX にする（2026-12-05・速さの試し）。GPU は使わない
# 使い方（PC）：python -m modal run export_modal.py --name actor7id --sizes 320,256,192
#  → Volume の runs/<名前>/<名前>_<大きさ>.onnx ができる（`python -m modal volume get hands-data runs/<名前>/<ファイル> <PC の場所>` で取り出す）
#  YOLO は入力の大きさを変えても同じ重みで動く（大きさは書き出すときに決める）。2 人の周りの切り出しも、速さは同じ大きさの入力と同じ
import modal
app = modal.App("hands-eye-export")
image = (modal.Image.debian_slim(python_version="3.11").apt_install("libgl1", "libglib2.0-0")
         .pip_install("ultralytics", "onnx", "onnxslim", "onnxruntime"))
vol = modal.Volume.from_name("hands-data")

@app.function(image=image, volumes={"/data": vol}, timeout=1200, cpu=2)
def export(name: str, sizes: str):
    import shutil, os
    from ultralytics import YOLO
    out = []
    for sz in [int(s) for s in sizes.split(',')]:
        p = YOLO(f'/data/runs/{name}/{name}.pt').export(format='onnx', imgsz=sz, opset=17, simplify=True)
        dst = f'/data/runs/{name}/{name}_{sz}.onnx'; shutil.copy(p, dst); out.append((dst, os.path.getsize(dst)))
    vol.commit(); return out

# 速さだけを先に測るための、学んでいない作りの書き出し（2026-12-05）：python -m modal run export_modal.py::arch --size 256
#  速さは重みに依らず作り（層の数・大きさ）だけで決まるので、学ぶ前にブラウザで測って、毎コマ（10 ミリ秒以下）に届く作りを選ぶ
TINY = '''nc: 8
scales:
  n: [0.33, 0.25, 1024]
backbone:
  - [-1, 1, Conv, [64, 3, 2]]
  - [-1, 1, Conv, [128, 3, 2]]
  - [-1, 1, C2f, [128, True]]
  - [-1, 1, Conv, [256, 3, 2]]
  - [-1, 1, C2f, [256, True]]
  - [-1, 1, Conv, [512, 3, 2]]
  - [-1, 1, C2f, [512, True]]
  - [-1, 1, SPPF, [512, 5]]
head:
  - [-1, 1, nn.Upsample, [None, 2, "nearest"]]
  - [[-1, 4], 1, Concat, [1]]
  - [-1, 1, C2f, [256]]
  - [-1, 1, Conv, [256, 3, 2]]
  - [[-1, 7], 1, Concat, [1]]
  - [-1, 1, C2f, [512]]
  - [[10, 13], 1, Detect, [nc]]
'''
MICRO = '''nc: 8
scales:
  n: [0.33, 0.25, 1024]
backbone:
  - [-1, 1, Conv, [64, 3, 2]]
  - [-1, 1, Conv, [128, 3, 2]]
  - [-1, 1, Conv, [256, 3, 2]]
  - [-1, 1, C2f, [256, True]]
  - [-1, 1, Conv, [512, 3, 2]]
  - [-1, 1, C2f, [512, True]]
head:
  - [[5], 1, Detect, [nc]]
'''

@app.function(image=image, volumes={"/data": vol}, timeout=1200, cpu=2)
def arch_export(size: int):
    import shutil, os
    from ultralytics import YOLO
    os.makedirs('/tmp/y', exist_ok=True); open('/tmp/y/tiny.yaml', 'w').write(TINY); open('/tmp/y/micro.yaml', 'w').write(MICRO)
    out = []
    import json
    from ultralytics.nn.tasks import yaml_model_load
    for nm, y in (('y11n', 'yolo11n.yaml'), ('y8n', 'yolov8n.yaml'), ('tiny', '/tmp/y/tiny.yaml'), ('micro', '/tmp/y/micro.yaml')):
        if not y.startswith('/'):  # 公式の作りも種類 8 つにそろえる（出口の大きさを同じにして比べる）
            d = yaml_model_load(y); d['nc'] = 8; d.pop('yaml_file', None); json.dump(d, open(f'/tmp/y/{nm}.yaml', 'w'))  # JSON も YAML として読める; y = f'/tmp/y/{nm}.yaml'
        m = YOLO(y)
        try:
            info = m.info(verbose=False); p = m.export(format='onnx', imgsz=size, opset=17, simplify=True)
            dst = f'/data/arch/{nm}_{size}.onnx'; os.makedirs('/data/arch', exist_ok=True); shutil.copy(p, dst); out.append((dst, os.path.getsize(dst), str(info)))
        except Exception as e: out.append((nm, 0, 'ERR ' + str(e)[:200]))
    vol.commit(); return out

@app.local_entrypoint()
def main(name: str = 'actor7id', sizes: str = '320,256,192'):
    for d, n in export.remote(name, sizes): print('できた', d, n)

@app.local_entrypoint()
def arch(size: int = 256):
    for d, n, i in arch_export.remote(size): print('できた', d, n, i)
