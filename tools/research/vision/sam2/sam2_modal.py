# SAM 2 で録画の 2 人を最後まで追う（正解作りの先生の試し・2026-12-04）。体（毎コマ）には入れない
# 使い方（PC・devkit\downloads\modal\sam2 で）：
#   python -m modal volume put hands-data <録画>.tar /rec/<録画>.tar --force   … 録画の tar（PC の sf2-rec にある物）
#   python -m modal volume put hands-data prompts.json /sam2/prompts.json --force
#   python -m modal run sam2_modal.py --recs rec11,recv04,recv14,recv12 [--model large]
#   → 切り抜き（マスク）は Volume の sam2/masks/<録画>.npz（コマ_番号 → np.packbits した 448×512。2026-12-06〜）
#   → ここに sam2_<録画>.json（コマごとの 1P・2P の枠と、切り抜きの面積・確からしさ）と sam2_time.json（1 本ごとの秒数）ができる
#  PC を切ってもよい形（2026-12-05 夜）：python -m modal deploy sam2_modal.py → python sam2_modal.py rec11,recv04,…（呼びっぱなし）
#   → 結果は Volume の sam2/out/sam2_<録画>.json にもできる。`python -m modal volume get hands-data sam2/out .` で取り出す
#  GPU は L4（T4 は bfloat16 を GPU で計算できない世代なので、SAM 2 の公式の動かし方の bfloat16 に合わせた）
# 決まり：録画のコマ・切り抜きは Modal の自分だけの置き場と PC の中だけ（公開 repo に入れない）。SAM 2.1（Apache 2.0）の公式の重みを使う
import modal, json, time
app = modal.App("hands-sam2")
image = (modal.Image.debian_slim(python_version="3.11").apt_install("git", "libgl1", "libglib2.0-0")
         .pip_install("torch==2.5.1", "torchvision==0.20.1", "numpy", "pillow", "huggingface_hub")
         .run_commands("git clone --depth 1 https://github.com/facebookresearch/sam2.git /opt/sam2 && cd /opt/sam2 && SAM2_BUILD_CUDA=0 pip install -e ."))
vol = modal.Volume.from_name("hands-data")
CK = {'tiny': 'facebook/sam2.1-hiera-tiny', 'small': 'facebook/sam2.1-hiera-small', 'base': 'facebook/sam2.1-hiera-base-plus', 'large': 'facebook/sam2.1-hiera-large'}

@app.function(gpu="L4", timeout=3600, image=image, volumes={"/data": vol})
def track(rec: str, model: str = 'large'):
    import os, tarfile, shutil, numpy as np, torch
    from PIL import Image
    from sam2.sam2_video_predictor import SAM2VideoPredictor
    vol.reload()   # 受付口から送った直後の録画も見えるように（2026-12-06：送った直後の呼び出しが FileNotFoundError になった）
    t0 = time.time(); P = json.load(open('/data/sam2/prompts.json'))[rec]; masks = {}
    src = f'/tmp/{rec}'; shutil.rmtree(src, ignore_errors=True); os.makedirs(src)
    with tarfile.open(f'/data/rec/{rec}.tar') as tf: tf.extractall(src)
    pred = SAM2VideoPredictor.from_pretrained(CK[model]); t_load = time.time() - t0
    out = {'model': model, 'segments': []}
    for si, sg in enumerate(P['segments']):
        if not sg.get('prompt'): out['segments'].append({'skip': 'prompt なし'}); continue
        # SAM 2 の動画の読み込みは「数字.jpg」のフォルダ。切れ目の分だけ JPEG にする（0 から番号を振り直す）
        jd = f'/tmp/{rec}_s{si}'; shutil.rmtree(jd, ignore_errors=True); os.makedirs(jd)
        for j, k in enumerate(range(sg['from'], sg['to'] + 1)):
            Image.open(f'{src}/f{k:05d}.png').convert('RGB').save(f'{jd}/{j:05d}.jpg', quality=95)
        t1 = time.time(); res = {}
        with torch.inference_mode(), torch.autocast('cuda', dtype=torch.bfloat16):
            st = pred.init_state(jd, offload_video_to_cpu=True)
            pk = sg['prompt']['k'] - sg['from']
            for oid, b in ((1, sg['prompt']['p1']), (2, sg['prompt']['p2'])):
                pred.add_new_points_or_box(st, frame_idx=pk, obj_id=oid, box=np.array([b[0], b[1], b[0] + b[2], b[1] + b[3]], dtype=np.float32))
            for reverse in (False, True):   # 枠を与えたコマから前へ・後ろへ
                for fi, oids, logits in pred.propagate_in_video(st, start_frame_idx=pk, reverse=reverse):
                    k = sg['from'] + fi; r = res.setdefault(k, {})
                    for oid, lg in zip(oids, logits):
                        m = (lg[0] > 0).cpu().numpy(); a = int(m.sum())
                        if a: masks[f'{k}_{oid}'] = np.packbits(m)   # 切り抜きそのもの（2026-12-06：枠の決め方をそろえるため。448×512 を 1 ビットずつ）
                        if a == 0: r[str(oid)] = None; continue
                        ys, xs = np.nonzero(m); sc = float(torch.sigmoid(lg[0].max().float()).item())   # 確からしさ（切り抜きのいちばん強い所）
                        r[str(oid)] = [int(xs.min()), int(ys.min()), int(xs.max() - xs.min() + 1), int(ys.max() - ys.min() + 1), a, round(sc, 3)]
            pred.reset_state(st)
        out['segments'].append({'from': sg['from'], 'to': sg['to'], 'frames': {str(k): v for k, v in sorted(res.items())},
                                'sec': round(time.time() - t1, 1), 'n': sg['to'] - sg['from'] + 1})
        shutil.rmtree(jd, ignore_errors=True)
    out['sec_total'] = round(time.time() - t0, 1); out['sec_load'] = round(t_load, 1)
    os.makedirs('/data/sam2/out', exist_ok=True); json.dump(out, open(f'/data/sam2/out/sam2_{rec}.json', 'w'))
    os.makedirs('/data/sam2/masks', exist_ok=True); np.savez_compressed(f'/data/sam2/masks/{rec}.npz', **masks); vol.commit()
    return out

@app.local_entrypoint()
def main(recs: str, model: str = 'large'):
    times = {}
    for rec, r in zip(recs.split(','), track.map(recs.split(','), kwargs={'model': model})):   # 録画ごとに別の GPU で同時に
        json.dump(r, open(f'sam2_{rec}.json', 'w'))
        times[rec] = {'sec_total': r['sec_total'], 'frames': sum(s.get('n', 0) for s in r['segments'])}
        print(rec, times[rec])
    json.dump(times, open('sam2_time.json', 'w'), indent=1)

if __name__ == '__main__':  # 置いておいた SAM 2 を録画ごとに呼びっぱなしで始める（PC を切ってもよい）
    import sys
    f = modal.Function.from_name('hands-sam2', 'track')
    for rec in sys.argv[1].split(','): print(rec, '始めた：呼び出しの番号', f.spawn(rec, sys.argv[2] if len(sys.argv) > 2 else 'large').object_id)
