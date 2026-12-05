# claude-hands（クロードハンド）

Claude が PC・iPhone・ブラウザ（Chrome）を見て・動かすための道具と、iPhone アプリ開発の仕組み。2026-11-26 に iphone-dev-kit から名前を変えた。

Windows と Claude で iPhone アプリを作るための道具箱です。Mac は使いません。
コードは GitHub に置き、ビルドは GitHub Actions のクラウドの Mac で行い、iPhone には SideStore / LiveContainer で入れます。

## 中身

| フォルダ | 役割 | 確かめ方 |
| --- | --- | --- |
| `Core/` | iPhone に依存しないロジック | `swift test`（Linux / Windows / Mac） |
| `App/` | iPhone の画面と機能（SwiftUI） | クラウドのシミュレーター、実機 |
| `App/UITests/` | シミュレーターで実際に操作するテスト | Actions で自動実行、スクリーンショットを保存 |
| `scripts/` | Actions で使う補助スクリプト。`scripts/pc/` は道具が無いときの古い台本（go.bat + plan.json。docs/GOBAT.md） | |
| `docs/` | 手順書と記録。**どれを読むかは docs/OPERATIONS.md の頭の「md の地図」**。Claude は CLAUDE.md の「最初にやること」から | |
| `tools/iphone-mcp/` | Claude が iPhone を見て・動かす道具（Claude デスクトップの拡張機能。手順は docs/MCP.md） | Actions で試験 → Releases `mcp-N` |
| `tools/pc-mcp/` | Claude が PC と Chrome を見て・動かす道具（拡張機能＋常駐役。手順は docs/PC.md） | Actions で Windows の通し試験 → Releases `pc-N` |
| `tools/switch-window/`・`tools/hands-window/` | スイッチと「許可しますか？」の窓・LIVE と TRY の窓（Go ＋ Wails。pc-switch.zip に入る） | Actions で試験 |
| `tools/research/` | 操作研究（ブラウザのゲームを動かす選手）。作業は stage/research-1 | |
| `tools/sim/` | iPhone のシミュレーター（x86sim）の確かめ | |
| `tools/switch-app/` | 予備の PowerShell のスイッチの窓（今の窓は tools/switch-window） | PC で確かめた |
| `tools/pc-settings/` | PC の設定の点検と戻し（いまは新しい Outlook の通知・自動起動） | PC で確かめた |
| `tools/lc-install/`・`tools/wda-sidestore/` | LiveContainer への入れ替え・WebDriverAgent を SideStore 向けにする道具 | |

## 試作1：スワイプ

画面をスワイプすると、向き（下スワイプ・上スワイプなど）が1行ずつ出ます。
同じ内容が iPhone のシステムログに `DEVKIT swipe=...` として出るので、PC の go-ios で確かめられます。
画面下の端からのスワイプは、1回目をアプリが受け取ります（2回目でホームに戻る）。

## iPhone に入れる

1. iPhone の Safari で最新の IPA をダウンロード：
   `https://github.com/iwataka793/claude-hands/releases/latest/download/DevKit.ipa`
2. LiveContainer（または SideStore）でその IPA を開いて入れる
3. 画面下の `build:` の文字が、GitHub の最新コミットの番号と同じなら最新版

## 自動ビルド

- `Core/` を変えると：Linux でロジックのテスト（`core-tests.yml`）
- `App/` か `Core/` を変えて main に push すると：Mac でシミュレーターの UI テスト → 署名なし IPA → Releases（`ios.yml`）

## 決まりごと

- この リポジトリは公開。パスワード、トークン、API キー、会社や仕事の情報、個人情報は入れない（秘密は GitHub の Secrets に置く）
- 頼まれていない機能は足さない
- 分かったこと・変えたことは `docs/LOG.md` に書く
