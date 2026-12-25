// 家のマイコンの役をする、PC・試験用の中継。クラウドから届いた形をそのまま RS-WFIREX4 へ渡す。
// 使い方：RELAY_KEY=… node tools/relay.js wss://…/relay 192.168.x.x
import net from "node:net";
import WebSocket from "ws";
import { SENSOR } from "../src/packet.js";

export function talk(host, hexStr, port = 60001) {
  return new Promise((ok) => {
    const s = net.connect({ host, port, timeout: 4000 }, () => s.write(Buffer.from(hexStr, "hex")));
    s.once("data", (d) => { ok(d); s.destroy(); });
    s.once("timeout", () => { ok(null); s.destroy(); });
    s.once("error", () => ok(null));
  });
}
export function relay(url, key, host, port) {
  let ws, stop = false;
  const open = () => {
    ws = new WebSocket(url, { headers: { authorization: "Bearer " + key } });
    const room = async () => {
      const r = await talk(host, SENSOR, port);
      if (r?.length >= 12 && ws.readyState === 1) ws.send(JSON.stringify({ humidity: r.readUInt16BE(5) / 10, temp: r.readUInt16BE(7) / 10 }));
    };
    let every;
    ws.on("open", () => { room(); every = setInterval(room, 300e3); });
    ws.on("message", async (m) => {
      if (String(m) === "pong") return;
      const { id, send } = JSON.parse(m);
      let ok = true;
      for (const x of send) { const r = await talk(host, x, port); ok &&= !!r && r[3] === 0x11 && r[4] === 0; }
      ws.send(JSON.stringify({ id, ok }));
    });
    ws.on("close", () => { clearInterval(every); if (!stop) setTimeout(open, 2000); });
    ws.on("error", (e) => console.error("つなげない", e.message));
  };
  open();
  return () => { stop = true; ws.close(); };
}
if (process.argv[2] && import.meta.url === new URL("file://" + process.argv[1]).href) relay(process.argv[2], process.env.RELAY_KEY, process.argv[3]);
