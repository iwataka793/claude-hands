// エアコン（富士通 AR-RFC5J）と照明（NEC RE0206）の赤外線の信号を組み立てる・読み解く。
// RS-WFIREX4 の波形の形：0.1 ミリ秒を 1 とした「光る・休む」の長さの並び。255 以上は FF を重ねて足す。

export const MODES = { auto: 0, cool: 1, fan: 3, heat: 4, dry: 5 };
export const FANS = { auto: 0, quiet: 1, low: 3, medium: 6, high: 8 };
export const RANGE = { cool: [18, 30], dry: [18, 30], heat: [16, 30] };
const LIGHT = { on: 0xa6, off: 0xbe, night: 0xbc, brighter: 0xba, darker: 0xbb, favorite: 0xa2 }; // スリープタイマーは 0xaf（1 回で 60 分・続けて 2 回で 30 分・もう 1 回で解除）
const HEAD = [0x14, 0x63, 0x00, 0x10, 0x10];

const hex = (times) => {
  const out = [];
  for (let n of times) {
    for (; n >= 255; n -= 255) out.push(255);
    out.push(n);
  }
  return out.map((b) => b.toString(16).padStart(2, "0")).join("").toUpperCase();
};
const bits = (data) => data.flatMap((b) => [0, 1, 2, 3, 4, 5, 6, 7].map((i) => (b >> i) & 1));

// ---- エアコン ----
// s = { mode, temp, fan, offset, swing, gentle, cut, clean, sleep }
//   auto は offset（標準から -2〜+2）、ほかは temp（℃）。gentle＝ひかえめ除湿、cut＝電流カット、
//   clean＝止めたあとの自動の内部クリーン（買った時は入）、sleep＝おやすみタイマー（分。0 はなし）
// どの印がどこに入るかは、2026-12-25 に本物のリモコン（AR-RFC5J）から 1 つずつ取って確かめた
export function acBytes({ mode, temp, fan = "auto", offset = 0, swing = false, gentle = false, cut = false, clean = true, sleep = 0 }) {
  if (mode === "off") return [...HEAD, 0x02, 0xfd];
  if (!(mode in MODES) || !(fan in FANS)) throw new Error("知らない運転・風量");
  if (mode === "auto") {
    if (!(offset >= -2 && offset <= 2)) throw new Error("自動の加減は -2〜+2");
    temp = 30;
  } else if (mode === "fan") {
    temp = 24;
    offset = 0;
  } else {
    const [lo, hi] = RANGE[mode];
    if (!Number.isInteger(temp) || temp < lo || temp > hi) throw new Error(`${mode} の温度は ${lo}〜${hi} 度`);
    offset = 0;
  }
  if (mode === "dry") fan = "auto"; // 除湿の風量は自動だけ（取扱説明書）
  if (!Number.isInteger(sleep) || sleep < 0 || sleep > 720) throw new Error("おやすみは 12 時間まで");
  const t = sleep ? 0x800 | sleep : 0;
  const p = [0x41, (temp - 8) * 8 + 1, MODES[mode] | (sleep ? 0x10 : 0), FANS[fan] | (swing ? 0x10 : 0), t & 0xff, t >> 8, 0, (offset * 10) & 0xff,
    0x12 | (cut ? 0x01 : 0) | (sleep ? 0x80 : 0), 0x02 | (clean ? 0x01 : 0) | (mode === "dry" && gentle ? 0x04 : 0)];
  return [...HEAD, 0xfe, 0x0b, ...p, -p.reduce((a, b) => a + b, 0) & 0xff];
}
// 1 回だけの合図。ハイパワーは押すたびに入・切、風向は 1 段動く（今どちらかは信号からは分からない）
const ONCE = { powerful: 0x39, vane: 0x6c };
export const acOnce = (k) => acWave([...HEAD, ONCE[k], ~ONCE[k] & 0xff]);

export function acWave(data) {
  return hex([32, 16, ...bits(data).flatMap((b) => [4, b ? 12 : 4]), 4]);
}

// ---- 照明 ----
// 信号の本体を 4 回続けて送る（1 回だけだと約 7 割しか受け取られない。2026-12-06 の試し）
export function lightWave(cmd, repeat = 4) {
  const c = typeof cmd === "number" ? cmd : LIGHT[cmd];
  if (c === undefined) throw new Error("知らない照明の命令");
  const frame = [90, 45, ...bits([0x82, 0x6d, c, ~c & 0xff]).flatMap((b) => [5, b ? 17 : 6]), 5, 408];
  return hex([...Array(repeat).fill(frame).flat(), 90, 22, 5]);
}
// 明るさ 1〜100% → B9（いちばん暗い）〜 B0（全部）。点いている時だけ効く（2026-12-25 の試し）
export const brightnessCode = (pct) => 0xb0 + (10 - Math.min(10, Math.max(1, Math.round(pct / 10))));

// ---- 学習した波形 → 中身 ----
export function decode(h) {
  const times = [];
  let acc = 0;
  for (let i = 0; i + 1 < h.length; i += 2) {
    const b = parseInt(h.slice(i, i + 2), 16);
    acc += b;
    if (b !== 255) { times.push(acc); acc = 0; }
  }
  const out = [];
  for (let i = 0; i + 1 < times.length; ) {
    const [m, s] = [times[i], times[i + 1]];
    i += 2;
    const kind = m >= 25 && m <= 40 && s >= 10 && s <= 22 ? "fujitsu" : m >= 75 && m <= 105 && s >= 35 && s <= 55 ? "nec" : null;
    if (!kind) continue;
    const cut = kind === "nec" ? 11 : 8, bs = [];
    while (i + 1 < times.length && times[i] < 12 && times[i + 1] < 30) { bs.push(times[i + 1] >= cut ? 1 : 0); i += 2; }
    const data = [];
    for (let j = 0; j + 8 <= bs.length; j += 8) data.push(bs.slice(j, j + 8).reduce((a, b, k) => a | (b << k), 0));
    out.push({ kind, data, rest: bs.length % 8 });
  }
  return out;
}
