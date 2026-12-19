# スマホから家の PC の claude-hands を使う設計（2026-12-13 決めた・作っている途中）

## 目的
外にいても、スマホの Claude から、家の PC の claude-hands を今と同じように使う。PC は動いたまま、見た目はほぼスリープ（画面は消えて静か）。

## 決めたこと（カオル・12-13）
- 起動の形：**Claude 専用の状態**で起動（Claude デスクトップと claude-hands だけ。ほかの自動起動は止める。画面は消しておく）
- 再起動のあと：**自動でサインイン**（パスワードは Windows に置く。入れるのはカオル）→ 画面はすぐロック
- スイッチと「許可しますか？」の窓：**スマホにも出す**（作り直し。守りの作りを変えるので、設計を見せてから作る）
- iPhone を動かすツールは、iPhone が家の Wi-Fi にいるときだけ（12-07 に外からの iPhone 操作はやめた）

## 段階
1. **PC の電源と自動起動**（12-13 済み）：電源につないでいる間はスリープしない・画面は 1 分で消える・電源モードは「最適な電力効率」。自動起動は f.lux・Edge・Outlook を止め（消さずに「無効」の印）、Claude デスクトップを足した（スタートアップの「Claude（自動起動）」）。残り：Logi のダウンロード支援（管理者の場所）・ふたの動き（この PC の電源の設定に項目が出ない）・電池の保護モード（Lenovo Vantage）
1b. **Claude モード**（12-13 済み）：`devkit\claude-mode\claude-mode.ps1`・デスクトップとスタートのボタン・電源ボタン＝画面を消す。スマホからは「Claude モードにして」で Claude が claude-hands から動かす。ロック中も PC のツールは動く
2. **自動サインインと、サインインしたらすぐロック**：Microsoft の Autologon（Sysinternals）でカオルがパスワードを入れる。サインインのときに画面をロックする仕事をタスクスケジューラに置く
3. **claude-hands の常駐プログラムの自動起動**：サインインのとき起動（スイッチはオフのまま）
4. **スマホに許可を出す**：スイッチの切り替えと ALLOW の頼みを、スマホの通知にも出し、カオルがスマホで認証して押す。Claude が押せない作り（スマホの中の合言葉で署名する・Claude はその合言葉を読めない）。中継の置き場所（Google Cloud など）と通知の道（ntfy・Bark など）は設計で決める
5. **起動したときの自己点検**：口の予約（12-13 の件）・常駐プログラム・Claude デスクトップのつながりを確かめ、だめならスマホに知らせる

## 守ること
- スイッチ・許可・取り置きのファイルは Claude が触らない（今まで通り）。スマホの許可も、押すのはカオルだけ
- 自動サインインのパスワードは Claude が見ない・入れない

## 4 の設計：スマホで頼みに答える（12-13 カオルの OK：Swift・スマホでも ALLOW・ntfy で始める）

今の仕組み（tools/switch-window）：Claude のツールが `devkit\requests` に頼み（署名つき）を置く → 窓が PC の画面に WHAT・WHY を出す → カオルが［ALLOW］［DENY］→ 窓が答えを書く。**これに、スマホの承認アプリ HandsKey（Swift。LiveContainer の中）からも答えられる道を足す**。PC の画面の窓はそのまま使える（どちらで答えてもよい。先に答えた方が通る）

### つなぎ方（最初に 1 回。PC の前で）
1. PC のスイッチの窓の **PHONE**［つなぐ］→ 16 文字の**つなぐコード**が出る（`devkit\hands\remote.json`）
2. スマホの HandsKey にコードを打つ →［登録の頼みを送る（Face ID）］→ スマホの中で鍵を作り（Secure Enclave の P-256）、確かめる側の鍵を PC へ送る
3. PC の窓に「登録しますか？」と**指紋**が出る → スマホの画面の指紋と同じなら［登録する］→ **UAC** → `%ProgramData%\claude-hands\keys\phone.pub`（管理者だけが書ける）
4. 通知：ntfy のアプリで n の話題を受ける（HandsKey に話題の名前が出る）

### 中継（ntfy.sh）と中身
- 話題は 3 つ。名前はつなぐコードから作る：**q**（PC→スマホ：頼み・終わり・様子・結果）・**a**（スマホ→PC：返事・命令）・**n**（通知。短い文だけ：「Claude の頼み · OPERATE」と WHAT）
- q・a の中身は**暗号**（AES-GCM。鍵はつなぐコードから作る）。WHY などは暗号の中だけ
- 窓は a を読み続ける（ntfy の流れ。数秒おきに聞きに行かない）。スマホのアプリは開いている間 q を読み続け、開いたときに 10 分前からの分を読み直す（通知が抜けても頼みは見える）

### 鍵（Claude が答えを作れないこと）
- 秘密の鍵は iPhone の **Secure Enclave の中だけ**（取り出せない）。**署名のたびに Face ID**（顔を登録し直すと鍵は使えなくなる → つなぎ直し）
- 署名する文に「頼みの番号（窓が毎回作る）・種類・答え・時刻」を入れる → 窓は登録した鍵で確かめ、**署名なし・違う鍵・書き換え・使い回し・5 分より古い**ものを捨てる（記録 `devkit\hands\phone.jsonl`）
- つなぐコードはカオルの権限の場所にある（Claude も読める）。読まれてできるのは、害のないものだけ：**様子を聞く・全部オフ・スイッチをオフ・ALLOW の取り消し・断る**。入れる側（スイッチを VIEW・OPERATE・許可・ALLOW・Claude モード）は必ず署名
- 登録の頼みは窓に出すだけ。登録はカオルが PC で指紋を見比べて UAC

### ALLOW（パスワード・セキュリティ・お金の 10 分）
- スマホの許可が合ったら、窓が返事を `devkit\requests\phone-allow.json` に置き、予定のタスク **\claude-hands\PhoneAllow**（SYSTEM）を起こす
- タスクは `%ProgramData%\claude-hands\bin\hands-phone-allow.exe`（窓と同じ exe。bin は管理者だけが書ける）で、**自分でもう一度スマホの署名を確かめて**から allow.txt を書く。使った番号は keys\phone-used.txt。結果は `status\phone-allow.txt`
- 窓（カオルの権限）からは「起こす」だけができる（タスクの権限：カオルは読む・動かすだけ）
- → ALLOW の守りが「PC の前で UAC」に「スマホの Face ID＋署名」が加わる（カオルが決めた）

### 待ち時間
- スマホが登録されているときは、窓の時間切れを 170 秒にする（今まで 55 秒・ALLOW 80 秒）。道具は最大 180 秒待ち、窓の「時間切れ」で終わる

### スマホからできること（HandsKey）＝ PC の 2 つの窓（スイッチの窓・LIVE の窓）と同じ（2026-12-19 カオル「PC と同じことをできる」）
- 頼み：WHAT・WHY・IF ALLOWED・残り秒 →［断る］［許可する（Face ID）］
- 様子：iPhone・PC・WEB のスイッチ（OFF・VIEW・OPERATE を切り替え。入れるときは Face ID）・LIVE（作業の名前・最後の動きと何分前）
- **ALLOW**：残りと取り消し・**自分から 10 分**（Face ID。cmd `allow-now` → 管理者の仕事 PhoneAllow が署名を確かめ直して書く。使った番号は `cmd:<番号>` で phone-used.txt）
- **AUTO**（見張り）：入れる（Face ID）・切る
- **TRY**（箱で試したもの）：中身（増えた・変わった・消えたと、ファイルの最初の 12 行）・注意 →［捨てる］［本物に入れる］（Face ID。窓と同じく合言葉 request.key で署名して常駐役の pc_try に頼む。記録の by は「カオル（スマホ）」）
- **DONE**（いちばん新しい作業の報告）・**UNDO**（まとめて戻す。Face ID。常駐役の hands undo）
- **CHECK**（点検の知らせ）・閉じる（PC と同じく今日はもう出ない）
- **CLAUDE MODE**（Face ID）：PC の `claude-mode.ps1`（アプリを閉じ、ロックして画面を消す）。PC のスイッチの窓にも同じボタン
- ALL OFF
- PC にだけ残すもの：PHONE（スマホの登録。PC の前で指紋を見比べて UAC）

### 様子をすぐ送る・通知（2026-12-19）
- HandsKey は開いている間、60 秒ごとに `watch`（害がないので署名なし）を送る。PC の窓は最後の watch から 150 秒の間だけ、2 秒ごとに様子を見て、変わったら（スイッチ・ALLOW の有無・AUTO・作業の名前・最後の動き・TRY・DONE・CHECK・頼み）4 秒以上あけて送る。ntfy.sh の回数の決まりがあるので、閉じている間は送らない
- 通知：頼みが来ると、PC の窓が n の話題に短い文を送る。**スマホの ntfy のアプリがその話題を受けていないと何も出ない**（12-19 に確かめた：ntfy が受けていたのは 12-13 の試しの話題だけ → 12-18 の頼み 16 回はスマホに出ず、全部 PC で答えるか時間切れ）。HandsKey の「頼みの通知を受ける」に話題の名前が出る（コピーして ntfy で Subscribe）
- 通知を押したら開く URL：LiveContainer の「起動 URL をコピー」の形は `…bundle-name=io.github.iwataka793.handskey.app&container-folder-name=<入れ物の番号>`。**入れ物の番号が無いと「アプリが見つかりません」**（12-19 に確かめた）。番号は端末ごとなので repo に書かない：HandsKey が自分の場所から作って watch で教え、PC の窓が形を確かめてから `devkit\hands\remote.json` の click に置く

### 作ったもの
- `tools/switch-window`：remote_core.go（決まり・暗号・署名の確かめ・試験 remote_core_test.go）・remote.go（中継・窓とのつなぎ）・sys_phone_windows.go・画面の PHONE と CLAUDE MODE・phone_core.go（TRY・DONE・CHECK の読み方は LIVE の窓と同じ・開く URL。試験 phone_core_test.go）・phone_more.go（足した命令・様子をすぐ送る）
- `tools/pc-mcp/switch/hands-protect.ps1`：PhoneAllow のタスクと bin の exe
- `HandsKey/`：Swift のアプリ（.github/workflows/handskey.yml → Releases `handskey-N`）
