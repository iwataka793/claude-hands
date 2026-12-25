import test from "node:test";
import assert from "node:assert/strict";
import { START, devices, queryState, run, HomeError } from "../src/home.js";
import { decode } from "../src/ir.js";

const cmd = (id, c, p, st = START) => run(id, "action.devices.commands." + c, p, st);
const bytes = (w) => decode(w)[0].data;
const err = (f, code) => assert.throws(f, (e) => e instanceof HomeError && e.message === code);

test("暖房 24 度にして → 暖房 24 度が 1 回送られる", () => {
  const a = cmd("ac", "ThermostatSetMode", { thermostatMode: "heat" });
  const b = cmd("ac", "ThermostatTemperatureSetpoint", { thermostatTemperatureSetpoint: 24 }, a.state);
  assert.equal(b.waves.length, 1);
  assert.deepEqual(bytes(b.waves[0]).slice(8, 11), [0x81, 4, 0]);
  assert.equal(queryState("ac", b.state).thermostatTemperatureSetpoint, 24);
});
test("運転ごとに温度を覚えている", () => {
  let s = cmd("ac", "ThermostatTemperatureSetpoint", { thermostatTemperatureSetpoint: 20 }).state;
  s = cmd("ac", "ThermostatSetMode", { thermostatMode: "cool" }, s).state;
  assert.equal(queryState("ac", s).thermostatTemperatureSetpoint, 26);
  s = cmd("ac", "ThermostatSetMode", { thermostatMode: "heat" }, s).state;
  assert.equal(queryState("ac", s).thermostatTemperatureSetpoint, 20);
});
test("止める・送風・自動・除湿", () => {
  assert.deepEqual(bytes(cmd("ac", "OnOff", { on: false }).waves[0]), [0x14, 0x63, 0, 0x10, 0x10, 2, 0xfd]);
  for (const [g, n] of [["fan-only", 3], ["auto", 0], ["dry", 5]]) assert.equal(bytes(cmd("ac", "ThermostatSetMode", { thermostatMode: g }).waves[0])[9], n);
});
test("できないことは、信号を送らずに理由を返す", () => {
  const dry = cmd("ac", "ThermostatSetMode", { thermostatMode: "dry" }).state;
  const auto = cmd("ac", "ThermostatSetMode", { thermostatMode: "auto" }).state;
  err(() => cmd("ac", "SetFanSpeed", { fanSpeed: "high" }, dry), "inDryMode");
  err(() => cmd("ac", "ThermostatTemperatureSetpoint", { thermostatTemperatureSetpoint: 24 }, auto), "inAutoMode");
  err(() => cmd("ac", "ThermostatTemperatureSetpoint", { thermostatTemperatureSetpoint: 40 }), "valueOutOfRange");
  err(() => cmd("nai", "OnOff", { on: true }), "deviceNotFound");
});
test("電気を 50% → 先に点けてから B5", () => {
  const r = cmd("light", "BrightnessAbsolute", { brightness: 50 });
  assert.deepEqual(r.waves.map((w) => bytes(w)[2]), [0xa6, 0xb5]);
  assert.equal(queryState("light", r.state).brightness, 50);
});
test("明るく・暗く は 20% ずつ、暗くしても消えない", () => {
  let s = cmd("light", "OnOff", { on: true }).state;
  for (const want of [80, 60, 40, 20, 10, 10]) {
    s = cmd("light", "BrightnessRelative", { brightnessRelativeWeight: -1 }, s).state;
    assert.deepEqual([s.light.on, s.light.brightness], [true, want]);
  }
});
test("出かける → 電気とエアコンの両方を切る", () => {
  const r = cmd("scene:leave", "ActivateScene", { deactivate: false }, { ...START, light: { on: true, brightness: 100 } });
  assert.equal(r.waves.length, 2);
  assert.deepEqual([r.state.light.on, r.state.ac.on], [false, false]);
});
test("機器の一覧：id が重ならず、元の状態を書き換えない", () => {
  const ids = devices().map((d) => d.id);
  assert.equal(new Set(ids).size, ids.length);
  const before = JSON.stringify(START);
  cmd("ac", "OnOff", { on: true });
  assert.equal(JSON.stringify(START), before);
});

const scene = (id, st = START) => run("scene:" + id, "action.devices.commands.ActivateScene", { deactivate: false }, st);
test("ひかえめ除湿 → そのあとの「除湿」はふつうの除湿に戻る", () => {
  const a = scene("gentle");
  assert.equal(bytes(a.waves[0])[16], 0x07);
  assert.equal(bytes(cmd("ac", "ThermostatSetMode", { thermostatMode: "dry" }, a.state).waves[0])[16], 0x03);
});
test("寝るよ → 豆電球とおやすみ 3 時間", () => {
  const w = scene("bed").waves.map(bytes);
  assert.equal(w[0][2], 0xbc);
  assert.deepEqual([w[1][9] & 0x30, w[1][11] | (w[1][12] << 8)], [0x10, 0x800 | 180]);
});
test("スイングは覚えていて、温度を変えても続く。止めてと言えば止まる", () => {
  let s = scene("swing").state;
  assert.equal(bytes(cmd("ac", "ThermostatTemperatureSetpoint", { thermostatTemperatureSetpoint: 22 }, s).waves[0])[10], 0x10);
  assert.equal(bytes(scene("noswing", s).waves[0])[10], 0);
});
test("タイマーは信号を送らず、時間だけ頼む", () => {
  const r = scene("lightoff30");
  assert.deepEqual([r.waves.length, r.timers], [0, [{ id: "light", minutes: 30 }]]);
});
test("全部のシーンが動き、送る信号はどれも正しい形", () => {
  for (const d of devices().filter((x) => x.id.startsWith("scene:"))) {
    const r = run(d.id, "action.devices.commands.ActivateScene", { deactivate: false }, START);
    for (const w of r.waves) assert.equal(decode(w)[0].rest, 0, d.id);
    assert.ok(r.waves.length || r.timers.length, d.id);
  }
});
test("声の名前が、ほかの名前と重ならない", () => {
  const all = devices().flatMap((d) => [...new Set(d.name.nicknames)]);
  assert.equal(new Set(all).size, all.length);
});
