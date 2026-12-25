import test from "node:test";
import assert from "node:assert/strict";
import { acBytes, acWave, acOnce, lightWave, brightnessCode, decode } from "../src/ir.js";

// 公式の登録から控えた本物の信号（2026-12-06 の控え）。全 185 個との一致は 2026-12-25 に PC で確かめた
const REAL = [
  [{ mode: "off" }, "14 63 00 10 10 02 FD"],
  [{ mode: "cool", temp: 18, fan: "quiet" }, "14 63 00 10 10 FE 0B 41 51 01 01 00 00 00 00 12 03 57"],
  [{ mode: "cool", temp: 26 }, "14 63 00 10 10 FE 0B 41 91 01 00 00 00 00 00 12 03 18"],
  [{ mode: "cool", temp: 30, fan: "high" }, "14 63 00 10 10 FE 0B 41 B1 01 08 00 00 00 00 12 03 F0"],
  [{ mode: "heat", temp: 16 }, "14 63 00 10 10 FE 0B 41 41 04 00 00 00 00 00 12 03 65"],
  [{ mode: "heat", temp: 22, fan: "low" }, "14 63 00 10 10 FE 0B 41 71 04 03 00 00 00 00 12 03 32"],
  [{ mode: "heat", temp: 28, fan: "medium" }, "14 63 00 10 10 FE 0B 41 A1 04 06 00 00 00 00 12 03 FF"],
  [{ mode: "dry", temp: 24 }, "14 63 00 10 10 FE 0B 41 81 05 00 00 00 00 00 12 03 24"],
  [{ mode: "fan", fan: "high" }, "14 63 00 10 10 FE 0B 41 81 03 08 00 00 00 00 12 03 1E"],
  [{ mode: "auto" }, "14 63 00 10 10 FE 0B 41 B1 00 00 00 00 00 00 12 03 F9"],
  [{ mode: "auto", offset: 2, fan: "low" }, "14 63 00 10 10 FE 0B 41 B1 00 03 00 00 00 14 12 03 E2"],
  [{ mode: "auto", offset: -2, fan: "high" }, "14 63 00 10 10 FE 0B 41 B1 00 08 00 00 00 EC 12 03 05"],
];
const show = (d) => d.map((b) => b.toString(16).padStart(2, "0")).join(" ").toUpperCase();

test("エアコン：控えの本物と同じバイトになる", () => {
  for (const [s, want] of REAL) assert.equal(show(acBytes(s)), want, JSON.stringify(s));
});
test("エアコン：波形にして読み戻すと元に戻る", () => {
  for (const [s, want] of REAL) assert.equal(show(decode(acWave(acBytes(s)))[0].data), want);
});
test("エアコン：範囲の外は送らない", () => {
  for (const s of [{ mode: "cool", temp: 17 }, { mode: "heat", temp: 31 }, { mode: "cool", temp: 22.5 }, { mode: "cool" }, { mode: "x" }, { mode: "auto", offset: 3 }])
    assert.throws(() => acBytes(s), undefined, JSON.stringify(s));
});
test("照明：4 回版が、実機で 128/128 成功した波形と同じ", () => {
  const f = "5A2D0506051105060506050605060506051105110506051105110506051105110506050605110511050605060511050605110511050605060511051105060511050605FF99";
  assert.equal(lightWave("on"), f.repeat(4) + "5A1605");
  assert.deepEqual(decode(lightWave("off")).map((x) => show(x.data)), Array(4).fill("82 6D BE 41"));
});
test("明るさ：% から番号へ", () => {
  assert.deepEqual([100, 95, 70, 50, 10, 1, 0].map((p) => brightnessCode(p).toString(16)), ["b0", "b0", "b3", "b5", "b9", "b9", "b9"]);
});

test("エアコン：今日リモコンから取った信号と同じ（運転中に押したので、電源の印だけ違う）", () => {
  const cap = (x) => { const b = x.split(" ").map((v) => parseInt(v, 16)); if (!(b[8] & 1)) { b[8] |= 1; b[17] = (b[17] - 1) & 0xff; } return show(b); };
  const h = { mode: "heat", temp: 24, fan: "high" };
  for (const [s, want] of [
    [{ mode: "heat", temp: 24 }, "14 63 00 10 10 FE 0B 41 81 04 00 00 00 00 00 12 03 25"],
    [h, "14 63 00 10 10 FE 0B 41 80 04 08 00 00 00 00 12 03 1E"],
    [{ ...h, swing: true }, "14 63 00 10 10 FE 0B 41 80 04 18 00 00 00 00 12 03 0E"],
    [{ ...h, cut: true }, "14 63 00 10 10 FE 0B 41 80 04 08 00 00 00 00 13 03 1D"],
    [{ ...h, clean: false }, "14 63 00 10 10 FE 0B 41 80 04 08 00 00 00 00 12 02 1F"],
    [{ ...h, sleep: 180 }, "14 63 00 10 10 FE 0B 41 80 14 08 B4 08 00 00 92 03 D2"],
    [{ ...h, sleep: 300 }, "14 63 00 10 10 FE 0B 41 80 14 08 2C 09 00 00 92 03 59"],
    [{ mode: "dry", temp: 25 }, "14 63 00 10 10 FE 0B 41 89 05 00 00 00 00 00 12 03 1C"],
    [{ mode: "dry", temp: 25, gentle: true }, "14 63 00 10 10 FE 0B 41 89 05 00 00 00 00 00 12 07 18"],
  ]) assert.equal(show(acBytes(s)), cap(want), JSON.stringify(s));
  assert.equal(show(decode(acOnce("powerful"))[0].data), "14 63 00 10 10 39 C6");
  assert.equal(show(decode(acOnce("vane"))[0].data), "14 63 00 10 10 6C 93");
  assert.equal(show(decode(lightWave("favorite"))[0].data), "82 6D A2 5D");
});
