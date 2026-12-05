# 速さ測り（bench2.html）の材料を作る（2026-12-05）：コマ 10 枚（frames.js：FRAMES と、作業場の onnxruntime の答え REF）と、
#  目ごとの重みを埋め込んだ JS（MODELS[名前]）。名前は eye<入力の大きさ><印>（bench2 は名前の数字を入力の大きさにする）
#  使い方：python mkbench.py <出力フォルダ> <録画のフォルダ> 名前=目.onnx …   → 出力フォルダを PC の devkit\downloads\eyebench に置いて
#    Claude 用の Chrome で bench2.html?m=名前,名前&ep=webgpu,wasm&n=30 を開く。重み・コマは repo に入れない（出力は PC と作業場だけ）
import base64, json, os, sys, numpy as np, onnxruntime as ort
from PIL import Image
out, rec = sys.argv[1], sys.argv[2]; os.makedirs(out, exist_ok=True)
models = dict(a.split('=', 1) for a in sys.argv[3:])
keys = sorted(int(k) for k in json.load(open(os.path.join(rec, 'det_actor6.onnx.json'))))
pick = [keys[int(i * (len(keys) - 1) / 9)] for i in range(10)]
def prep(im, Z=416):
    w, h = im.size; s = min(Z/w, Z/h); nw, nh = round(w*s), round(h*s); c = Image.new('RGB', (Z, Z), (114, 114, 114)); px = (Z-nw)//2; py = (Z-nh)//2
    c.paste(im.resize((nw, nh), Image.BILINEAR), (px, py)); return np.asarray(c, dtype=np.float32).transpose(2, 0, 1)[None]/255., s, px, py
F, R = {}, {}
for k in pick: F[str(k)] = base64.b64encode(open(os.path.join(rec, f'f{k:05d}.png'), 'rb').read()).decode()
for name, path in models.items():  # 目ごとに、作業場の onnxruntime で出した答え（いちばん確かな枠の真ん中と確かさ）
    S = ort.InferenceSession(path); R[name] = {}; Z = S.get_inputs()[0].shape[2]
    for k in pick:
        x, s, px, py = prep(Image.open(os.path.join(rec, f'f{k:05d}.png')).convert('RGB'), Z); o = S.run(None, {'images': x})[0][0]
        sc = o[4:].max(0); i = int(sc.argmax()); R[name][str(k)] = [[round((float(o[0, i])-px)/s), round((float(o[1, i])-py)/s), round(float(sc[i])*100)]]
open(os.path.join(out, 'frames.js'), 'w').write('const FRAMES=' + json.dumps(F) + ';\nconst REF=' + json.dumps(R) + ';\n')
for name, path in models.items():
    open(os.path.join(out, name + '.js'), 'w').write('var MODELS=window.MODELS||{};window.MODELS=MODELS;MODELS[' + json.dumps(name) + ']="' + base64.b64encode(open(path, 'rb').read()).decode() + '";\n')
print('コマ', pick, '・目', list(models))
