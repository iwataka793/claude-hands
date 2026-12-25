# home-remote：エアコンと照明を、自作の Google 連携で細かく動かす

Google Home（声・アプリ）→ `src/worker.js`（Cloudflare Workers）→ 家のマイコン（WebSocket）→ RS-WFIREX4（TCP 60001）→ 家電

- `src/ir.js`：赤外線の信号を組み立てる・読み解く
- `src/home.js`：Google の命令 → 家電の状態と信号
- `src/scenes.js`：言葉の表（`docs/VOICE.md`）のうち、Google に無いボタンと、まとめて動かす言葉。足すのはここ
- `tools/relay.js`：マイコンの代わりに PC で動かす中継／`tools/e2e.js`：丸ごとの試験

秘密の値は `wrangler secret put` で入れる（名前は `wrangler.toml`）。repo には書かない。
