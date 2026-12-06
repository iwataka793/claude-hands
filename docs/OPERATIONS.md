# 運用の手順書（Claude 向け）

**名前**：claude-hands（クロードハンド。2026-11-26 に iphone-dev-kit から変えた）。カオルは「クロードハンドで〜」とも、ふつうに「PC の〜を見て」とも頼む。どちらでもこの道具を使う

この repo で iPhone アプリを作るときに、Claude が道具を使いこなすための手順書です。
この repo には、iPhone アプリの開発のほかに、**Claude が PC と iPhone を見て・動かす道具**（拡張機能 2 つ：iPhone の道具 [MCP.md](MCP.md)・PC の道具 [PC.md](PC.md)）と、カオルが任せる範囲を決める**スイッチの窓**（tools/switch-app）も入っている。PC の容量・不具合・片付け・アプリの出し入れも、この repo の PC の道具でやる。
新しいセッションでは、まずこれを全部読んでから作業します。経過・分かったことの記録は [LOG.md](LOG.md)（新しいものが上）。

- 「未検証」と書いてある所は、まだ実機で確かめていない。使う前に記録を取って確かめる
- 手順が変わったら、この文書も同じコミットで直す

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
   ├─ %USERPROFILE%\devkit\installers\     … 入れ物（.mcpb・.msi・.ipa など）
   └─ %USERPROFILE%\devkit\setup\          … 台本（go.bat / go.ps1 / plan.json）、ID などの設定 config.ps1（公開 repo に入れない）、記録（runs\）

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
- **作業のまとまり（hands）**：PC・ファイル・iPhone の中身を変える作業は、始める前に `hands action=start title=…`、終わったら `hands action=done`（DONE の報告をカオルに見せる）。戻すときは `hands action=undo task=…`（[PC.md](PC.md) の「作業のまとまり」）
- どの道具も、カオルのスイッチ（デスクトップの「Claude 操作スイッチ」）の範囲でだけ動く。足りないと「許可しますか？」の窓が出る

---

### 1-1. PC のどこに何があるか（2026-11-25 に整理した）

カオルに「これは何？」と聞かれたら、この表で答える。ここに無いものは、開発とは関係のないカオルのもの（勝手に動かさない）。

| 場所 | 中身 | 消してよいか |
| --- | --- | --- |
| デスクトップ「Claude 操作スイッチ」 | スイッチの窓を開くショートカット（アイコンは緑と灰色のスイッチ 2 つ） | 消してもよい（pc-setup.bat を動かすとまた作る） |
| デスクトップ `selfIdentity.plist` | 鍵の写し（go-ios を別のフォルダで動かしたときにできたもの）。2026-11-25 にカオルが消した。本物は `devkit\go-ios`。またできたら、カオルに聞いてから消す | — |
| `devkit\switch-app\` | 予備のスイッチの窓（devkit-switch.ps1 / .vbs / .ico。`/old` で開く）。アイコンはデスクトップのショートカットも使う | 消さない |
| `devkit\requests\` | Claude の道具がスイッチ不足のときに置く「頼み」と、窓の返事（*.answer.json） | 消さない |
| `devkit\iphone-mcp\` | iPhone の道具の状態：mode.txt（スイッチ）・last-used.txt・server.log・logs\（iPhone のログ。100 MB ずつ回して 2 つまで。mcp-25 から）・backup\（LiveContainer に入れ替える前の DevKit の控え）・files\ | 消さない（backup の古いものは消してよい） |
| `devkit\pc-agent\` | PC の道具の常駐役（pc-agent.exe）・スイッチ（mode.txt）・合言葉（token.txt）・記録（audit.log・agent.log） | 消さない |
| `%ProgramData%\pc-agent\allow.txt` | 10 分の許可（管理者しか書けない場所） | 触らない |
| `devkit\hands\` | 作業のまとまり：timeline\（TIMELINE）・task.json（今の作業）・done\（DONE の報告）・git-folders.txt（Git で記録するフォルダ）・claude-hands-live.exe（LIVE の窓。スタートアップの「claude-hands LIVE」から起動）・claude-hands-switch.exe（スイッチと「許可しますか？」の窓。デスクトップの「Claude 操作スイッチ」）・asks.jsonl（許可・断るの記録）・tests\（試しの台本） | 消さない |
| `devkit\downloads\` | Claude が落としたもの（2026-11-28 から。カオルのダウンロードには置かない）。作業の終わりに分ける：取り直せるもの → 消す／結果・材料 → OneDrive の `2_移したデータ（本体はクラウドだけ）/claude-hands/datasets/`／次も使うもの → 残す。分け忘れが 14 日たったら容量の点検が取り置きへ（2026-12-05 変えた） | Claude が片付ける |
| `devkit\backup\` | バックアップの台本と結果（2026-11-27）：setup-restore.ps1（システムの保護の設定。管理者で 1 回）・onedrive-policy.ps1（OneDrive のフォルダの移動を止めるポリシー。管理者で 1 回）・copy-onedrive.ps1（OneDrive\1_バックアップ（PC の控え）\PC-Backup へ写す。毎時）・restore-test.ps1（戻す練習。管理者で読むだけ）と、それぞれの結果の .txt / .log | 消さない |
| `%ProgramData%\claude-hands\` | 守りの場所（pc-15 から。pc-setup.bat が UAC で作る）：holding（取り置き。Claude は入れるだけ）・status（毎日の点検の結果）・bin（点検の台本） | 触らない（取り置きから戻すのはカオル） |
| 予定のタスク `\claude-hands\` | RestorePoint（SYSTEM・毎日 12:00 に復元ポイント・30 日たった取り置きを消す・status\daily.txt に結果。pc-15 から台本は bin\hands-daily.ps1）・CopyToOneDrive（カオル・毎時とサインイン時に OneDrive へ写す） | 消さない |
| `OneDrive\1_バックアップ（PC の控え）\PC-Backup\` | デスクトップ・ドキュメント・ピクチャ・ビデオ・ミュージックの写し（元の場所はそのまま）。「クラウドだけ」の印つき（PC には 0.1 MB だけ。ショートカットは OneDrive の決まりで PC に残る）。2026-11-28 に「常に保持」から変えた | 消さない（中身は毎時作り直す） |
| `OneDrive\デスクトップ` ほか | 2026-06-10 に OneDrive のフォルダのバックアップが止まったときに残った前のデスクトップなど（クラウドだけ） | カオルが決める |
| `C:\Program Files\Sandboxie-Plus\`・`C:\Windows\Sandboxie.ini`・`C:\Sandbox\` | 箱（Sandboxie-Plus 1.18.6。2026-11-28 カオルが入れた）。Claude 用の箱 ClaudeBox の設定は pc-setup.bat が入れる（変えるには Sandboxie の設定のパスワードが要る。カオルだけが知る）。C:\Sandbox は箱の中身 | 本体と設定は触らない。箱の中身は Claude が Sandboxie の機能で空にする（PC.md の「箱」） |
| `devkit\go-ios\` | ios.exe・wintun.dll・鍵 selfIdentity.plist（iPhone の信頼はこれと結びついている。消すと iPhone で「信頼」をやり直す） | 消さない |
| `devkit\pymd3\` | pymobiledevice3 11.69.1（GPL-3.0）の Python の venv（2026-12-04。Python 3.14 から）。iPhone の道具の iphone_backup の local_*（PC のバックアップを取る）が使う。入れ直しは `scripts/pc/pymd3-setup.ps1`。読む台本 bkread.py は道具が自分の中の写しを devkit\iphone-mcp\py に書き出して使う | 消してよい（入れ直せる） |
| `devkit\iphone-backup\` | iPhone の PC バックアップ（暗号化なし・約 4 GB・個人の情報。2026-12-04 にカオルが「置いたまま」に決めた）。中を読むため（MCP.md の「PC のバックアップ」）。横の iphone-backup.out.log・.pid は最後に取った回の記録 | 消さない（repo・クラウド・チャットに中身を出さない） |
| `devkit\downloads\probe\` | 試しの道具 probe.exe（Releases の probe-N）と、その結果の絵（probe-shot.png・probe-sheet.jpg。iPhone の画面が写る）。試すときだけできる | 試しが済んだら Claude が片付ける（2026-12-04 の分は取り置きへ送った） |
| `devkit\setup\` | go.bat / go.ps1（道具が無いときの古いやり方）・config.ps1（ID など。公開しない）・files\・記録 | 消さない |
| `devkit\installers\` | **2026-12-05 から空（README.txt だけ）**。入れ直し用（.mcpb・pc-switch.zip・iloader の .msi・Apple Devices・WDA の .ipa など）は OneDrive の `2_移したデータ（本体はクラウドだけ）/claude-hands/installers/` に移した。使うときだけ `rclone copy onedrive:2_移したデータ（本体はクラウドだけ）/claude-hands/installers/<名前> %USERPROFILE%\devkit\installers\` で落とし、使い終わったら消す | 新しい版は OneDrive に上げ、古い版は OneDrive から消す |
| Claude の拡張機能 | `AppData\Local\Claude-Data\…\Claude Extensions\local.mcpb.iwataka793.iphone-dev-kit`・`…pc-dev-kit`（.mcpb を入れるとできる）。2026-11-26 に名前を claude-hands に変えたが、拡張機能の中の名前（iphone-dev-kit・pc-dev-kit）はそのまま（変えると別の拡張機能として二重に入るため）。見える名前は「iPhone（claude-hands）」「PC（claude-hands）」 | 触らない（入れ直しは設定の画面から） |
| `ドキュメント\pwtest-docker-code.zip` | Docker に残っていた pwtest（2026-02 の PC 版。CityRank の前身）のイメージ 3 つ（cloudv2:run・cloudv2:test・pwtest-core）から取り出した Python のコード。ほかに写しが無かったので残した | カオルが決める |
| Docker Desktop | 2026-11-25 にアンインストールした。どの開発でも PC の Docker は使っていない（CityRank の観測の箱は GitHub の上で作る）。Git（`C:\Program Files\Git`）は残した（今は使っていないが軽い） | — |
| 開発の道具でアンインストールしたもの（2026-11-25） | Swift Developer Toolkit 6.4.3・Visual Studio Build Tools 2022・Windows SDK・VS Installer（11/24 に Windows で swift test を試すために入れた。今は GitHub の CI で試す）。また要るときは winget で入れ直す | — |
| `AppData\Local\ms-playwright` | Playwright のブラウザ（701 MB・2026-08）。今は使っていないが、カオルが「あとで使うかも」で残した | 消さない |
| `.cache\codex-runtimes` | OpenAI の ChatGPT（Codex）アプリの部品（2.4 GB）。アプリはストア版で入っていて、いつも動いている（サービス「ChatGPT」） | 消さない（アプリを使うなら要る） |
| スタートアップ「新しい Outlook（最小化で起動）」 | Windows の起動時に新しい Outlook（olk）を最小化で開く。新しい Outlook は閉じると通知が来ないので、開いたままにするため（2026-11-25） | 消さない |
| `devkit\setup\outlook-new-check.ps1` | 新しい Outlook の設定の点検（そのまま実行）と戻し（-Fix）。repo の `tools/pc-settings/` が元。手で確かめる一覧も出す | 消さない |
| `devkit\setup\backup\Outlook（最小化で起動）.lnk` | 昔の Outlook（classic）の自動起動のショートカット。新しい Outlook に替えたので外した（両方動くと通知が二重） | classic に戻すときはスタートアップへ戻す |
| `AppData\Local\Microsoft\Olk_old_20261125` | 新しい Outlook の古いデータ（534 MB。7 月の古いアカウントが残っていてサインインできなかったので、リセットの前に名前を変えた）。2026-11-25 にカオルの許可でごみ箱へ | — |
| ダウンロード・デスクトップの .bat | もう無い。スイッチは窓に替えた（2026-11-25 にごみ箱へ）。.bat は Releases の zip の中に予備として残っている | — |

- 2026-11-25 にごみ箱へ送ったもの：ダウンロードの iphone-mcp・pc-mcp（古い .bat と pc-agent.exe）、デスクトップの .bat 7 つ、`devkit\iphone-dev-kit`（11/24 に Windows で swift test を試したときの repo の写しとビルドの残り 174 MB。今は CI で試す。要るときは clone し直す）、古い .mcpb、作業の残り。ごみ箱から戻せる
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
4. **iPhone に入れる**（人の手なし。2026-11-24 確認済み）：3-5 の手順で PC から LiveContainer に直接置く
   - 予備：カオルに Safari で `https://github.com/iwataka793/claude-hands/releases/latest/download/DevKit.ipa` を開いて LiveContainer で入れてもらう
   - 入ったかどうかは DEVKIT のログの `commit=` か、画面下の `build:` がコミット番号と同じかで確かめる
   - 比べる相手は「入れた build-N のタグのコミット」。ios.yml は App/・Core/・ios.yml・scripts/*.sh が変わったときだけ動くので、ほかのファイル（docs など）だけのコミットでは新しい build-N はできない
   - Actions が実行中なら、終わるまで待ってから比べる
5. **実機で動かして見る**：PC の go.bat（3 章）。ログ・画面・操作が一度にできる
6. **記録**：分かったことは LOG.md の一番上に書く

### 2-0. PC・iPhone が無いときは stage のブランチで用意しておく（2026-11-29〜）

- カオルの PC・iPhone がつながっていない間に作れるもの（確かめが CI でできるもの）は、`stage/…` のブランチで作って push する。CI（pc-mcp build）は stage のブランチでも組み立てと Windows の通しの試験をするが、入れ直し用（pc-N）は作らない（release は main だけ）
- PC がつながったら、明日の確かめ（今の main の版）が済んでから stage を main に入れる → 入れ直し用が 1 つできる → カオルの入れ替えは 1 回 → Claude が箱と実機で確かめる（LOG にその回の「PC で確かめること」の一覧を書いておく）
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

**iPhone のときは、まず MCP（[MCP.md](MCP.md)）が使えるか確かめる**：道具に `iphone_status` があれば、iPhone の確認・操作・DevKit の入れ替えはそれで行う（速い）。スイッチがオフなら、カオルに「見るだけ」か「操作も可」にしてもらう。MCP が無いときだけ、以下の go.bat のやり方を使う。

### 3-1. つながっているか

- `get_device_info` → `connectedFolders` に `%USERPROFILE%\Downloads`（ユーザーフォルダの Downloads） があれば OK
- つながらないとき：PC が寝ている／Claude デスクトップアプリが閉じている。カオルに頼む
- iPhone は USB でつなぎ、ロックを外してもらう（ロック中はつながらないことがある）

### 3-2. 台本を置く（初回・更新時）

最初に、PC の go.ps1 / go.bat が repo と同じかを確かめる（`device_stage_files` で取って `cmp`）。違えば置き直す。

repo の `scripts/pc/` を PC の `%USERPROFILE%\devkit\setup\` に置く（2026-11-25 に Downloads\devkit-setup から移した）。このフォルダが get_device_info の connectedFolders に無ければ、先に `device_request_folder_access` で `~\devkit\setup` をつないでもらう。

1. `SendUserFile` で go.ps1 / go.bat を送る（file_uuid が返る）
2. `device_commit_files` で `<ユーザーフォルダ>\devkit\setup\go.ps1`（get_device_info の connectedFolders の下） などに書く（既にあるなら `force: true`）
3. 初回だけ：`config.example.ps1` を元に `setup\config.ps1` を作って置く（Claude が作れる。LiveContainer の bundle id は `ios apps --list` の LiveContainer の行だけを絞って調べる）
   - 値は PC の中だけに置く。公開 repo に書かない

.ps1 は「UTF-8（BOM 付き）＋ CRLF」でないと、Windows PowerShell 5.1 で日本語が壊れる。repo では `.gitattributes` で CRLF にし、BOM はファイルに入れてある。新しく作るときも同じにする。

### 3-3. 実行する（go.bat）

1. `plan.json`（3-4）を作り、`SendUserFile` → `device_commit_files` で `setup\plan.json` に置く
2. computer use でエクスプローラーを開き、`devkit\setup` の `go.bat` をダブルクリックする
   - 開き方：`computer_open_application("エクスプローラー")`（またはタスクバーのフォルダのアイコン）→ ホームが開くので、アドレス欄の上の一覧から「devkit」→「setup」と開く
   - 許可していないアプリ（通知の窓など）が一番前にあるとクリックが断られる。エクスプローラーの窓を一度押して前に出してからやり直す
   - 初回は `computer_resolve_access(["File Explorer"])` → `computer_request_access`
   - エクスプローラーは click 権限だけ（打鍵・右クリック不可）。ダブルクリックで .bat を動かすのは可
   - 一覧の並びはファイルを置くたびに変わる（新しい順）。**ファイルを置いたら 2 秒待ち、押す直前に `computer_zoom` で名前を確かめてから、別の呼び出しで押す**（zoom と押すのを同じ batch に入れると確かめた意味がない。2026-11-24 に config.ps1 を開いてしまった）
   - 待ちは 1 回 50 秒まで。長いときは分けて待つ
3. 結果を読む：`device_stage_files` で `setup\last-result.txt` を取る。画面は `runs\<日時>-<name>\*.png`
   - かかる時間：WDA ありで 40〜90 秒（トンネル 15 秒＋WDA の起動 5 秒＋操作）。最後の行が `== 完了` なら終わっている。1 行目の時刻が今回のものかも確かめる（前の結果を読まない）
   - iPhone のログの時刻は PC の記録より 2 秒ほど早く出ることがある（時計のずれ）
4. 終わったら `computer_release_lock`

### 3-4. plan.json の書き方

```json
{
  "name": "swipe",
  "match": "DEVKIT",
  "wda": true,
  "target": "livecontainer",
  "actions": [
    {"do": "activate"},
    {"do": "screenshot", "name": "before"},
    {"do": "drag", "from": [195, 250], "to": [195, 550], "duration": 0.2},
    {"do": "tap", "at": [195, 400]},
    {"do": "wait", "sec": 2},
    {"do": "source"},
    {"do": "screenshot", "name": "after"}
  ]
}
```

- よく使う形（DevKit を前に出して上下にスワイプ）：`{"name":"check","match":"DEVKIT","wda":true,"target":"livecontainer","actions":[{"do":"activate"},{"do":"wait","sec":2},{"do":"drag","from":[195,250],"to":[195,550]},{"do":"wait","sec":2},{"do":"drag","from":[195,550],"to":[195,250]},{"do":"screenshot","name":"after"}]}`
  - `activate` で LiveContainer の一覧（マイアプリ）が出たときは、DevKit は動いていない。`{"do":"tapText","text":"実行"}` と `wait` 8 秒を足す。どちらが出るかは、その前の状態しだい
- `match`：iPhone のログから抜き出す文字（正規表現）。結果に最後の 60 行が出る。全部は `runs\...\syslog-match.txt`
- `wda: false`：操作せず、`seconds` 秒ログを取って前後の画面を撮るだけ
- 座標は WebDriverAgent の単位（iPhone 16e は 390×844）。結果の「画面の大きさ」に出る
- `source`：画面の部品一覧（XML）。ボタンの位置や文字を調べるのに使う
- `target`：`livecontainer` は config.ps1 の LiveContainer。ほかのアプリは bundle id を書く
- ほかの操作：`terminate`（アプリを終わらせる）、`tapText`（`"text":"実行"` のように文字で部品を探して押す。`index` で何番目か）、`tree` / `pull` / `push` / `pushdir`（開発者署名のアプリの中のファイル。書き方は go.ps1 の先頭）
- WDA の失敗は理由（返ってきた本文）も結果に出る

### 3-5. DevKit を LiveContainer に直接入れる（確認済み）

LiveContainer は起動前に `LCAppInfo.plist` の `LCPatchRevision` を見て、古ければ実行ファイルにパッチを当てて自分の証明書で署名し直す。これを使う。

1. 今の `LCAppInfo.plist` を取る（plan）：
   `{"name":"lc-pull","wda":false,"actions":[{"do":"pull","app":"livecontainer","path":"/Documents/Applications/io.github.iwataka793.devkit.app"}]}`
   → `device_stage_files` で `runs\<日時>-lc-pull\pulled\io.github.iwataka793.devkit.app\LCAppInfo.plist` を取る（これが控えにもなる）
2. クラウドで作る：Releases `build-N` の DevKit.ipa を取り、
   `python3 -I tools/lc-install/prepare.py DevKit.ipa LCAppInfo.plist out/`
   （.app の中身 ＋ `LCPatchRevision` を消した LCAppInfo.plist ができる）
3. `out/` の各ファイルを `SendUserFile` → `device_commit_files` で `setup\files\` に置く（`force: true`）
4. plan で入れて起動：
   ```json
   {"name":"lc-install","match":"DEVKIT","wda":true,"target":"livecontainer","actions":[
     {"do":"terminate"},
     {"do":"pushdir","app":"livecontainer","local":"files","remote":"/Documents/Applications/io.github.iwataka793.devkit.app"},
     {"do":"activate"},{"do":"wait","sec":2},
     {"do":"tapText","text":"実行"},{"do":"wait","sec":8},
     {"do":"screenshot","name":"after-run"}
   ]}
   ```
   - 先に `terminate` で LiveContainer を止める（動いている実行ファイルを上書きしない）
   - LiveContainer の画面は日本語（ボタンは「実行」）。`tapText` で押せる
   - LiveContainer を起動し直したとき、前に動かしていたアプリがそのまま立ち上がることがある（`tapText` が 0 個でも、DEVKIT のログが出ていれば起動している）
5. 確かめる：DEVKIT のログの `commit=` が新しい番号か、`after-run.png` の画面下 `build:`
- 注意：`pushdir` は上書きだけで、新しい版で無くなったファイルは消えずに残る
- うまくいかないときは、1 の控え（pulled の中身）を `files` にして `pushdir` すれば元に戻せる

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

- 道具：rclone v1.76.0（winget の Rclone.Rclone。本体は `%LOCALAPPDATA%\Microsoft\WinGet\Packages\Rclone.Rclone_…\rclone-v1.76.0-windows-amd64\rclone.exe`）。設定（鍵）は `%APPDATA%\rclone\rclone.conf`（PC の中だけ。表示しない・repo と箱に入れない）。名前は `onedrive:`
- つなぎ方：`rclone config create onedrive onedrive config_type=onedrive` → Chrome に Microsoft のサインイン → カオルがサインインして許可。**この OneDrive には隠れた領域（driveId が b! で始まるもの）が 4 つあり、rclone が最初にそれを選んで「ObjectHandle is Invalid」で失敗した**。Graph の `/me/drive` で本体の id（16 桁）を確かめ、`rclone config update onedrive drive_id=<本体の id> drive_type=personal` で直した（id は記録に書かない）
- OneDrive のいちばん上は 2 つに分ける（2026-12-05 夜に今の形にした）：`1_バックアップ（PC の控え）`（PC にあるものの控え。中に `PC-Backup`。PC に出すのはこれだけ）と `2_移したデータ（本体はクラウドだけ）`（PC から移したもの・クラウドにしか無いもの。`01_仕事`〜`05_電子書籍`・`Videos`・`ドキュメント`・`claude-hands`）。claude-hands の分は `2_移したデータ（本体はクラウドだけ）/claude-hands/`（datasets・installers・sim・downloads-auto）。ほかに一番上に残るのは Microsoft のアプリが使う決まった場所（個人用 Vault・アプリ・Attachments・Microsoft File Share・Microsoft Copilot Chat ファイル。動かさない）と「OneDrive をクラウドで開く.url」
- 見るとき：PC の OneDrive のフォルダ（%USERPROFILE%\OneDrive）の「OneDrive 移したデータを開く.url」（カオルの頼みでデスクトップではなくここ。ブラウザの OneDrive で `2_移したデータ（本体はクラウドだけ）` が開く。URL は `https://onedrive.live.com/?id=<フォルダの id>&cid=<ドライブの id>`。id は `rclone lsjson --dirs-only onedrive:` の ID 欄の「#」の右と左。id は記録に書かない）。中身の大きさは `rclone size "onedrive:<フォルダ>"`
- 移す手順：`rclone copy <PC の元> onedrive:2_移したデータ（本体はクラウドだけ）/claude-hands/<先>` → `rclone check <元> <先> --one-way` で「0 differences」を確かめる → カオルに聞いてから PC の元を消す（大きいものは取り置きに入らないので、取り置きを通さずに消す。控えは OneDrive と OneDrive のごみ箱 30 日）
- クラウドの中だけで動かす：`rclone move onedrive:A onedrive:B`（PC には落ちない）。大きさは `rclone size`、一覧は `rclone lsd`
- 同期のフォルダ（%USERPROFILE%\OneDrive）は通さないので、PC とクラウドの二重にはならない

### 3-6. 守ること（PC）

- 結果（last-result.txt・iPhone のログ）には、チーム ID 付きの bundle id や端末の名前が入る。LOG.md などに写すときは `<チームID>` のように伏せる
- iPhone の出力は**必要な行だけに絞ってから読む**。`ios apps --list` などはアプリ一覧が全部出る（個人情報）
- SideStore の記録（ConsoleLogs）には Apple ID のメールアドレスやログイン用の一時データが入る。チャットに出さない・repo に入れない
- PC のファイルを消すときは、先にカオルに確認する。消すときは完全削除ではなく「ごみ箱へ」（`Microsoft.VisualBasic.FileIO.FileSystem.DeleteFile(..., 'SendToRecycleBin')`）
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

- ビルド：wda.yml。Releases `wda-N` の **WebDriverAgentRunner-ss.ipa** を使う（`WebDriverAgentRunner.ipa` は旧形式）
- 入れ方：iPhone の Safari で ss.ipa を落とす → LocalDevVPN をオン → SideStore の My Apps「＋」→ 選ぶ
  - LiveContainer の中ではなく iPhone 本体に入る（LiveContainer の中では動かない）
- 更新：SideStore の 7 日更新（Refresh）に任せる。PC 側の自動更新はやめた
- 形：テスト本体は `アプリ/WebDriverAgentRunner`（PlugIns の外。PlugIns は空）。道具（iphone-mcp）の既定のテスト本体の名前は `../WebDriverAgentRunner`（環境変数 `IPHONE_MCP_WDA_TEST` で変えられる）。PlugIns に何か入った形だと SideStore の更新が毎回断られる（6 章）
- 使う API（go.ps1 の中）：`/status`、`POST /session`、`/session/{id}/wda/apps/activate`、`/session/{id}/window/size`、`/session/{id}/wda/dragfromtoforduration`、`/session/{id}/wda/tap`、`/session/{id}/source`

---

## 6. SideStore / LiveContainer の注意

- SideStore は LiveContainer 同梱版（0.6.4-20260714、LiveContainer/SideStore の ddf08f58）
- **本番ビルドでも DEBUG が有効**で、署名の準備のときに PlugIns の中の「.xctest」を含む名前のものを黙って消す（2026-11-24 の LOG）。テスト部品を含むアプリは名前から `.xctest` を外す（`tools/wda-sidestore/make_ss_ipa.py`）
- **PlugIns に「.appex」でないものを入れない**：入れるときは PlugIns の中の束を全部「拡張」として表に書くが、更新（Refresh）は .appex だけを数えて表と比べ、合わないとエラー 1408「App Extensions in DB and Disk are matching: false」で断る。同じ Refresh All の中のほかのアプリ（LiveContainer も）まで同じエラーで失敗する（LOG 2026-12-02）。WebDriverAgent はテスト本体を PlugIns の外に出した形で入れる
- 更新は「新しいプロファイルを入れる」だけ（アプリは入れ直さない）。期限の前でもいつでも 7 日に戻せる（App ID の期限は関係ない。2026-11-25 の「期限前の Refresh は何もしない」は間違いだった）
- 自動更新：ショートカット DevKitRefresh6 の先頭の時刻「21:00 に・毎日」（iOS 27 のオートメーション。ショートカットを消すと一緒に消える）。前の更新から 6 日たっていて Wi-Fi があるときだけ、LocalDevVPN に接続して Refresh All。前の更新の日は iCloud Drive のショートカットのフォルダの `devkit-refresh-last.txt`（PC では `iCloudDrive\iCloud~is~workflow~my~workflows\`）
- 更新に PC は要らない。要るのは LocalDevVPN のオンと **Wi-Fi**（モバイル回線だけだと「not connected to Wi-Fi, Bridge or a Wired network」で止まる。LOG 2026-12-02）
- 更新がうまくいかないときは、まず記録（ConsoleLogs）の `AppManager.log(): error` と `Failed to Refresh` の行を見る（アカウントの行は除いて絞る）
- LocalDevVPN の Tunnel IP は `10.7.0.0`（SideStore は Tunnel IP + 1 に話しかける）。SideStore の Health Check がすべて緑なら OK
- Anisette サーバーは「SideStore (New)」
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

### 7-0. 目の学び直し（Modal の GPU。2026-12-01〜・いまはこちらを使う）

- アカウント：カオル（GitHub で登録・ワークスペース iwataka793）。カード登録済み（GPU はカードが無いと使えない）。無料分は毎月 30 ドル（T4 は 1 時間 0.59 ドル＝月 50 時間ほど）。**使える上限（Usage limit）は 30 ドル**にしてある（無料分を超えて請求されない）。上限を変えるのはカオル
- 鍵：PC で `python -m modal token new` → カオルの Chrome に「Create token」が出る → カオルが Authorize。鍵は PC の Modal の設定に入る（Claude は見ない）
- **1 回の回し方（録画 → 正解 → 材料 → 学習 → 試験）**
  1. 録画：ゲームのタブで rec.js・rec2p.js を入れ（窓を 4 つ並べて同時に撮れる：別の窓にしないと見えないゲームは止まる。4 つのときは `REC_EVERY=2`）、オプションで「タイムせいげん なし」、選ぶ画面（青）で `RECLOOP.run(PLAN, 0)`（PLAN の 1 つ＝[1P キャラ, 2P キャラ, 面]・1 試合 3 分ほど・40 秒撮る）。tar はカオルのダウンロードに落ちる → `devkit\downloads\sf2-rec` へ移して stage
     - **2026-12-06〜の撮り方**：Claude 用の Chrome は「隠れても止めない」指定で起動する（stage/chrome-visible の直し。入る前は手で起動し直す：LOG 2026-12-06 昼）。広告は「広告を再生」→「広告視聴完了」→「ゲームをプレイ」をこの会話のときだけ Claude が押した（カオルの許可）。窓を足すときは **`window.open(url, '_blank', 'popup,noopener')`**（noopener が無いと 4 つが 1 つのプロセスに入り、1 つあたり 1 秒 25 コマに落ちる。別にすると 4 つとも 60）。**窓を閉じると「このサイトを離れますか？」が出て、同じプロセスの窓が全部固まる**（UI オートメーションで「このページを離れる」を押して直した）
     - キャラと面は `recver.js` の `VER.run(PLAN, 'sf2-za', 1)` で、画面の名前の形を読みながら選ぶ（1P と 2P のカーソルは同じ枠に重なれず、そこへのキーは無視される。面のカーソルは前の試合の面から始まる）。形は 1 つの窓で `VER.learnNames()`・`VER.learnStages(今の面)` で覚え、見本を目で確かめてから `VER.send()`、ほかの窓は `VER.listen()` で受ける
     - 面の番号：0 日本（リュウ）1 日本（本田・風呂）2 ブラジル 3 アメリカ（ガイル・空軍基地）4 アメリカ（ケン・船）5 中国 6 ソ連 7 インド 8 タイ（ベガ・鐘）9 タイ（サガット・大仏）10 ラスベガス 11 スペイン
  2. 正解：作業場で `vision/ingest.sh vNN`（tar を開いて `vision/selflabel.py` で正解。目の答えは `det_<目>.json` にとっておくので 2 回目からは数秒）。新しい面は **`vision/labsheet.py` の見本 12 枚を必ず目で見る**（観客・背景の人に枠が付いていないか）
  3. 材料：`python vision/mkds.py <作業場> <出力>` → ds.zip（rec2・rec3 と exclude.txt の録画は入れない。「誰か」まで答える目は `--id`、SAM 2 と目を合わせた正解は `--id --lab=s2.json`。暗転の写し `--dim=0.15`・金網を重ねた写し `--fence=0.1`）。24 MB ずつに分け（**device_commit_files は文字に見えるファイルの改行を書き換えることがある**ので、tar は 512 の倍数でない 23999999 バイトで分け、必ず MD5 を両方で比べる。LOG 2026-12-05 夜 3）、`/mnt/user-data/outputs/` から device_commit_files で `devkit\downloads\<回>` に置き、PC でつなぐ（MD5 を両方で比べる） → `python -m modal volume put hands-data ds.zip /<回>/ds.zip --force`。続きから学ぶ前の目の .pt も Volume の一番上へ。材料は OneDrive の `datasets/modal/<回>/` にも控える（置き場所の決まり）
  4. 学習（2026-12-05 から）：`tools/research/vision/modal/train_modal.py` を同じフォルダに置き、`python -m modal deploy train_modal.py` → `python train_modal.py --epochs 40 --base actor6.pt --out actor7id --ds <回>/ds.zip [--names "RYU,…"]`（呼びっぱなし。すぐ返る）。**このあと PC を切っても最後まで学ぶ**（`modal run`・`--detach` は PC が眠ると 2 分で取り消された。LOG 2026-12-05 夜 2）。進みは `python -m modal app logs hands-eye-train`、終わると Volume の `runs/<out>/` に onnx・pt・csv・done.txt ができる → `python -m modal volume get hands-data runs/<out>/<名前> <PC の場所>`（フォルダごとの get は 1 つのファイルにまとまってしまったので、ファイルごとに）。材料 12000 枚で 40 回 21 分。**Modal は終われば自分で止まる**
  5. 試験：`vision/evaltest.py <目.onnx>…`（rec2・rec3 の手で付けた正解で「見つけた割合」「余計な枠」）と、学習に入れていない録画で比べる。名前は `vision/detrun.py <目.onnx> sf2/<録画>…` で答えを作り、`test/name_test.js <録画>… --det=det_<目>.json --gt=id [--byclass]`（自動の正解で、どの目も同じコマを数える）。
  - **正解の作り方（2026-12-06 午後〜）**：SAM 2（sam2_modal.py。切り抜きも `sam2/masks/<録画>.npz` に残る）→ `sam2/sam2mask.py <結果> <マスク> 録画…` で切り抜きの外枠 1 通りの正解 `s2m.json` → `mkds.py … --id --lab=s2m.json --dim=0.15 --fence=0.1`。**ソ連の面は手前の金網で切り抜きが頭だけになる**ので、`sam2/defence.py` で金網を消した絵を `<録画>_nf` として SAM 2 にかける（sam2mask.py が自動でそちらを使う）
  - 目の答えの後片付け（detrun.py の nms）：重なり 0.5 で 1 つ ＋ **同じ名前の枠の入れ子（小さいほうの 7 割以上が入る）は大きいほう 1 つ**（2026-12-06〜。ザンギエフの回る技で体全体と足だけの 2 つを出したため）
  - 面ごとの試験（2026-12-06〜）：作業場の `exclude.txt` に面ごとの試験の録画（その面とその 2 人の組み合わせは学習に 1 本も入れない）と理由を書く。面と 2 人の一覧は作業場の `stages.json`。数えは `vision/idcount.py det_<目>.json <録画>…`（2 人ちょうど・余計な名前の枠）。**完成の基準①は全部の試験の録画で 2 人ちょうど 90% 以上・余計な枠 5% 以下**
  - 暗転を含めて測るとき：`detrun.py … --all`（体力の帯が見えないコマにもかける → det_all_<目>.json）。ゲームを動かしながらの目は帯に関係なく毎回かけるので、名前の試しはこちらで（帯のあるコマだけだと、暗転のコマで前のラウンドの答えが残り「取り違え」に数えてしまう。LOG 2026-12-06 朝 2）
  - ブラウザで動かす目は `vision/rgbaeye.py <目.onnx> <出す.onnx>` で準備を中に入れる（入力は getImageData の RGBA 448×512 そのまま。縮め方は PIL の BILINEAR と同じ。**2×2 の平均や drawImage で縮めると点が大きく落ちる**）
  - **ゲームの上で毎コマ（2026-12-06 夜〜）**：目は CPU の Worker で動かす（`vision/eyebench/ingamecpu.js` の `EYEC.start({ n: 4 })`。wasm・1 本ずつ・1 回 22 ミリ秒）。WebGPU の Worker は GPU が遅くなる時間に 1 回 300 ミリ秒まで落ちた。目の中身はゲームのタブの `window.EYEBUF`（送り役のページ `devkit\downloads\eye\sender<N>.html` から postMessage）
  - **CPU 戦（完成の基準③）**：ゲームのタブに `player-sf2.js` と `sf2live.js` を入れて `SF2LIVE.start({ me: 0 })`（選手の 2 人の位置を名前の付いた目で決める）。ページへの入れ方：repo に push して `https://cdn.jsdelivr.net/gh/iwataka793/claude-hands@<コミット>/tools/research/<ファイル>` を fetch して eval（コミットの番号で指すので古い控えを読まない）。取り違えの候補は `SF2LIVE_L.report()`・`shots`（候補の絵）で確かめる
- **作業場から PC なしで Modal を使う（2026-12-06〜）**：作業場の外への出口は gRPC を通さないので Modal の CLI は作業場から動かない → Modal に置いた受付口 `hands-gate`（`tools/research/vision/modal/gate_modal.py`・住所 `https://iwataka793--hands-gate-web.us-east.modal.run`）にふつうの HTTPS で頼む。作業場で `python gate.py ls / put / get / spawn / call`（`gate.py`）。合言葉は Modal の Proxy tokens の `hands-gate`（Environments は main）で、作業場の `~/.hands-gate` に置く（会話ごとに作業場が新しくなるので、使うたびに置き直す。カオルが devkit\downloads に 2 行のメモを置き、Claude が移したら PC のメモは消す）。claude.ai の設定「機能 → 許可ウェブサイト」に受付口の住所と `api.modal.com` を足した。50 MB ずつ送って 1 秒 10 MB ほど。呼べる関数は gate_modal.py の ALLOWED だけ。**送った直後に spawn すると、動き出した側から見えず FileNotFoundError になることがある**（2026-12-06：送り終わってすぐの 15 本が失敗・数分後に呼び直して通った）→ 送り終えてから少し待って spawn し、失敗は呼び直す。受付口を直したときだけ PC で `python -m modal deploy gate_modal.py`
- **PC の Python・rclone の置き場所（2026-12-06 に分かった）**：Claude のアプリ（ストア版）から動いた PC の道具が `AppData\Roaming` に入れたものは、実は `AppData\Local\Packages\Claude_pzs8sxrjxfjjc\LocalCache\Roaming` に振り分けられていた（modal 1.7.0・kaggle 2.2.5 と rclone の設定）。PC の道具が振り分けの外で動くと見えなくなる → Modal・Kaggle は本来の場所に入れ直した。rclone は `--config C:\Users\iwata\AppData\Local\Packages\Claude_pzs8sxrjxfjjc\LocalCache\Roaming\rclone\rclone.conf` を付けて呼ぶ（どちらで動いても使える）
- **PC を離れるとき**：画面を消さない。この PC は画面が消えると待機（モダンスタンバイ）に入り、スリープ止め（SetThreadExecutionState）が入っていてもつながりが切れた（2026-12-05）。Modal に置いた学習は止まらないが、受け取り・試しは PC が要る
- PC の Python 3.14 では `PYTHONUTF8=1` を付ける（日本語の出力で止まらないように）

### 7-1. 目の学び直し（Kaggle の GPU。2026-12-01〜）

- 2026-12-01 午後は編集画面からでも GPU の待ち列が 1 時間以上だった → Modal に切り替えた。Kaggle は予備

- アカウント：カオル（ユーザー名 iwataka793・Google で登録・電話の確認済み）。GPU は週 30 時間ほど（T4×2。P100 は引退）
- 鍵：`%USERPROFILE%\.kaggle\access_token`（新しい API トークン。kaggle 2.2.5 が読む）。置くのはカオル：PowerShell で `Read-Host -AsSecureString` に鍵を貼る形（**コマンドを先に動かしてから鍵をコピーして貼る**。先に鍵をコピーするとコマンドのコピーで上書きされる）。Claude は中身を見ない
- PC の kaggle コマンド：`python -m kaggle …`（`PYTHONIOENCODING=utf-8`。`cmd /c` は許可が要るので使わない）
- 自分だけのデータ（private。公開しない・公開 repo に入れない）：
  - `iwataka793/sf2-rec`：記録（`devkit\downloads\sf2-rec\sf2-recN.tar`）。Kaggle は tar を中で開いて `sf2-recN/f00000.png…` のフォルダにする
  - `iwataka793/hands-train`：正解 `labels.json`・作り物の場面 `synth.zip`（中で開かれ synth/synth/…）・始めの重み `actor2.pt`
  - 足すとき：フォルダにファイルを置いて `python -m kaggle datasets version -p <フォルダ> -m "<何を足したか>"`（全部上げ直し。1 秒 40 MB ほど）
- 台本：`tools/research/vision/kaggle/train.py`・`kernel-metadata.json`（ノートブック `iwataka793/hands-eye-train`・GPU・ネットあり）。`python -m kaggle kernels push -p <フォルダ> --no-run` で保存だけする
- **動かすのは編集画面から**：`https://www.kaggle.com/code/iwataka793/hands-eye-train/edit` を **カオルの Chrome**（profile=kaoru）で開き「Run All」。裏で動かす列（push で走らせる・Save Version）は GPU のとき何時間も順番待ちのままになる（2026-12-01。掲示板にも同じ報告）
  - コンソールの Enter は道具の決まりで Claude は押せない（押すのはカオル）
  - 終わったら出力の一覧（/kaggle/working）の「Download」で best.onnx・result.json をカオルのダウンロードに落とし、`devkit\downloads\kaggle-out` へ移す（best.pt は落ちてこないことがある）
  - **使い終わったら「⋮ → Stop session」で止める**（開いている間は GPU の時間が減る）
- 正解の付け方：`vision/bridge.py`（合ったコマの間を色の目で埋める）・`vision/selflabel.py`（新しい目の確かな枠 2 つのコマ＋前後から見積もった所の弱い枠で 1 人足すコマ）。足したら見本を目で見る

---

## 8. 未検証・これから

- 新しいセッションでの試験は 2026-11-24 に済み（LOG 参照）。手順が大きく変わったらもう一度やる

### 次に PC がつながったらやること（2026-11-25 カオルに頼まれた）

PC の道具（[PC.md](PC.md)）を入れて確かめる：
1. （済 2026-11-25。2〜5 も済。残りは DPI と画面・部品の操作）Releases の最新の `pc-N`（いまは pc-4）の `claude-hands-pc.mcpb` と `pc-switch.zip` を PC のダウンロードに置く
2. カオルに `pc-switch.zip` の中の `pc-setup.bat` を 1 回実行してもらい、`claude-hands-pc.mcpb` を拡張機能に入れてもらう
3. カオルに PC-VIEW を押してもらい、`pc_status` → `pc_disk`（引数なし）→ `pc_problems` で、カオルの PC で実際に動くか確かめる
4. PC-ALLOW の流れ（UAC の「はい」→ 10 分の許可 → 切り替えで取り消し）を 1 回試す
5. PC.md の最後の「まだ確かめていないこと」（ストア版 Claude からの 127.0.0.1 と token.txt・UAC と %ProgramData% の書き込みの制限・.bat の日本語・画面の拡大率）を 1 つずつ確かめて、PC.md と LOG.md を直す

iPhone の道具（[MCP.md](MCP.md)）の残り：
6. （済 0.1.7）文字で押す（iphone_tap_text）：同じ文字が複数あるとき、見えていて押せる方を選ぶ（マップの「出発」で外れた）
7. （済 0.1.7。かかっている・外れているの両方を実機で確かめた）ロックの判定：画面（真っ黒）ではなく iOS の状態で見て、外れていなければ「カオルに外してもらう」と返す
8. （済 0.1.7）ログを PC のファイルにも残す（3 万行からあふれて、前のことを確かめられなかった）
9. （済 2026-11-25）設定アプリの操作（名前で開く → 検索欄に打つ → スクロールして探す。見るだけで何も変えない）と、ショートカットを 1 つ作って URL で実行するところまで確かめる
10. （済 2026-12-02。更新が効かなかった本当の理由は WebDriverAgent の PlugIns の形だった。直した形で入れ直し、Refresh All とショートカットの両方で WDA・LiveContainer とも 7 日に戻った。自動更新は毎日 21:00 のオートメーションから DevKitRefresh6（Wi-Fi・6 日・VPN 接続を見てから更新。LOG 2026-12-02 朝 2）。画面ロック中の本番は 12/8 21:00 に記録で確かめる）SideStore に、ショートカットから入れ直し（Refresh All）を呼ぶ機能があるか見る（次の入れ直しの期限は 12 月 1 日ごろ）

安全の見直し（2026-11-25）：

11. （済 2026-11-25）PC に残っていた SideStore のログの写しは消した

遠隔で PC の電源を入れる（Wake-on-LAN）の下調べ（2026-11-25 カオルの頼み）：

12. （終わり 2026-11-25：今の PC では合図で起こせないと分かり、カオルが打ち切った。試しのものは片付けた。LOG 参照）PC の道具で、見るだけで調べる（何も変えない）：スリープの方式（`powercfg /a`。モダン スタンバイか S3 か）、LAN アダプター（USB-C の変換）の種類と起こす機能（`Get-NetAdapter`・`Get-NetAdapterPowerManagement`・`Get-NetAdapterAdvancedProperty` のマジックパケット）、起こせる機器（`powercfg /devicequery wake_armed`）、最近の起きた理由（イベントログの Power-Troubleshooter）。見込み：USB の LAN アダプターは電源を切った状態からは起こせない。スリープからなら見込みあり。結果と、変えるなら要る設定をまとめてカオルに出し、変えるのは決めてから

iPhone の中身を調べる道具（PC の道具の iPhone 版。2026-11-25 カオルの頼み）：

13. （済 2026-11-25。仮の位置・Safari のページ・DevKit ののぞき窓まで）今の iPhone の道具は画面の操作が中心。PC の道具のように、iPhone の中身を見る道具にする。先に、各窓口が iOS 27 で答えるかを見るだけで 1 つずつ試す（go-ios v1.3.2 に部品あり）：端末の情報と空き容量（lockdown・disk_usage）、アプリごとの大きさ（installationproxy）、クラッシュの記録（crashreport。ほかのアプリの分も）、プログラムごとの CPU・メモリ（instruments の sysmontap）、電池の状態（diagnostics の IORegistry）、構成プロファイル（mcinstall）。答えたものだけを道具にする（5〜7 個に抑える。見るだけで使える）。アプリの一覧・クラッシュの記録は個人の情報なので repo に写さない
    さらに、画面を毎回操作するのではなく、中から動かす分も同じ形で試す（カオルの頼み：PC の道具のように効率よく内部で動く）：アプリの起動・終了（instruments の processcontrol。WDA なし）、自分のアプリ・LiveContainer のファイルの読み書き（house_arrest。テストのデータ・設定）、写真などのフォルダ（afc）、クリップボードへの書き込み（pasteboard。打つ代わりに貼る）、URL・ショートカットの直接実行、開発用の仮の位置（simlocation）、言語・時刻の形式・タイムゾーンなどの一部の設定（lockdown。変える前にカオルに確かめる）、WDA なしの画面（instruments の screenshot）、Safari の中のページ（webinspector。設定でオンが要る）。ほかのアプリの細かい操作だけは画面（WDA。部品の名前で押す）が残る。自分のアプリには PC から呼べる受け口（のぞき窓）を入れる

残り（2026-11-25 時点）：

14. 「消してから打つ」：設定の検索欄は 0.1.16 で確かめた（2026-11-25。「Wi-Fi」→「一般」に入れ替わった）。残り：Flutter のアプリで「消してから打った」と返したのに実際は消えていなかった件（Wolow で見つけた。Wolow は消したので、次に Flutter のアプリを触るときに、打ったあとに欄の値を読んで確かめるよう直す）
15. PC の道具：画面の拡大率（DPI）が 100% でないときの座標と、画面・部品の操作（pc_ui_do・pc_keys）を、カオルの PC で確かめる
16. （済 2026-11-26）ブラウザの道具をカオルの PC で確かめた（pc-13：chrome://inspect のリモートデバッグ・Chrome の許可・ブラウザのスイッチ・速さ。PC.md の「ブラウザ」）。残り：ふつうのサイト（買い物・設定の画面）で、読む量（トークン）と往復の数を見る
17. 守りと窓の作り直し（2026-11-26〜27 に設計だけ。[ASK-DESIGN.md](ASK-DESIGN.md)）：作る前に、PC で確かめること 12 こ（ASK-DESIGN.md の最後。古い道 go.bat の転送を PC の中だけに直すことも含む）を記録を取って確かめる。作るのはカオルが「作って」と言ってから
18. 3 つの手の連動（[LINK-DESIGN.md](LINK-DESIGN.md)）：2026-11-29 に 17 を待たずに作った（台本の iPhone・iCloud の手・COMPARE・見張り AUTO・外からの入口。LINK-DESIGN.md の「作ったもの」）。作る前の確かめ 5 つは LOG.md の 11-29 朝 5
19. iPhone を中から扱う（2026-11-27 に方針だけ。[LINK-DESIGN.md](LINK-DESIGN.md) の「iPhone を中から扱う」）：内部の窓口の棚卸し → 読むだけの窓口を試す → 読み方を比べる（Claude の分かり方を第一に）→ 中から動かす道を調べる → 地図を書いて道具に入れる
22. iPhone を外から API で呼ぶ（2026-12-04 に設計だけ。[IPHONE-API-DESIGN.md](IPHONE-API-DESIGN.md)）：iPhone の道具の中で JavaScript の台本を動かし、覚えた操作を関数として貯める。次に PC がつながったら、作る順番の 1（ロックを先に知らせる）と 2（部品の取り出しの秒数を測る）から
21. 全体の点検：まだ試していない所の一覧は [CHECK-ALL.md](CHECK-ALL.md)（2026-11-29 にまとめた。済んだら印を付ける）
20. 操作研究（2026-11-28〜29 に構想だけ。[RESEARCH-DESIGN.md](RESEARCH-DESIGN.md)）：考えるのは AI・手を動かすのはプログラム。**2026-11-29 夕からこれを始める（カオル「web 操作の高速化の研究に移行」。まずブラウザ。引き継ぎは LOG の 11-29 夕の区切り）**。8 番の RECIPE（台本）が第 1 歩。最後の目標はブラウザ版のストリートファイター II でベガを倒す。**2026-11-29 夜に第 1 歩を始めた**：選手はページの中で動かす（`tools/research/` の player-*.js を GitHub の raw から LOAD で入れる）。測った数字・ストII のキーと目・次にやることは LOG の 11-29 夕〜夜

