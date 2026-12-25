// Google Home ⇔ 家のマイコンの中継（Cloudflare Workers）。
// 入口は 4 つだけ：/oauth/auth（つなぐ画面）・/oauth/token・/smarthome（Google の命令）・/relay（家のマイコン）
import { DurableObject } from "cloudflare:workers";
import { START, devices, queryState, run, HomeError } from "./home.js";
import { sendPacket } from "./packet.js";

const enc = new TextEncoder();
const hexOf = (buf) => [...new Uint8Array(buf)].map((b) => b.toString(16).padStart(2, "0")).join("");
const sha = async (s) => hexOf(await crypto.subtle.digest("SHA-256", enc.encode(s)));
const token = () => hexOf(crypto.getRandomValues(new Uint8Array(32)));
// 長さや違う位置から中身を当てられないように、どちらも要約してから比べる
const same = async (a, b) => {
  if (!b) return false; // 秘密の値が入っていなければ、誰も通さない
  const [x, y] = await Promise.all([crypto.subtle.digest("SHA-256", enc.encode(a ?? "")), crypto.subtle.digest("SHA-256", enc.encode(b))]);
  return crypto.subtle.timingSafeEqual(x, y);
};
const json = (o, status = 200) => Response.json(o, { status, headers: { "cache-control": "no-store" } });
const bearer = (req) => /^Bearer (\S+)$/.exec(req.headers.get("authorization") ?? "")?.[1];
const esc = (s) => String(s).replace(/[&<>"']/g, (c) => `&#${c.charCodeAt(0)};`);

const page = (q, msg = "") => new Response(`<!doctype html><html lang="ja"><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1">
<title>家のリモコン</title><style>body{font:17px system-ui;max-width:22em;margin:18vh auto;padding:0 1.2em}input,button{font:inherit;width:100%;box-sizing:border-box;padding:.7em;margin:.4em 0;border-radius:.6em;border:1px solid #999}button{background:#5b3fd6;color:#fff;border:0}p.e{color:#c22}</style>
<h1>家のリモコン</h1><p>Google Home とつなぎます。合言葉を入れてください。</p>${msg && `<p class="e">${esc(msg)}</p>`}
<form method="post"><input type="password" name="pass" autocomplete="current-password" required autofocus aria-label="合言葉">
${["client_id", "redirect_uri", "state"].map((k) => `<input type="hidden" name="${k}" value="${esc(q.get(k) ?? "")}">`).join("")}<button>つなぐ</button></form></html>`,
  { status: msg ? 403 : 200, headers: { "content-type": "text/html; charset=utf-8", "cache-control": "no-store", "content-security-policy": "default-src 'none'; style-src 'unsafe-inline'; frame-ancestors 'none'", "referrer-policy": "no-referrer" } });

export default {
  async fetch(req, env) {
    const { pathname } = new URL(req.url);
    if (!["/oauth/auth", "/oauth/token", "/smarthome", "/relay"].includes(pathname)) return new Response("not found", { status: 404 });
    if (pathname === "/relay" && !(await same(bearer(req), env.RELAY_KEY))) return new Response("no", { status: 401 });
    return env.HOME.get(env.HOME.idFromName("home")).fetch(req);
  },
};

export class Home extends DurableObject {
  constructor(ctx, env) {
    super(ctx, env);
    this.kv = ctx.storage.kv;
    this.waiting = new Map();
    this.queue = Promise.resolve();
    // 「生きているか」の合図は、眠ったまま自動で返す（料金の時間に入らない）
    ctx.setWebSocketAutoResponse(new WebSocketRequestResponsePair("ping", "pong"));
  }

  async fetch(req) {
    const { pathname, searchParams } = new URL(req.url);
    if (pathname === "/relay") return this.relay(req);
    if (pathname === "/oauth/auth") return this.auth(req, searchParams);
    if (pathname === "/oauth/token" && req.method === "POST") return this.token(req);
    if (pathname === "/smarthome" && req.method === "POST") return this.google(req);
    return new Response("no", { status: 405 });
  }

  // ---- 家のマイコンとのつなぎ ----
  relay(req) {
    if (req.headers.get("upgrade") !== "websocket") return new Response("websocket だけ", { status: 426 });
    const [client, server] = Object.values(new WebSocketPair());
    for (const old of this.ctx.getWebSockets()) old.close(1000, "新しいつなぎに替えた");
    this.ctx.acceptWebSocket(server);
    console.log("relay つながった");
    return new Response(null, { status: 101, webSocket: client });
  }
  webSocketMessage(ws, msg) {
    let m;
    try { m = JSON.parse(msg); } catch { return; }
    if (m.id && this.waiting.has(m.id)) this.waiting.get(m.id)(m.ok === true);
    if (typeof m.temp === "number" && typeof m.humidity === "number") this.kv.put("room", { temp: m.temp, humidity: m.humidity, at: Date.now() });
  }
  webSocketClose(ws, code) { ws.close(); console.log("relay 切れた", code); }

  async sendHome(waves) {
    const ws = this.ctx.getWebSockets().find((w) => w.readyState === WebSocket.OPEN);
    if (!ws) return false;
    const id = crypto.randomUUID();
    const done = new Promise((ok) => {
      this.waiting.set(id, ok);
      setTimeout(() => ok(false), 6000);
    });
    ws.send(JSON.stringify({ id, send: waves.map(sendPacket) }));
    try { return await done; } finally { this.waiting.delete(id); }
  }

  // ---- Google の命令 ----
  async google(req) {
    const t = bearer(req);
    const rec = t && this.kv.get("access:" + (await sha(t)));
    if (!rec || rec.until < Date.now()) return json({ error: "invalid_token" }, 401);
    const body = await req.json().catch(() => null), input = body?.inputs?.[0];
    if (!input) return json({ error: "bad_request" }, 400);
    const reply = (payload) => json({ requestId: body.requestId, payload });
    switch (input.intent) {
      case "action.devices.SYNC": return reply({ agentUserId: "home", devices: devices() });
      case "action.devices.QUERY": {
        const st = this.kv.get("state") ?? START, r = this.kv.get("room");
        const room = r && Date.now() - r.at < 20 * 60e3 ? r : null;
        return reply({ devices: Object.fromEntries(input.payload.devices.map(({ id }) => [id, { status: "SUCCESS", ...queryState(id, st, room) }])) });
      }
      case "action.devices.EXECUTE": {
        // 続けて来た命令が混ざらないように、1 つずつ順に動かす
        const work = this.queue.then(() => this.execute(input.payload.commands));
        this.queue = work.catch(() => {});
        return reply({ commands: await work });
      }
      case "action.devices.DISCONNECT":
        for (const [k] of this.kv.list({ prefix: "access:" })) this.kv.delete(k);
        for (const [k] of this.kv.list({ prefix: "refresh:" })) this.kv.delete(k);
        return json({});
    }
    return reply({ errorCode: "notSupported" });
  }

  async execute(commands) {
    const out = [];
    for (const c of commands) for (const { id } of c.devices) for (const e of c.execution) {
      const st = this.kv.get("state") ?? START;
      let res;
      try {
        const r = run(id, e.command, e.params ?? {}, st);
        // 家まで届いたと返事が来たときだけ、状態を変える
        if (!r.waves.length || (await this.sendHome(r.waves))) {
          this.kv.put("state", r.state);
          await this.setTimers(st, r);
          res = { ids: [id], status: "SUCCESS", states: queryState(id, r.state) };
        } else res = { ids: [id], status: "ERROR", errorCode: "deviceOffline" };
      } catch (x) {
        if (!(x instanceof HomeError)) console.error("予想外", x?.message);
        res = { ids: [id], status: "ERROR", errorCode: x instanceof HomeError ? x.message : "transientError" };
      }
      console.log(id, e.command.split(".").pop(), res.status, res.errorCode ?? "");
      out.push(res);
    }
    return out;
  }

  // ---- 時間がたったら切る ----
  async setTimers(before, { state, timers = [] }) {
    const t = this.kv.get("timers") ?? {};
    for (const id of ["ac", "light"]) if (before[id].on && !state[id].on) delete t[id]; // 先に切ったら、残っている分は消す
    for (const { id, minutes } of timers) minutes ? (t[id] = Date.now() + minutes * 60e3) : delete t[id];
    this.kv.put("timers", t);
    const next = Math.min(...Object.values(t));
    if (Number.isFinite(next)) await this.ctx.storage.setAlarm(next); else await this.ctx.storage.deleteAlarm();
  }
  async alarm() {
    const t = this.kv.get("timers") ?? {};
    for (const [id, at] of Object.entries(t)) if (at <= Date.now() + 500) {
      const [r] = await this.execute([{ devices: [{ id }], execution: [{ command: "action.devices.commands.OnOff", params: { on: false } }] }]);
      const left = this.kv.get("timers") ?? {};
      // 家につながらなければ 1 分おきにやり直し、10 分たったらあきらめる
      if (r.status === "SUCCESS" || Date.now() - at > 600e3) delete left[id]; else left[id] ??= at;
      this.kv.put("timers", left);
    }
    const next = Math.min(...Object.values(this.kv.get("timers") ?? {}));
    if (Number.isFinite(next)) await this.ctx.storage.setAlarm(Math.max(next, Date.now() + 60e3));
  }

  // ---- Google とつなぐ（OAuth の認可コードの流れ） ----
  async auth(req, q) {
    if (req.method === "POST") q = new URLSearchParams(await req.text());
    else if (req.method !== "GET") return new Response("no", { status: 405 });
    const p = this.env.GOOGLE_PROJECT, back = q.get("redirect_uri");
    const okBack = p && [`https://oauth-redirect.googleusercontent.com/r/${p}`, `https://oauth-redirect-sandbox.googleusercontent.com/r/${p}`].includes(back);
    if (!okBack || !(await same(q.get("client_id"), this.env.CLIENT_ID))) return new Response("つなぎ先が違います", { status: 400 });
    if (req.method === "GET") return page(q);
    const lock = this.kv.get("lock") ?? { n: 0, until: 0 };
    if (lock.until > Date.now()) return page(q, "まちがいが続いたので、15 分止めています");
    if (!(await same(q.get("pass"), this.env.LOGIN_PASS))) {
      const n = lock.n + 1;
      this.kv.put("lock", n >= 5 ? { n: 0, until: Date.now() + 15 * 60e3 } : { n, until: 0 });
      return page(q, "合言葉が違います");
    }
    this.kv.delete("lock");
    const code = token();
    this.kv.put("code:" + (await sha(code)), { until: Date.now() + 10 * 60e3, back });
    const to = new URL(back);
    to.searchParams.set("code", code);
    to.searchParams.set("state", q.get("state") ?? "");
    return new Response(null, { status: 302, headers: { location: to.href, "cache-control": "no-store" } });
  }

  async token(req) {
    const q = new URLSearchParams(await req.text());
    if (!(await same(q.get("client_id"), this.env.CLIENT_ID)) || !(await same(q.get("client_secret"), this.env.CLIENT_SECRET))) return json({ error: "invalid_client" }, 401);
    const access = token(), answer = { token_type: "Bearer", access_token: access, expires_in: 3600 };
    if (q.get("grant_type") === "authorization_code") {
      const key = "code:" + (await sha(q.get("code") ?? "")), rec = this.kv.get(key);
      this.kv.delete(key); // 1 回しか使えない
      if (!rec || rec.until < Date.now() || rec.back !== q.get("redirect_uri")) return json({ error: "invalid_grant" }, 400);
      answer.refresh_token = token();
      this.kv.put("refresh:" + (await sha(answer.refresh_token)), { at: Date.now() });
    } else if (q.get("grant_type") === "refresh_token") {
      if (!this.kv.get("refresh:" + (await sha(q.get("refresh_token") ?? "")))) return json({ error: "invalid_grant" }, 400);
    } else return json({ error: "unsupported_grant_type" }, 400);
    for (const [k, v] of this.kv.list({ prefix: "access:" })) if (v.until < Date.now()) this.kv.delete(k);
    this.kv.put("access:" + (await sha(access)), { until: Date.now() + 3600e3 });
    return json(answer);
  }
}
