// RS-WFIREX4 に送る形（TCP 60001）：AA・長さ 2・中身・検算
export function crc8(data) {
  let c = 0;
  for (const b of data) {
    c ^= b;
    for (let i = 0; i < 8; i++) c = (c & 0x80 ? (c << 1) ^ 0x85 : c << 1) & 0xff;
  }
  return c;
}
const h = (a) => a.map((b) => b.toString(16).padStart(2, "0")).join("").toUpperCase();
const two = (n) => [n >> 8, n & 0xff];
export function packet(payload) { return h([0xaa, ...two(payload.length), ...payload, crc8(payload)]); }
export function sendPacket(wave) {
  const w = wave.match(/../g).map((x) => parseInt(x, 16));
  return packet([0x11, 0x00, ...two(w.length), ...w]);
}
export const SENSOR = packet([0x18]);
export const LEARN = packet([0x12]);
