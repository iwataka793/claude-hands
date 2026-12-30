# 運用の手順書（Claude 向け）

**名前**：claude-hands（クロードハンド。2026-11-26 に iphone-dev-kit から変えた）。カオルは「クロードハンドで〜」とも、ふつうに「PC の〜を見て」とも頼む。どちらでもこの道具を使う

この repo で iPhone アプリを作るときに、Claude が道具を使いこなすための手順書です。
この repo には、iPhone アプリの開発のほかに、**Claude が PC と iPhone を見て・動かす道具**（拡張機能 2 つ：iPhone の道具 [MCP.md](MCP.md)・PC の道具 [PC.md](PC.md)）と、カオルが任せる範囲を決める**スイッチの窓**（tools/switch-app）も入っている。PC の容量・不具合・片付け・アプリの出し入れも、この repo の PC の道具でやる。
新しいセッションでは、まずこれを全部読んでから作業します。経過・分かったことの記録は [LOG.md](LOG.md)（新しいものが上）。

- 「未検証」と書いてある所は、まだ実機で確かめていない。使う前に記録を取って確かめる
- 手順が変わったら、この文書も同じコミットで直す

### md の地図（どれを・いつ読むか。2026-12-05 に整理した）

| ファイル | 中身 | いつ読む |
| --- | --- | --- |
| `CLAUDE.md`（repo の一番上） | Claude の動き方の決まりだけ（変える前はカオルに聞く） | いつも（自動で読まれる） |
| `docs/OPERATIONS.md`（これ） | 全体の形・PC の置き場所・開発の 1 周・x86sim・OneDrive・残りの作業 | 新しいセッションの最初に全部 |
| `docs/LOG.md` | 経過の記録（**12 月から**。新しいものが上） | 最初に上の方（最近の数件）。11 月の分は `docs/log/2026-11.md` |
| `docs/PC.md` | PC とブラウザの道具（pc_・browser_・hands）の使い方・スイッチと許可・箱・取り置き・容量の点検 | PC かブラウザを使う前に、要る章だけ |
| `docs/MCP.md` | iPhone の道具（iphone_）の使い方・台本・ロック・Wi-Fi・バックアップ | iPhone を使う前に、要る章だけ |
| `docs/CHECK-ALL.md` | まだ試していない所の一覧（日にちが決まっているものもある） | 点検をするとき・入れ替えのあと |
| `docs/ASK-DESIGN.md` | 守りと窓の設計（作った）・**容量と置き場所の決まり** | 容量・置き場所・守りを変えるとき |
| `docs/LINK-DESIGN.md` | 3 つの手の連動の設計（作った）・iPhone を中から扱う | 連動・iPhone の中を扱うとき |
| `docs/IPHONE-API-DESIGN.md` | iPhone を外から API で呼ぶ設計（一部作った） | iPhone の台本・API の続きのとき |
| `docs/RESEARCH-DESIGN.md` | 操作研究の設計（**新しい版はブランチ stage/research-1**） | 操作研究の続きのとき（そのブランチで） |
| `docs/REMOTE-DESIGN.md` | スマホから家の PC の claude-hands を使う設計（作っている途中）・PC の電源と自動起動の決まり | 遠隔で使う形・PC の電源の話のとき |
| `docs/CAPABILITY-MAP.md` | iPhone で何と何を組み合わせると何ができるか（調べた一覧・★確かめ済み ☆まだ）。アプリどうしをつなぐ・疑似 API の前に読む | iPhone の連携・自動化を考えるとき |
| `docs/GOBAT.md` | 道具が無いときの古いやり方（go.bat・plan.json） | iPhone の道具が使えないときだけ |
| `README.md` | repo の中身（フォルダの役割） | 人向け。Claude は読まなくてよい |

- 設計の md（〜-DESIGN.md）は「なぜこう作ったか」の元。**今の使い方は PC.md・MCP.md が正**。食い違ったら PC.md・MCP.md と実機の記録に合わせ、設計の md の頭の「今の状態」を直す
- 道具の名前は 2026-11-29 に 30 個にまとめた（PC 15・iPhone 15）。古い記録に出る pc_disk・pc_ui_do・iphone_tap などは、今の pc_check・pc_do・iphone_do の中の手（PC.md・MCP.md の道具の表）

---

## 1. 全体の形

```
[GitHub]  iwataka793/claude-hands（公開）
   ├─ Actions ios.yml   … main への push で DevKit をビルド → シミュレーターで UI テスト → Releases に build-N（最新版）
   ├─ Actions wda.yml   … WebDriverAgent をビルド → Releases に wda-N（最新版にはしない）
   └─ Actions core-tests.yml … Core/ のテスト（Linux）

[Windows PC]（カオルの PC。Claude はデスクトップアプリ経由でつなぐ）。置き場所の全部と、それぞれ何かは 1-1
   ├─ %USERPROFILE%\devkit\go-ios\ios.exe   … iPhone とやりとりする道具（go-ios v1.3.2）
   ├─ %USERPROFILE%\devkit\switch-app\     … 予備のスイッチの窓（PowerShell。今の窓は devkit\hands\claude-hands-switch.exe）
   ├─ %USERPROFILE%\devkit\pc-agent\ ・hands\ ・iphone-mcp\ … 道具の常駐役・窓・記録
   ├─ %USERPROFILE%\devkit\setup\          … ID などの設定 config.ps1（公開 repo に入れない）と古いやり方の go.bat（GOBAT.md）
   ├─ WSL の Ubuntu-24.04                  … iPhone のシミュレーター（x86sim）と xtool（3-5c）
   └─ OneDrive（rclone の onedrive:）      … 控え（1_バックアップ）と、PC から移したもの（2_移したデータ。入れ直し用・研究の材料など）（3-5d）

[iPhone 16e / iOS 27.2.1]（USB で PC につなぐ）
   ├─ LiveContainer … 自作アプリ（DevKit など）はこの中で動かす。SideStore も中に同梱
   ├─ SideStore     … 無料 Apple ID で署名・7 日ごとの更新（LiveContainer と WebDriverAgent）
   ├─ LocalDevVPN   … SideStore が iPhone 自身にインストールするための VPN
   └─ WebDriverAgent（WebDriverAgentRunner-Runner）… PC から画面を操作するための部品
```

Claude の手元のシェル（Bash）はクラウドの Linux で、PC ではない。PC と iPhone には次の道具で触る（速い順）。

- **PC の道具**（`pc_` で始まる。[PC.md](PC.md)）：PowerShell・容量・不具合の記録・アプリ・ファイル・ごみ箱・画面・窓の部品。PC の作業はまずこれ
- **iPhone の道具**（`iphone_` で始まる。[MCP.md](MCP.md)）：画面・タップ・打つ・ログ・アプリの起動・中のファイル・LiveContainer への入れ替えなど。iPhone の作業はまずこれ
- **ブラウザの道具**（`browser_` で始まる。PC の道具の中。[PC.md](PC.md) の「ブラウザ」）：カオルのいつもの Chrome を、画面を撮らずに文字と番号で読み（browser_read）、何手もまとめて動かす（browser_do）。Chrome の作業はまずこれ。Claude in Chrome・内蔵ブラウザより速い。スイッチは PC と別の「ブラウザ」（許可は共通）
- ファイルを置く・読む（デスクトップアプリの橋渡し：device_commit_files・device_stage_files）
- 画面を見てクリックする（computer use）：上の道具でできないときだけ
- **作業のまとまり（hands）**：PC・ファイル・iPhone の中身を変える作業と、**iPhone の画面を何手も動かす作業**は、始める前に `hands action=start title=…`、終わったら `hands action=done`（DONE の報告をカオルに見せる）。iPhone の自動ロックは、この間だけ道具が「なし」にして done で戻す（2026-12-07〜。[MCP.md](MCP.md)「処理中にロックさせない」）。戻すときは `hands action=undo task=…`（[PC.md](PC.md) の「作業のまとまり」）
- **PC が眠っていて道具が見えないとき**：カオルに「起こして」と頼む前に、home-remote の `wake` の枝に push して聞く（LOG.md の 2026-12-26 16:05）。「はい」で起きて、Claude デスクトップも自分で開く
- どの道具も、カオルのスイッチ（デスクトップの「Claude 操作スイッチ」）の範囲でだけ動く。足りないと「許可しますか？」の窓が出る

---

### 1-1. PC のどこに何があるか（2026-11-25 に整理した）

カオルに「これは何？」と聞かれたら、この表で答える。前にあって今は無いもの（Docker・古い .bat など）は log/2026-11.md の 2026-11-25。ここに無いものは、開発とは関係のないカオルのもの（勝手に動かさない）。

| 場所 | 中身 | 消してよいか |
| --- | --- | --- |
| デスクトップ「Claude 操作スイッチ」 | スイッチの窓を開くショートカット（アイコンは緑と灰色のスイッチ 2 つ） | 消してもよい（pc-setup.bat を動かすとまた作る） |
| `devkit\switch-app\` | 予備のスイッチの窓（devkit-switch.ps1 / .vbs / .ico。`/old` で開く）。アイコンはデスクトップのショートカットも使う | 消さない |
| `devkit\requests\` | Claude の道具がスイッチ不足のときに置く「頼み」と、窓の返事（*.answer.json） | 消さない |
| `devkit\iphone-mcp\` | iPhone の道具の状態：mode.txt（スイッチ）・last-used.txt・server.log・logs\（iPhone のログ。100 MB ずつ回して 2 つまで。mcp-25 から）・backup\（LiveContainer に入れ替える前の DevKit の控え）・files\ | 消さない（backup の古いものは消してよい） |
| `devkit\pc-agent\` | PC の道具の常駐役（pc-agent.exe）・スイッチ（mode.txt）・合言葉（token.txt）・記録（audit.log・agent.log） | 消さない |
| `%ProgramData%\pc-agent\allow.txt` | 10 分の許可（管理者しか書けない場所） | 触らない |
| `devkit\hands\` | 作業のまとまり：timeline\（TIMELINE）・task.json（今の作業）・done\（DONE の報告）・git-folders.txt（Git で記録するフォルダ）・claude-hands-live.exe（LIVE の窓。スタートアップの「claude-hands LIVE」から起動）・claude-hands-switch.exe（スイッチと「許可しますか？」の窓。デスクトップの「Claude 操作スイッチ」）・asks.jsonl（許可・断るの記録）・tests\（試しの台本） | 消さない |
| `devkit\downloads\` | Claude が落としたもの（2026-11-28 から。カオルのダウンロードには置かない）。作業の終わりに分ける：取り直せるもの → 消す／結果・材料 → OneDrive の `2_移したデータ（本体はクラウドだけ）/claude-hands/datasets/`／次も使うもの → 残す。分け忘れが 14 日たったら容量の点検が取り置きへ（2026-12-05 変えた） | Claude が片付ける |
| `devkit\backup\` | バックアップの台本と結果（2026-11-27）：setup-restore.ps1（システムの保護の設定。管理者で 1 回）・onedrive-policy.ps1（OneDrive のフォルダの移動を止めるポリシー。管理者で 1 回）・copy-onedrive.ps1（OneDrive\1_バックアップ（PC の控え）\PC-Backup へ写す。毎時）・restore-test.ps1（戻す練習。管理者で読むだけ）と、それぞれの結果の .txt / .log | 消さない |
| `%ProgramData%\claude-hands\` | 守りの場所（pc-15 から。pc-setup.bat が UAC で作る）：holding（取り置き。Claude は入れるだけ）・status（毎日の点検の結果）・bin（点検の台本） | 触らない（取り置きから戻すのはカオル） |
| 予定のタスク `\claude-hands\` | RestorePoint（SYSTEM・毎日 12:00 に復元ポイント・30 日たった取り置きを消す・status\daily.txt に結果。pc-15 から台本は bin\hands-daily.ps1）・CopyToOneDrive（カオル・毎時とサインイン時に OneDrive へ写す）・NetWifi／NetLan（SYSTEM・Claude モードの回線）・NetWatch（SYSTEM・動いたままが正しい。スリープに入る瞬間に LAN を止めて Wi-Fi）／NetWake（SYSTEM・ロックを外すと LAN。2026-12-22）・PhoneAllow（SYSTEM・スマホの許可） | 消さない |
| `OneDrive\1_バックアップ（PC の控え）\PC-Backup\` | デスクトップ・ドキュメント・ピクチャ・ビデオ・ミュージックの写し（元の場所はそのまま）。「クラウドだけ」の印つき（PC には 0.1 MB だけ。ショートカットは OneDrive の決まりで PC に残る）。2026-11-28 に「常に保持」から変えた | 消さない（中身は毎時作り直す） |
| `devkit\sim\` | シミュレーター（WSL の Ubuntu）を PC の道具から呼ぶ台本（*.sh・LF）とその出力、x86sim の help の控え、スリープさせない台本 keepawake.ps1（awake.flag が on の間・最長 4 時間）（2026-12-05） | Claude が片付ける（台本は残してよい） |
| WSL の Ubuntu-24.04（ext4.vhdx） | x86sim・xtool・Swift・iOS 27.2（中で約 36 GB。3-5c） | 消さない（詰め方は 3-5c） |
| `OneDrive\` | 一番上は `1_バックアップ（PC の控え）`（PC に出ているのはこれだけ）・`2_移したデータ（本体はクラウドだけ）`（クラウドだけ）・「OneDrive 移したデータを開く.url」（3-5d） | 消さない（中身を消すのはカオルが決める） |
| `C:\Program Files\Sandboxie-Plus\`・`C:\Windows\Sandboxie.ini`・`C:\Sandbox\` | 箱（Sandboxie-Plus 1.18.6。2026-11-28 カオルが入れた）。Claude 用の箱 ClaudeBox の設定は pc-setup.bat が入れる（変えるには Sandboxie の設定のパスワードが要る。カオルだけが知る）。C:\Sandbox は箱の中身 | 本体と設定は触らない。箱の中身は Claude が Sandboxie の機能で空にする（PC.md の「箱」） |
| `devkit\go-ios\` | ios.exe・wintun.dll・鍵 selfIdentity.plist（iPhone の信頼はこれと結びついている。消すと iPhone で「信頼」をやり直す） | 消さない |
| `devkit\pymd3\` | pymobiledevice3 11.69.1（GPL-3.0）の Python の venv（2026-12-04。Python 3.14 から）。iPhone の道具の iphone_backup の local_*（PC のバックアップを取る）が使う。入れ直しは `scripts/pc/pymd3-setup.ps1`。読む台本 bkread.py は道具が自分の中の写しを devkit\iphone-mcp\py に書き出して使う | 消してよい（入れ直せる） |
| `devkit\iphone-backup\` | iPhone の PC バックアップ（暗号化なし・約 4 GB・個人の情報。2026-12-04 にカオルが「置いたまま」に決めた）。中を読むため（MCP.md の「PC のバックアップ」）。横の iphone-backup.out.log・.pid は最後に取った回の記録 | 消さない（repo・クラウド・チャットに中身を出さない） |
| `devkit\downloads\probe\` | 試しの道具 probe.exe（Releases の probe-N）と、その結果の絵（probe-shot.png・probe-sheet.jpg。iPhone の画面が写る）。試すときだけできる | 試しが済んだら Claude が片付ける（2026-12-04 の分は取り置きへ送った） |
| `devkit\setup\` | go.bat / go.ps1（道具が無いときの古いやり方。[GOBAT.md](GOBAT.md)）・config.ps1（ID など。公開しない）・files\・記録 | 消さない |
| `devkit\installers\` | 2026-12-30 から、期限が切れたときに入れ直す 4 つ（iloader 2.4.8 の .msi・LiveContainer+SideStore-3.8.0.ipa・SideInstaller-2.7.4.ipa・WebDriverAgentRunner-iloader-wda8.ipa）だけ置く。ほかは 2026-12-05 から空。入れ直し用（.mcpb・pc-switch.zip・iloader の .msi・Apple Devices・WDA の .ipa など）は OneDrive の `2_移したデータ（本体はクラウドだけ）/claude-hands/installers/` に移した。使うときだけ `rclone copy onedrive:2_移したデータ（本体はクラウドだけ）/claude-hands/installers/<名前> %USERPROFILE%\devkit\installers\` で落とし、使い終わったら消す | 新しい版は OneDrive に上げ、古い版は OneDrive から消す |
| Claude の拡張機能 | `AppData\Local\Claude-Data\…\Claude Extensions\local.mcpb.iwataka793.iphone-dev-kit`・`…pc-dev-kit`（.mcpb を入れるとできる）。2026-11-26 に名前を claude-hands に変えたが、拡張機能の中の名前（iphone-dev-kit・pc-dev-kit）はそのまま（変えると別の拡張機能として二重に入るため）。見える名前は「iPhone（claude-hands）」「PC（claude-hands）」 | 触らない（入れ直しは設定の画面から） |
| `ドキュメント\pwtest-docker-code.zip` | Docker に残っていた pwtest（2026-02 の PC 版。CityRank の前身）のイメージ 3 つ（cloudv2:run・cloudv2:test・pwtest-core）から取り出した Python のコード。ほかに写しが無かったので残した | カオルが決める |
| `AppData\Local\ms-playwright` | Playwright のブラウザ（701 MB・2026-08）。今は使っていないが、カオルが「あとで使うかも」で残した | 消さない |
| `.cache\codex-runtimes` | OpenAI の ChatGPT（Codex）アプリの部品（2.4 GB）。アプリはストア版で入っていて、いつも動いている（サービス「ChatGPT」） | 消さない（アプリを使うなら要る） |
| スタートアップ「新しい Outlook（最小化で起動）」 | Windows の起動時に新しい Outlook（olk）を最小化で開く。新しい Outlook は閉じると通知が来ないので、開いたままにするため（2026-11-25） | 消さない |
| `devkit\setup\outlook-new-check.ps1` | 新しい Outlook の設定の点検（そのまま実行）と戻し（-Fix）。repo の `tools/pc-settings/` が元。手で確かめる一覧も出す | 消さない |
| `devkit\setup\backup\Outlook（最小化で起動）.lnk` | 昔の Outlook（classic）の自動起動のショートカット。新しい Outlook に替えたので外した（両方動くと通知が二重） | classic に戻すときはスタートアップへ戻す |

- 版の確かめ方：iPhone は iphone_status の「版」、PC の道具は拡張機能の server\pc-mcp.exe の日付、常駐役は pc_status の「版」

## 2. 開発の 1 周

1. **書く**：`App/`（画面）と `Core/`（iPhone に依存しないロジック）を直す。動きを確かめたい所には、iPhone のログに出る印を入れる（例：`logger.notice("DEVKIT ...")`、`privacy: .public` を付ける）
2. **ビルド**：main に push → ios.yml が動く
   - 結果は REST で見る（このセッションの gh は GraphQL を使うコマンドが通らないことがある）：
     `gh api 'repos/iwataka793/claude-hands/actions/runs?per_page=5' --jq '.workflow_runs[] | "\(.id) \(.name) \(.status) \(.conclusion) \(.head_sha[0:7])"'`
     失敗したら `gh api repos/iwataka793/claude-hands/actions/runs/<id>/jobs` で段階を見る
   - ファイルは `curl -sL https://github.com/iwataka793/claude-hands/releases/download/<タグ>/<ファイル>` で取れる。最新のタグは `gh api repos/iwataka793/claude-hands/releases/latest --jq .tag_name`。そのタグのコミットは `gh api repos/iwataka793/claude-hands/git/ref/tags/build-N --jq .object.sha`（リリースの説明文にも書いてある）
   - Releases の `build-N` に DevKit.ipa・simulator-check.zip（シミュレーターの画面）・simulator-test.log が置かれる
   - このセッションからは Releases を作れない（403）。作るのは Actions に任せる
3. **シミュレーターで確かめる**：`curl -sL https://github.com/iwataka793/claude-hands/releases/download/build-N/simulator-check.zip` などで取って見る
4. **iPhone に入れる**（人の手なし）：`iphone_lc_install`（Releases の DevKit.ipa を LiveContainer に入れ替える。[MCP.md](MCP.md)）。ほかの repo のアプリは 3-5b
   - 予備：カオルに Safari で `https://github.com/iwataka793/claude-hands/releases/latest/download/DevKit.ipa` を開いて LiveContainer で入れてもらう
   - 入ったかどうかは DEVKIT のログの `commit=` か、画面下の `build:` がコミット番号と同じかで確かめる
   - 比べる相手は「入れた build-N のタグのコミット」。ios.yml は App/・Core/・ios.yml・scripts/*.sh が変わったときだけ動くので、ほかのファイル（docs など）だけのコミットでは新しい build-N はできない
   - Actions が実行中なら、終わるまで待ってから比べる
5. **実機で動かして見る**：iPhone の道具（`iphone_app`・`iphone_do`・`iphone_devkit`・`iphone_logs`）。道具が無いときだけ go.bat（[GOBAT.md](GOBAT.md)）
6. **記録**：分かったことは LOG.md の一番上に書く

### 2-0. PC・iPhone が無いときは stage のブランチで用意しておく（2026-11-29〜）

- カオルの PC・iPhone がつながっていない間に作れるもの（確かめが CI でできるもの）は、`stage/…` のブランチで作って push する。CI（pc-mcp build）は stage のブランチでも組み立てと Windows の通しの試験をするが、入れ直し用（pc-N）は作らない（release は main だけ）
- PC がつながったら、明日の確かめ（今の main の版）が済んでから stage を main に入れる → 入れ直し用が 1 つできる → カオルの入れ替えは 1 回 → Claude が箱と実機で確かめる（LOG にその回の「PC で確かめること」の一覧を書いておく）
- 承認アプリ HandsKey（Swift）も stage のブランチで組み立てる（HandsKey build。2026-12-19〜）。入れ直し用の `handskey-N` は main だけが Releases に置く（このセッションからは Actions の artifact を落とせないので、iPhone に入れるのは main に入れてから）
- 作る前に PC・iPhone で確かめる決まりのもの（LINK-DESIGN・ASK-DESIGN の「PC で確かめること」）は、stage でも作らない（とにかくログ）
- **iPhone の道具の新しいやり方は、入れ直す前に試しの道具 probe で確かめる（2026-12-04〜）**：tools/iphone-mcp/probe に試す手を書き、stage に push → CI が Releases に `probe-N`（試し用・入れ直し用ではない）を置く → pc_powershell（real・ALLOW）で `devkit\downloads\probe` に落とし、pc_powershell（real・ALLOW）で動かして出力（ログ）で確かめる。**devkit\downloads の動くものは箱の外で動かさない決まり（PC.md）だが、probe は iPhone（127.0.0.1:27015）につなぐので箱の中では動かない（2026-12-05 に記録で確かめた）。そこで pc-86 から、claude-hands の Releases の probe-N と中身（SHA-256）が同じで Defender でも見つからない exe だけ、カオルの ALLOW で本物で動かせる（tools/pc-mcp/ownrelease.go。2026-12-05 カオルが決めた）。台本にはフルパスで書く。** 2026-12-04 の probe は、この守りに止められずに本物で動いていた（決まりに合っていなかった）。台本の試しの文（.js）は `devkit\iphone-mcp\probe-js\` に置く（downloads に置くと .js が「動くもの」になるため）道具に入れる部分は probe と同じコード（パッケージ）にしておく。カオルの入れ直しは、全部確かめたあとの 1 回だけ。このセッションからは Actions の artifact を落とせない（保存先のサイトが許可されていない）ので Releases を使う

### 2-1. Claude が作った PC の台本・道具は、まず箱で試してから渡す（2026-11-28〜。pc-57）

- カオルに「動かしてみて」と頼む前に、**Claude が pc_try で ClaudeBox の中で動かして確かめる**（本物の PC は変わらない・ネットは許可したサイトだけ・管理者なし・鍵などは見えない）
  1. `pc_try path=<台本や道具のファイル>`（または `script=<PowerShell の台本>`）。返事に、終わりのコード（0＝成功）・画面の文字とエラー・増えた／変わった（前 → 後の行）／消えたファイルが出る
  2. だめなら直して、もう一度 `pc_try`（箱はそのまま続く。前の回の結果の上で試せる）。画面の文字をもっと見るときは `action=show lines=…`
  3. 動いたら：本物に入れたいファイルがあれば `action=offer` でカオルの TRY の窓に出す（入れるかはカオルが決める）。試しだけなら `action=discard`
  4. カオルには「箱で試して、こう動いた（コード・画面の文字・変わったファイル）」を添えて渡す
- **pc_powershell も、何かを変える台本は既定で箱の中**（pc-61〜。カオルが決めた B）。読むだけの台本は本物で。本物を変えるのは、頼まれた作業で本物を変える必要があるときだけ `real: true`（許可・控え・確かめは今までどおり）。箱で作ったものを本物に入れたいときは `pc_try action=offer`（入れるのはカオルの TRY の窓）。claude-hands の新しい版を devkit\downloads に落とすのも本物に置く作業なので `real: true`（と ALLOW）
- 箱で試せないもの（管理者が要る・許可していないサイトが要る・箱を嫌うアプリ）は、そう言ってから今までどおりカオルに頼む
- claude-hands 自身の入れ替え（pc-setup.bat の UAC・.mcpb）はカオルの手のまま（Claude が自分の守りを入れ替えられないように）
- 鍵・トークン・パスワードを置くソフト（CLI・パスワード管理・クラウドの道具など）を PC に入れたら、その置き場所を `tools/pc-mcp/switch/box-closed.ps1` に足し、次の pc-setup で箱から見えなくする（一覧のやり方なので、足さないと箱から読める。PC.md の「箱から見えない場所」）

---

## 3. PC の使い方

**PC そのものを調べる・動かすとき**（容量・不具合・アプリの操作など）は、道具に `pc_status` があれば [PC.md](PC.md) の道具を使う。画面を撮って押す computer use より速い。

**ブラウザ（Chrome）を動かすとき**は、道具に `browser_read` があればそれを使う（[PC.md](PC.md) の「ブラウザ」）。読む順は：部品の一覧（browser_read）→ 文字（mode=text）→ ページの中のデータ（browser_js。見えているものだけ）→ 画像（browser_screenshot）は最後。次の手が読めるときは browser_do に何手もまとめる（1 回の往復で済む）。人のまねをしなくてよい（2026-11-26 カオル）

**iPhone のときは、まず MCP（[MCP.md](MCP.md)）が使えるか確かめる**：道具に `iphone_status` があれば、iPhone の確認・操作・DevKit の入れ替えはそれで行う（速い）。スイッチがオフなら、カオルに「見るだけ」か「操作も可」にしてもらう。MCP が無いときだけ、古い go.bat のやり方（[GOBAT.md](GOBAT.md)）を使う。

### 3-1. つながっているか

- `pc_status`（常駐役・スイッチ・版）と `iphone_status`（USB / Wi-Fi・ロック・版）を見る。スイッチが足りないときは、道具を why 付きで呼べばカオルの PC に「許可しますか？」の窓が出る
- 道具が見えない・答えないとき：PC が寝ている／Claude デスクトップアプリが閉じている／常駐役が止まっている。何が足りないかをカオルに言う
- iPhone は USB でつなぎ、ロックを外してもらう（ロック中はつながらないことがある）

- **道具が急に「常駐役が動いていない」「別の iPhone の道具が使っている」「署名が確かめられない」と言い出し、スイッチの窓は OPERATE のまま**（2026-12-13、Windows Update の再起動のあと）：Windows が口の番号を予約して、claude-hands の口（60204・60205・60210・60230）を使えなくしていた。`devkit\pc-agent\agent.log` に `bind: An attempt was made to access a socket in a way forbidden by its access permissions` が出る。`netsh interface ipv4 show excludedportrange protocol=tcp` で 60200 前後が予約に入っているかを見る。直し方（管理者のコマンドプロンプトで 1 行ずつ）：`net stop winnat` → `netsh int ipv4 add excludedportrange protocol=tcp startport=60200 numberofports=40 store=persistent` → `net start winnat`。60200〜60239 を claude-hands 用に取っておく登録で、再起動しても残る（12-13 に入れ済み）。そのあとスイッチの窓で PC を OFF → OPERATE

### 3-2〜3-5. 古いやり方（go.bat・plan.json）

道具（iphone_・pc_）が無いときだけ使う。手順は [GOBAT.md](GOBAT.md) に移した（2026-12-05）。DevKit の入れ替えは今は `iphone_lc_install`

### 3-5b. ほかの repo のアプリ（CoatPulse など）を LiveContainer に入れる（2026-12-05 確認済み）

`iphone_lc_install` は claude-hands の Releases しか見ない。ほかの repo（非公開の coatpulse など）のアプリは:

1. サンドボックスで Releases の IPA を取る（`gh api repos/<owner>/<repo>/releases/assets/<id> -H 'Accept: application/octet-stream'`。非公開でも取れる）
2. `device_commit_files` で PC の接続済みフォルダ（今は `devkit\iphone-mcp\export`）に置く
3. `iphone_files` の push で LiveContainer の `/Documents/<名前>.ipa` に置く
4. LiveContainer の左上「+」→「IPA ファイルをインストール」→ LiveContainer のフォルダ → IPA を押す。2 回目からは「同じバンドル識別子…」の窓で `<bundle id>.app`（置き換え）を押す。データフォルダは別なので残る
- のぞき窓：アプリが iPhone の中の 127.0.0.1:8765 で待てば、`iphone_devkit` で聞ける（DevKit と同時には動かないのでぶつからない。/state に app の名前を入れて見分ける）
- **ホーム画面のアイコンはショートカットで作る（CoatPulse はこちら。2026-12-05 カオルが決めた）**：LiveContainer の一覧でアプリを長押し →「ホーム画面に追加」→「起動 URL をコピー」と「アプリアイコンを保存」（オリジナル → LiveContainer のフォルダに png）→ ショートカットアプリで新規 → 右上の「編集」→「URL を開く」に起動 URL（`livecontainer://livecontainer-launch?bundle-name=<bundle>.app&container-folder-name=<データの UUID>`）→ 題名の「名称変更」→ 題名の「ホーム画面に追加」→ 画像 →「ファイルを選択」で png → 名前 → ✓。初回だけ「“ショートカット名”が“LiveContainer”を開くことを許可」が出る。切り替え画面は LiveContainer の 1 枚だけ（ショートカットアプリは残らない）。LiveContainer で SideStore を開いたままだと「切り替えてもよろしいですか」が出る（OK → もう一度押す）
- 独立したアプリにする（2026-12-05 に試して戻した）：LiveContainer の中の SideStore →「My Apps」→ 左上「+」→ LiveContainer のフォルダの IPA を押すと、署名して iPhone 本体に入る（数秒）。ホーム画面に本物のアイコン・切り替え画面も 1 枚・Files の「この iPhone 内」に書類が出る。無料 Apple ID のアプリの枠（3 つ）を 1 つ使う（試したとき WebDriverAgent・LiveContainer・CoatPulse で満杯になった。アプリ ID も 7 日で 10 個のうち 1 つ使う）。7 日の更新は SideStore の Refresh All（6 日ごとのショートカット）に乗る。bundle id の後ろにチーム ID が付く（記録に書くときは伏せる）。中のファイルは `iphone_files` の app にその bundle id を書けば読める・置ける
- ホーム画面のアイコン（LiveContainer の中のまま使うとき）：LiveContainer の一覧でアプリを長押し →「ホーム画面に追加」→「アプリクリップを作成」→ スタイル → Safari の「構成プロファイルをダウンロード…許可」→ 設定アプリの「ダウンロード済みのプロファイル」→ インストール（パスコードが要るのでカオルが押す）。ただしこのアイコンは `livecontainer://` を開く「踏み台」なので、アプリの切り替え画面に踏み台と LiveContainer の 2 枚が残る
- LiveContainer の中では SwiftUI の `fileImporter` でファイルを選べない（押しても選べず、「開く」でフォルダが返る）。`UIDocumentPickerViewController(forOpeningContentTypes:asCopy: true)` を使う

### 3-5c. iPhone のシミュレーター（x86sim）と xtool（PC の WSL・2026-12-05 入れた）

- 置き場：WSL の Ubuntu-24.04（利用者 iwata・パスワードなし。root の作業は `wsl -u root`）。設定は `%USERPROFILE%\.wslconfig`（メモリ 10 GB・CPU 14 本・スワップ 4 GB・容量の上限 80 GB）。sparseVhd は WSL 2.6.3 では無効なので入れない
- x86sim 本体：`~/x86sim/x86sim.AppImage`（v0.11.0）。使い方は `~/x86sim/x86sim.AppImage x86sim <コマンド>`（`check`・`device list`・`start main`・`stop main`・`install X.app`・`launch <bundle>`・`tap x y`・`screenshot out.png`・`wait home`）。全部の一覧は PC の `devkit\sim\x86sim-help.txt`。端末は `iphone16e`（カオルの実機に合わせた iPhone 16e・iOS 27.2 24B8117。実機は 27.2.1 だが、Apple のシミュレーター用は 27.2 までしか無い）。**画面撮りなど端末を選ぶコマンドは `X86SIM_DEVICE=device-a64-<名前>` を付ける**（名前だけだと「fb2png: ring: No such file」になる）。`start` は負荷が高いと断られるので `start iphone16e --wait 600`。起動はホーム画面まで 35 秒（控えを作る初回は約 4 分）。**AOT（前もっての変換）は切ってある**（x86sim.env。0.11.0 では像を使うと真っ黒で止まった）。**起動の途中で stop しない**（控えが壊れる）。ホーム画面に着いたかは `wait home` ではなく画面撮りの大きさで見る（りんごマーク約 22 KB）。**りんごマークで 5 分以上止まり、中の部品が CPU を使い続けて記録が増えないときは、起動の控え（`~/.cache/x86sim/jc-<build>`）が壊れている**：止めて控えを消してから起動（作り直される）。機能は lean＋ウォレット・地図・写真・ヘルス・位置を切ってある（`x86sim.AppImage aot --device device-a64-<名前> features list|set`）
- 画面をブラウザで見る・触る：`x86sim.AppImage serve --bg` → PC の Chrome で 127.0.0.1:7380（URL のトークンは記録に書かない）
- アプリを作る：xtool・Swift 6.4.2・iOS 27.2 SDK（Xcode 27.2 の .xip から）入り。`x86sim dev new NAME`・`dev build`・`dev run --phone iphone16e`。作ったもの（画面・録画・アプリ）は OneDrive の `2_移したデータ（本体はクラウドだけ）/claude-hands/sim/` へ（3-5d）。PC の Ubuntu には残さない
- **PC の道具から Ubuntu を呼ぶとき**：`& wsl.exe ...` を直接待たない（返らないと PC の道具の PowerShell が詰まって全部止まる）。`Start-Process wsl.exe -ArgumentList ... -WindowStyle Hidden -PassThru` ＋ `WaitForExit(ミリ秒)`、出力は台本の中で `exec > /mnt/c/Users/iwata/devkit/sim/xxx.txt 2>&1` にして読む。台本は `devkit\sim\*.sh`（LF で書く）。長い作業は待たずに起動して、ログを読みに行く（`--bg` は wsl.exe が終わると Ubuntu ごと止まることがあるので使わない）
- 固まったら：カオルに Win+R →`wsl --shutdown` を頼む（中身は消えない）
- `x86sim account login` は v0.11.0 では不具合で通らない。Xcode は Chrome で developer.apple.com の download/applications から .xip を取り、`x86sim dev setup toolchain --xip <path>`（署名は `account verify-xip` で確かめる）
- xtool を作るのに要ったもの：liblzma-dev、libimobiledevice 1.4.0 一式（Ubuntu の 1.3.0 は古い。/usr/local に公式の tar から）
- 容量：Ubuntu の中で 42 GB（iOS 本体 20 GB・起動の控え 5 GB・iOS の部品 5 GB・Swift 3.5 GB など。iOS の元イメージの .dmg は起動に要らないので消した）。消した分は Windows に戻らないので、片付けたあとは `wsl -u root fstrim -v /` → `wsl --shutdown` → diskpart（`select vdisk file=…ext4.vhdx`・`attach vdisk readonly`・`compact vdisk`・`detach vdisk`。管理者・カオルの確認）で詰める

### 3-5d. OneDrive に直接置く・動かす（rclone・2026-12-05 入れた）

- 道具：rclone v1.76.0（winget の Rclone.Rclone。本体は `%LOCALAPPDATA%\Microsoft\WinGet\Packages\Rclone.Rclone_…\rclone-v1.76.0-windows-amd64\rclone.exe`）。設定（鍵）は **`C:\Users\iwata\AppData\Local\Packages\Claude_pzs8sxrjxfjjc\LocalCache\Roaming\rclone\rclone.conf`**（PC の中だけ。表示しない・repo と箱に入れない）。名前は `onedrive:`
- **設定の場所に注意（2026-12-06）**：入れたときは `%APPDATA%\rclone\rclone.conf` に書いたつもりだったが、Claude のアプリ（ストア版）から動いた道具の `AppData\Roaming` への書き込みは、上の振り分け先に入っていた。2026-12-06 朝から PC の道具が振り分けの外で動くようになり、`%APPDATA%\rclone` は空に見える（`rclone` は「Config file … not found」「didn't find section in config file ("onedrive")」と言う）。**消えていない。つなぎ直し（サインイン）もしない**。必ず `--config <上の場所>` を付けて呼ぶ（振り分けの中でも外でも使える）。同じ日に別のセッションで 2 回「鍵が無くなった」と取り違えた
- つなぎ方：`rclone config create onedrive onedrive config_type=onedrive` → Chrome に Microsoft のサインイン → カオルがサインインして許可。**この OneDrive には隠れた領域（driveId が b! で始まるもの）が 4 つあり、rclone が最初にそれを選んで「ObjectHandle is Invalid」で失敗した**。Graph の `/me/drive` で本体の id（16 桁）を確かめ、`rclone config update onedrive drive_id=<本体の id> drive_type=personal` で直した（id は記録に書かない）
- OneDrive のいちばん上は 2 つに分ける（2026-12-05 夜に今の形にした）：`1_バックアップ（PC の控え）`（PC にあるものの控え。中に `PC-Backup`。PC に出すのはこれだけ）と `2_移したデータ（本体はクラウドだけ）`（PC から移したもの・クラウドにしか無いもの。`01_仕事`〜`05_電子書籍`・`Videos`・`ドキュメント`・`claude-hands`）。claude-hands の分は `2_移したデータ（本体はクラウドだけ）/claude-hands/`（datasets・installers・sim・downloads-auto）。ほかに一番上に残るのは Microsoft のアプリが使う決まった場所（個人用 Vault・アプリ・Attachments・Microsoft File Share・Microsoft Copilot Chat ファイル。動かさない）と「OneDrive をクラウドで開く.url」
- 見るとき：PC の OneDrive のフォルダ（%USERPROFILE%\OneDrive）の「OneDrive 移したデータを開く.url」（カオルの頼みでデスクトップではなくここ。ブラウザの OneDrive で `2_移したデータ（本体はクラウドだけ）` が開く。URL は `https://onedrive.live.com/?id=<フォルダの id>&cid=<ドライブの id>`。id は `rclone lsjson --dirs-only onedrive:` の ID 欄の「#」の右と左。id は記録に書かない）。中身の大きさは `rclone size "onedrive:<フォルダ>"`
- 移す手順：`rclone copy <PC の元> onedrive:2_移したデータ（本体はクラウドだけ）/claude-hands/<先>` → `rclone check <元> <先> --one-way` で「0 differences」を確かめる → カオルに聞いてから PC の元を消す（大きいものは取り置きに入らないので、取り置きを通さずに消す。控えは OneDrive と OneDrive のごみ箱 30 日）
- pc_powershell から呼ぶとき：**`real: true` で、名前だけ `rclone …` と書き、`--config` を付ける**。台本の頭で `$cf='C:\Users\iwata\AppData\Local\Packages\Claude_pzs8sxrjxfjjc\LocalCache\Roaming\rclone\rclone.conf'` として、`rclone lsd "onedrive:…" --config $cf` の形（2026-12-06 に、スマートリモコンの記録を移すのに使って通った）。（PATH に入っている。`& $変数` で呼ぶと「中身が決まっていない呼び出し」で ALLOW が要る・real を付けないと箱で動いて鍵が見えず失敗する・`WinGet\Links\rclone.exe` は無い）。2026-12-05 夜にこの 3 つで 3 回やり直した
- クラウドの中だけで動かす：`rclone move onedrive:A onedrive:B`（PC には落ちない）。大きさは `rclone size`、一覧は `rclone lsd`
- 同期のフォルダ（%USERPROFILE%\OneDrive）は通さないので、PC とクラウドの二重にはならない

### 3-6. 守ること（PC）

- 結果（道具の返事・iPhone のログ・古いやり方の last-result.txt）には、チーム ID 付きの bundle id や端末の名前が入る。LOG.md などに写すときは `<チームID>` のように伏せる
- iPhone の出力は**必要な行だけに絞ってから読む**。`ios apps --list` などはアプリ一覧が全部出る（個人情報）
- SideStore の記録（ConsoleLogs）には Apple ID のメールアドレスやログイン用の一時データが入る。チャットに出さない・repo に入れない
- PC のファイルを消すときは、先にカオルに確認する。消すのは `pc_trash`（取り置きに 30 日。戻すのはカオル）。取り置きに入らない大きいものは、カオルに聞いてから `recycle: true`（ごみ箱）
- iloader のパスワード（資格情報マネージャー "iloader"）には触らない

---

## 4. go-ios のコツ

| やること | コマンド | 注意 |
| --- | --- | --- |
| ログ | `ios syslog` | **トンネルより先に始める**（後だと失敗する）。トンネル無しで動く |
| トンネル | `ios tunnel start --userspace` | 管理者権限いらない。15 秒ほど待つ |
| 画面 | `ios screenshot --output=x.png` | トンネルが要る |
| アプリ一覧 | `ios apps --list` | 全部出るので必ず絞る |
| WDA 起動 | `ios runwda --bundleid=B --testrunnerbundleid=B --xctestconfig=../WebDriverAgentRunner` | テスト本体は PlugIns の外（アプリの一番上）。go-ios は「アプリ/PlugIns/<名前>」を渡すので `../` を付ける（6 章） |
| 転送 | `ios forward 8100 8100` | PC の 8100 番 → iPhone の WDA |
| 落ちた記録 | `ios crash ls` | 名前だけ絞って見る |
| アプリの中のファイル | `ios fsync --app=<bundle id> tree --path=/` / `pull --srcPath= --dstPath=` | 開発者署名のアプリ（LiveContainer など）の中が読める。Windows では tree の字下げが出ない（全部平ら） |
| 受け渡し場所 | `ios fsync tree --path=/PublicStaging` | インストール後は空になる |

- 詳しいやりとりを全部見るとき：`-t`（trace）。エラーの中身（NSError）は go-ios が説明文しか出さないことがある
- `runwda` は `--log-output=<file>` でテスト側のログが取れる
- LiveContainer の中の場所：`/Documents/Applications/<bundle id>.app`（入れたアプリ）、`/Documents/Data/Application/<UUID>/`（アプリのデータ）、`/Documents/SideStore/Documents/`（同梱 SideStore の書類。ConsoleLogs・ResignedApps）

---

## 5. WebDriverAgent（PC から実機を操作する部品）

- ビルド：wda.yml。Releases `wda-N` の **WebDriverAgentRunner-ss.ipa** を使う（iloader で入れるときは `WebDriverAgentRunner-iloader.ipa`。`WebDriverAgentRunner.ipa` は旧形式でどちらにも使えない）
- 入れ方：iPhone の Safari で ss.ipa を落とす → LocalDevVPN をオン → SideStore の My Apps「＋」→ 選ぶ
  - LiveContainer の中ではなく iPhone 本体に入る（LiveContainer の中では動かない）
- 更新：SideStore の 7 日更新（Refresh）に任せる。PC 側の自動更新はやめた
- 形：テスト本体は `アプリ/WebDriverAgentRunner`（PlugIns の外。PlugIns は空）。道具（iphone-mcp）の既定のテスト本体の名前は `../WebDriverAgentRunner`（環境変数 `IPHONE_MCP_WDA_TEST` で変えられる）。PlugIns に何か入った形だと SideStore の更新が毎回断られる（6 章）
- **ショートカットのエディタで画面を動かすときは、swipe を duration 0.01 のはじきだけにする**（duration 0.3 の swipe と script の scroll() は長押しのドラッグになり、アクションの並びが変わる。12-13・12-15 に 2 回起きた）。ずれたら「取り消す」を何度も押さない（前の動きまで戻って崩れる）：やり直すで開いた時の形に戻し、ずれた 1 つだけをドラッグで戻して、全部の並びを画面で確かめる
- 使う API（go.ps1 の中）：`/status`、`POST /session`、`/session/{id}/wda/apps/activate`、`/session/{id}/window/size`、`/session/{id}/wda/dragfromtoforduration`、`/session/{id}/wda/tap`、`/session/{id}/source`

---

## 6. SideStore / LiveContainer の注意

- **期限の更新は、ショートカット DevKitRefresh6 → SideInstaller の「Refresh All Apps」（2026-12-30〜）**。3 つ（LiveContainer・WebDriverAgent・SideInstaller）をまとめて延ばす。LocalDevVPN がつながらなくても、Wi-Fi なら自分でつながる
  - きっかけ：毎日 21:00 **または** 家の Wi-Fi に接続。前の成功から **1 日**たっていて Wi-Fi があるときだけ動く（2026-12-31 にカオルが 4 → 1。下の「自動更新」の行の「4 日」は前の値）。日数が足りずに止まった時も、成功した時も、何も出ない
  - 成功＝返事に「3／3 個」が入っているとき。そのときだけ `devkit-refresh-last.txt` に日付を書く（PC では `iCloudDrive\iCloud~is~workflow~my~workflows\`）。それ以外は通知「アプリ更新に失敗」を出して止まる。1 つも更新できないときは動作そのものがエラーになり、日付は書かれない
  - **アプリの数を変えたら、ショートカットの「3／3 個」も直す**（直さないと、成功しても失敗の通知が出る）
  - SideInstaller が更新できるのは、元の IPA を持っているアプリだけ。`/Documents/Custom/` に 3 つ置いてある（消さない）。アプリの版を上げたら、同じ版の IPA に置き換える
  - 失敗の通知が来たら：SideInstaller →「マイアプリ」→「すべて更新」。パスワード・確認コードはカオル。-22406 は「パスワードが違う」（歯車 → アカウントの行を左へなぞる →「編集」）
  - 期限を確かめる：`devkit\pymd3\Scripts\python.exe -m pymobiledevice3 provision list`。古いプロファイルも残るので、同じアプリの中でいちばん新しい CreationDate を見る（UTC）。SideInstaller が動いている間は、Wi-Fi のつながりが一度切れる
  - 数分後に試すとき：時刻のきっかけを数分後にし、「1 より小さい」を 0 にする（または、iPhone のファイルのアプリで日付のファイルの名前を変えて外す。無ければ日数を見ずに更新する。2026-12-31 に確認。**更新できて新しい日付のファイルができたら、外した古い方はその場で消す**。ショートカットは同じファイルに上書きするだけなので、余りは試しのときしかできない） → 終わったら両方戻す（日付のファイルを PC で書き換えても、iPhone に届くのを待つことになる）
  - SideInstaller の記録（歯車 → アクティビティログ）の「コピー」は押さない（道具で押すと、同じ行の「消去」も効いて消えた）。画面を読む
- 下の SideStore の更新の話は 2026-12-30 までのやり方。SideStore は LiveContainer に同梱されているので残っているが、更新には使っていない
- SideStore は LiveContainer 同梱版（0.6.4-20260714、LiveContainer/SideStore の ddf08f58）
- **本番ビルドでも DEBUG が有効**で、署名の準備のときに PlugIns の中の「.xctest」を含む名前のものを黙って消す（log/2026-11.md の 11-24）。テスト部品を含むアプリは名前から `.xctest` を外す（`tools/wda-sidestore/make_ss_ipa.py`）
- **PlugIns に「.appex」でないものを入れない**：入れるときは PlugIns の中の束を全部「拡張」として表に書くが、更新（Refresh）は .appex だけを数えて表と比べ、合わないとエラー 1408「App Extensions in DB and Disk are matching: false」で断る。同じ Refresh All の中のほかのアプリ（LiveContainer も）まで同じエラーで失敗する（LOG 2026-12-02）。WebDriverAgent はテスト本体を PlugIns の外に出した形で入れる
- 更新は「新しいプロファイルを入れる」だけ（アプリは入れ直さない）。期限の前でもいつでも 7 日に戻せる（App ID の期限は関係ない。2026-11-25 の「期限前の Refresh は何もしない」は間違いだった）
- 自動更新（きっかけと編集のこつは今も同じ。更新する中身は上の SideInstaller に替えた）：ショートカット DevKitRefresh6 の先頭のきっかけ 2 つ（iOS 27 のオートメーション。ショートカットを消すと一緒に消える）＝「21:00 に・毎日」**または**「家の Wi-Fi（52159932-2.4G・5G）に接続されたとき」。どちらも通知オフ・実行前に確認オフ（裏で動く）。前の更新から **4 日**（期限 7 日の残り 3 日）たっていて Wi-Fi があるときだけ、LocalDevVPN に接続して Refresh All（2026-12-13 に 6 日 → 4 日・Wi-Fi のきっかけを足した。名前は 6 のまま）。**エディタで動かすときは、なぞる（swipe）の duration を 0.01 にする**（0.3 だと長押しになって手のブロックが動いてしまう。動いたら「取り消す」を灰色になるまで押す）。前の更新の日は iCloud Drive のショートカットのフォルダの `devkit-refresh-last.txt`（PC では `iCloudDrive\iCloud~is~workflow~my~workflows\`）。手のブロックをわざと動かすときは、duration 1.2 で上へなぞる（2026-12-30 に確認）
- 更新に PC は要らない。要るのは LocalDevVPN のオンと **Wi-Fi**（モバイル回線だけだと「not connected to Wi-Fi, Bridge or a Wired network」で止まる。LOG 2026-12-02）
- 更新がうまくいかないときは、まず記録（ConsoleLogs）の `AppManager.log(): error` と `Failed to Refresh` の行を見る（アカウントの行は除いて絞る）
- **anisette のサーバー（SideStore の設定 → Anisette Servers）は SideStore (New)（`https://new.ani.sidestore.io`）**（2026-12-22 に jkcoxson から戻した）。選ぶ決まりは 2 つ：①**`Mac OS X` と名乗る**（Apple は 2026-11-20 から `macOS;` と名乗るログインを 503 で断る）②速い（SideStore は 10 秒であきらめる。毎回つなぎ直して 1 秒以内）。両方を PC から `curl.exe -s -w "%{time_total}" <サーバー>/v3/client_info` で見られる（client_info に名乗りが出る。ログイン情報は送らない。一覧は `https://servers.sidestore.io/servers.json`）。サーバーの中身は持ち主が予告なしに変えるので、更新が止まったら最初にここを見る：記録の `Client-Info:` と `Found working server:` の行。`Encountered unknown tag html on line 1` は、Apple がログインを断ったしるし。替えると端末の登録とログインのやり直しが自動で走る（12-22 はパスワードを聞かれずに通った）
- **一覧の URL（Anisette Servers の画面の入力欄）は `https://raw.githubusercontent.com/iwataka793/claude-hands/main/tools/wda-sidestore/anisette-servers.json`**（公式だけ。2026-12-30 から）。元の一覧だと、公式が一瞬返事をしないだけで次のサーバーへ切り替わり、そのまま戻らず、ログインも無効になる
- **ログインが -20970 で断られるときは、パスワードではなく SideStore 側が古い**（Apple が 2026-12-25 に決まりを変えた。LOG 2026-12-30）。Refresh を連打しない・サインアウトしない・Reset adi.pb を押さない。SideStore の修正が出るまでは iloader 2.4.8 以降で入れ直す
- （SideStore で更新していたころの話）**日付のファイル（devkit-refresh-last.txt）は成功の証拠にしない**：RefreshAllIntent は更新に失敗してもエラーを返さず、日付は書かれる（LOG 2026-12-30 12:16）。更新できたかは iPhone の中の期限で見る
- **iloader で入れ直す手順**（期限が切れて SideInstaller も開かないとき。2026-12-30 に確認）：
  1. iloader は 2.4.8 以降。道具から開くときは、先に環境変数 `WEBVIEW2_*` を外して Start-Process する（空の値のままだとすぐ終わる）。iPhone は Wi-Fi でも見える（USB は無くてよい）
  2. Anisette Server は「iloader」。Sign in と確認コードはカオル
  3. Import IPA → `WebDriverAgentRunner-iloader.ipa`（Releases の wda-8 以降。**ss.ipa は署名されず動かない**）→ iphone_do の home で動くか確かめる
  4. LiveContainer の中を `devkit\iphone-mcp\backup\` に控える → Import IPA → **今と同じ版**の LiveContainer+SideStore.ipa（今は 3.8.0）→ 自作アプリが開くか確かめる
  5. SideInstaller も同じように Import IPA で入れ直す（sideinstaller.net の公式の IPA。IPA の置き場は上の `/Documents/Custom/`）
  6. 期限は `devkit\pymd3\Scripts\python.exe -m pymobiledevice3 provision list` の ExpirationDate（UTC）で見る（SideStore の画面の残り日数は変わらない）
- LocalDevVPN の Tunnel IP は `10.7.0.0`（SideStore は Tunnel IP + 1 に話しかける）。SideStore の Health Check がすべて緑なら OK
- 無料 Apple ID の制限：有効なアプリ 3 つまで、App ID は 7 日で 10 個まで（My Apps の下に残り数）、証明書は 1 年
- 同じ ID のアプリを別の道具（iloader など）で入れると上書きし合い、SideStore の一覧から消える
- 隠しメニュー（DIAGNOSTICS）：Settings で 3 本指で下から上へ素早く 3 回スワイプ。詳しい記録は「Enable Verbose Ops Logging」
- 記録の場所：LiveContainer の中 `/Documents/SideStore/Documents/ConsoleLogs/console-*.log`（ログイン用データを含む）
- 「Export Resigned Apps」をオンにすると、送る直前の署名済みアプリが `ResignedApps/` に残る（調べるとき用）

---

## 7. 調べ方の決まり

- **とにかくログ**：推測やソースを読むより先に、実物（送られたファイル・実機のログ・書き出したもの）を見る。2026-11-24 は、ソースを読んで「入っているはず」と決めて遠回りした
- 原因が分からないときは、わざと同じ失敗を起こして形を比べる（例：無い名前を指定して同じエラーになるか）
- 実際に動いている版のソースを見る（SideStore は LiveContainer 版、AltSign + ldid。upstream とは別物）

---

## 8. 残りの作業（2026-12-05 に見直した。済んだものは LOG.md・log/2026-11.md にある）

番号は前の一覧のまま（CHECK-ALL.md などから指しているため）。始める前にカオルと順番を決める。

14. 「消してから打つ」：Flutter のアプリで「消した」と返したのに消えていなかった件。次に Flutter のアプリを触るときに、打ったあとに欄の値を読んで確かめるよう直す
15. PC の道具：画面の拡大率（DPI）が 100% でないときの座標と、画面・部品の操作（pc_ui・pc_do）をカオルの PC で確かめる
16. ブラウザの道具：ふつうのサイト（買い物・設定の画面）で、読む量（トークン）と往復の数を見る
17. 守りと窓の作り直し（[ASK-DESIGN.md](ASK-DESIGN.md)）：2026-11-27〜29 に全部作った。残りは試していない所だけ（[CHECK-ALL.md](CHECK-ALL.md) の B）
19. iPhone を中から扱う（[LINK-DESIGN.md](LINK-DESIGN.md) の「iPhone を中から扱う」）：読むだけの窓口・中から動かす道の残り
20. 操作研究（[RESEARCH-DESIGN.md](RESEARCH-DESIGN.md)）：最後の目標はブラウザ版のストリートファイター II でベガを倒す。**作業はブランチ `stage/research-1`**（main に入れていない。経過はそのブランチの docs/LOG.md の 11-29 夕〜12-01 夜 2。main に入れるときは、12-01 の分を LOG.md の 12-02 の下に、11-29〜30 の分は log/2026-11.md にあるものと比べて足りない分だけ入れる）。次は「誰か」まで答える目（actor7id）を Modal で学ぶ → 名前の試し場で比べる → ブラウザで速さを測る。材料は OneDrive の `2_移したデータ（本体はクラウドだけ）/claude-hands/datasets/`（3-5d）
21. 全体の点検：まだ試していない所の一覧は [CHECK-ALL.md](CHECK-ALL.md)（済んだら行を消して LOG.md に書く）
22. iPhone を外から API で呼ぶ（[IPHONE-API-DESIGN.md](IPHONE-API-DESIGN.md)）：台本（goja）・ねらって探す関数・覚えた関数（lib）・ロックを先に知らせる、までは作った（mcp-63〜68）。残りは決めること（知らせ方・最初に API にするアプリ）
23. CI の順番の見直し：xtool で PC で作るのと CI で作るのを比べる（3-5c）
24. CoatPulse：実際のラインの数字と比べる（カオル）
25. 自作アプリの中をのぞく窓：アプリを Swift にするときに作る（3-5b の「のぞき窓」）
