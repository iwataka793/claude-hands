# iPhone の MCP サーバー（tools/iphone-mcp）

この md は道具の動かし方だけを書く。書いてあることは 2026-11-24・25 に実機（iPhone 16e・iOS 27.2.1）で確かめたもの。確かめていないものは「（未確認）」と書く。

Claude が iPhone を「その場で」見て・動かすための道具。Claude デスクトップの拡張機能（.mcpb）として PC に入れる。
go.bat ＋ plan.json（OPERATIONS.md 3 章）より速い：トンネル・ログ・WebDriverAgent をつないだまま持ち、1 回の操作が数秒で返る。

## 入れ方（カオル・初回だけ）

1. Releases の `mcp-N` のうち番号がいちばん大きいもの（一覧の並びは名前順のことがあるので、`mcp-11` が `mcp-7` より下に出ることがある）から `claude-hands-iphone.mcpb` と `iphone-switch.zip` を PC に落とす
2. Claude デスクトップの「設定 → デスクトップアプリ → 拡張機能」の画面に `claude-hands-iphone.mcpb` をドラッグする（.mcpb のダブルクリックは Windows の「開くアプリ」選びになるだけ。Claude は自分で Claude デスクトップを操作できないので、ここはカオルの作業）
3. スイッチは PC のデスクトップの「Claude 操作スイッチ」の窓で切り替える（pc-switch.zip の pc-setup.bat が置く。[PC.md](PC.md)）。`iphone-switch.zip` の .bat は予備
- 更新するときは、新しい `mcp-N` の .mcpb で同じように入れ直す

## スイッチ（カオルだけが切り替える）

| .bat | 状態 | Claude ができること |
| --- | --- | --- |
| iPhone-OFF | オフ | 何もできない（iPhone につながない） |
| iPhone-VIEW | 見るだけ | 状態・ログ・画面・部品の一覧・ポップアップを読む・文字が出るまで待つ・中の様子（iphone_info）・アプリの中のファイルを見る・読む・PC に取る |
| iPhone-OPERATE | 操作も可 | 上に加えて、タップ・長押し・スワイプ・ピンチ・文字で押す・文字入力・ボタン・ポップアップを押す・スクロールして探す・アプリの操作・まとめて実行・LiveContainer への入れ替え・アプリの中のファイルを書く・クリップボード・仮の位置 |

- 状態は `%USERPROFILE%\devkit\iphone-mcp\mode.txt`。MCP サーバーには切り替える道具を作っていない
- 置き場所を `%LOCALAPPDATA%` にしないこと：ストア版の Claude から動くと、AppData への書き込みが `AppData\Local\Packages\Claude_…\LocalCache\Local\` に振り分けられ、.bat が書いたファイルとずれる（0.1.2 で実際に起きた）
- 最後の動き（.bat で切り替えた時刻か、道具を使った時刻の新しい方）から 30 分（拡張機能の設定で変えられる）たつとオフに戻り、iPhone から切る。PC を起動し直しても、30 分以内ならスイッチはそのまま
- Claude デスクトップはこのサーバーを 2 つ同時に動かしたり、途中で起動し直したりする。だから起動のたびにオフを書く作りにはしない（0.1.3 まではそうしていて、.bat の切り替えが消えた）。時刻は `mode.txt` と `last-used.txt` の更新時刻で持つ
- iPhone につなぐのは 1 つのサーバーだけ（PC の中だけで開く 60204 番を札にする）。札を取れないと「別の iPhone の道具が使っています」と返す
- Claude 側の決まり：スイッチの .bat・窓のボタンを押さない・mode.txt を書き換えない。オフなら「オンにしてください」と頼む
- スイッチが足りないとき、道具は PC に「iPhone を『○○』にしますか？」の窓を出して 60 秒待つ（窓の作りは [PC.md](PC.md) の「スイッチの窓と『許可しますか？』」）。窓は 1 つで、iPhone と PC の両方を切り替えられる
- カオルだけが押すボタン：HandsKey の ALLOW の［10 MIN］は、どの押し方でも道具が断る（humanonly.go。2026-12-22）
- Claude 側の決まり（操作の中身）：お金（支払い・送金・銀行・証券・ポイント）・本人確認（マイナンバー・ワンタイムパスワード）・パスワード・セキュリティの設定にかかわるアプリと操作は、開く前にカオルの許可をもらう。それ以外の見る・動かす・アプリを開く・打つ・スクロールなどは、いちいち許可を取らずに進めてよい（2026-11-24 カオルが決めた）
- ロックは Claude からは外せない（パスコード・顔認証の端末）。外すのはカオル

## 使う前に

1. この会話で道具が見えるか：道具の一覧に `iphone_status` があるか。無ければ、この会話が PC の Claude デスクトップとつながっていない（カオルがスマホのアプリだけで話しているときなど）。カオルに「PC の Claude デスクトップでこの会話を開いてほしい」と頼む
2. `iphone_status` を呼ぶ（iPhone にはつながない・スイッチがオフでも使える）。見るところ：`スイッチ`、`つながっている`、`WebDriverAgent`、`版`
3. スイッチがオフなら、カオルにオンにしてもらう
4. ほかの道具を初めて呼んだとき、USB でつなぐ（1 秒かからない）。USB が無ければ Wi-Fi でつなぐ（下の「ケーブルなし（Wi-Fi）」。mcp-55〜）。部品を使う操作（押す・打つ・部品の一覧など）が要るときだけ WDA を起動する（数秒〜10 秒）。画面を撮る・アプリの起動と終了・中の様子・ファイルは WDA なしで動く
   - WDA の守り（mcp-20 から）：WDA は使い終わったら止める（WDA 自身の `/wda/shutdown` を呼んでから切る。切るだけでは iPhone の中で動き続け、Wi-Fi から 8100 番に届いた。2026-11-27）。動いている間は Wi-Fi の口でも待つ（合言葉なし）。`USE_IP=127.0.0.1`（環境 `IPHONE_MCP_WDA_IP`）で iPhone の中だけで待たせると、USB の経路からも届かなくなったので、既定では使わない
   - WDA は 5 分使わなければ止める（スイッチが入っていても。`IPHONE_MCP_WDA_IDLE_MINUTES`）。次に要るときにまた起動する（数秒）
5. Claude デスクトップは、道具ごとに初回だけ「許可」を聞いてくることがある。カオルが「常に許可」を選べば次から出ない（Claude からは変えられない）

## 外から見る（観察）

### 何が分かって、何が分からないか

| 分かる | 道具 |
| --- | --- |
| 前に出ているアプリ（名前と bundle id） | 操作の道具の返事の「前のアプリ」、`iphone_app` action=state |
| 画面の見た目 | `iphone_screenshot` |
| 画面の動き（アニメーション・読み込み中・すぐ消える表示） | `iphone_screenshot` seconds（何枚かを 1 枚に並べる。mcp-55〜） |
| ショートカットの中身・引き金・動いた記録、Pythonista のファイルなど（画面を使わずに） | `iphone_backup` local_*（PC のバックアップから。下の「PC のバックアップ」） |
| 画面の部品（種類・文字・作った人が付けた名前・位置・大きさ） | `iphone_elements` |
| アプリや iOS が出したログ | `iphone_logs` |
| アプリの通信の相手のポート・量・時間（相手の IP は伏せ字） | `iphone_logs`（下のレシピ） |
| アプリごとの通信量の合計と増えた分 | `iphone_logs`（下のレシピ） |
| ポップアップの文とボタン | `iphone_alert` read |
| 機種・iOS・ロック・容量・電池・言語・時刻の形式・デベロッパモード・構成プロファイルの数 | `iphone_info`（既定） |
| 動いているアプリ（新しく起動した順・pid） | `iphone_info` what=processes（`all` でアプリ以外も） |
| 入れたアプリの大きさ（本体・データ） | `iphone_info` what=apps |
| 落ちた記録（クラッシュなど。ほかのアプリの分も） | `iphone_info` what=crashes（`file` で中身） |
| 開発者の署名のアプリ（LiveContainer など）の中のファイル・写真などのフォルダ | `iphone_files` |

分からないもの：ほかのアプリのコード・関数・変数、暗号化された通信の中身、ほかのアプリが保存したデータ（中を開けるのは開発者の署名のアプリだけ）、ロック中の画面（真っ黒に写る）。

### ログの読み方

- 1 行の形：`PC が受け取った時刻 iPhone の時刻 端末名 プロセス名(サブシステム)[pid] <レベル>: 本文`
- iPhone の時計は PC より 2〜3 秒遅れている。操作の時刻（道具の返事に出る）と比べるときは、この分をずらす
- 道具が覚えているのは最新 3 万行（1〜2 分ぶん。iPhone のログは 1 分で 9 MB ほど流れる）。それより前は PC のファイル `%USERPROFILE%\devkit\iphone-mcp\logs\syslog.txt` から探す（`since_seconds` を大きくすれば自動。ファイルから来た行は先頭に日付が付く）。ファイルは 200 MB で `syslog.1.txt` に回すので、残るのは 1 時間ほど。**見たいことが起きたら、なるべく早く取る**
- ログのファイルは PC の中だけ。端末の名前などが入るので repo に写さない
- `max_lines` は新しい方から数える。うるさい行（例：ロック中の `bioLockoutState` は 1 秒ごとに出る）に合う正規表現にすると、見たい古い行が押し出される。**正規表現はできるだけ狭くする**
- 本文の中の値は、アプリが公開にしていないものは `<private>` になる（自分のアプリは `privacy: .public` を付ければ出る）
- アプリの実行ファイル名（ログのプロセス名）は、bundle id や画面の名前と違うことがある（画面の名前とまったく違う英数字のこともある）。まず操作した直後のログを広く見て、名前をつかむ

### レシピ（実機で確かめたもの）

| 知りたいこと | iphone_logs の match | 読み方 |
| --- | --- | --- |
| 自分のアプリ（DevKit）の動き | `DEVKIT` | コードの `logger.notice("DEVKIT ...")` が出す |
| あるアプリの通信 1 回ずつ | `process: 実行ファイル名:\d+ Duration.*bytes in/out` | `[伏せ字:自分のポート<->伏せ字:相手のポート]`、`bytes in/out: 受信/送信`。ボタンを押したのと同じ時刻に送信があれば、押した命令が出ている |
| あるアプリの通信量 | `Data Usage for bundle id` | WiFi・モバイルの合計と増えた分（delta） |
| アプリのプロセス名を探す | `実行ファイル名\(` か、操作の直後を広めに | `名前(サブシステム)[pid]` の名前の部分 |
| ロック・画面の状態 | 表の下の (1) | `backlightState=0` は画面が消えている扱い。`authed: false` はロック中 |
| 顔認証が止まっていないか | `bioLockoutState:forUser: -> ` | `-> 1` ならパスコードを入れるまで顔認証は使えない |

(1) `Passcode lock view|backlightState|lockScreenActive`

## 動かす（操作）

### 押す場所の決め方

- 画面の画像の座標は、そのまま `iphone_do` の tap の座標に使える（縮めた画像 390x844 = WDA の単位）。画像を見て押すのがいちばん早い
- 設定の検索欄は、押すと中身が消えた新しい欄に作り直される。`clear` は要らない（欄を押してそのまま打つ）。0.1.15 からは作り直されたらキーボードで消して打つ（未確認）
- 文字がはっきりしているボタンは `iphone_do` の tap_text。見えている部品から先に探す（0.1.7 から。前はマップの「出発」で隠れた方を押した）。それでも画面が変わらなかったら、`index` を変えるか、画像の座標で tap する
- `iphone_elements` は確実だが遅い（ホーム画面で 10 秒ほど）。押す場所が画像で分からないときに使う

### 台本（iphone_do の script。mcp-63〜。設計は IPHONE-API-DESIGN.md）

- **画面を使う作業は、まず台本で書く**。Claude が 1 手ずつ見て考えると、1 手ごとに道具のやりとり（画面を撮って落ち着くまで待つので約 3 秒）と Claude の考える時間がかかる。台本は道具の中で最後まで動かし、文字で返す（画像は止まったときだけ。止まったときは最後の数手・エラー・見えている部品の要約が付く）
- 実機で比べた（2026-12-05・USB・設定を閉じて開き 一般 → 情報 → iOS の版を読む）：1 手ずつの iphone_do（考える時間を入れずに続けて呼んで）31 秒 → 台本 4.9 秒。閉じる・開くが各 1 秒、探す 0.25〜0.45 秒、押す 0.45〜0.6 秒（押す前に部品の文字を見て最後の一押し E を止める分を含む）
- 書き方：`iphone_do {script: "…"}`。q は文字（その文字の部品）か `{text, partial, type, id, visible}`。**iOS 27 の設定の行は Button**（Cell ではない）。Wi‑Fi の「‑」は特別なハイフン（U+2011）なので、`partial` で「Fi」などで探す
  ```js
  goto("設定/一般/情報", {fresh: true})        // 閉じてから開き、文字を順に押す。見えなければ自分でなぞって探す
  log(read({text: "iOS", partial: true}))      // → iOSバージョン、27.2.1
  return first({text: "自動ロック", partial: true})?.label()
  ```
- 関数：find・first・exists・tap・type・read・wait・gone・sleep・swipe・scroll・scrollTo・button・launch・activate・terminate・app・alert・accept・dismiss・goto・routes・screen・log（説明は道具の script の欄と script/script.go の頭）
- 速さの決まり（実測）：文字で探すのは速い（0.25 秒前後）。**種類だけで全部探す（`find({type: "StaticText"})`）は、見えるかを調べると 8 秒かかったので、種類だけのときは見えるかを調べない**。`screen()`（丸ごと）は 1.6 秒。画面の外の行は、iOS 27 の設定では作られていないので、goto・scrollTo は上になぞりながら探す（8 回まで）
- **覚えた関数**：うまくいった手順は関数にして `iphone_do {save: "名前", script: "function 名前(…){…}"}` で置く（書き方の誤りは置く前に止める。置き換えると前の中身は .prev に残る）。次の台本から全部読み込まれる。`lib: "list"` で一覧、`lib: "名前"` で中身。置き場所は `%USERPROFILE%\devkit\iphone-mcp\lib\`（PC の中だけ）
- **地図**：goto で行けた道（アプリ・押した文字の並び・かかった秒数・回数）を `%USERPROFILE%\devkit\iphone-mcp\map\routes.json` に残す。台本の `routes()` で一覧。残るのは Claude が goto に書いた文字だけ（画面の中身は残さない）。2000 件で止める
- 守り：スイッチが操作も可でなくなったら次の手で止まる。押す前に部品の文字を見て、送信・購入・ログインなどの最後の一押し（E）は押さない（確認の窓のボタンも）。1 回 100 秒まで。座標で押す `tap({x,y})` は文字を見ない（iphone_do の tap と同じ）ので、最後の一押しの画面では使わない
- 台本の中身は試しの道具 probe でも同じものが動く（`probe.exe -wda -script ファイル.js`。1 手ごとの秒数が出る）

### 返事の読み方

- 「画面：変わった／変わらない（○秒で落ち着いた）」：押した結果、画面が変わったか。「3 秒たってもまだ動いている」は、地図の案内中など動き続ける画面
- 「前のアプリ」：いま前に出ているアプリ。ほかのアプリに飛んだかが分かる
- `show: never` にすると待たずに返る。そのとき `log` はまだ何も拾えていないことが多いので、あとで `iphone_logs` を `wait_seconds` 付きで呼ぶ
- 画面が変わらないアプリもある（ボタンを押しても見た目が同じアプリなど）。その時は通信のログで、命令が出たかを確かめる

### 決まった動き

| したいこと | やり方 |
| --- | --- |
| アプリを開く | `iphone_app` action=activate、bundle=ホーム画面の名前（標準アプリは「マップ」「設定」など日本語）か bundle id。WDA が動いていなければ中から開く（0.1 秒） |
| アプリを起動し直す・終わらせる | `iphone_app` action=launch / terminate（中から。WDA なし） |
| 長い文を入れる | `iphone_clipboard` set で入れて、欄を長押しして「ペースト」 |
| 設定の項目を探す | app activate「設定」→ tap_text「検索」→ type で項目名（見るだけなら、ここで止める） |
| ホーム画面のページ送り | `iphone_do` の swipe (330,400)→(60,400)。戻るは逆。1 回 2.5 秒ほど |
| 検索欄に打って検索 | `iphone_do` の type field=欄の薄い文字（`partial: true`）、`enter: true` |
| 何回か続けて操作 | `iphone_do` の steps（決まった流れは script の台本の方が速い）。途中で失敗したらそこで止まり、その時の画面が付く |
| 文字が出るまで待つ | `iphone_wait` |
| ポップアップ | `iphone_alert` read で文とボタンを見てから、accept / dismiss（`button` で文字を選ぶ） |
| ショートカットを動かす | `iphone_app` action=url、url=`shortcuts://run-shortcut?name=名前`（名前は英数字にしておくと楽）。ショートカットのアプリが前に出て動く |
| SideStore の入れ直し（7 日ごと） | すぐ更新するなら LiveContainer の中の SideStore で Refresh All（前のショートカット `DevKitRefresh` は 12/2 に無くなっていた）。自動は `DevKitRefresh6`（前の更新から 4 日で、毎日 21:00 か家の Wi-Fi につながったとき。OPERATIONS.md 6 章。中身は LOG 2026-12-02 朝 2・昼）。iOS 27 ではオートメーションはショートカットの先頭の時刻なので、ショートカットを消すとオートメーションも消える |
| 例：マップで目的地へ案内 | app activate「マップ」→ type field「Apple マップ」に目的地・enter → 経路のボタン（「○分」）→ 緑の「出発」を座標で押す |

### バックアップ（7 番。mcp-26〜。決めたこと：ASK-DESIGN.md「5. iPhone」の「バックアップ」）

- 守るためのバックアップは iCloud に任せる（iPhone 自身が毎日取る）。PC にも OneDrive にも置かない（中を読むための PC のバックアップは別。下の「PC のバックアップ」）
- **大きめの iPhone の操作（設定をまとめて変える・アプリを消す・入れ替えるなど）の前に `iphone_backup` action=ensure**。1 日より古いときだけ道具が「今すぐバックアップを作成」を押す（押すかは道具の決まり。Claude が決めない）。100 秒まで待って読み直し、取れたかを返す。まだ作っている最中なら、数分あとに action=read で確かめる
- 取れない（お知らせが出た・押せない・画面が開けない）ときは、右下の CHECK の窓で知らせる（`devkit\hands\status\iphone-backup.txt`）。**取れないまま大きめの操作には進まず、チャットでカオルに聞く**
- 画面の道（iOS 26 の実機で 2026-11-29 に確かめた）：設定（起動し直す）→ いちばん上の名前のボタン（「〇〇、Apple Account、iCloud+、およびその他」）→「iCloud」→ 下の方の「iCloudバックアップ」→「今すぐバックアップを作成」と「最後に作成されたバックアップ: 昨日 15:41」。設定の URL（App-prefs:CASTLE&path=BACKUP）は効かない（アプリの一覧が開く）。iOS の更新で画面が変わったら backup.go の道を直す
- 時刻の書き方：今日・昨日・曜日・月日・年月日に H:MM。読めないときは古い扱い（押す）
- 作っている間の画面（2026-11-29）：ボタンが「バックアップの作成をキャンセル」・「バックアップを作成中…」・「進行状況 / N%」・「残り時間…」。終わると「最後に作成されたバックアップ: 今日 H:MM」に戻る（この日は約 30 秒）
- Claude がしないこと：入れるもの（アプリごと）を変える・自動のバックアップやモバイル通信経由を変える・バックアップを消す・容量の買い足し・サインイン（カオル）

### PC のバックアップ（中を読む用。mcp-55〜。2026-12-04 カオルが決めた）

- 上の iCloud のバックアップ（守る用）とは別。**画面を使わずに iPhone の中を読むため**に、PC に暗号化なしのバックアップを取って置いておく（`%USERPROFILE%\devkit\iphone-backup`・約 4 GB。カオルが「置いたまま」に決めた。2 回目からは変わった分だけ）。repo・クラウド・チャットには中身を出さない（必要な行だけ読む）
- 取る：`iphone_backup` action=local（操作も可）。pymobiledevice3（`devkit\pymd3`。入れ方は `scripts/pc/pymd3-setup.ps1`）を別の動きとして始めるだけ。**iPhone に「パスコードを入力」が出るので、Claude は PushNotification と SendUserMessage でカオルに知らせる**（パスコードを入れるのはカオル）。初回は全部で 5 分 37 秒（2026-12-04）。終わったかは action=local_status
- 読む（見るだけ〜）：local_shortcuts（一覧・引き金の有効／無効。`name` で絞り、`detail` で手と最近動いた記録）／local_files（`domain`・`path` の正規表現で探す。例 domain=`group.pythonista`）／local_cat（そのファイルの中身）。読むのは道具に埋め込んだ `py/bkread.py`（パスワード・鍵・Keychain などは読まない）
- 分かったこと（2026-12-04）：ショートカットは HomeDomain の `Library/Shortcuts/Shortcuts.sqlite`（ZSHORTCUT・ZSHORTCUTACTIONS・ZUNIFIEDTRIGGER・ZSHORTCUTRUNEVENT。時刻は 2001-01-01 からの秒）。Pythonista は `AppDomainGroup-group.pythonista` の `Pythonista3/Documents/…`

### 連動の口（8 番。mcp-29〜）

- PC の台本（RECIPE）から iPhone の道具を動かすための、PC の中だけの受け口（`link.go`）。起きるたびに 127.0.0.1 の空いた番号で待ち、番号と合言葉を `devkit\iphone-mcp\link.json` に書く（箱からは見えない）
- 受けた頼みは、この拡張機能の中で、ふつうの呼び出しと同じ道（スイッチ・TIMELINE・前後の画面）で動かす。why は外す（許可の窓は出さない。スイッチが足りなければ止まる）。画面の画像は返さない
- **もう 1 つの拡張機能に回す（mcp-31〜）**：Claude デスクトップは iPhone の拡張機能を 2 つ動かすことがある（同じ Claude.exe の下。2026-11-29 に 09:55:27 と 09:55:44 の 2 つを確かめた）。iPhone を動かせるのは札（holdPort）を持った 1 つだけなので、札を持っていない方に来た呼び出しは「別の iPhone の道具が使っています」で失敗していた（最大 30 分）→ 札を持っていない方は、札を持った方の連動の口へそのまま回す（画像も返す・why もそのまま）。札を取った方が link.json を書き直す
- 使い方は PC.md の「台本」の連動の手

### 見張り（WATCH。8 番。mcp-32〜）

- スイッチの窓の **AUTO** が on（`devkit\hands\auto.txt`。切り替えるのはカオルだけ）で、iPhone のスイッチがオフでなく、この拡張機能が iPhone を持っている（つながっている）ときだけ動く。見張りのためにはつながない・スイッチの「使った時刻」も進めない
- iPhone のアプリが落ちた記録：1 分ごとに一覧を見て、新しい .ips を `devkit\iphone-mcp\crashes` に写し、TIMELINE に「見張り：…を PC に写した」と残す。最初の 1 回は今ある分を見たことにするだけ（`crashes\seen.txt`）。200 個・50 MB を超えたら古い写しから消す
- 中身を読むのは Claude（pc_files か iphone_info crashes の file）

### 操作の記録（7 番。mcp-26〜）

- 道具の呼び出しは全部 TIMELINE（`devkit\hands\timeline`）に入る（前から）。**動かす道具の前後の画面**も小さな JPEG で `devkit\hands\iphone-shots\日付\` に残し、TIMELINE の行の `shot` に名前を付ける（PC の中だけ。通知やメッセージが写るので外へ出さない）
- 前の画面は、もともと比べるために撮るとき（show が既定の changed）だけ残る（撮り足して遅くしない）。後の画面は撮ったときだけ（show=never は残らない）
- 14 日より古い日と、合わせて 1 GB を超えた分は古い日から道具が消す（1 時間に 1 回まで見る）

### ロック

- ロック中かどうかは `iphone_info` の「ロック」（iOS の lockdown の PasswordProtected）。かかっているとき「かかっている」、外れているとき「外れている」と出ることを確かめた（2026-11-25。サイドボタンでかけて 10 秒後）
- `iphone_button` lock：使えない。iOS 27 では WDA の lock がサイドボタンの長押しになり、Siri の案内が出るだけ（2026-11-25）。道具は断る。かけるならカオルにサイドボタンを押してもらう
- `iphone_button` unlock：外れない（パスコード・顔認証の端末）。ロックがかかっていれば「外すのはカオル」と返す
- ロック中は画面が真っ黒に写り、`iphone_button` home は「ロックが外れていない」と断られる
- 外す試しを続けると顔認証が止まる。くり返さない
- **ロック待ち（mcp-40〜）**：画面を使う手（iphone_do・iphone_app・画面を撮る・部品を読むなど WDA を使うもの）の前に、道具がロックを見る。かかっていれば PC の LIVE の窓に赤で「iPhone がロック中（カオルが外すのを待っています）」を出し、**5 秒**まで外れるのを待つ（mcp-63〜。前は 45 秒。黙って待つ間はカオルに届く知らせが無く、気づかないまま止まっていた。2026-12-04 カオル）。外れたらそのまま続ける（「iPhone のロックが外れた（続けます）」）
- **作業を始める前に**、画面を使う作業なら `iphone_info` の「ロック」を見て、かかっていれば下の 1 を先にやる（途中で止まって気づく、をなくす）
- **5 秒で外れなかったら（返事に「iPhone がロックされています」）Claude がやること**：
  1. `PushNotification` で「iPhone のロックを外してください（○○の途中）」とカオルに知らせ、`SendUserMessage` でも同じことを書く（カオルが画面を見ていなくても気づけるように）
  2. 待つ間は、画面を使わない作業（コード・ログ・ファイル・ビルド）を進める
  3. `iphone_wait` の `unlock: true`（既定・最大とも 120 秒。PC とのやりとりが 140 秒ほどで切れるため）で外れるのを待ち、外れたら止まったところから続ける。外れなければ、ほかの作業のあとでもう一度
- ロック・解除はログでもすぐ分かる：`ScreenLockChange: Screen lock state changed - unlocked: (yes|no)`・`Keybag state changed from \w+ to (Locked|Unlocked)`（2026-12-02。ロックは押した直後、keybag の Locked はその 10 秒後）

### ケーブルなし（Wi-Fi。mcp-55〜）

- USB の iPhone が無ければ、Wi-Fi（PC と同じ家の Wi-Fi。iTunes の Wi-Fi 同期の口）でつなぐ。USB と同じトンネル（CoreDeviceProxy）を張るので、画面・WDA・ログ・中の様子・動きは全部同じに使える（2026-12-04 に確かめた：トンネル 0.5 秒・画面 1 秒・WDA の起動 3 秒・動き 1 秒に 29 枚）。`iphone_status` の「つなぎ方」が Wi-Fi になる
- go-ios の TunnelManager は Wi-Fi の端末を飛ばす（「張れない」と書いてある）が、iOS 27 では張れた。道具は TunnelManager を通さずに直接張る
- **画面が消えると切れる**（PC から見えなくなり、トンネルも切れる。画面をつけると戻る。2026-12-04 10:34）。道具はこれをロック中と同じに扱う：画面を使う手の前に 45 秒まで画面がつくのを待ち（LIVE に赤で「iPhone の画面が消えている（Wi-Fi・ロック中…）」）、だめなら「iPhone がロックされています…（ケーブルなしの Wi-Fi でつないでいる…）」と返す。そのあとは上の「ロック」と同じ（カオルに知らせて iphone_wait の unlock）
- 操作も可の間は自動ロックが「なし」になるので（下）、操作の途中では切れない。5 分使わなければ元に戻り、画面が消えると切れる
- Wi-Fi でつないでいる間に USB をさすと、USB でつなぎ直す（速い・画面が消えても切れない）
- WDA はトンネルの口だけで待つので、Wi-Fi でつないでも家のほかの機器から 8100・9100 番には届かない（2026-12-04 に PC から iPhone の Wi-Fi の住所へつないで、届かないことを確かめた）

### 画面の動き（mcp-55〜）

- `iphone_screenshot` seconds（0.5〜10 秒）：WDA の MJPEG（iPhone の中の 9100 番）を読み、時間で均等に選んだ frames 枚（既定 8・最大 16）を左上から右へ 4 列に並べた 1 枚の JPEG で返す。返事の文に、それぞれの枚が何秒目か
- 読むのは 1 秒に 10 枚・大きさ 33%（並べるときにさらに半分）。WDA は 1 秒に 29 枚まで出せた（Wi-Fi・大きさ 50%）
- WDA がトンネルの口だけで待っているときだけ撮る（全部の口で待っているとき＝戻り道では、9100 番が家の Wi-Fi から見えるので断る）。撮った絵は PC にも残さない

### 処理中にロックさせない

- **iPhone は作業の区切り（hands start〜done）の間だけ「なし」にする（2026-12-07 に作り直した。前は mcp-40〜のスイッチ・5 分で裏で戻すやり方）**：作業（`hands action=start`）が開いていて、Claude が画面を動かす手（iphone_do の操作・iphone_app・台本）をその作業で最初に使うとき、道具が設定の「自動ロック」を「なし」にし、元の値と作業の番号を `devkit\iphone-mcp\autolock.json` に控える（そのあと前に出ていたアプリに戻す。10 秒ほど）。その手の結果の頭に「なしにした」の一行が付く。`hands action=done` で PC の道具が連動の口から `iphone_autolock action=restore` を呼んで元に戻し、DONE の報告に結果が載る。**作業を開かずに iPhone を動かすときは自動ロックに触らない**（ロックで止まったら、今までどおり Claude がカオルに知らせる）
- **道具は iPhone の画面を裏で勝手に動かさない**：スイッチが切れた・5 分使わなかった・Claude デスクトップを閉じた、では戻さない（12-07 20:41 に作業の途中で戻ってロックがかかり、23:17 にカオルが使っている最中に設定へ飛んだため）。done で戻せなかったとき（ロック中・スイッチが足りない・つながらない）は「なし」のまま残し、`iphone_status` の「自動ロック」と LIVE の窓の CHECK に「なしのまま」と出す。次の `hands action=start` が最初に戻す。Claude が今すぐ戻すなら `iphone_autolock action=restore`（操作も可）
- 今の様子は `iphone_status` の「自動ロック」。はじめから「なし」だったときは道具は触らない（戻しもしない）。止めたいときは環境 `IPHONE_MCP_KEEP_AWAKE=off`
- 設定の場所（iOS 27.2.1）：設定 → 検索欄に「自動ロック」→「自動ロック、画面表示と明るさ」→ 30秒〜5分・なし。今の値は「checkmark」の部品と同じ高さの行。元の値は 4 分（2026-11-25・2026-12-02）
- **設定アプリは、値を変えてすぐ終わらせると保存しない**（3 分にしてすぐ起動し直したら元の値だった。2026-12-02）。道具は変えたら一度ホームに戻して保存させ、開き直して確かめる（mcp-45〜）。手で変えるときも、変えたらホームに戻ってから設定を閉じる
- Face ID が通った直後はロック画面が残っていて、その間のアプリを開く操作は無視される。道具は外れたのを見つけたら、ロック画面を WDA の unlock（上へのスワイプ）で閉じてから続ける（mcp-44〜）
- PC は今までどおり、長い処理のときに pc_powershell で `SetThreadExecutionState`（ES_CONTINUOUS・ES_SYSTEM_REQUIRED・ES_DISPLAY_REQUIRED）。終わったら ES_CONTINUOUS だけを渡して戻す

### 仮の位置

- `iphone_location` set で仮の位置、reset で本当の位置に戻る（2026-11-25 に東京駅にして、マップで確かめた）
- iOS 17 からは instruments の LocationSimulation の窓口を使う（古い com.apple.dt.simulatelocation は iOS 27 では答えない）。道具がつないでいる間だけ効き、切れると本当の位置に戻る

### Safari などの中のページ（iphone_web）

- iPhone の設定 → アプリ → Safari → 詳細 →「ウェブインスペクタ」がオンのときだけ（2026-11-25 にオンにした）
- `list`：開いているページ（page の値・アプリ・題名・URL）。Safari の機能拡張の裏のページも出る
- `eval`：ページで JavaScript を動かして結果を返す（例 `document.title`）。page を省くと Safari のふつうのページ（http / https）
- 自分のアプリの WKWebView を見るには、アプリ側で `isInspectable = true` が要る（未確認）

## うまくいかないとき

| 症状 | まずやること |
| --- | --- |
| 道具が一覧に無い | 上の「使う前に」1 |
| 「スイッチが足りません」 | 「許可しますか？」の窓に 60 秒返事が無かったか、断られた。カオルに聞く |
| 「別の iPhone の道具が使っています」 | もう 1 つのサーバーがつないでいる。30 分待つか、カオルにスイッチをいったんオフ → オンにしてもらう |
| 「iPhone が見つかりません」 | USB・ロック・「このコンピュータを信頼」をカオルに確かめてもらう。ケーブルなしなら、iPhone の画面をつけて PC と同じ Wi-Fi にいるか。PC の Apple のサービスが iPhone を見失っているときは、道具が自分で起動し直す（2026-12-24〜。最大で約 45 秒かかる・3 分に 1 回まで。「Appleデバイス」の窓が少しの間出る。server.log の `relist`）。道具が「起動し直しても戻りません」と返したら USB で |
| 画面が真っ黒 | ロック中か画面が消えている。ログで確かめる |
| WDA のエラー | `iphone_status` の `WDA の最後のエラー`。7 日ごとの SideStore の更新が切れていないか（更新が断られていないかは SideStore の記録で見る。OPERATIONS.md 6 章）。Error 104（テスト本体が作れない）なら、入っている WDA の形と道具のテスト本体の名前（既定 `../WebDriverAgentRunner`）が合っているか |
| 道具が急に「つなげません」「トンネル」のエラーを返す | ロックや USB の抜き差しで切れた。0.1.8 からは次に呼んだとき自分でつなぎ直す。それでもだめならスイッチをオフ → 操作も可 |
| 道具そのものがおかしい | `%USERPROFILE%\devkit\iphone-mcp\server.log` を読む（device_list_dir / device_stage_files で。このフォルダが会話につながっていなければ、カオルに許可をもらう。`AppData` の中は許可が出ない） |

## 道具の一覧

| 道具 | スイッチ | 中身 |
| --- | --- | --- |
| iphone_status | いつでも | スイッチ・つながり・WDA の状態 |
| iphone_logs | 見るだけ〜 | つないだ時から覚えているログを正規表現で絞る。`wait_seconds` で出るまで待つ |
| iphone_screenshot | 見るだけ〜 | 画面（既定は 1/3 の JPEG、`full` で元の PNG）。`seconds` で動き（何枚かを並べた 1 枚） |
| iphone_elements | 見るだけ〜 | 画面の部品を「種類 「文字」 中心(x,y)」で |
| iphone_info | 見るだけ〜 | 中の様子：summary（既定）/ processes / apps / crashes。WDA なし |
| iphone_files（list / read / pull） | 見るだけ〜 | アプリの中のファイル（省略で LiveContainer）、`app=media` で写真などのフォルダ。pull は PC の `devkit\iphone-mcp\files` へ |
| iphone_wait | 見るだけ〜 | 文字が出るまで（`gone` なら消えるまで）待つ |
| iphone_do | 操作も可（alert の read・wait・sleep・lib だけなら見るだけ〜） | **`script`：JavaScript の台本（上の「台本」。mcp-63〜）・`save`／`lib`：覚えた関数**。または画面を動かす手を `steps` に 1 つ以上（2026-11-29 に前の 9 つの道具をまとめた。前の名前は台本・回した頼みで 1 版だけ読み替える）。手：tap・tap_text・swipe・type・button・pinch・alert・scroll_to・app・wait・sleep。1 手なら前と同じく画面が変わったときだけ画面を付ける。最後の一押し（送信など）を押す手は E で止まる。前の道具ごとの中身：`alert（read）`：ポップアップの文とボタンを読む／`tap`：(x, y) をタップ。`count=2` でダブルタップ、`hold` で長押し。WDA の単位（390x844）／`swipe`：スワイプ／`tap_text`：文字で部品を探して押す（例「実行」）。`partial` で一部一致／`type`：文字を打つ。`field` で欄を指定、`clear` で消してから、`enter` で改行／`button`：home / volumeup / volumedown / lock / unlock / hide_keyboard / notifications / control_center / back／`pinch`：拡大・縮小（`scale`）／`alert（accept / dismiss）`：ポップアップのボタンを押す（`button` で文字を選ぶ）／`scroll_to`：文字が出るまでスクロール。端で止まる。`tap` で押す／`steps`：上の操作を並べて 1 回で行う。失敗したらそこで止めてその時の画面を返す |
| iphone_app | 操作も可 | activate / launch / terminate / state / url。`bundle` はホーム画面の名前（標準アプリは日本語名）か bundle id。省略時 LiveContainer |
| iphone_backup | 操作も可（local_status・local_shortcuts・local_files・local_cat は見るだけ〜） | iCloud バックアップ（上の「バックアップ」）。read：最後の時刻を読む／ensure：1 日より古いときだけ「今すぐバックアップを作成」を押して確かめる（mcp-26〜）。PC のバックアップ（上の「PC のバックアップ」）：local（取る）／local_status／local_shortcuts／local_files／local_cat |
| iphone_files（write / push） | 操作も可 | アプリの中にファイルを書く・置く（テストのデータ・設定） |
| iphone_clipboard | 操作も可 | クリップボードを読む・入れる（パスワードが入っていることがあるので、読むのは要るときだけ） |
| iphone_location | 操作も可 | 仮の位置（set / reset） |
| iphone_web（list） | 見るだけ〜 | Safari などの中のページの一覧 |
| iphone_web（eval） | 操作も可 | ページで JavaScript を動かす |
| iphone_devkit | 見るだけ〜（/cmd は操作も可） | DevKit ののぞき窓に聞く（下の「DevKit の開発の 1 周」） |
| iphone_lc_install | 操作も可 | Releases の IPA（既定 latest の DevKit.ipa）を LiveContainer に入れ替える。前の中身は `%USERPROFILE%\devkit\iphone-mcp\backup\` に控え |


## DevKit の開発の 1 周

`iphone_lc_install` → `iphone_app` launch（LiveContainer）→ `iphone_do` の tap_text「実行」→ `iphone_devkit`（版と中の様子）→ 操作 → `iphone_logs` match=DEVKIT。全部で 30 秒ほど。

### のぞき窓（iphone_devkit）

- DevKit は iPhone の中のループバックの 8765 番で待つ（Wi-Fi など外からは届かない）。道具は USB の経路で直接つなぐ（届いた接続は 127.0.0.1 から来る）
- `/state`：版（commit）・画面に出ている行・行の数・呼ばれた回数
- `/cmd?do=clear`（行を消す）・`/cmd?do=add&text=…`（行を足す）：画面を触らずに DevKit を動かす
- DevKit が前で動いているときだけ答える（裏に回ると iOS が止める。前に戻ると待ち受けを始め直す）
- 新しい画面・機能を作ったら、ここに道を足す（App/Sources/Probe.swift の route）

## 写すときの注意

道具の返事には、LiveContainer の bundle id（チーム ID 入り）・iPhone の名前・アプリの一覧・端末の識別番号が出る。repo や記録に写すときは伏せる。

## 中の作り

- Go。go-ios v1.3.2 をライブラリとして組み込み（トンネルは userspace、鍵は `%USERPROFILE%\devkit\go-ios` の selfIdentity.plist を使い回す）
- WDA への HTTP は、既定はトンネルの中を通す（WDA はトンネルの口だけで待つ）。戻り道は USB の経路を直接つなぐ（PC にポートを開けない。`ios forward` は 0.0.0.0 で開くので使わない）
- 試しの道具 `probe`（tools/iphone-mcp/probe）：道具を入れ直さずに、Claude が PC で新しいつなぎ方などを試すためのもの。stage のブランチの CI が Releases に `probe-N`（試し用。入れ直し用ではない）として置く → `devkit\downloads\probe` に落として動かす（OPERATIONS.md 2-0）。MJPEG を読んで並べるところ（tools/iphone-mcp/mjpeg）は道具と probe で同じものを使う
- ログは USB の経路で取り続け、3 万行まで覚え、PC のファイルにも書く
- 画面は、WDA が動いていれば WDA、動いていなければ instruments（1 秒かからない）で撮る。前のアプリは WDA が動いているときだけ返す
- 中の様子・アプリの起動と終了は instruments・lockdown・installation_proxy・coredevice の窓口に直接たのむ（WDA なし）
- 記録：`%USERPROFILE%\devkit\iphone-mcp\server.log`
- ビルド：`.github/workflows/iphone-mcp.yml`（Linux で MCP の受け答えとスイッチの試験 → Windows exe → .mcpb → Releases `mcp-N`）
