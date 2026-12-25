// 声の言葉の表（docs/VOICE.md）のうち、Google の決まった操作に無いボタンと、まとめて動かす言葉。足すのはここ。
//   do：状態を変えて送る／id・command・params：ふつうの操作／timer：分がたったら切る（0 は取り消し）
import { lightWave, acOnce } from "./ir.js";

const on = (id) => ({ id, command: "OnOff", params: { on: true } });
const off = (id) => ({ id, command: "OnOff", params: { on: false } });
const ac = (change, sleep = 0) => ({ do: (s, send) => { s.ac.on = true; Object.assign(s.ac, change); return { state: s, waves: [send(s.ac, sleep)] }; } });
const once = (k) => ({ do: (s) => ({ state: s, waves: [acOnce(k)] }) });
const light = (cmd, brightness) => ({ do: (s) => { s.light = { on: true, brightness: brightness ?? s.light.brightness }; return { state: s, waves: [lightWave(cmd)] }; } });
const timer = (id, minutes) => ({ timer: { id, minutes } });
const sleepAc = (h) => ac({}, h * 60);

export const SCENES = [
  // エアコン
  { id: "gentle", name: "ひかえめ除湿", also: ["弱い除湿"], steps: [ac({ mode: "dry", gentle: true })] },
  { id: "swing", name: "スイング", also: ["スイング入れて"], steps: [ac({ swing: true })] },
  { id: "noswing", name: "スイング止めて", also: ["スイング切って"], steps: [ac({ swing: false })] },
  { id: "vane", name: "風向き", also: ["風向", "風の向き"], steps: [once("vane")] },
  { id: "powerful", name: "ハイパワー", also: ["パワフル"], steps: [once("powerful")] },
  { id: "cut", name: "電流カット", steps: [ac({ cut: true })] },
  { id: "nocut", name: "電流カット切って", also: ["電流カット解除"], steps: [ac({ cut: false })] },
  { id: "sleep3", name: "エアコンおやすみ3時間", also: ["エアコンおやすみ"], steps: [sleepAc(3)] },
  { id: "sleep5", name: "エアコンおやすみ5時間", steps: [sleepAc(5)] },
  { id: "acoff1", name: "エアコン1時間後に消して", steps: [timer("ac", 60)] },
  { id: "acoff2", name: "エアコン2時間後に消して", steps: [timer("ac", 120)] },
  // 照明
  { id: "night", name: "豆電球", also: ["常夜灯"], steps: [light("night", 10)] },
  { id: "favorite", name: "お好み", also: ["いつもの明るさ"], steps: [light("favorite")] },
  { id: "lightoff30", name: "電気30分後に消して", also: ["電気30分で消して"], steps: [timer("light", 30)] },
  { id: "lightoff60", name: "電気60分後に消して", also: ["電気1時間後に消して"], steps: [timer("light", 60)] },
  { id: "notimer", name: "タイマー取り消し", also: ["タイマー解除"], steps: [timer("ac", 0), timer("light", 0), { do: (s, send) => ({ state: s, waves: s.ac.on ? [send(s.ac)] : [] }) }] },
  // まとめて
  { id: "bed", name: "寝るよ", steps: [light("night", 10), sleepAc(3)] },
  { id: "wake", name: "起きた", steps: [on("light")] },
  { id: "leave", name: "出かける", steps: [off("light"), off("ac")] },
];
