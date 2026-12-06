# 目の前の準備を目（ONNX）の中に入れる（2026-12-06 朝）：ゲームの canvas から getImageData した RGBA（縦 448・横 512・uint8）を
#  そのまま渡せば答えが出る目を作る。今まで Worker の JavaScript でしていた「RGB だけ取る・並べ替え・半分に縮める・灰色で埋める・255 で割る」を
#  目の中（WebGPU の上）でする → 主の流れと Worker の準備がほぼ 0 になり、60 コマのまま毎コマ目にかけるための土台
#  縮め方：PIL の BILINEAR（detrun.py・試しで使う縮め方）と同じ。ちょうど半分なので、4×4 の重み [1,3,3,1]/8 を縦横にかけて 2 つおき（Conv・端は重みの和で割り直す）
#    → 四捨五入して整数に（PIL は 0〜255 の整数で返すので）。2×2 の平均（cv2・Chrome の drawImage の縮め方）だと micro8id が recv12 で 2 人ちょうど 91% → 66% に落ちた
#  埋め方：上下に (Z−縮めた高さ)/2 ずつ 114（学習の letterbox と同じ）
#  使い方：python rgbaeye.py <目.onnx> <出す.onnx> [--w=512 --h=448]   → 確かめ（同じ準備を numpy でした元の目と答えが合うか）も出す
import sys, numpy as np, onnx, onnxruntime as ort
from onnx import helper, TensorProto, numpy_helper
args = [a for a in sys.argv[1:] if not a.startswith('--')]; opt = dict(a[2:].split('=', 1) for a in sys.argv[1:] if a.startswith('--') and '=' in a)
SRC, DST = args; W, H = int(opt.get('w', 512)), int(opt.get('h', 448))
m = onnx.load(SRC); g = m.graph; inp = g.input[0]; Z = inp.type.tensor_type.shape.dim[2].dim_value
assert W == 2 * Z and H // 2 <= Z, '半分にして目の入力に入る大きさだけ（512×448 → 256）'
nh = H // 2; top = (Z - nh) // 2; bot = Z - nh - top
C = lambda name, arr: numpy_helper.from_array(np.array(arr), name)
init = [C('pp_starts', np.array([0], np.int64)), C('pp_ends', np.array([3], np.int64)), C('pp_axes1', np.array([1], np.int64)),
        C('pp_axes0', np.array([0], np.int64)), C('pp_pads', np.array([0, 0, top, 0, 0, 0, bot, 0], np.int64)),
        C('pp_fill', np.array(114, np.float32)), C('pp_scale', np.array(1 / 255, np.float32))]
w1 = np.array([1, 3, 3, 1], np.float32) / 8; k = np.outer(w1, w1)[None, None].repeat(3, 0)  # [3, 1, 4, 4]
def edge(n):  # 端の行・列は、はみ出した分の重みを除いて割り直す（PIL と同じ）
    r = np.ones(n // 2, np.float32); r[0] = r[-1] = 7 / 8; return r
init += [C('pp_k', k.astype(np.float32)), C('pp_norm', (1 / np.outer(edge(H), edge(W)))[None, None].astype(np.float32))]
nodes = [helper.make_node('Cast', ['rgba'], ['pp_f'], to=TensorProto.FLOAT),                        # [H, W, 4]
         helper.make_node('Unsqueeze', ['pp_f', 'pp_axes0'], ['pp_u']),                            # [1, H, W, 4]
         helper.make_node('Transpose', ['pp_u'], ['pp_t'], perm=[0, 3, 1, 2]),                     # [1, 4, H, W]
         helper.make_node('Slice', ['pp_t', 'pp_starts', 'pp_ends', 'pp_axes1'], ['pp_rgb']),      # [1, 3, H, W]
         helper.make_node('Conv', ['pp_rgb', 'pp_k'], ['pp_c'], group=3, kernel_shape=[4, 4], strides=[2, 2], pads=[1, 1, 1, 1]),  # [1, 3, H/2, W/2]
         helper.make_node('Mul', ['pp_c', 'pp_norm'], ['pp_n']),
         helper.make_node('Round', ['pp_n'], ['pp_half']),
         helper.make_node('Pad', ['pp_half', 'pp_pads', 'pp_fill'], ['pp_pad'], mode='constant'),  # [1, 3, Z, Z]
         helper.make_node('Mul', ['pp_pad', 'pp_scale'], [inp.name])]
new_in = helper.make_tensor_value_info('rgba', TensorProto.UINT8, [H, W, 4])
g.input.remove(inp); g.input.insert(0, new_in)
for i, n in enumerate(nodes): g.node.insert(i, n)
g.initializer.extend(init); onnx.checker.check_model(m); onnx.save(m, DST)
# 確かめ：本物のコマ数枚で、新しい目（RGBA）と、PIL で準備した元の目（detrun.py と同じ）の答えを比べる
import glob
from PIL import Image
A, B = ort.InferenceSession(DST), ort.InferenceSession(SRC); worst = 0
fs = sorted(glob.glob('/home/claude/work/sf2/rec3/f0*.png'))[::200][:8]
for f in fs:
    rgba = np.asarray(Image.open(f).convert('RGBA')); assert rgba.shape == (H, W, 4)
    x = np.asarray(Image.fromarray(rgba[..., :3]).resize((W // 2, nh), Image.BILINEAR), np.float32)
    c = np.full((Z, Z, 3), 114, np.float32); c[top:top + nh] = x; x = (c / 255).transpose(2, 0, 1)[None].astype(np.float32)
    oa = A.run(None, {'rgba': rgba})[0]; ob = B.run(None, {inp.name: x})[0]; worst = max(worst, float(np.abs(oa - ob).max()))
print(DST, f'入力 rgba {H}×{W}×4 uint8・確かめ {len(fs)} コマ・答えの差の最大 {worst:.2e}')
