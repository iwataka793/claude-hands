// Google の命令（SYNC・QUERY・EXECUTE）を、家電の状態と赤外線の信号に変える。ここは計算だけ（通信はしない）。
import { MODES, FANS, RANGE, acBytes, acWave, lightWave, brightnessCode } from "./ir.js";
import { SCENES } from "./scenes.js";

export const START = {
  ac: { on: false, mode: "heat", temp: { cool: 26, dry: 25, heat: 24 }, fan: "auto", offset: 0, swing: false, gentle: false, cut: false, clean: true },
  light: { on: false, brightness: 100 },
};

// Google の運転の名前 ⇔ こちらの名前
const G2M = { heat: "heat", cool: "cool", dry: "dry", "fan-only": "fan", auto: "auto" };
const M2G = Object.fromEntries(Object.entries(G2M).map(([g, m]) => [m, g]));
const FAN_WORDS = {
  auto: ["自動", "おまかせ"], quiet: ["静か", "静音"], low: ["微風", "微"], medium: ["弱", "弱風"], high: ["強", "強風"],
};
const FAN_ORDER = ["quiet", "low", "medium", "high"];

class HomeError extends Error {}
const fail = (code) => { throw new HomeError(code); };

export function devices() {
  const base = (id, type, traits, name, nicknames, attributes = {}) => ({
    id, type: "action.devices.types." + type, traits: traits.map((t) => "action.devices.traits." + t),
    name: { name, nicknames: [name, ...nicknames] }, willReportState: false, attributes,
  });
  return [
    base("ac", "AC_UNIT", ["OnOff", "TemperatureSetting", "FanSpeed"], "エアコン", ["クーラー", "暖房"], {
      availableThermostatModes: ["off", "on", "heat", "cool", "dry", "fan-only", "auto"],
      thermostatTemperatureUnit: "C",
      thermostatTemperatureRange: { minThresholdCelsius: 16, maxThresholdCelsius: 30 },
      availableFanSpeeds: {
        ordered: false,
        speeds: Object.keys(FANS).map((k) => ({
          speed_name: k,
          speed_values: [{ speed_synonym: FAN_WORDS[k], lang: "ja" }, { speed_synonym: [k], lang: "en" }],
        })),
      },
    }),
    base("light", "LIGHT", ["OnOff", "Brightness"], "電気", ["照明", "ライト"]),
    ...SCENES.map((s) => base("scene:" + s.id, "SCENE", ["Scene"], s.name, s.also ?? [], { sceneReversible: false })),
  ];
}

export function queryState(id, st, room) {
  if (id === "ac") {
    const { on, mode, temp, fan } = st.ac;
    const out = { online: true, on, thermostatMode: on ? M2G[mode] : "off", currentFanSpeedSetting: fan };
    if (temp[mode] !== undefined) out.thermostatTemperatureSetpoint = temp[mode];
    if (room) { out.thermostatTemperatureAmbient = room.temp; out.thermostatHumidityAmbient = Math.round(room.humidity); }
    return out;
  }
  if (id === "light") return { online: true, on: st.light.on, brightness: st.light.brightness };
  if (id.startsWith("scene:") && SCENES.some((s) => "scene:" + s.id === id)) return { online: true };
  return { online: false, errorCode: "deviceNotFound", status: "ERROR" };
}

export const acSend = (ac, sleep = 0) => acWave(acBytes(ac.on ? { ...ac, temp: ac.temp[ac.mode], sleep } : { mode: "off" }));
const clone = (x) => structuredClone(x);
const setTemp = (ac, t) => {
  if (ac.mode === "auto") fail("inAutoMode");
  if (ac.mode === "fan") fail("inFanOnlyMode");
  const [lo, hi] = RANGE[ac.mode];
  t = Math.round(t);
  if (t < lo || t > hi) fail("valueOutOfRange");
  ac.temp[ac.mode] = t;
  ac.on = true;
};

// 1 つの命令 → { state: 次の状態, waves: 送る波形の並び }。できない命令は HomeError
export function run(id, command, p, st) {
  const s = clone(st), name = command.replace("action.devices.commands.", "");
  if (id === "ac") {
    const ac = s.ac;
    switch (name) {
      case "OnOff": ac.on = !!p.on; break;
      case "ThermostatSetMode":
        if (p.thermostatMode === "off") ac.on = false;
        else {
          if (p.thermostatMode === "dry") ac.gentle = false; // 「除湿」はふつうの除湿。ひかえめは言葉を分けてある
          if (p.thermostatMode !== "on") ac.mode = G2M[p.thermostatMode] ?? fail("transientError");
          ac.on = true;
        }
        break;
      case "ThermostatTemperatureSetpoint": setTemp(ac, p.thermostatTemperatureSetpoint); break;
      case "TemperatureRelative":
        setTemp(ac, (ac.temp[ac.mode] ?? 0) + (p.thermostatTemperatureRelativeDegree ?? Math.sign(p.thermostatTemperatureRelativeWeight ?? 0)));
        break;
      case "SetFanSpeed":
        if (!(p.fanSpeed in FANS)) fail("transientError");
        if (ac.mode === "dry" && p.fanSpeed !== "auto") fail("inDryMode");
        ac.fan = p.fanSpeed;
        ac.on = true;
        break;
      case "SetFanSpeedRelative": {
        if (ac.mode === "dry") fail("inDryMode");
        const i = ac.fan === "auto" ? 1 : FAN_ORDER.indexOf(ac.fan), d = Math.sign(p.fanSpeedRelativeWeight ?? p.fanSpeedRelativePercent ?? 0);
        ac.fan = FAN_ORDER[Math.min(3, Math.max(0, i + d))];
        ac.on = true;
        break;
      }
      default: fail("functionNotSupported");
    }
    return { state: s, waves: [acSend(ac)] };
  }
  if (id === "light") {
    const l = s.light;
    const bright = (pct) => {
      pct = Math.min(100, Math.max(0, pct));
      if (pct === 0) { l.on = false; return [lightWave("off")]; }
      l.on = true;
      l.brightness = Math.min(100, Math.max(10, Math.round(pct / 10) * 10));
      // 消えている間は明るさの指定が効かない。本物のリモコンで消されていることもあるので、必ず先に点ける
      return l.brightness === 100 ? [lightWave("on")] : [lightWave("on"), lightWave(brightnessCode(l.brightness))];
    };
    switch (name) {
      case "OnOff":
        l.on = !!p.on;
        if (l.on) l.brightness = 100;
        return { state: s, waves: [lightWave(l.on ? "on" : "off")] };
      case "BrightnessAbsolute": return { state: s, waves: bright(p.brightness) };
      case "BrightnessRelative": {
        const step = p.brightnessRelativePercent ?? Math.sign(p.brightnessRelativeWeight ?? 0) * 20;
        return { state: s, waves: bright(Math.max(10, (l.on ? l.brightness : 100) + step)) };
      }
    }
    fail("functionNotSupported");
  }
  const scene = SCENES.find((x) => "scene:" + x.id === id);
  if (scene && name === "ActivateScene") {
    if (p.deactivate) fail("functionNotSupported");
    let cur = s;
    const waves = [], timers = [];
    for (const step of scene.steps) {
      if (step.timer) { timers.push(step.timer); continue; }
      if (step.do) {
        const r = step.do(clone(cur), acSend);
        cur = r.state;
        waves.push(...r.waves);
        continue;
      }
      const r = run(step.id, "action.devices.commands." + step.command, step.params, cur);
      cur = r.state;
      waves.push(...r.waves);
    }
    return { state: cur, waves, timers };
  }
  fail(scene ? "functionNotSupported" : "deviceNotFound");
}

export { HomeError };
