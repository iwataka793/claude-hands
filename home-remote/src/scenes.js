// 声の言葉の表（docs/VOICE.md）のうち、Google の決まった操作に無いボタンと、まとめて動かす言葉。
// 本物のリモコンから信号を取ったら、ここに足す。
import { lightWave } from "./ir.js";

const night = { wave: lightWave("night"), set: (s) => ({ ...s, light: { on: true, brightness: 10 } }) };
const lightOn = { id: "light", command: "OnOff", params: { on: true } };
const lightOff = { id: "light", command: "OnOff", params: { on: false } };
const acOff = { id: "ac", command: "OnOff", params: { on: false } };

export const SCENES = [
  { id: "night", name: "豆電球", also: ["常夜灯"], steps: [night] },
  { id: "wake", name: "起きた", steps: [lightOn] },
  { id: "leave", name: "出かける", steps: [lightOff, acOff] },
];
