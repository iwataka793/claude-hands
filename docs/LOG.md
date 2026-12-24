# 経過の記録（2026-12 から）

新しいものが上。分かったこと・決めたこと・手順の変化は、ここの一番上に書く。
**2026-11-30 以前（11-24〜11-30）は [log/2026-11.md](log/2026-11.md)**。ほかの md が「LOG.md の 11-xx」と書いていたら、そちらを見る。
操作研究（ストII）の 12-01 の経過はブランチ `stage/research-1` の LOG.md にある（main にはまだ入れていない）。


## 2026-12-24 朝：スリープから起こすと、画面がすぐ消える → 台本の誤り（直した）

- カオル「スリープから起こしたら画面がちょっとついてすぐ消えた。ノートの画面でもログイン画面がすぐ消えた。消える前に入力したらついた」
- 記録（claude-mode.log・Kernel-Power 506/507）：08:52:13 にマウスで起きて、5〜6 秒で `awake but still locked, sleep again` → Screen Off Request。08:52:19〜08:56:23 に 18 回。08:56:30 にロックが外れて止まった
- 原因：12-23 に足した「起きてロックのまま 30 秒さわらなければ、また眠らせる」の比べ方。`Idle` は最後にさわった**時刻**（ミリ秒）を返すのに、秒数として 30 と比べていて、いつも「30 秒以上」になった。画面・ケーブルは関係ない
- 試験が見のがした理由：まねの Idle が秒数を返していた → まねを本物と同じ値にし、本物の Idle の形が変わったら試験が落ちるようにした
- 直し：起きてから（507 の時刻）と、最後にさわってからの**両方**が 2 分たったときだけ、また眠らせる。記録に両方の秒数を残す
- 約束の確かめ：スマホの SLEEP は本当に眠っていた（12-23 22:23:39 → 07:22:19、SleepEntered=true・32320 秒・DRIPS 17319 秒。ロック中・モニターなし）
- 先のこと：マイコンで起こして外から使うときは、この「2 分でまた眠る」が作業の途中で働かないようにする（起こしたら Claude モードに戻す など）。作るときに決める

## 2026-12-23 夕方：PC の窓（スイッチ・許可・LIVE）を作り直した

- カオル「デザインが間延び。もっとスマートに」「0 になった後も動かないのに OPERATE のまま」「画面の数ミリ上に出てくる」「指摘したものだけでなく広く調べて、アプリデザインを考えて作って」
- **「0 分・OPERATE」が残る原因**：30 分でオフに戻すのは道具の側（pc-agent・iphone-mcp）だけで、窓は表示するだけだった。道具が先に終わっていると誰も戻さない。12-23 も iPhone の mode.txt は、Claude デスクトップを起動した 17:59 に off へ書き換わっている（server.log の前の行は 17:27）→ 常駐しているスイッチの窓でも戻す（`expireModes`。0.5 秒ごと）
- **下から浮く原因**：右下から 16（拡大 175% で 28 画素）空けて置いていた → すき間なし。中身の高さが変わるたびに、動かした窓が右下へ戻るのも直した（場所を守る・高さは状態で変わらない）
- 見た目：スイッチの窓 400×772 → 360×362。AUTO・PHONE は OPTION の面へ（スマホの HandsKey と同じ分け方）。許可の窓は中身の高さに。LIVE も同じ形
- 足した動き：Esc・右下のアイコンをもう一度押すと隠れる、CLAUDE MODE は 2 回押し、止めるものが無いとき ALL OFF は押せない
- 前からの誤りも直した：LIVE の窓のボタンの字体の書き方（`font: … inherit` は効かない）
- 実機（12-24 09:30、pc-130）：3 つの exe の SHA256 が一致。スイッチの窓は (3210,1446)-(3840,2076) でタスクバーの上端とすき間 0・文字の崩れなし。許可の窓は VIEW・OPERATE とも出て答えが届いた（形は撮っていない）。窓のボタンは守り（guard.go）で Claude からは押せないので、Esc・OPTION・動かしたあとの場所はカオルの手で。道具が終わったあとの 0 分のオフは CI だけで確認
- 試験：`tools/switch-window/test/switch_window.py`（10 の状態で高さ・はみ出し・押しまちがい防止・Esc）を CI に足した。`TestExpireModes`

## 2026-12-23 朝：スマホの SLEEP は「画面が消えるだけ」でスリープに入っていなかった → 直した

- カオル「本スリープにしたのにずっと PC がつながっていた。Windows でスリープしたら切れた」→ そのとおりだった
- 記録（Kernel-Power 507 の SleepEntered・SleepDurationInUs）：12-22 17:31・17:35（301 分）・22:38（646 分）の 3 回とも **SleepEntered=false**（画面オフだけ）。スリープ中のはずの 22:36:05・22:36:15 に、スマホの命令にも答えていた。12-22 の「entered standby」の判定は 506 があるかだけを見ていて、間違いだった
- 理由ごとの数（08-12〜12-23、電源あり）：Idle Timeout（放置）は 199 回中 162 回が SleepEntered=false。Screen Off Request（スタートのスリープ）は 34 回中 32 回が true。SC_MONITORPOWER は 19 回中 16 回が true
- 原因：眠らせる前に「画面を消す時間」を元に戻していた。もう 30 秒以上さわっていないので、その瞬間に放置の画面オフ（Idle Timeout）になる。電源につないでいる間のスリープまでの時間が「しない」相当（AC=2147483767）なので、画面オフで止まる。あとから SC_MONITORPOWER を送っても画面は消えているので何も起きない
- 直し：①`NtPowerInformation(73=ScreenOff)`＝スタートのスリープと同じ命令（09:30:08 に実機で 506 Screen Off Request・SleepEntered=true を確かめた）②時間を戻すのはロックを外してから ③506 の理由が Idle Timeout なら失敗として、起こしてやり直す（3 回まで）④マウスなどで起きて、ロックのまま 30 秒さわらなければ、また同じ命令で眠らせる（12-22 17:35 の形）
- 確かめ方の決まり：スリープに入ったかは 507 の **SleepEntered と DripsResidencyInUs** で見る（506 だけで判断しない）
- NetWatch（回線）：12-23 09:23:33 に起きる → ロックを外して 09:24:07 に LAN に戻った。ロックがかかる長いスリープの間 LAN は止まったまま＝12-22 の残りの確かめは OK
- 残り：ロック中・モニターなし（Claude モードのあと）で SleepEntered=true になるか（次に SLEEP を押したとき）

## 2026-12-22 17 時：SideStore がまた更新できない → jkcoxson の「機種の名乗り」が変わり、Apple がログインを断っていた（17:09 に直した）

- カオル「また更新されないんだよね。定期的にこうなるなんで？」（My Apps は WDA・LiveContainer とも 4 DAYS）
- 前の自動更新は成功：12/19 16:39:39（日付のファイル・SideStore の記録とも。misagent_install succeeded が 2 つ）。期限は 12/26 16:39 ごろ
- 失敗：12/21 17:34・12/22 16:32・17:02 は全部同じ形（ConsoleLogs）：
  - 12/21 17:34:57 に `-45061 … adi_pb is not modern-profile state` → SideStore が端末の登録を作り直す → 前のログインが無効（`Your session has expired` 1100）→ メールとパスワードで入り直そうとする → Apple（gsa.apple.com）がデータではなく HTML のエラー画面を返す（`Encountered unknown tag html on line 1`）→ 止まる
- 変わったもの：jkcoxson（mac-ani.jkcoxson.com）が 12/19 は native-c **0.2.0**・`Mac OS X;10.12.6`、12/21 は **0.3.0**・`macOS;27.0`。Apple は 2026-11-20 から、名乗り（X-Mme-Client-Info）に `macOS;` が入ったログインを 503 で断る（SideStore #1745・LiveContainer #1744。`Mac OS X;` なら通る）
- PC から一覧の 22 台に聞いた：`Mac OS X` と名乗るのは SideStore の公式 5 台と nythepegasus だけ。jkcoxson の 2 台とほかは `macOS`。公式（new.ani.sidestore.io）は 12 回つなぎ直して 0.5〜0.8 秒で、12/12 の遅さ（6〜9 秒）は直っている
- **直した（カオル「とりあえずは修正してくれ」）**：Anisette Servers を SideStore (New) に戻す → Refresh All（17:08:49）→ 端末の登録とログインのやり直しが自動で通り（パスワード・確認コードは聞かれなかった）→ 17:09:09 に WDA・LiveContainer とも misagent_install succeeded・失敗 0。画面は両方 7 DAYS（期限 12/29）
- 手で更新したので日付のファイルは 12/19 のまま → 自動更新は予定どおり 12/23 の帰宅か 21:00 に走る。**自動でも通るかは 12/23 の記録で確かめる**
- 認証用サーバーを自分で持つ案（Raspberry Pi）は、カオルが「後にしよう」

## 2026-12-22 夕 2：許可の頼みを 1 回にまとめる（カオルが決めた）

- カオル「許可の頼みを最終的に 1 回でまとめるようにしてほしい」。今までは足りないものに 1 つ当たるたびに頼んでいた（オフ → 見るだけ → 操作 → ALLOW で最大 3 回）
- 作ったもの：①呼び出しの引数から、最後まで要るスイッチと ALLOW を先に見分けて 1 つの頼みにする（tools/pc-mcp/need.go。種類は「pc-operate+pc-allow」のように + でつなぐ。種類は署名に入る）②窓はスイッチを入れてから ALLOW を出す（raiseModes。今の方が強いスイッチは下げない。ALLOW が通らなければスイッチも元に戻す）③`hands action=start` の need：作業で使うもの（iPhone・PC・ブラウザ・allow）を始まりに 1 回で頼む
- 決めるのは今までどおり常駐役の守り（need.go は見分けるだけ）。いま前にある窓・開いているページで決まるものは先に分からないので、当たったときにもう 1 回頼む
- 守りで止まる台本には、余分な許可を頼まない
- 実機（16:22、pc-120・mcp-78・handskey-11）：HandsKey 0.5.0 の 2 つのタブが出た。Claude が［10 MIN］を押そうとすると、座標・文字・台本の 3 通りとも断られた
- 残り（実機）：まとめた頼みが 1 回で通るか・ALLOW を続けるとき Face ID が出ないか・SLEEP・PC の前で通知が来ないか

## 2026-12-22 夕：ALLOW を切れる前に続ける・OPTION のタブ・Claude モードから SLEEP・PC の前では通知を出さない

- カオルの頼み：①毎回 Face ID で 10 分が切れる → 0 になる前に押したら続けたい ②普段使わないものは OPTION のタブへ ③Claude モードはファンの音がうるさいので結局スリープにしたい → Claude モードのあと、ボタンが SLEEP に変わる ④PC で動かしているときはアプリの通知はいらない（スマホだけのときに出す）
- 記録で数えた（phone.jsonl、12-14〜12-22 の頼み 69 回）：ALLOW 41 回。うち 16 回は前の ALLOW から 20 分以内の聞き直し（①で減る見込み）。11 回は「見るだけ → 操作 → ALLOW」を 2 分以内に 1 段ずつ聞いたもの（1 回にまとめる案は、許可の聞き方が変わるので作っていない。カオルに聞く）
- 作ったもの：HandsKey 0.5.0・スイッチの窓（sleep・claudeOn・notifyNow）・claude-mode.ps1（GoSleep）・iPhone の道具（humanonly.go）。決まりは REMOTE-DESIGN.md
- 試験で見つけたこと：PowerShell 5.1 では `0x80000000` が負の数になり、SetThreadExecutionState に渡せずエラーになる（まねの PC の試験で出た）。やめる側は直した。出す側（`0x80000003`）も同じ書き方なので、**Claude モードの「眠らない合図」は今まで一度も出ていなかった**と見てよい。眠らないのは画面を消す時間を「しない」にしているおかげで、動きは足りているので、出す側は変えていない
- 入れる順番：iPhone の道具（.mcpb）と PC の窓（pc-setup.bat）→ HandsKey（続けるボタンは、Claude が押せない守りが入ってから）
- 残り（実機）：続けるときに Face ID が出ないか・Claude が［10 MIN］を押せないか・SLEEP で本当に入るか（ふたを閉じてモニターが消えた状態）と起きたあとの LAN・PC の前で通知が来ないか

## 2026-12-22 昼：HandsKey に「中継の今日の残り」が出なかったのを直した

- HandsKey 0.4.0 を入れても残りが出なかった。原因は PC の窓：ntfy は残りの見出し `RateLimit` を **2 行**（"requests"・"messages"）に分けて返す（ntfy のソース setRateLimitHeaders と、本物の返事で確かめた）。Go の `Header.Get` は 1 行目だけなので "messages" が読めず、ずっと「分からない（-1）」。12-19 の試験は 1 行につないだ形で書いてあったので通っていた。**そのため「少なくなったら通知・様子から止める」も 12-19 から働いていなかった**
- 直した：見出しを全部つなげて読む（rateHeader）。窓を開き直した直後など分からないときだけ、通数の減らない `/v1/account` で聞く（askBudget）。スマホの側（HandsKey）は変えない
- 知っておくこと：残りは続けて聞いても 229 → 238 のように数通ずれることがある（理由は未確認）。目安として見る
- 見つけたこと：11:21 の pc-113 の入れ替えで、スイッチの窓だけ pc-111 のまま残っていた（中身の照合で確かめた。理由の記録は無い＝1 回だけコピーして、だめでも画面に 1 行出るだけだった）。今回の直しは窓の中なので、hands-place.bat で「止める→コピー→中身を比べる」を同じになるまで最大 20 回やり直し、だめなら最後に大きく出す。記録は `%TEMP%\claude-hands-setup.txt`
- 実機で確かめた（pc-117、14:03）：スイッチの窓は 1 回で置き換わり（中身の照合も一致）、HandsKey の「様子を聞く」で「中継の今日の残り 207 通」と出た。HandsKey は 0.4.0 のまま

## 2026-12-22 朝：ふつうのスリープでも LAN を止めて Wi-Fi にする（NetWatch・NetWake）

- カオル「まずはこのパソコンのスリープモード中に Wi-Fi にしてルーターからの LED を消したい」。12-20 の回線の切り替えは Claude モードのときだけだったので、ふつうのスリープにもつないだ
- 最初に作った形（hands-net.ps1 に sleep・wake、hands-net-setup.ps1 に予定のタスク 2 つ）：NetSleep＝Kernel-Power 506（スリープに入る）で有線 LAN を止める。NetWake＝507（出る）・ロックを外した・サインインで、ロック中でなければ LAN を戻す
- 記録で分かったこと：スリープ中も 507 と 506 が同じ秒に出ることがある（12-21 03:08〜12-22 09:16 に 13 回）。507 だけで LAN を戻すと夜中に LED がつくので、ロック中は何もしない。スリープ中は Wi-Fi がつながらなくても LAN を戻さない（Claude モードは今までどおり 40 秒で戻す）
- 試し：hands-net-test.ps1（まねの回線で 11 通り・CI の Windows で本物のタスクの登録）は全部 OK
- **1 回目の実機（pc-109・10:44）はだめ**：10:44:01 スリープに入る（506・理由 11）→ NetSleep が動いたのは 10:45:09（起きた 2 秒後）。予定のタスクは、スリープの間は待たされる。カオル「消えないな」
- **LAN を止めるとルーターの LAN の LED は消える**（10:47 に起きたまま NetWifi を動かし、カオルが目で確かめた「きえてるね」）→ 切り替え方は合っている・悪いのは動くタイミングだけ
- 作り直した：NetSleep をやめて **NetWatch（見張り役。SYSTEM・起動のときから動いたまま）**。画面が消えた合図（GUID_CONSOLE_DISPLAY_STATE）を Windows から直接受けて、その場で「まだ動いていたい」（PowerSetRequest）を出し、LAN を止める。LAN に戻すのは NetWake（ロックを外した・サインイン）
- 記録は Windows の Application（ソース claude-hands）にも残す（守りの場所の net.txt は Claude の道具から読めないため）：`Get-WinEvent -FilterHashtable @{LogName='Application';ProviderName='claude-hands'}`
- **2 回目の実機（pc-111）：スリープに入るときは OK**：11:00:25 → 3 秒で LAN 停止・11:04:06 → 2.7 秒で LAN 停止。どちらも Wi-Fi でネットにつながった
- **起きたあとがだめ**：1 回目はロックを外して 8 秒で LAN に戻ったが、2 回目（11:04:22 に起きる）は戻らず、11:08 に手で戻すまで 173 Mbps の Wi-Fi のまま（カオル「回線速度が回復しない」）。原因：16 秒のスリープではロックがかからず（Winlogon の 4・5 の合図が無い）、ロックを外した合図も来ない。なのにロックの画面のプログラム（LogonUI）だけは 11:04:08 から出ていたので「ロック中」と取り違えた
- 直した：見張り役は合図を待たず、自分が LAN を止めたあと画面がついている間は 1 秒おきに見る。Windows が答えるロックの様子（WTSSessionInfoEx）が「開いている」か、LogonUI が消えていれば必ず戻す。11:04 の形を CI で再現して OK
- **3 回目の実機（pc-113）：OK**：11:24:02 スリープ → 11:24:05 LAN 停止 → 11:24:32 起きる → 11:24:34 LAN。11:25:02 → 11:25:04 停止 → 11:25:19 起きる → 11:25:21 LAN。どちらも入って約 3 秒・起きて約 2 秒。**まだ見ていないこと**：2 回とも 30 秒以内でロックがかからなかったので、ロックがかかる長いスリープ（一晩）から戻るところ
- 画面が消えるまでの時間（電源につないでいるとき）を 60 秒 → 30 分にした（12:58・カオル「30分ぐらいでもいいと思う」）。電池の 180 秒とロックの画面の 30 秒はそのまま。Claude モードは始めに今の値を読んで戻すので影響なし
- 知っておくこと：LAN に戻った約 1 分後に、Windows が Wi-Fi を自分で切る（WLAN 8003「自動接続を無効にするポリシー」10:01:57・10:49:37・11:03:08）。画面が消えるまでの時間は（12-22 12:58 まで）電源につないでいるとき 60 秒で、消えるとこの PC はスリープに入るので、そのたびに回線が切り替わる
- 入れ替えはカオルの pc-setup.bat 1 回（12-19 からたまっていた pc-104〜106 の分も一緒に入る）。スマホの HandsKey 0.4.0（handskey-9）は 13:30 に Wi-Fi（USB なし）で iphone_lc_install で入れた。開いて、PC の様子（スイッチ・ALLOW の残り・DONE）が出るのを確かめた


## 2026-12-20 夜：クラムシェル・Claude モードを「眠らない・モニターだけ切る・Wi-Fi」に

- ふたを閉じたまま：外のモニター 1 枚（1920×1080）で動き続ける。充電器なしだと電池で動いていた（20:39 は電源なし 89%）→ カオルが充電器をつないだ
- **ふたを閉じたままスリープ → マウスで起きる**（20:41:41 入る・理由 SC_MONITORPOWER → 20:42:51 出る・理由 Input Mouse。充電中）
- **眠らない合図（ES_SYSTEM_REQUIRED）を出しても、Windows が画面を消すとその秒にモダンスタンバイに入る**（20:46:04 合図 → 20:46:07 入る）。12-19 の「1 分つながった」とは合わない。今回の記録を正とする
- 直した（claude-mode.ps1）：Windows に画面を消させない。画面を消す時間（ふだん・ロック中）を Claude モードの間だけ「しない」にして（元の値は saved-timeouts.txt に控え、ロックを外すと戻す。元は idle 60/180・lock 30/30）、モニターは DDC/CI で切る。20:59 から 10 分以上、モニターが無い状態でもスリープに入らず Claude とつながったまま
- **このモニター（JAPANNEXT）は DDC で 05（切る）を送ると約 10 秒で PC から見えなくなり、01 では戻せない**（21:07〜21:08。04 も同じ見込み。手で電源ボタンで切っても同じ見え方）。05 なら赤い LED も消える（カオルが確かめた）→ Claude モードは 05。つけるのはモニターの電源ボタン
- 回線（カオル「Claude モードのときは Wi-Fi に。ルーターの LAN の LED がまぶしい」）：予定のタスク \claude-hands\NetWifi・NetLan（SYSTEM。hands-net.ps1・hands-net-setup.ps1。カオルの権限では起こすだけ）。Wi-Fi：LAN（ASIX）を止めて Wi-Fi（登録済み 3 つ）につながるのを待つ。40 秒でつながらなければ LAN を戻す。ロックを外すと LAN に戻す。記録は %ProgramData%\claude-hands\status\net.txt。21:18 にカオルの UAC で入れた（devkit\claude-mode\setup\hands-net-setup.ps1）。単独で試した：NetWifi 21:19:06 LAN を止める → 21:19:09 Wi-Fi でネットにつながる・NetLan 21:20:27 LAN に戻る。どちらも Claude とのつながりは切れなかった
- 通しの試し（21:21・21:25）：Claude モードにした時点で、もう Windows が画面を消していた（21:19:43 アイドルでスタンバイ。507 なし）。そのままでは「画面を消さない」が効かない → **始めにマウスを 0 だけ動かして画面をつける**ようにした（21:25:23 に 507・理由 Input Mouse で起きた）。Wi-Fi は 21:25:44 につながった。モニターは前の 05 で消えていたので 05 は「失敗 5 回」（見えないだけ。害なし）
- 分かったこと（記録だけ・理由は未確認）：アイドルで入ったスタンバイの間は Claude の命令が届いた（20:55・21:20〜21:23）。画面を消す命令（SC_MONITORPOWER）で入ったときは届かなかった（20:41・20:46）
- 21:34：Claude モードに入って 9 分以上、スタンバイなし・Wi-Fi・ロック中・つながったまま。まだ確かめていないのは、ロックを外したときに LAN と画面を消す時間が戻るか（次にカオルが外したとき記録で見る）
- 次（カオルと決めた・明日）：電気の差を測る。充電器を抜いて、付けっぱなし・Claude モード・スリープ（PwrTest で自動で起こす）を 15 分ずつ、電池の残り（mWh）の減り方で比べる。カオルは抜く・挿すだけ
- 別件（見ただけ）：スリープから起きた直後、モニターに緑の線が一瞬出た（カオル）。続くなら調べる

## 2026-12-19 夕：スマホ（HandsKey）を PC の窓と同じに（カオル「PC と同じことをできる」）

- カオル「クロードハンドのスマホ版を PC 版と同じように操作できるように。一番のめんどくささはそこ」
- 記録で確かめたこと（推測でなく）：
  - 12-18 の頼み 16 回は全部スマホにも送られていたが、スマホで答えたのは 0 回（3 回は PC の前にいなくて時間切れ）
  - HandsKey を開いていれば、頼みは 1〜2 秒で届く（12-19 の 4 回とも handskey.log に ask が入った）
  - **閉じているとスマホに何も出ない**：ntfy のアプリが受けていたのは 12-13 の試しの話題だけで、頼みの通知の話題を受けていなかった
  - **通知を押して開く URL が間違っていた**：入れ物の番号（container-folder-name）が無いと LiveContainer が「アプリが見つかりません」。「起動 URL をコピー」の形なら開く（12-19 17:38 に確かめた）
  - HandsKey の表示は開き直すか「様子を聞く」まで古いまま（PC で PC を OPERATE にしても VIEW のまま出ていた）
  - PC の窓にあってスマホに無かったもの：ALLOW 10 分・AUTO・TRY・DONE・UNDO・CHECK・LIVE の細目
- 作った（stage/phone-parity → main。設計は REMOTE-DESIGN.md の 4）：上の全部を HandsKey 0.3.0 と PC の窓に足した。入れる・戻す操作（ALLOW 10 分・AUTO を入れる・TRY・UNDO）は Face ID の署名つき。開いている間は PC が様子を変わったときにすぐ送る。開く URL は HandsKey が自分で作って PC に教える（入れ物の番号は repo に書かない）。HandsKey は stage のブランチでも組み立てる（Releases は main だけ）
- 寄り道（反省）：最初に「PC を消して操作する」を電源の話に広げ、Claude モードの画面オフ＝スリープの試しで、使っている最中の PC の画面を 2 回消した。分かったこと：Claude モードは画面を消した同じ秒にモダンスタンバイに入る（5 回とも）。眠らないようにする合図（ES_SYSTEM_REQUIRED）を出してから画面を消すと、中の動きも Claude とのつながりも 1 分止まらなかった。合図なしだと消した直後から Claude が PC に届かなくなった（これが 12-14 にロックで切れた理由の見込み）。**カオルが PC を使っている間は、画面を消す試しをしない**
- 入れた・確かめた（18:11〜18:52。pc-101・HandsKey 0.3.2＝handskey-8）：ntfy に頼みの通知の話題を足した（足すと今日の通知 5 件が届いた＝話題は合っている）。通知は頼みから 1 秒ほどで届く（iPhone のログ 18:33:46）・スマホの許可で ALLOW（by カオル（スマホ）18:16）・PC の作業の題名がスマホに数秒で出る（様子を聞くを押さずに）・TRY をスマホで本物に入れた・DONE が出る・UNDO（18:19）・ntfy の通知を押すと HandsKey が開く（18:49。入れ物の番号つきの URL）
- 直した：TRY を本物に入れた人が「TRY の窓」と記録されていた → スマホからは「カオル（スマホ）」（pc-mcp。次の .mcpb で効く）／UNDO の結果が画面のいちばん上にしか出ず、カオルが 2 回押した → 結果をそのカードの中に出す（0.3.2）
- 分かったこと：iPhone の ntfy は `ntfy://` で開けない（話題はコピーだけ）。Claude の道具は頼みの返事を待つ間ほかの道具が動かない（頼みを出しながらスマホを押す試しは Claude 1 人ではできない。通知を押す確かめは、残っている通知を ntfy のアプリから押した）。スマホから WEB を OFF にした直後に ALLOW の残りが消えた（取り消しの記録なし。スイッチを切ると ALLOW も消える PC の動きの見込み・未確認）
- ALLOW の［10 MIN］（18:55・スマホ）・AUTO を入れる（18:57:05）・切る（18:57:07）は PC で効いた
- **18:57:07 から ntfy.sh が 429（回数の上限）で、PC → スマホが全部止まった**（スマホ → PC は届いていた。カオルは結果が来ないので AUTO を 3 回・全部オフを 4 回・ALLOW 取り消しを 6 回押した）。19:10 に 1 回だけ聞いた答え：`Ratelimit-Policy: "requests";q=60;w=300,"messages";q=250;w=86400`・`"messages";r=0;t=75202`＝**1 日（24 時間）250 通の上限を使い切った。戻るのは約 21 時間後（12-20 16:05 ごろ）**。数えるのはつなぐ元の回線（IP）ごとなので、家の Wi-Fi のスマホと PC は同じ枠
- 原因は今日足した作り：スマホが開いている間 60 秒ごとの watch（1 通）と、PC が様子を変わるたびに送る分（1 通ずつ）と、試しの頼みの通知。1 日 250 通では足りない。
- 決めた（カオル「通知以外でも操作できればいい。通知は便利だけど」）：費用をかけず、操作を一番にして通知はおまけ。60 秒ごとの watch と変わるたびの様子をやめ、結果は様子と 1 通に。PC が残りを見て通知 → 様子の順に止める（REMOTE-DESIGN の 4「中継の通数」）。確かめは上限が戻る 12-20 16:05 以降


## 2026-12-18 夜：PwrTest で自動で眠らせて起こせるようになった・LAN が落ち着く設定が見えた（合図の確かめはまだ）

- 方向（カオルと決めた）：1 回 1 回カオルに試させない。Claude の側で自動で回して、結果を報告する
- 眠らせる：PSStandby などのオープンソースでもできる。起こす：ソフトだけではできない（Windows の作り）→ Microsoft の PwrTest（WDK）＋仮想の電源ボタンのドライバーで解決。WDK の NuGet 版（110 MB）から pwrtest.exe だけ、WDK の入れ物（wdksetup /layout・689 MB）から WDTF の button だけを取り出して入れた（カオルの OK）。18:46 に 30 秒眠って自動で起きた
- 自動の試し（auto-standby・1 回の ALLOW で回る）：今の設定は ASIX が 3 分で 26 回 休む→呼び戻す（最長 0.1 秒）。**スタンバイ中のネット接続を切る（AC＝0）と、ASIX は 1 回休んだまま眠っている間ずっと落ち着いた**（19:07・19:11・19:15。19:55〜20:03 の 3 回のくり返しでも同じ・記録の抜け 0）。ドライバーは 4.20.2.0（12-17 に 4.22 にしたが、18:55 の自動の試しの戻しで 4.20 になり、今は 4.20。12-17 より前と同じ）
- ただし 19:34 の 1 回は同じ設定でも 1〜3 秒ごとに呼び戻されていた（違いは分かっていない）。手で試した 12-18 夕の 4 回目（4.22）も呼び戻され続けた
- 合図の確かめはできていない：19:34 は合図がスリープの後（19:52）。20:21 はマウスの入力で 20:21:47 に起きて（カオルは触っていない）、合図（20:23:47）のときは起きていた
- auto-standby の 1 回目（18:55）は台本の関数名 Measure が Measure-Object の別名とぶつかって眠らなかった → RunVar に直した。v5・v6（ドライバーを入れ直したあと）は ASIX の休みの記録が 0 回（理由は未確認）
- 戻した：スタンバイ中のネット接続 AC＝1・セレクティブ サスペンド 有効・LAN の部品は全部元どおり・Wi-Fi は元の Disconnected。ドライバーは 4.20.2.0。仮想の電源ボタンは明日も使うので入れたまま
- 明日：マウスの電源を切って、wolt.ps1 で「スタンバイ中のネット接続を切る」形の合図の確かめ（決めた時刻に眠らせ、決めた時刻に wol_pc.py）。起きれば、その設定を常に使うか（眠っている間はネットが切れる＝ブリッジも切れる）をカオルと決める


## 2026-12-18 夕：有線 LAN で起こす試し 5 回（寝ている間の記録を全部取った）

- 1 回目（16:48）：SetSuspendState(false) は、この PC では**休止**になる（起きたときに起動の記録・時計の合わせ直し・起きた理由は電源ボタン）。USB に電気が来ないので何でも起きない。→ 眠らせるのはスタートの「スリープ」（506 の理由 Screen Off Request）
- 2 回目（17:06・今の設定のまま）：合図 17:08:42〜48 で起きない。ASIX は寝ている間、NDIS が低電力（Dx_NicQuiet）に入れると、入り終わった直後に「TCPIP OID」の起こし（10303）で D0 に戻る、を 3〜6 秒ごとに 28 回。capture に合図は出ない
- 3 回目（17:31・スタンバイ中のネット接続 AC＝無効）：17:32:54・17:34:01 の FullWake は合図（17:34:16〜22）より前＝合図ではない。「無効」が効いたのは 17:34:07（172 Disconnected: Policy Setting）
- 4 回目（17:45・同じ設定）：すぐ効いた（17:45:56）が、ASIX は約 1 秒ごとに Dx→D0 をくり返した。合図 17:47:57〜48:03 で起きない
- 5 回目（17:57・＋ASIX のセレクティブ サスペンド無効）：OID_PNP_SET_POWER のやり方に変わったが、約 2 秒ごとに 146 回 Dx↔D0。**Wi-Fi（AX211・未接続）も同じくり返し**。合図 18:00:55〜18:01:01 で起きない
- 寝ている間、戻るたびに OID 0x20106（統計）の問い合わせが ASIX に約 80 回/秒・DHCP の確かめ直しが走る。起きている 10 秒ではほぼ 0 → 問い合わせは結果で、きっかけは「休み中（DORMANT_LOW_POWER）」の直後の TCPIP の呼び戻し
- わかったこと：合図は LAN に届く・ハブ（USB）は休め／起きろに毎回応える（ハブは原因ではない）。止めているのは、この PC の Windows がスタンバイ中も LAN（と Wi-Fi）を数秒おきに呼び戻すこと。LAN が「合図を待つ状態」に落ち着かない。どの部品が引き金かはまだ分からない（Wi-Fi も同じなので LAN の部品・ドライバーではない見込み）
- 設定は全部元に戻した（CONNECTIVITYINSTANDBY AC＝1・*SelectiveSuspend＝1）。ドライバーは 4.22.1.0 のまま
- 方向（カオルと相談中）：①Windows 全体の引き金を探す（眠らせて起こすのが要る）②USB キーボードのふりをするマイコンで起こす（キーボード・マウスで起きるのは毎回確かめ済み）③PwrTest（WDK・試験用の電源ボタンで自動で眠らせて起こす。数 GB）。眠らせるのは PSStandby などでできるが、起こすのはソフトだけでは無理（Windows の作り）
- 別件：画面が消えて約 4 分でマウスが勝手に起こす（12-13 から毎日。人の操作ではない間隔）
- 容量：今日の生の記録 34 GB を消した（カオルの OK。C の空き 256→290 GB）。WPR の Power（1 回 3 GB・読まなかった）は capture-start から外した。C を食っている大物は WSL の ext4.vhdx 44 GB（縮めるかは中の使用量を測ってから）


## 2026-12-18 朝：有線 LAN で起きないわけ：ハブのせいという見立てには裏付けが無い・次は全部の記録を取る

- **訂正（12-17 夕・11-25 の見立て）**：`Get-NetAdapterPowerManagement` のエラー 31 は、管理者で動かしていなかっただけ。管理者なら WakeOnMagicPacket=Enabled・ArpOffload／NSOffload=Enabled・SelectiveSuspend=Enabled と答える。NDIS の PM の能力でも ASIX は WakeOnMagicPacket＝2（対応）・管理者の設定も 2（有効）。「起こせる機器」の一覧（wake_programmable・MSPower_DeviceWakeEnable）には **Wi-Fi（AX211）も出ない**ので、一覧に無いことは起こせない理由にならない。＝「ハブの中の LAN だから起きない」には今は裏付けが無い
- 12-17 17:18 ドライバーを 4.22.1.0（oem122.inf）にした（`tools/lan-wake/switch-driver.ps1`。網は 8 秒で戻った）。まだ「起こせる機器」には出ない
- 12-17 の試し（PC の中で pktmon・netsh trace）：
  - 起きているとき、iPhone（Pythonista の wol_pc.py）からの合図は**有線 LAN に届く**（宛先そのもの・サブネットのブロードキャストの 2 通り。255.255.255.255 は iPhone 側で送れない＝Errno 65）。「ドロップ」は受け手が無いだけ
  - 17:23〜17:30・17:38〜17:42・17:43〜17:56 のスタンバイ：合図では起きず、起きた理由は全部 Input Mouse（17:42 は合図の前に勝手に起きた）
  - 17:43〜17:56 の記録：ASIX は**ずっと普通に動いていた**（NDIS の送受信が毎分・省電力に入った記録なし）。17:56 の合図も LAN が受けて Windows に渡し、ふつうの通信として捨てた。＝この PC の今の設定（電源につないでいる間はスリープしない・画面は 1 分で消える）だと、待っていても**画面が消えるだけ**（sleepstudy の型も Screen Off）で、LAN は合図を待つ状態に入らない
- 見立て（記録で確かめる前）：止めているのはハブではなく、Windows のスタンバイの仕方（スタンバイ中もネットをつないだまま＝CONNECTIVITYINSTANDBY の AC＝1）。11-25 の Wi-Fi の記録（寝ている間に合図が届いて捨てられた）とも合う
- カオルが決めた（12-18）：使わないときは PC を止め（スリープ）、外から起こして Claude モードで作業したい。**決め打ちで調べると見逃すので、寝ている間に取れる記録は全部取る**。読むのは Claude → 道具と手順を `tools/lan-wake/README.md` に用意した（snapshot・capture-start・capture-stop）。カオルが PC の前にいるときに 1 回目（今の設定）・2 回目（スタンバイ中のネット接続を AC だけ無効。OK を取ってから・あとで戻す）
- 残り：外から合図を送る役（家の中で動いているもの）は、起こせると決まってから考える。Claude モードでロックするとブリッジが切れる件（12-14）も別に残っている


## 2026-12-17 夕：有線 LAN で PC が起きないわけをハブの中まで調べた（読むだけ）（**訂正あり：12-18 朝を見る**）

- カオル「ハブ自体の内部を調べられないか・どんな方法でもいいから」→ PC から読んだ（何も変えていない）
- ハブ（UGREEN Revodok 107）の中：LAN は **ASIX AX88179A**（USB\VID_0B95&PID_1790・REV_0200）。ASIX の資料では AX88179A は Wake-on-LAN とモダン スタンバイに対応。USB の分岐は Genesys（05E3:0626・0610）、SD は 05E3:0749
- ドライバー：**ASIX の本物（axusbeth.inf・4.20.2.0・2026-10-12）**が入っている（汎用ではない）。新しい版 4.22.1.0（2026-01-05）も PC に入っているが、日付が古いので選ばれていない
- USB の電源の情報（PowerData）：**LAN（ASIX）とロジクールの受信機はまったく同じ**（D0〜D2 から起こせる・D3 からは不可）。道筋も同じハブの下。＝ハブや USB の道は原因ではない
- 違い：受信機のキーボード・マウスは Windows の「起こせる機器」（wake_armed・wake_programmable）に出るが、**LAN は出ない**。`Get-NetAdapterPowerManagement` は「A device attached to the system is not functioning（エラー 31）」で、**Windows がこの LAN の電源の働き（起こせるか）を聞けていない**。詳細設定は Modern standby wake on Magic packet・Wake on Magic Packet とも有効。スタンバイ中のネット（CONNECTIVITYINSTANDBY）は AC で有効
- 見立て：ドライバー 4.20.2.0 が電源の働きの問い合わせに答えていない → Windows が「起こせる」と扱わない。次の試し（カオルの OK 待ち）：ドライバーを 4.22.1.0 に切り替えて、①問い合わせが通るか ②起こせる機器に出るか ③スリープ中にマジックパケットで起きるかを記録で見る

## 2026-12-17 朝：**Modal の写真撮りが確実に動いた・新しい箱から 8 枚まで 5 分 40 秒（4 台で同時に撮って 8 枚 34 秒）**

- 前日の課題「新しく作った iPhone の最初の起動で壁紙の部品（*Poster）が止まり真っ黒」への手：**一度ホームまで起動できた iPhone を Volume に保存し、次からはそこから始める**
- 道具（`tools/sim/modal_vm/`・PC は `devkit\downloads\sim-cloud` に同じもの。`python vmsim.py start <台本>`）：
  - `common.sh`：箱の用意（本体・部品・持ち主・Apple の部品は入れない・iOS の本体を Apple から取る・`home` 関数）
  - `save.sh`：1 台作ってホームに届くまで起動し直す → 止めて Volume `state/cr16e.tar.zst`（1.3 GB）へ
  - `make4.sh`：その箱で 3 台作って同じく通す → 4 台を Volume `state4/cr16e4.tar.zst`（3.6 GB）へ → 同時撮りを測る
  - `restore.sh`（1 台）・`restore4.sh`（4 台）：保存から戻して起動 → アプリを入れる → 写真
- 記録（数字）：
  - 新しい iPhone の最初の起動：真っ黒が多い（cr16eb は 2 回目・cr16ec は 4 回目・cr16ed は 2 回目で通った。1 回 4 分待って起動し直し）。保存した状態からは毎回 1 回目で通る（Intel で保存 → AMD で戻しても）
  - 1 台：戻す 7 秒・ホーム 22 秒・入れる＋訳し 34 秒・写真 11〜23 秒
  - **4 台（新しい箱 C）**：箱を作って本体を取る＋戻す 4 分 → 4 台ともホーム 45 秒 → 入れる 26 秒 → **8 枚を同時に 34 秒**（1 台で順に 8 枚は 99 秒・PC の WSL は約 5 分）。写真は 4 台でも 1 台でも大きさまで同じ
  - メモリ：4 台で約 17 GB → 箱は memory=24576 にした（CPU 8）
- x86sim の `saved save` は止まったまま返らなかった（止めた直後は「Booted」で断られ、その後は無言）→ 使わず、tar で Volume に置く形にした。`--phone A clone B` は「no device B」で使えなかった
- 箱は全部止めた（10:19）。今日の Modal は 2 時間ほど・2〜3 ドル（月の無料分の中）
- 次：Swift 版の会話の crvm.py（`devkit\sim\cr\modal\`）を、state4 から始めて 4 台で撮る形にする（Swift 版の会話の仕事）

## 2026-12-16 昼：PC が重い原因・PC の使っていない力・x86sim を Modal の VM の箱で試した

- カオル「処理が重いのが問題の核」→ 記録（11:06〜11:28・Swift 版の会話が x86sim で写真を撮っている最中。触らず読むだけ）：
  - Windows：空き 1.9 GB・メモリの出し入れ 1 秒に約 17,000 回（ページング）・使用の約束 23.5 GB（上限近く）。重く感じるのはこれ。vmmemWSL 3.6 GB・Chrome 1 GB・Claude 0.9 GB
  - WSL の中は余裕あり（使う CPU は 3 本ほど・メモリ不足で待つ時間ほぼ 0・swap 10 MB）。写真 1 枚約 40 秒（うち描くのが 19.8 秒）・組み立てと試験 31 秒。12-15 朝（1 枚 60〜75 秒）より遅くなっていない＝PC が重くても Swift の作業は遅れていない
  - **x86sim は CPU で絵を描いている（llvmpipe）**。WSL に /dev/dxg・libd3d12 はあるが、Vulkan を Windows の GPU へ渡す部品（Mesa の Dozen）が入っていない。Intel Arc は使われていない
  - 使っていない力：CPU（全体 15〜44%・コア 16/17 は 0）・Intel Arc（x86sim は使わない。Chrome の compute 48% だけ）・NPU（Intel AI Boost・使っていない）。足りないのはメモリだけ
- 私の作業場からクラウドの機械へ直接はつなげない（Google Cloud の IAP の入口 tunnel.cloudproxy.app は出口で 403）。Modal は受付口（hands-gate）で越えられる
- **Modal の VM の箱（`runtime="vm"`・GPU なし）で x86sim を試した**（`tools/sim/x86sim_vm_check.py`・PC から・CPU 4・55 秒・数円）：12-05 の普通の箱（gVisor）で不可だった **overlayfs が root でも名前空間の中でもつながった**・/dev/fuse あり・/dev/kvm なし・カーネル 7.3.4・見える CPU 20・ディスク 504 GB。x86sim 0.13.3（GitHub の公開の置き場から Volume「x86sim」へ）の CLI は動いた。GPU は無く llvmpipe（PC と同じ CPU 描き）
  - 次（カオルの OK 待ち）：Modal で iOS 27.2 の本体を Apple から取り（x86sim runtime fetch・20 GB）、PC から xcrt（87 MB）・applesim（40 MB）を送り、端末を起動してアプリを開き写真を撮るまでの時間を測る
  - Modal の GPU 付きの箱は今も gVisor だけ＝x86sim は GPU 付きでは動かない（overlayfs）。GPU で描くなら PC の Dozen か、GPU 付きの普通の Linux（Google Cloud など）
- Modal の古い書き方 `experimental_options={"vm_runtime": True}` は「`runtime='vm'` を使え」と警告（動きはした）

## 2026-12-16 午後：Modal の写真撮り「Swift 版の会話ではうまく行かなかった」の調べ（途中で区切り）

- Swift 版の会話は run.sh を元に `devkit\sim\cr\modal\`（crvm.py・up.sh・箱を立てっぱなしにする形）を作ったが、箱の iPhone がホーム画面まで行かず真っ黒のまま → 止めた
- 分かったこと（記録で）：
  - 真っ黒の間、壁紙を描く部品（PhotosPosterProvider・Unity2025Poster ほか *Poster）が CPU 100% のまま数分止まっている。mtlvk に「6 秒かかった」の記録
  - 機械の種類のせいではない：Intel Xeon 8375C（Swift 版の箱）でも AMD EPYC 9655P（私の 2 つ目の箱）でも起きた。Modal の Starter では機械の種類もクラウドも選べない（cloud= は「plan entitlements にない」で断られる。速い AMD を選ぶ performance_sensitive は Team 以上）
  - **新しく作った端末の最初の起動で起きる**。同じ端末を止めて起動し直すと出ることがある（2 回目 67 秒・3 回目 11 秒でホーム）が、出ないこともある（最後の箱は起動し直しても 3 分真っ黒）。12-16 昼の 1 回目の成功は、たまたま最初の起動が通った
  - **Apple の部品（applesim・Xcode から取ったもの）は要らない**：無くても x86sim 自前の画面操作で、起動・install・launch・写真が全部できた（ホーム 11 秒・入れる＋訳し 30 秒・写真 8〜18 秒・大きさも前と同じ）。parts.tgz から抜いた（元は sim-cloud の parts-with-applesim.tgz）。run.sh も入れない形にした
- まだ（次）：最初の起動を確実に通すこと。案：①ホームに届いた端末を x86sim の saved（`saved save`）で残して Volume に置き、次からは起動済みの端末から始める ②起動が N 分で進まなければ自動で止めて起動し直す（何回まで）③x86sim の作者の記録（RELEASE.md など）で *Poster の止まりを調べる
- 費用：今日の Modal の箱は合わせて 2 ドルほど（月の無料分の中）。箱は全部止めた（13:27）
- 13:26 に PC の記録に「disk の controller error（Harddisk2）」。10:31・10:37 にも同じものがあり、この作業より前から出ている。中身はまだ見ていない

## 2026-12-16 昼 2：**Modal の VM の箱で CityRank（Swift 版）の写真が撮れた・1 枚 12 秒（PC は約 40 秒）・PC と画素まで同じ**

- カオル OK「SWIFTプログラム作成のチャットに引き継げるように」。Swift 版の作業（WSL）には触らず、読むだけ・写すだけ（写した先は `devkit\downloads\sim-cloud`）
- 道具：`tools/sim/modal_vm/`（PC の `devkit\downloads\sim-cloud` に同じもの）。`vmsim.py start|log|get|stop`（材料を Volume「x86sim」の parts/ へ送り、箱を作って run.sh を動かしっぱなし）・`vmsh.py <base64 の命令>`（箱の中で 1 つ動かす）・`run.sh`（箱の中の手順）。どれも Modal の鍵を使うので PC から（real・ALLOW）
- 材料（PC の WSL から写した）：parts.tgz 37 MB（applesim＝Xcode 27.2 から取った Apple の部品・xcrt・x86sim.env・geo-seed。**~/.config/x86sim は鍵（serve-tokens.json）があるので入れない**）・fixture-f1.tgz（試験の材料・仮の名前）・CityRank-sim.app.zip（11:14 の組み立て）。iOS 27.2 の本体（24B8117・20 GB）は箱が Apple から直接取る
- 時間（CPU 8・メモリ 16 GB・AMD EPYC）：本体を取る 7 分 → 起動 80 秒 → アプリを入れる＋訳し（AOT）40 秒 → **写真 1 枚 12 秒（アプリを開くまで 1 秒・st0/450/900/1350）**。PC の WSL は 1 枚約 40 秒
- 確かめ：同じ組み立ての st900 を PC の写真と画素でくらべた → **違う画素 0**
- つまずき：①最初の起動で「画面操作の窓口が立たない（no input socket yet）」→ install が答えない。原因は WSL で固めた部品の持ち主（uid 1000）。Darling は利用者の名前空間で動くので Apple の部品が読めず、indigohid が起動しなかった → `chown -R root:root` して起動し直したら直った ②アプリの記録（app_日付.txt）が PC と違って score_data/ios/logs に出ない → 写真のファイルができたら次へ進む形にした ③PowerShell から wsl に `|` を含む命令を渡すと壊れる → base64 で渡す
- run.sh は直した形（持ち主を直す・Volume に本体の控えがあればそこから・`wait home`・写真のファイルで待つ）。本体の控え（Volume「x86sim」の cache/）は、tar が 20 GB を超えて 27 GB でも終わらなかったので 12:13 に箱ごと止めた（途中の runtimes-24B8117.tar が残っている。消すかはカオルに聞く）。run.sh は保存が終わった印（.ok）があるときだけ控えを使うので、次も Apple から取る（7 分）
- 費用：箱は 11:37〜12:13（CPU 8・16 GB）でおよそ 0.6 ドル。12:13 に止めた。止めるのは `vmsim.py stop`
- 片付け（カオル「いらないものは全部消してよし」・PC の分は一覧を見せて選んでもらった）：Modal の Volume「x86sim」の途中の控え cache/（27 GB）と古い本体 0.11.0 を消した（Modal に取り置きは無い）。sim-cloud の調べもの用のファイル・写真の写しは取り置きへ。devkit\downloads の install-1214・pc-93 は取り置きへ。Temp の古い WSL のスワップ（12/14・2.1 GB）と WSL の落ちた記録（09:29 の swift-package・0.8 GB）はごみ箱へ。Codex の部品（.cache\codex-runtimes 2.3 GB）は残した。常駐（Lenovo Vantage・スマホ連携・新しい Outlook・Logi）はカオルが選ばなかったので触っていない
- まだ：Swift 版の会話の手順（PC の snaps.sh）を Modal に切り替えるかは、カオルと Swift 版の会話で決める。並べて同時に撮る形・受付口（hands-gate）から作業場だけで動かす形はまだ作っていない

## 2026-12-15 0 時：DevKitRefresh6 が「Wi-Fi をつけただけでは動かない」の確かめ

- カオル「Wi-Fi つけただけじゃ動かない」→ 中身を確かめた：きっかけ（21:00・52159932-2.4G／5G に接続）・日数の条件 **4**・VPN → Refresh All → 日付を保存、の並びは 12-13 に直した形のまま。日付のファイル（iCloud Drive の Shortcuts）は **2026-12-13**＝今日まで 2 日なので、つながっても「4 日より小さい」で止まって何もしないのが作りどおり（通知はオフなので見えない）。次に更新まで進むのは 12/17 以降の最初の帰宅か 21:00
- **やってしまったこと**：エディタで iphone_do の swipe（duration 0.3）と script の scroll('down') を使ったら、また長押しのドラッグになり、「このショートカットを停止」が If の外へ出た（毎回すぐ止まる形）。取り消すを押すと前の会話の動きまで戻って余計に崩れたので、やり直すで開いた時の形に戻し、「If 文の終了」を「停止」の下へドラッグして直した。全部の並びを画面で確かめた（00:18）。**エディタで画面を動かすのは duration 0.01 のはじきだけ。scroll() も使わない**（12-13 と同じつまずき。OPERATIONS に書く）
- カオル「いったん日付関係なくリフレッシュできる？」→ ファイルのアプリで Shortcuts/devkit-refresh-last.txt を **devkit-refresh-last-1213.txt に名前を変えて外し**（ファイルが無いと日数を見ずに更新する作り）、`shortcuts://run-shortcut?name=DevKitRefresh6` で動かした。00:23:08 開始 → RefreshAllIntent 7 秒で error false → 日付を保存。00:23:15 に profiled が署名者の信頼を 2 つ（WDA・LiveContainer）入れ直した＝更新できた。次は 4 日後（12/19 以降の帰宅か 21:00）。外した 1213 のファイルは Shortcuts フォルダに残っている（消すならカオルに聞く）
- 詳細の画面の「このショートカットは：」の説明は古いまま（「6 日未満なら中断」と出る）。本物の条件はエディタの 4

## 2026-12-14 朝 4：HandsKey はショートカットで開く・ショートカットの整理

- カオル：LiveContainer のウェブクリップだと 2 つ起動してしまうので、iPhone のショートカットで開きたい → ショートカット「HandsKey」（CoatPulse Swift を複製：「URL を開く」`livecontainer://livecontainer-launch?bundle-name=io.github.iwataka793.handskey.app&container-folder-name=…`）。アイコンは LiveContainer の［アプリアイコンを保存］（LiveContainer のフォルダの HandsKey Icon.png）を「ファイルを選択」で。ホーム画面に置いた（最初の 1 回だけ「LiveContainer を開くことを許可」）。押すと 1 回で HandsKey が開いた
- ウェブクリップのプロファイルはカオルが消した（カオルの指示）。ホーム画面の「Claude 連携」フォルダ：ProxyPin・ntfy・WebDriverAgent・LiveContainer・LocalDevVPN。HandsKey はホーム画面の 1 ページ目に単独
- ショートカット（13 個）をフォルダに分けた（カオルの OK）：**Claude 連携**（HandsKey・DevKitRefresh6・乗換検索テスト・ntfy 通知をメモに追加）／**CityRank**（Run Timer・CityRank・CityRank ロック。前の名前 CityRankRun）／**仕事・生活**（シフト自動・予定を削除・FormGuard・CoatPulse Swift・PDF のファイルサイズを最適化・Rancher）。空のフォルダ「スリープパーツ」は「Claude 連携」に名前を変えて使った。試し途中のものは消さない（カオル）。オートメーション 9 個はそのまま


## 2026-12-14 朝 3：スマホのアイコンと「Claude 連携」フォルダ

- 確かめた（phone.jsonl・asks.jsonl）：10:03:29 pc-allow もスマホの許可で通った（by「カオル（スマホ）」）。10:03:31 カオルがスマホから Claude モード、10:09 全部オフ、10:11 iPhone・PC を OPERATE（どれも動いた。Claude モードで PC がロックされ、ブリッジが切れた）
- LiveContainer の一覧の HandsKey のアイコンが白かったのは、iphone_lc_install（ファイルの上書き）だとアイコンの覚えが更新されないため。`livecontainer://install?url=…` で入れ直し（「置き換え」）たら出た。データ・鍵・登録はそのまま
- ホーム画面：LiveContainer の［ホーム画面に追加］→［アプリクリップを作成］→ オリジナル → プロファイル（中身はウェブクリップだけ・カオルがパスコードで入れた）。押すと HandsKey が直接開く
- LiveContainer の「起動 URL をコピー」で分かった正しい形：`livecontainer://livecontainer-launch?bundle-name=io.github.iwataka793.handskey.app`（＋container-folder-name）。窓の通知の Click を直した（次の pc の版で入る。今の pc-98 は bundle-name=HandsKey.app で違う）
- ホーム画面に「Claude 連携」フォルダを作り、ProxyPin・ntfy・HandsKey・WebDriverAgent・LiveContainer・LocalDevVPN をまとめた（フォルダの中の並べ替えは WDA のドラッグでは動かなかった）。SideStore はアプリライブラリのまま
- 注意：クリップボードを読んだとき、カオルが貼ったつなぐコードが入っていた（Claude が見た）


## 2026-12-14 朝 2：スマホで頼みに答える・実機で動いた

- カオルが pc-98・mcp-76 を入れた（PhoneAllow のタスク OK）。HandsKey handskey-4 を LiveContainer に入れた
- 10:02 つないだ：PHONE［つなぐ］→ コード（カオルが打った）→ 登録の頼み（Face ID）→ PC で指紋 04-58-94-77 を見比べて［登録する］（UAC）。スマホに PC の様子（スイッチ・LIVE・最後の Claude モード）が出た。中継「つながっている」
- 10:02:58 browser-view の頼みがスマホへ → 10:03:02 スマホの許可で通った（asks.jsonl の by が「カオル（スマホ）」）
- ALLOW の頼みも出して、台本は最後まで動いた（ALLOW は書かれた）。スマホと PC のどちらで許可されたかは、記録を読む前に PC とのつながりが切れて未確認（phone.jsonl・status\phone-allow.txt を見る）
- 残り：ALLOW がスマホから通ったかの確かめ／通知（ntfy のアプリで n の話題を受ける。HandsKey に話題の名前と登録ボタンを出す）／通知を押して HandsKey が開くか／LiveContainer の一覧のアイコンが白いまま（IPA の中には AppIcon が入っている）／デスクトップの「Claude モード.lnk」を取り置きへ／スマホから Claude モード


## 2026-12-14 朝：窓を 1 つに・Claude デスクトップは Claude モードで開く・新しいアイコン

- カオルが決めた：PC の窓は 1 つにまとめる（スイッチの窓の中に CLAUDE MODE・PHONE。今の作り）。デスクトップのショートカットは最後は「Claude 操作スイッチ」1 つ（「Claude モード.lnk」は pc-98 を入れたあと取り置きへ）
- 09:22 スタートアップの「Claude（自動起動）.lnk」は取り置きへ移した（holding\\20261214-092217-229）
- カオルが決めた：Claude デスクトップはふだんの起動では開かない。Claude モードになったときに開く → スタートアップの「Claude（自動起動）.lnk」を外し、claude-mode.ps1 が Claude デスクトップを開く（動いていなければ。30 秒待つ）。台本は repo に入れた（tools/pc-mcp/switch/claude-mode.ps1。pc-setup.bat が devkit\claude-mode に置く）
- アイコン：カオルの頼みで新しく作った。最初に Claude がコードで描いた案 → カオル「キャンバを使ってもっと完成度をあげて」→ Canva の画像生成で作り直し（藍の背景・つやのあるオレンジの開いた手・手のひらに白い 6 本の光）。Claude のロゴを入れる案は、ロゴは使わずオリジナルの光の印にした。Canva の書き出しで緑の点が消えたので、右上の緑の点は Claude が足した（角丸で欠けないよう少し内側）。元の絵は `tools/switch-window/winres/icon-source.png`（Canva：デザイン DAHdqG6yHFE・画像 MAHdqJa6hSw）。版：pc-98（スイッチの窓・CLAUDE MODE・PHONE・新しいアイコン・Claude モードの台本）・mcp-76・handskey-4。使う所：スイッチの窓の exe（go-winres で埋める）・「Claude 操作スイッチ」のショートカット（devkit-switch.ico）・HandsKey（AppIcon）。通知領域の点は今までどおり（スイッチの色を出すため）


## 2026-12-13 夜 6：スマホで頼みに答える仕組み（pc-96・mcp-76・handskey-2）

- 作った（設計は REMOTE-DESIGN.md の 4 に書き直した）：スイッチの窓に PHONE（つなぐコード・登録の頼み・指紋・UAC で keys\phone.pub）と CLAUDE MODE のボタン。中継は ntfy.sh の 3 つの話題（q・a は暗号、n は通知の短い文）。スマホの許可・スイッチを入れる・Claude モードは署名（毎回 Face ID）が合うものだけ。ALLOW は予定のタスク \claude-hands\PhoneAllow（SYSTEM）が署名を確かめ直して書く
- 窓の時間切れ：スマホを登録しているときは 170 秒。道具（pc-mcp・iphone-mcp）は最大 180 秒待つ（前は 60・90 秒）
- 試験（remote_core_test.go。CI でも回す）：暗号の行き来・署名なし・違う鍵・中身や種類の書き換え・使い回し・古い・先の時刻・番号なし・登録なし・ALLOW の使い回しを全部はじく
- まだ：pc-96 を入れる（pc-setup.bat・UAC）・つなぐ・実機で一通り（ntfy の通知を押して HandsKey が開くか＝`livecontainer://livecontainer-launch?bundle-name=HandsKey.app` を確かめる・カオルの権限で PhoneAllow を起こせるか・道具が 3 分待っても Claude アプリの側で切れないか）


## 2026-12-13 夜 5：承認アプリ HandsKey の最小版（鍵と Face ID）

- REMOTE-DESIGN.md の 4（スマホで頼みに答える）の土台。Swift で作る（カオル「パイソニスタよりスイフトの方が良くない？」）。`HandsKey/`（XcodeGen）と `.github/workflows/handskey.yml`（署名なしの IPA → Releases `handskey-N`）。無料の枠が埋まっているので LiveContainer の中に入れる（最初の 1 回は `livecontainer://install?url=…` で入れた）
- 21:19 実機で確かめた：LiveContainer の中でも **Secure Enclave の P-256 の鍵を作れた**（指紋 04-58-94-77）。署名を押すと **Face ID が動いて（coreauthd の FaceID・Match）署名できた**（4.1 秒）。鍵は `.privateKeyUsage` と `.biometryCurrentSet`：署名のたびに顔が要る・顔を登録し直すと鍵は使えなくなる
- アプリの Logger の行は iPhone のログに出なかった（LiveContainer の中のため？）。確かめは coreauthd・LocalAuthentication の行で取れた。次の版から結果を画面と Documents のファイルにも残す


## 2026-12-13 夜 4：スマホから家の PC を使う形にする（REMOTE-DESIGN.md）

- カオル「スマホで遠隔で同じことをしたい」「PC は動いていて見た目止まっているならずっと動いていてもいい」。決めたこと：Claude 専用の状態で起動・再起動のあとは自動でサインイン・スイッチと許可の窓をスマホにも出す（作り直し）。設計と段階は [REMOTE-DESIGN.md](REMOTE-DESIGN.md)
- 今の PC（読んだだけ）：電源につないでいても 5 分でスリープ・画面 5 分・スリープはモダンスタンバイ（S0）。起こせる部品は USB4・HID のマウスとキーボード。自動起動は claude-hands LIVE・Outlook・Lenovo Vantage・f.lux・OneDrive・Edge・Logi のダウンロード支援など（Claude デスクトップは無し）。記録：16:37〜16:40 Windows Update の再起動（TrustedInstaller）→ 18:23 まで電源が切れていた → 19:41 スタートメニューからスリープ
- 変えた（カオル「おすすめ」「必要なもの以外はいらない・画面は消していたい」）：電源につないでいる間はスリープしない（0）・画面は 1 分で消える（60 秒）・電源モード「最適な電力効率」（overlay 961cc777…）。自動起動は f.lux・Edge・Outlook を「無効」の印（StartupApproved）にした（消していない）。Claude デスクトップ（ストアの版・AUMID Claude_pzs8sxrjxfjjc!Claude）をスタートアップに足した
- 元の値：スリープ AC 300 秒・画面 AC 300 秒。控えのファイルを devkit\setup に置いたら、同じ台本のエラー（この Windows に無い powercfg の口を 2 か所呼んだ）で道具が自動で取り置きへ戻した → 控えはここに書いたもので代える
- 残り：電池の保護モード・Logi（管理者の場所）・段階 2〜5。ふたは `powercfg /qh` で見ると AC・DC とも 0（何もしない）だった（`/q` では隠れて出ない）
- **Claude モード**（カオル「スリープやシャットダウンに代わる Claude のみのモードを作って、スマホで操作できるように」）：`devkit\claude-mode\claude-mode.ps1`。窓のあるアプリを閉じる（CloseMainWindow。保存の確認で閉じないものは止めずに記録だけ）→ 電源モード「最適な電力効率」→ 画面をロック → 画面を消す。残すのは Claude・claude-hands・エクスプローラー・OneDrive など（`C:\Program Files\S…` の下のアプリも閉じない。箱の管理のアプリを守りの決まりで名前に書けないため）。デスクトップとスタートに「Claude モード」のボタン。電源ボタン（電源につないでいるとき）をスリープ → **画面を消す**（4）に変えた
- 21:09 スマホ（この会話）から claude-hands で動かした：Outlook を閉じ、ロック・画面オフまで 11 秒。記録 `claude-mode.log`。最初の版は画面を消す所が SendMessage（全部の窓の返事を待つ）だったので PostMessage に直した。**ロック中も claude-hands の PC のツールは動いた**


## 2026-12-13 夜 3：iPhone のアプリ全部で通信を調べた（46 本）

- カオル「スマホにあるアプリ全部で試して。パスワードにかかわるもの（＝お金にかかわるもの）以外」。お金・パスワード・本人確認・健康の 18 本と道具のアプリ 6 本を外し、46 本を調べた（アプリ名入りの表は PC の `devkit\iphone-mcp\files\app-survey-1213.md`。公開 repo には数だけ）
- やり方：PC の mitmproxy を起動し直し、iPhone の Wi-Fi のプロキシを PC へ → 1 本ずつ 11〜13 秒開いて時刻で区切る → 読めた JSON の GET を 1 本あたり 4 つまで、ログインの鍵を外して PC から 1 回ずつ送り直す
- 結果（本体の情報で数えた。広告の SDK の口は数えない）：
  - A. 鍵なしで本体の情報が取れた（ショートカットの「URL の内容を取得」で使える）：**8 本**
  - B. 読めるが本人のログインの鍵が要る（鍵を外すと 401・403）：**22 本**。アプリを使っているときに ProxyPin の台本で受け取る形なら使える
  - C. 読めない（鍵で守る通信・独自の形）：**7 本**
  - D. ほとんど通信しない（カメラ・コピー機と直接など）：**6 本**
  - 区切りの境目で前のアプリの通信が混ざることがある（ブラウザ・SNS で目立った）
- 後片付け：iPhone の Wi-Fi のプロキシはオフに戻した・PC の mitmdump は止めた。途中でアプリの「ローカルネットワークの許可」が 1 回出たので「許可しない」にした。証明書（mitmproxy・ProxyPin）は入れたまま

## 2026-12-13 夜 2：ショートカットだけで乗換検索（アプリを開かない疑似 API）が動いた

- 問い合わせの形を PC の記録から削った：`navi-transit.yahooapis.jp/v3/naviSearchAuth` に `appid`（アプリに入っている値。公開 repo には書かない）・`fcode`／`tcode`（駅の番号。新宿 22741・栗橋 22030）・`date`（yyyyMMddHHmm）・`type=1`・`output=json`・`userpass=0`・`results=3`・**`detail=full`**（無いと時刻が入らない 5.8 KB、あると 29 KB で `DepartureTimetableDatetime` などが入る）だけで通る（PC から確かめ 2 回）
- iOS 27 の説明文から組むショートカットで「乗換検索テスト」を作った（説明文の送信はカオル）：現在の日付 → 書式 → URL の内容を取得 → テキスト → 正規表現で発・着の時刻 → 通知。中身は画面で確かめた（URL・日付・正規表現とも説明どおり）
- 最初の 1 回だけ「navi-transit.yahooapis.jp に接続することを許可しますか？」が出る（WDA の部品にも警告にも出ない別の窓。安全の許可なのでカオルが押した）
- 結果：通知「発 19:19 → 着 19:49」（PC で同じ時刻に取った答えと同じ）。**6 回続けて 6 回とも成功**（URL の取得〜通知まで、押してから 1 秒ほど）。乗換案内のアプリも ProxyPin も通知の中継も使っていない
- → アプリの通信の形が分かれば、ショートカットの「URL の内容を取得」だけでアプリの出力を受け取れる（ログインの鍵が要らない口に限る）

## 2026-12-13 夜：Windows Update のあと claude-hands がつながらなかった（口の予約）

- 18:44〜 PC の道具は「常駐役が動いていない」、iPhone の道具は「別の iPhone の道具が使っている」、PC の頼みは「署名が確かめられず捨てた」。スイッチの窓は iPhone・PC とも OPERATE なのに食い違った。Claude アプリの起動し直しでは直らなかった
- カオルの OK で Claude デスクトップの機能（フォルダを読むだけ・画面を見るだけ）で調べた：`devkit\pc-agent\agent.log` に 16:36 の停止のあと、18:44〜18:59 に `listen tcp 127.0.0.1:60210: bind: An attempt was made to access a socket in a way forbidden by its access permissions`。カオルが `netsh interface ipv4 show excludedportrange protocol=tcp` を打ち、**60149〜60248 が予約**（60049〜60148 なども）。claude-hands の口 60204（iPhone の札）・60205（トンネル）・60210（常駐役）・60230（箱の中継）が全部その中。Windows Update の再起動で winnat（WSL・Hyper-V の仕組み）が取り直した予約の範囲に入った
- 直した（カオルが管理者のコマンドプロンプトで）：`net stop winnat` → `netsh int ipv4 add excludedportrange protocol=tcp startport=60200 numberofports=40 store=persistent`（OK）→ `net start winnat`（2 行が 1 行につながって 1 回失敗し、打ち直して開始）。19:09 に iPhone の道具が iPhone まで届いた（ロック中と返った＝札の口が開けた）。常駐役はスイッチの OFF → OPERATE で起き直す
- 手順は OPERATIONS 3-1 に書いた。版のずれ（iPhone 0.1.68・PC 0.1.93 で、mcp-75・pc-95 が未入れ）は今回の原因ではない（16 時台まで同じ版で動いていた）

## 2026-12-13 夕：シフトに合わせて掃除機を動かす（調べ始め）

- カオル：今日の仕組みで便利な連携を 1 つ作る → 「シフトに合わせて掃除機を動かす」を選んだ（家のロボット掃除機・eufy Clean のアプリ。毎日正午の設定はあるが、仕事でいない時間に動かしたい。3 直の日は朝 7 時。12 日周期。memory の家電の件と同じ）
- 16:24〜16:25 ProxyPin で読みながら、eufy のアプリで「掃除開始」→ 10 秒後に「ドックへ戻る」を押した（カオルに先に知らせた）。**掃除開始・戻るの命令は HTTP には出なかった**（出たのは記録用の `log-eu.eufylife.com/push_log_es` だけ）。命令は MQTT（常時接続。朝の試しで鍵の都合で読めなかった `*.iot-dns.com` など）で送っている。HTTP の返事の中身もアプリが暗号にしている（`aiot-clean-api-pr.eufylife.com` の data が暗号の文字）
- → 乗り換えのように「同じ問い合わせを送り直す」はできない。代わりに、Home Assistant などで広く使われているオープンソースの **eufy-clean**（eufy のアカウントでログインし、MQTT で開始・停止を送る。Python 版・JS 版あり）を使う道がある。eufy のアカウント（メール・パスワード）をどこに置くか、どこで動かすか（Google Cloud・iPhone）、機種が MQTT 対応かをカオルと決める
- カオルの答え：動かす場所は **Google Cloud**、機種は **RoboVac G30**。G30 は古い型（Tuya の仕組み。朝の試しで読めなかった `*.iotbing.com`・`*.iot-dns.com` は Tuya の常時接続の名前）で、Python 版の eufy-clean（MQTT の新しい型だけ）は使えない見込み。G30 に使えそうなのは、JS 版の eufy-clean（martijnpoppen。古い型の道もある）か、家の中から直接送る道（ローカルの鍵。家の中の機械が要る）。どちらが G30 で動くかを、カオルの eufy のアカウントで試して決める

## 2026-12-13 午後：アプリの通信を読む方法を試した（CAPABILITY-MAP 12・2.6）

- カオル「組み合わせを一番多くできるもので調べたい。世の中の取れるアプリを試していい。だめなら全部消すだけ」。証明書を入れるのは「両方試す（PC の mitmproxy と iPhone の ProxyPin）」で OK をもらった
- PC：`devkit\mitm` に venv で mitmproxy 12.3.1。受け口 8080 は家のネットの中（LocalSubnet）だけ通す壁の決まり「claude-hands mitm 8080」を足した（管理者の窓をカオルが「はい」）。mitmdump を隠れた窓で起動、記録係 `log_flows.py`
- iPhone：ProxyPin を App Store から入れた（まだ使っていない）。Wi-Fi（52159932-5G）の HTTP プロキシを手動で PC の 8080 に。証明書は iphone_files で LiveContainer の Documents に置き、ファイルのアプリから開いてプロファイルを入れた（インストールとパスコード・信頼のスイッチはカオル）
- 結果：7 本中 7 本でアプリ本体の通信の多くが読めた。乗り換えの検索結果が JSON で取れた（細目は CAPABILITY-MAP 2.6）
- 気づき：設定のアプリを開くと、自動ロックの「なし」の画面や「自動ロック」の検索が残っていた（道具が自動ロックを変えた名残。8 章の件で一緒に見る）
- **疑似 API の確かめ（15:24）**：乗り換えの検索の問い合わせを、PC からアプリを通さずに送り直したら、同じ検索結果（約 100KB の JSON・時刻が画面と同じ）が返った。ログインの鍵（Authorization）は付けない。項目 `userpass` は定期券の切り替えで、1 だとログインが要る・0 なら要らない（記録係が「pass」の字で伏せていた → 伏せる名前の決め方は見直す）。アプリの内部の口なので、ふだん使いは規約の判断をカオルがする。送ったのは確かめの 3 回だけ
- **iPhone だけ（ProxyPin 1.4.1）でも読めた（15:30）**：ProxyPin の証明書を入れて信頼（カオル）・HTTPS を読む設定をオン・読み取りを開始（VPN 構成の追加はカオルのパスコード）。乗り換えの検索の JSON（19 KB）が ProxyPin の一覧に出た。PC は要らない。ProxyPin には MCP の口・台本（Scripts）・書き出しもある → 次に、読んだ出力をショートカット・a-Shell へ渡す道を調べる
- **iPhone の中だけで「アプリの出力 → 通知」まで通った（15:36〜15:48）**：ProxyPin の台本（Config → Scripts。URL `navi-transit.yahooapis.jp/v3/naviSearch*`・名前 chands-transit）で、検索結果の JSON から駅名と発着の時刻を取り出し、`fetch` で ntfy.sh の話題（ランダムな名前。PC の記録だけに置く）へ送る → ntfy のアプリ（オープンソース・App Store。入れたときの本人確認はカオル）が iPhone の通知として出した。iPhone のログに `[io.heckel.ntfy] Delivered user visible push notification`（15:48:31）。届いた中身の例：「新宿>大宮(埼玉県)>久喜 DepartureDatetime=16:09 ArrivalDatetime=16:38 …」
  - ProxyPin の台本で使えるもの（アプリの Use Guide で確かめた）：`fetch`・`md5`・`File`（書けるのは ProxyPin の中の Application Support だけ。ほかのアプリからは読めない）・`console.log`
  - 台本の入れ方のつまずき：エディタが括弧と引用符を自動で閉じるので、WDA で打つと閉じが重なる → **台本を 1 行で打ち、最後に ` //` を打って後ろのごみを注釈にする**。中身はエディタのコピーのボタン → iphone_clipboard で確かめる。Flutter の入力欄は、名前の欄に続けて打ちがち → 欄の入力の場所（URL は y=258）を押してから打つ
  - 時刻の項目名は `DepartureDatetime`・`ArrivalDatetime`（Time で終わらない）。最初は別の項目（更新の時刻など）を拾っていた
- **最後の 1 段（通知 → ショートカット → メモ）も通った（15:53〜16:03・カオルはお風呂で不在、メモに追記する試しで進めた）**：
  - iOS 27 のショートカットは「＋」で説明文から組む（AI）。説明文の「送信」は claude-hands の道具が押さない決まりなのでカオルが押した。組み上がった中身は「ntfy からの通知を受け取ったとき（オートメーション：オン・通知：オフ）→ 本文をメモの末尾に追加」。**追加先のメモを AI がカオルの既存のメモにしていた** → 試し用のメモ「chands通知」を作って付け替えた（既存のメモには一度も書いていない）。組ませたら中身を必ず見る
  - ログ：`Enqueuing trigger of type: WFNotificationTrigger` → `WFAppendToNoteAction … error: false`。通知が出てから 0.5〜2 秒でメモに入る
  - **回数**：乗り換えの検索 22 回（ProxyPin の一覧で 22 件）→ ntfy のサーバーには全部届いた → **iPhone に届いた通知は 10 回**（`Received remote notification` が 10）→ その 10 回は全部メモに入った（取りこぼし 0）。抜けたのは ntfy.sh から Apple の通知（APNs）へ送る所。最初の 7 回（14 秒おき）は全部届き、15:59:56 のあとは 16:01:09 の 1 回だけ。2 分あけた 16:03:23 も届かない → ntfy.sh の iOS 向けの中継の制限（短い間に多く送ると止まる）と見ている。iPhone 側（通知 → ショートカット → メモ）での取りこぼしは無い
  - 次：中継を替えて同じ回数で比べる（候補：Bark。オープンソースの通知アプリで、サーバーを自分の所に置くと Apple へ直接送る）
- 記録係の住所は 300 字で切っていた → 4000 字にした（mitmdump は台本を直すと自動で読み直す）
- **今の状態（後で戻すもの）**：iPhone の Wi-Fi のプロキシ＝15:24 にオフへ戻した。証明書＝mitmproxy と ProxyPin CA の 2 つを入れて信頼済み。ProxyPin の VPN＝読み取り中（台本 chands-transit が有効・ntfy を入れて話題を購読）（LocalDevVPN は外れている。DevKitRefresh6 は自分で LocalDevVPN を入れるので困らないはず）。PC の mitmdump＝起動中・壁の決まりあり。試験が終わったら、証明書のプロファイルを消す・読み取りを止める・PC の mitmdump を止める（カオルに確かめてから）

## 2026-12-13 昼：「何と何で何ができるか」を調べた（CAPABILITY-MAP.md）

- カオル：ショートカットの無いアプリの出力を別のアプリに入れたい（中身はいじらない）。画面の録画は信用しない。方法を決め打ちせず、まず何ができるかを調べて。個人の iPhone なので、許可すればオープンソースは基本使ってよい（ダメなのはカード・パスワードの流出）
- 調べた一覧を [CAPABILITY-MAP.md](CAPABILITY-MAP.md) に書いた。大きな見つけもの：iOS 27 の **通知のきっかけ**（アプリの通知の中身を受け取れる）・**選択テキストの取得**・アプリを閉じたとき（27.2 で名前も）、**idevice の新しい版が WebDriverAgent（XCTest）の起動に対応**（iPhone の中から起動できれば PC なしの疑似 API の道）
- 次：実機で、入っているアプリの口を画面を使わずに集める → 1〜4 を試す → idevice で WDA を iPhone の中から起動できるか
- 14:55〜 実機で数えた（CAPABILITY-MAP 2.5）：入れたアプリ 67 本・ショートカットのアクションがあるのは 27 本・結果を返すアクションは AI の「〜に聞く」と Pythonista の Run Script くらい。ショートカットのアクションの一覧は、PC のバックアップの ToolKit の sqlite から取れる（画面を使わない）。pymobiledevice3 は Windows の Python には無く `devkit\pymd3` の venv（オプションは `apps list` だけでユーザーのアプリ・`--user` は無い）
- 自動ロック：14:48 の iphone_status は「08:26 から『なし』にしている」のまま（iPhone がつながっていない間は戻せない）。14:55 にはその表示が消えていた。実機の設定が戻ったかは未確認 → 直す件（OPERATIONS 8 章）

## 2026-12-13 朝：自動更新（DevKitRefresh6）を「残り 3 日で・帰宅して Wi-Fi につながったら」に変えた

- カオル「21:00 に家にいて Wi-Fi のときだけ動くのでは？」「残り 3 日ぐらいになったら、家について Wi-Fi につながったら更新、でないと変」「毎日でいいなら毎日でいい。それなら完全に裏に」
- 変えたこと（Claude が Wi-Fi で iPhone を操作）：
  - 日数の条件 6 → **4**（期限 7 日の残り 3 日以下で更新）
  - きっかけに「**52159932-2.4G・52159932-5G に接続されたとき**」を足した（「または」。家のネットワークは PC の有線の名前 52159932-5G から判断）。実行前に確認オフ・接続が中断したあとに実行オフ
  - 「21:00 に・毎日」は残した（一日中家にいてつながりっぱなしの日の予備）。**通知をオフ**にした（裏で動く）
- **つまずき**：エディタで iphone_do の swipe（duration 0.3）を使うと長押しになり、「このショートカットを停止」のブロックが別の場所へ動いてしまった（2 回）。「取り消す」を灰色になるまで押して元に戻し、流れを画面とログで確かめた。duration 0.01 のはじきなら動かない
- 確かめ：中身の並び（Wi-Fi → ファイル → 日付 → ファイルがあれば日数 → 4 より小さければ停止 → VPN → Refresh All → 日付を保存）を画面で、そのまま動かして 1 日なら「停止」で終わるのをログで見た。更新まで通るのは 12/12 に確かめた形のまま（日数の数字だけ変えた）
- 確かめられなかったこと：PC から iCloud Drive の日付のファイルを 12-10 に書いても、iPhone が 6 分たっても古い中身のままだった（PC の iCloud が 08:21 に起きたばかり）。戻して 12-12 にした。Wi-Fi のきっかけが本当に動くかは、次の帰宅のとき（CHECK-ALL A）
- CHECK-ALL の「12/8 21:00 の自動更新」は、12/12 に記録で済んでいたので外した（12/8 21:00:11 に日付を書き、SideStore も成功）
- **Wi-Fi のきっかけで更新まで通るのを確かめた（08:45〜08:46。カオル「まず動くか確認してから」）**：
  - iPhone のファイルのアプリで `Shortcuts/devkit-refresh-last.txt` を iCloud Drive の一番上へ「移動」（消さずに外す。ファイルが無いときは日数を見ずに更新する作り）
  - USB でつないだまま、コントロールセンターで Wi-Fi をオフ → 5 秒 → オン。08:46:15 に 52159932-5G につながり、その 1 秒後に `Starting shortcut run … DevKitRefresh6 … runSource: trigger … automationType: WFWifiTrigger`
  - VPN → Refresh All → 日付を保存まで通った。SideStore の記録：jkcoxson が 0.3 秒・WDA と LiveContainer の両方 `misagent_install succeeded`・失敗 0
  - 新しい日付は 2026-12-13（次の更新は 12/17 以降の最初の帰宅か 21:00）。前のファイル（中身 2026-12-12）は iCloud Drive の一番上に残っている

## 2026-12-12 夕：SideStore の更新がときどき止まる本当の理由（anisette のサーバーが遅い）→ jkcoxson に替えた

- カオル「またリフレッシュできなくなった」「毎回ケーブルをつないで調べてもらうと動く感じ。また起きそう」→ ケーブルを外し、Wi-Fi だけで調べて直した（道具の読む・撮る・押すは全部 Wi-Fi で動いた）
- SideStore の記録（ConsoleLogs。PC に取ってアカウントの行を除いて読み、読み終わってから取り置きへ）：
  - 失敗した回（12/9 19:10・12/10 03:49・12/12 15:16・15:17）は全部同じ：Refresh を押す →「Authenticating Apple ID with tokens」→ ちょうど 10 秒後に `Authentication failed with token … The request timed out`（相手は new.ani.sidestore.io）→ 更新の本体まで進まない
  - 成功した回も、サーバーが見つかるまで 5 秒かかっていた（12/12 16:05）。ぎりぎり 10 秒に間に合ったかどうかの差
  - **ケーブルとの関係は無い**（「つないで調べると動く」に見えたのは、時間をおいて押し直した回がたまたま間に合っただけ）
- PC から測った（新しくつなぎ直して 12 回）：new.ani.sidestore.io と ani.sidestore.io（同じ 1 台）は、つなぐのは 0.2 秒だが TLS に毎回 6〜9 秒。ほかは mac-ani.jkcoxson.com 0.4 秒・ani3.stikstore.app 0.1 秒・github.com 0.2 秒 → **サーバー側が遅い**（PC の失効確認を切っても同じ）
- カオルの OK で、SideStore の設定 → Anisette Servers を **jkcoxson（mac-ani.jkcoxson.com）** に替えた（Claude が Wi-Fi で操作）。すぐ Refresh All → サーバーが 0.3 秒で見つかり、WDA・LiveContainer とも更新できた（失敗 0）。jkcoxson は SideStore の一覧に入っているもので、iloader・xtool も使う。Apple ID のパスワードは anisette のサーバーを通らない
- 自動更新（DevKitRefresh6・毎日 21:00）は SideStore の同じ設定を使うので、これで直る。失敗しても日付が書かれず次の日にやり直す作りは前のまま
- 手順書：OPERATIONS.md 6 章に、使うサーバーと確かめ方を書いた
- **ショートカット DevKitRefresh6 でも確かめた（16:17〜16:19・ケーブルなし・Wi-Fi だけ）**：
  - そのまま（前の日 12/08・4 日）→ Wi-Fi・ファイル・日数を見て「止める」で終わった（正しい）
  - 前の日を 2026-12-05 にして（PC の iCloud Drive で書き換え → iPhone のファイルのアプリで開いて新しい中身にしてから）→ VPN に接続 → Refresh All（4.5 秒）→ 今日の日付を保存、まで通った。SideStore の記録でも jkcoxson が 0.3 秒で見つかり、WDA・LiveContainer とも更新（失敗 0）。日付は 2026-12-12 になったので、次の自動更新は 12/18 21:00
  - 動いたかは、iPhone のログの BackgroundShortcutRunner の手の行（`is.workflow.actions.*` と `RefreshAllIntent`）で追える

## 2026-12-07 夜：iPhone の自動ロックを、作業の区切り（hands start〜done）の間だけ「なし」にする作りに変えた

- カオル「スマホが勝手に動いて自動ロックを 4 分にしたぞ」「Claude への指示に関係なく動いている部分がある」→「処理をするときに止めて、終わったら戻すようにしたい」
- 記録（devkit\hands\timeline\2026-12-07.jsonl）で確かめた順番：20:41 に 5 分使わなかったので道具が 4 分に戻した → 20:52 に作業の途中でロックがかかって止まった → 20:58 にまた「なし」 → 21:01 が最後の操作 → 21:06 ごろ戻すはずが戻せず → 23:11 にカオルがスイッチを入れ、23:17 にロックが外れていたので道具が設定を開いて 4 分に戻した（これが「勝手に動いた」）。21:06〜23:17 に戻せなかった理由（ロック中かつながらないか）は server.log にあるが、devkit\iphone-mcp はスイッチの置き場所なので Claude の pc_powershell では読めない（守りの決まりどおり）
- 指示と関係なく動く部分（調べた）：画面を動かすのは自動ロックを戻す動き（15 秒ごとの見張り・閉じるとき）と、画面の手の前に挟まる「なし」にする動きだけ。ほかは画面に触らない（WDA を止める・切る・落ちた記録を写す見張り）
- 決めたこと（カオル OK）：iPhone の画面を動かすのは Claude の指示か hands start・done の中だけ。作り：
  - 作業が開いているときだけ、その作業で最初の画面の手の前に「なし」にして、手の結果に一行出す（作業を開かずに動かすときは触らない）
  - hands done（pc-mcp）が連動の口から新しい道具 `iphone_autolock action=restore` を呼んで戻し、DONE の報告に載せる
  - 戻せなかったら勝手には戻さず、iphone_status と LIVE の窓の CHECK に「なしのまま」。次の hands start が最初に戻す
  - 消した：5 分使わなければ戻す・スイッチが切れたら戻す・2 分に 1 回つなぎに行って戻す・閉じるときに戻す
- 直したファイル：tools/iphone-mcp（autolock.go・main.go・link.go・manifest.json）、tools/pc-mcp/hands.go、tools/hands-window/app.go、iphone-mcp.yml（道具の数 15 → 16）
- stage/autolock-task の CI（iphone-mcp build・pc-mcp build）は通った。**PC で確かめること（入れ替えのあと）**：① hands start → iphone_do の 1 手で「なしにした」の一行が出て設定が「なし」になる ② hands done の報告に「4 分に戻した」が出て設定が 4 分 ③ 作業を開かずに iphone_do → 自動ロックに触らない ④ ロック中に done → 「なしのまま」と出て、LIVE の CHECK に出る → 次の start で戻る

## 2026-12-07 昼：PC の遠隔起動と、AI の iPhone の遠隔操作（目的・買うもの・作る前に確かめること）

- カオル「ようはパソコンの遠隔起動と AI のスマホの遠隔操作をしたいのさ」。止まる理由は 2 つ：PC が寝ていると Claude から届かない（12-07 11:22 も届かなかった）、claude-hands の iPhone がロック中だと画面を使えない
- 買うもの（カオルが注文する）：AtomS3U（スイッチサイエンス）・赤外線ユニット U002・Tapo P105・2 口タップ
- 作る形（案。部品が来てから実機のログで確かめて決める）：
  - PC を起こす：AtomS3U を PC の USB に挿し、キーボードとして起こす。指示は U002（スマートリモコンの赤外線・OK Google）と Wi-Fi（スマホのショートカット・Claude）の 2 本
  - iPhone のロック：**パスコードはカオルが入れる（変えない）**。claude-hands の iPhone はカオルが持ち歩く 1 台なので、ロックはカオルが手元で外す（AtomS3U で打ち込む案は要らなくなった。11:38 カオル）。残るのは、外のスマホの回線と家の PC をつなぐ通り道（LocalDevVPN は iPhone の中だけの VPN なので使えない。Tailscale などを入れるなら、iPhone は VPN を 1 つしかオンにできないので 21:00 の DevKitRefresh6 と切り替える作りが要る）
  - PC のロック（Windows Hello）：寝ていた PC を起こすとサインインの画面になる。**ロック中でも、画面を使わない道具（コマンド・iPhone とのつながり）は動くはず**だが、まだ確かめていない。最初に Win+L でロックして pc_status・iphone_status・iPhone の操作が通るかをログで見る。画面を見る・押す道具はロック中は使えない。PIN を Claude は入れない（入れるならカオルが遠くから自分で）
  - モニター・スピーカーは P105、HDMI 切替器の入力は赤外線（PS5・Switch 2 は本体をコントローラーで起こす）
- **順番（11:43 カオル）：まず PC・PS5・Switch 2 の起動と停止。iPhone の遠隔操作はそのあと**
  - PS5：家のネットワークから起こす・休ませる（非公式のツール playactor が PS5 の wake・standby に対応。最初に PSN のサインインが 1 回要る＝カオル。PS5 側は「レストモード中に使用する機能」でネットワークから電源を入れる設定が要る）。起きているか休んでいるかもネットワークで分かる
  - Switch 2：ネットワークから起こす方法は無い。Switch 1 用や多くの他社のコントローラーではスリープ解除できない（任天堂の告知・メーカーの説明書）。→ 本体の電源ボタンを小さなモーター（サーボ）で押す形を案にした（1 回押す＝起こす／寝かせる）。部品の追加が要る
- 16:15 PC のつながりを読んだ（見るだけ）：PC に挿さる USB-C は 1 本（16:23 カオル）。その先のハブ（Revodok 107）が PC から見える唯一の USB ハブ（Genesys の USB3＋USB2）。その中に有線 LAN（ASIX AX88179B・1 Gbps で使用中）・カードリーダー・ロジクールの受信機。Wi-Fi は使っていない。モニター（JAPANNEXT）は USB-C の映像（DisplayPort の形）で出ている。Bluetooth に DualSense・ELECOM の折りたたみキーボード・Skyline-Link がつながっている。iPhone は挿さっていなかった。電源は AC。※台本に Add-Type・New-Object・関数・powercfg があると箱で動き、箱では機器が読めない（アクセス拒否）。Get-PnpDeviceProperty を全部の機器にかけると 120 秒を超える → USB の機器だけにまとめて 1 回で読む
- **16:30 「前はキーボードでも起きなかった」の原因（Windows の記録 11-23〜12-07 で確かめた）**：PC の「止まる」は 2 種類あった
  - 画面が消えて寝る（Kernel-Power 506 Idle Timeout／Screen Off Request）→ 507 Input Mouse／Keyboard で起きる。キーボード・マウスで起きる
  - **シャットダウン**（Kernel-Power 187 SetSuspendState・Winlogon のログオフ → 42「Application API」TargetState=6（シャットダウン）EffectiveState=5（休止）＝高速スタートアップで休止）→ 起きるのは 507 Power Button だけ（Wake Source: Unknown・時刻を時計と合わせ直す）。12-01〜12-06 に 13 回。**キーボードで起きなかったのはこちら**。12-06 19:47 のシャットダウンから 12-07 16:12 まで止まっていたので、11:22 に Claude から届かなかった
  - → 遠くから起こすには、PC を「シャットダウン」でなく「スリープ（画面を消す）」で止めておく必要がある。「パソコン消して」はスリープにする
- **16:38 ロック中の試し（カオルが Win+L）**：LogonUI が動いている（ロック中）状態で、pc_status・pc_powershell（読む台本）は普通に動いた。pc_screenshot は撮れるが、写るのはロック画面の絵だけ（デスクトップは見えない）。iPhone は挿していなかったので未確認（iphone_status はスイッチがオフ）。Security の 4800／4801 はこの台本では読めなかった（管理者が要る見込み）
- **16:42 スリープのキーの試し（代わりの試し）**：PC の中から keybd_event で VK_SLEEP（0x5F）を押して離した（16:42:18。devkit\sleepkey-test.txt）→ **寝なかった**（Kernel-Power 506 が出ない）。スリープ ボタンの設定は AC・DC とも「スリープ」（1）、keepawake は動いていない（awake.flag は 12-05 から on のまま）。プログラムが作った仮のキーは Windows の電源の入口（ACPI Sleep Button・HID-compliant system controller）を通らないため、と見ている → **AtomS3U の本物の HID のスリープ（System Control の Sleep）が効くかは、この試しでは分からない。部品で確かめる**。寝かせる別の道（道具の SC_MONITORPOWER → スタンバイ）は 11-25 に確かめ済み
  - 調べた：プログラムが作った VK_SLEEP は効かない、という同じ報告がほかにもある（ほかの VK_ は効くのに VK_SLEEP だけ何も起きない）。一方、Dell の記事に「外付けキーボードのスリープのホットキーで、ノート PC がモダン スタンバイに入らない（押した直後の通知ですぐ戻る）」例がある → 本物の HID のスリープでも、押した直後に起きてしまう心配がある。**次は本物のキーの道を確かめる（スリープキーのあるキーボードがあれば今、無ければ部品が来て最初に）。ここが決まるまで先の作りに進まない**（16:44 カオル「ダメだったのにそのまま進めるの？」）
- **16:53 画面を消す命令で寝かせる試し**：16:53:50 に SC_MONITORPOWER 2（PC の中から SendMessageTimeout）→ 同じ秒に Kernel-Power 506「SC_MONITORPOWER」（566 の理由は SleepButton）でスタンバイ → 16:54:06 に 507「Input Keyboard」でカオルのキーボードで起きた。**寝かせる道として使える（今の設定で確かめた）**。「消して」は AtomS3U → PC の常駐の仕組み → この命令、で作る。HID のスリープは部品で別に確かめる
- **16:58 Bluetooth のキーボードで起きるか**：16:58:30 に画面を消す命令でスタンバイ → カオルが ELECOM TK-FBP102 だけを押し、数秒後に 16:58:39 507「Input Keyboard」で起きた（ロジクールには触っていない。押す前に勝手には戻っていない＝カオル）。**ELECOM は BLE（BTHLE・GATT の HID）でつながっている** → BLE のキーボードでも寝ている PC を起こせる。AtomS3U（ESP32-S3 は BLE だけ）を Bluetooth のキーボードにする作りも使える。キーボードが何台あっても Windows は同時に受け付ける。iPhone をキーボードにするアプリは iOS が許さないので作れない（11-25）
- **17:08 PS5 を探す試し（PS5 はレストモード・Wi-Fi）**：PC から UDP 9302 に PS5 の探す合図（SRCH・device-discovery-protocol-version:00030010）をブロードキャストで 3 回 → **返事なし**。ARP にいる 3 台へ 1 台ずつ送っても返事なし。PC は有線 100.64.1.x/22（Wi-Fi も同じ網につながっている）。有線のネットの種類は「パブリック」でファイアウォールは有効 → 返事が来ても止められている可能性あり。PS5 の「インターネットに接続したままにする」がオンかは未確認。次：PS5 の IP（設定 → ネットワーク → 接続状態）を聞いて直接送る・PS5 の 2 つの設定を確かめる
- **17:14 PS5 に直接送った → 返事あり**：PS5 の 2 つの設定（常にインターネットに接続・ネットワーク経由で PS5 の電源を入れる）はオンだった（カオルの写真）。PS5 の IP に UDP 9302 で SRCH を直接送ると「HTTP/1.1 620 Server Standby・host-type:PS5」（レストモード中という返事）。ファイアウォールでは止まっていない。ブロードキャストで返事が無かったのは、PC が有線と Wi-Fi の両方で同じ網にいるためと見ている（ARP で PS5 は有線側だけ Reachable）→ 送るときは PS5 の IP に直接。次：起こす・休ませるには PSN のサインイン（カオル）で鍵をもらう必要がある（playactor）。PS5 の IP はルーターで固定しておくと安心
- **17:16 カオルが決めた：今回は PC だけ**（モニター・スピーカー・切替器の入力を含む）。PS5（返事は確かめた・鍵はまだ）と Switch 2（電源ボタンをサーボで押す案）は今回はやらない。買うものは変わらない（AtomS3U・U002・Tapo P105・2 口タップ）
- **17:19 カオルの先の目標**：遠くから起こした PC の Claude が、遠くにある iPhone を動かし、そこから車（買う予定の現行フィット）のシステムに入って、エンジン始動以外の設定を操作する。だめでも車の状態を確かめられるようにしたい。つなぎ目は 3 つ：①PC を起こす（今やっている）②Claude → 遠くの iPhone（VPN 越しに Apple の開発用のつながりが通るか未確認・LocalDevVPN と同時に使えない）③iPhone → 車（ホンダ公式のリモート操作アプリ。車に Honda CONNECT ディスプレーが付いていて Honda Total Care プレミアムに入っていることが前提・できることは車種とグレードで違う。無ければ OBD の差し込み口＋マイコンで状態だけ）。鍵を開けるなどの防犯にかかわる操作は毎回カオルの許可
- **17:25 VPN をどうするか（調べた）**：家のネットは 100.64.1.0/22（出口 100.64.1.1）で、IPv6 の全体の住所もある。PC に VPN のアプリは入っていない
  - 第 1 候補は Tailscale（ルーターを触らない・外に口を開けない・家の回線がどんな形でも通る・Windows と iOS の公式アプリ）。気をつけること：Tailscale の住所も 100.64.0.0/10 なので家のネットと重なる（家の /22 の方が細かいので普通は家のほうへ流れる。困ったら Tailscale を IPv6 だけにする手が公式にある）／iPhone は VPN を 1 つしか使えないので、21:00 の DevKitRefresh6 で LocalDevVPN に切り替えて戻す作りが要る／アカウントを作るのはカオル
  - いちばんの山場：claude-hands の Wi-Fi のつなぎ方は家の Wi-Fi で iPhone を探して（iTunes の Wi-Fi 同期の口）トンネルを張る。VPN 越しにはこの探し方が届かないので、iPhone の Tailscale の住所を直接指してつなげるか、iOS がその口を VPN 側でも受けるかを試す（道具の手直しが要る見込み）
- **17:30 iPhone が Wi-Fi で見つからない（調べ中）**：カオルの iPhone は家の Wi-Fi（100.64.1.25・62078 が開いている）。PC から mDNS で聞くと、iPhone は `_apple-mobdev2._tcp`・`_remotepairing._tcp` を出していた（名前は Skyline-Link。PC の Bluetooth の「Skyline-Link」もこの iPhone）。**なのに Apple のサービス（AppleMobileDeviceProcess・16:12:56 に起動）の一覧は空**（go-ios の list が `{"deviceList":[]}`）→ 道具は「iPhone が見つかりません」。Apple の mDNS は有線（100.64.1.15）と WSL の仮の口（172.31.240.1）で待っている。PC の Wi-Fi は切れていた。Wi-Fi でつながった 12-04 のあと、12-05 に WSL（仮のネットの口）を入れたのが変わった点。次に試す：Apple のサービスを起動し直して一覧に出るか（カオルの許可）→ 出なければ WSL の口を止めて比べる
- **17:29 Wi-Fi の iPhone が見えるようになった（カオルの許可で Apple のサービスを起動し直した）**：AppleMobileDeviceProcess を止める → 親の AppleMobileDeviceLauncher は起こし直さなかった（8 秒待っても無い）→ ランチャーを直接起動は「Access is denied」（WindowsApps の中の exe）→ **スタートの「Appleデバイス」（AppleInc.AppleDevices_nzyj5cx40ttqa!App）を shell:AppsFolder で開くと、ランチャーと AppleMobileDeviceProcess が起動し直し、go-ios の一覧に iPhone が出た** → iphone_status「つなぎ方 Wi-Fi・つながっている」。WSL はそのままでも見えたので、WSL は原因ではなかった。古いサービスは 16:12:56（シャットダウンからの起動の直後）に起動していた＝起動の直後にネットが整う前に始まり、Wi-Fi の iPhone を拾えなくなっていた見込み（未確定。次にシャットダウンから起こしたときに一覧が空かを見る）。**道具の手直しの案（カオルに聞いてから）**：一覧が空で、mDNS で iPhone が見えるときは「Appleデバイス」を開き直す
- 17:30 iPhone に Tailscale を入れた（App Store・前に入手済みの無料アプリで認証なし）。開いて最初の画面まで。サインインと VPN の許可はカオル
- **17:36 Tailscale を PC と iPhone に入れた**：iPhone は App Store → 通知を許可 → VPN 構成を追加（許可・パスコードはカオル）→ Log In はカオル（Gmail のアカウント）→ Connected。PC は winget の Tailscale.Tailscale 1.106.4（公式の msi・ハッシュ確認済み・コード 0）、サインインはカオル（同じアカウント）。`tailscale status` で PC と iPhone の 2 台。Tailscale を入れたあとも claude-hands は Wi-Fi で iPhone を動かせた
- **17:38 Tailscale 越しに iPhone の同期の口（62078）に届いた**（iPhone はまだ家の Wi-Fi）：`tailscale ping` は 5 ms（家の IPv6 で直接）。iPhone の Tailscale の住所で 62078 が開いている＝iOS は VPN 側でも同期の口を受け付ける。次：iPhone の Wi-Fi を切ってモバイル回線だけで同じことを試す
- **17:39 iPhone をモバイル回線だけにした（Wi-Fi オフ・Tailscale オン）**：`tailscale ping` は届く（東京の中継 DERP(tok) で 42〜67 ms → すぐ携帯の IPv6 で直接 41 ms）。**でも同期の口 62078 は Tailscale の IPv4・IPv6 どちらでも 4 回とも届かない** → iOS の同期の口（lockdown の Wi-Fi 同期）は、iPhone が Wi-Fi にいるときしか開かない。今の claude-hands のつなぎ方（同期の口 → CoreDeviceProxy のトンネル）は外では使えない。次に試す：iOS 17 からの別の入口 RemotePairing（`_remotepairing._tcp`。Xcode の無線のつなぎ方）が、Wi-Fi なしでも VPN 側で開くか（Wi-Fi に戻して mDNS で口の番号を取る → Wi-Fi を切って Tailscale 越しにその番号へ）
- **17:41〜17:46 もう 1 つの入口 RemotePairing も試した**：家の Wi-Fi で mDNS の SRV を読むと `_remotepairing._tcp` は 49152、`_apple-mobdev2._tcp` は 32498（32498 は開いていない。同期の口は 62078）。Wi-Fi のときは 49152・62078 とも家の住所・Tailscale の住所の両方で開いている → **Claude がコントロールセンターから Wi-Fi を切ると（17:45）、Tailscale は届く（携帯の IPv6 で直接 41 ms）のに 49152・62078 とも 3 回とも届かない**。iOS は Wi-Fi にいないとき、開発用の入口をどちらも閉じる
  - 同じときに分かったこと：**iPhone が Wi-Fi を離れて戻ると、Apple のサービス（AppleMobileDeviceProcess）の一覧が空のまま戻らない**（17:42。iPhone は Wi-Fi で 62078 が開いているのに一覧が空 →「iPhone がロックされています」と出た。カオルはロックを外していた）。「Appleデバイス」を開き直すと一覧に出た（17:44）。16:12 のときも同じ原因の見込み → 道具の手直しの案：一覧が空で 62078 に届くときは「Appleデバイス」を開き直す（カオルに聞いてから）
  - 次の案（カオルと決める）：A）外でも iPhone をどこかの Wi-Fi（車の Wi-Fi・ポケット Wi-Fi など）につなげば入口が開くか試す（家以外の Wi-Fi で Tailscale の住所へ届くか）。B）iPhone の中で動く WDA を Tailscale の口でだけ待たせて、開発用の入口を使わずに操作する（安全の作りを先に決める。今は家の Wi-Fi から届かないようトンネルの口だけで待たせている）
- **17:55 WDA を Tailscale の口だけで待たせた（試しの道具 probe-71・ブランチ stage/wda-tailscale・カオルの許可）**：`probe.exe -conn network -shots 0 -wda -wdaip <iPhone の Tailscale の住所> -keep` → WDA は USE_IP にした Tailscale の住所の 8100 番で 3.1 秒で答えた（PC から Tailscale 越しに直接。トンネルを通さない）。そのあと testmanagerd のつながりを切ると、go-ios が自分から「Killing test runner」を送って WDA を止めた（その後は 8100 が拒否）＝これは go-ios の止め方で、Wi-Fi が急に切れたときに WDA が残るかはまだ分からない → probe に -hold（切らずに見張る）を足して試す
  - Wi-Fi が戻るたびに Apple のサービスが iPhone を見失う件は 17:51 にもう一度起きた（「Appleデバイス」を開き直して直った）
- **17:59 Wi-Fi が急に切れても WDA が残るか（probe-72 `-hold 150 -keep`）→ 残らない**：WDA は Tailscale の住所で 35 秒まで 200 → カオルが Wi-Fi を切る → 39.9 秒に testmanagerd が「lost connection」→ そのあとも 50 秒（約 10〜15 秒）までは Tailscale 越しに 200 → **57 秒から 8100 が拒否（WDA が iOS に止められた）**。Tailscale の道は生きたまま（拒否＝届いているが待つ人がいない）。iOS は操作をはじめたつながり（testmanagerd）が切れると、十数秒でテストの係（WDA）を終わらせる。開発の入口は Wi-Fi のときしか開かないので、**モバイル回線だけで iPhone の画面を動かす道（開発用の仕組みを使う形）はここで行き止まり**
  - 残る道（カオルと決める）：自分専用の安全な Wi-Fi（ポケット Wi-Fi・車内 Wi-Fi）に iPhone をつなぐ／画面を動かさずに頼む形（ホンダのアプリのショートカット〈Siri〉の動作を、外から合図で動かす）
- **18:05 WDA がいなくなる理由を調べ始めた（カオル）**：iPhone の「落ちた記録」に WebDriverAgentRunner は無い（0 件）＝落ちたのではなく、終わらされた。前の記録（11-27）では、USB のときに道具（PC 側）が落ちても WDA は 8100 で答え続けていた。今日との違いは、今日はトンネル（CoreDeviceProxy）ごと Wi-Fi で消えたこと → 見込み：iOS は「PC との開発のつながり（トンネル）」が消えると、その上で起こしたテストの係を終わらせる。確かめ方：iPhone を USB にもつなぎ（ログを USB で取り続ける）、Wi-Fi のトンネルで WDA を起こして ①PC 側の probe だけ止める ②Wi-Fi を切る、のそれぞれで WDA が残るかと testmanagerd のログを見る
- **18:06〜18:08 WDA がいなくなる理由をログで突き止めた（iPhone を USB にもつなぎ、`ios.exe syslog` を USB で取り続けた。devkit\downloads\probe\syslog-usb.txt 13.6 MB）**：probe-72 で Wi-Fi のトンネルから WDA を起こし（Tailscale の口）、40 秒後に probe だけ終わらせた（止める合図なし）→ WDA は 18:07:25 まで Tailscale 越しに 200 → 18:07:26 に iPhone の testmanagerd が「XCTDHarnessSession's DTXSocketTransport for socket 5 disconnected」「Closing harness session」「**Control session closed, will disconnect from matching testing client**」「Tearing down XCTestSession pid（WDA）」「Disabling Automation Mode」→ 同じ秒に runningboardd が WDA を生かしていた「assertion」を外し、「Set jetsam priority to 0」「**Suspending task**」「**Shutdown sockets**」→ 8100 に届かなくなった（落ちた記録は残らない）
  - わかったこと：WDA を動かし続けているのは iOS の testmanagerd の「テストの集まり（セッション）」。PC（ホスト）からの操作のつながり（control session）が切れると、testmanagerd は集まりを閉じて、WDA を眠らせ（サスペンド）、窓口を閉じる。PC が切れてから気づくまで約 28 秒（TCP が切れたと分かるまで）。タップなどの操作もこの集まり（Automation Mode）を通るので、WDA だけ生かしても画面は動かせない
  - 次に試す見込みのある道：開発のトンネル（lockdown 62078 → CoreDeviceProxy）を、家の Wi-Fi の住所ではなく **iPhone の Tailscale の住所**に張る（Wi-Fi のときは Tailscale の住所でも 62078 が開いていた）。Tailscale は回線が Wi-Fi からモバイルに替わっても同じ住所のまま続くので、張ったあとに Wi-Fi を切っても、つながりと集まりが残るかを見る。Apple のサービス（usbmux）は Wi-Fi の住所につなぐので、lockdown に直接つなぐ作り（pymobiledevice3 の TCP の lockdown など）で試す
- **18:15〜18:17 開発のつながりを Tailscale の住所で張る試し（probe-73 `-viaip`。usbmux の前に中継を置き、Wi-Fi の端末への Connect を決めた住所へ直接つなぐ）**：
  - 家の Wi-Fi の住所へ直接（`-viaip <家の住所>`）→ lockdown・CoreDeviceProxy のトンネル・画面まで **0.5 秒で通った**（中継の作りは正しい。iPhone のログでも lockdownd が en0 で受けて CoreDeviceProxy を起こした）
  - **iPhone の Tailscale の住所へ直接 → 62078 の TCP はつながるが、最初の頼み（StartSession）の直後に iPhone 側が切る（EOF・強制切断）**。2 回とも同じ。lockdownd は何もログを出さない。同じ道具・同じ鍵で、違いは iPhone に入ってくる口（Wi-Fi＝en0 か Tailscale＝utun か）だけ → iOS の開発の入口は、Wi-Fi（か USB）の口から来たつながりしか受け付けない（VPN の口から来たものは黙って切る）と見ている
  - **結論**：開発の仕組み（lockdown → トンネル → testmanagerd → WDA）は、PC から iPhone の Wi-Fi の口へ直接届くときだけ使える。Tailscale を iPhone に入れて上からつなぐ形では、家でも外でも使えない。外で使うには、iPhone から見て「ふつうの Wi-Fi」で、その Wi-Fi 自体が家とつながっている形（持ち歩くルーターが VPN を受け持ち、家のネットとつなぐ。iPhone には Tailscale も要らない）が要る。これは機械が無いのでまだ試せない
  - 後片付け：ios.exe syslog と probe を止めた。WDA は Tailscale の口で答えていない（閉じている）。ログ syslog-usb.txt・syslog-usb2.txt は devkit\downloads\probe（試しが済んだら片付ける）
- 18:31 カオル：持ち歩き用のルーターの案はいったんやめ（重視していない）。外の iPhone を動かす件はここで止めておく
- **18:35 同じことをしている人を調べた**：Mac の Xcode の無線デバッグを Tailscale 越しに使う道具がいくつもある（RoamRun・xbridge・Nuticast）。どれも iPhone の **RemotePairing（49152 の入口）** の通信を Tailscale で中継する形で、**iPhone が別の Wi-Fi にいれば動くが、モバイル回線では動かない**と書いている。Tailscale 越しに pymobiledevice3 でタップ・スワイプまでする道具（exrector/ios-remote-control。Mac で試しただけ）もある。→ 今日の「Tailscale の上からは使えない」は lockdown（62078）の入口で確かめたことで、RemotePairing の入口ではまだ試していない（直す）。モバイル回線では入口が閉じるのは、ほかの人の結果とも同じ
- **18:40 カオル「iPhone を区切ると、外で PC を動かせても意味がない」**：回線は 1 つ（iPhone のモバイル回線）のまま、2 つ目の回線は持たない前提。調べ直した：StikJIT（iPhone の中だけで開発の入口を使う道具）の作者も「lockdown は使える口がモバイル回線だけのときは、つながりを断る」と書いている（iPhone の中からつないでも同じ）→ モバイル回線だけで iPhone の画面を動かす道は、iOS の決まりで無い。目的（車の状態を見る・設定する）に直接届く道を探す：①ホンダのサービスが PC（Web）から使えるか（Honda リモート操作のページに「利用できるツール：スマホ・パソコン・クルマ」とあるが、PC で何ができるかは書かれていない）②iPhone のショートカットを外から動かす（公式の仕組み・モバイル回線でも動く。ホンダのアプリが動作を出しているかは未確認）。どちらも、買うフィットに Honda CONNECT が付いているかが先
- **18:41〜18:47 RemotePairing の入口なら Tailscale 越しに通り、張ったつながりはモバイル回線に替わっても続いた（大きな前進）**：
  - pymobiledevice3 11.69.1（devkit\pymd3）の `lockdown remotepairing --pair` で、USB の lockdown を使って RemotePairing の鍵を作った（iPhone の確認なし。`%USERPROFILE%\.pymobiledevice3\remote_….plist`。カオルの了承）
  - devkit\pymd3-tests\rp_test.py：RemotePairing（49152）に家の住所でも **Tailscale の住所でも照合（pair-verify）とトンネルまで通った**（lockdown 62078 は Tailscale からだと切られた。入口によって違う）
  - devkit\pymd3-tests\rp_hold.py：`UserspaceRsdTunnel(remotepairing_address=(Tailscale の住所, 49152))` で張り、5 秒ごとに DVT で画面（約 227 KB）→ **カオルが Wi-Fi を切っても（Tailscale の道が携帯の IPv6 に替わり、家の住所には届かない状態）画面を撮り続けた**（切り替わりのとき 1 回 10 秒あいただけ）
  - ただし **モバイル回線のときに新しくつなぐのは拒否**（ConnectionRefused）。家の Wi-Fi にいるうちに張っておけば、外に出ても続く。切れたら Wi-Fi に戻るまで張り直せない
  - 次に確かめること：この道で WDA（testmanagerd の集まり）を起こして、外でも画面を押せるか／iPhone をロックしたとき・長い時間でも切れないか
- **18:54〜19:16 RemotePairing のトンネルの上で WDA を起こし、モバイル回線でも 15 分動いた**：
  - pymobiledevice3 の `XCUITestService(rsd).run(TestConfig.create_for(rsd, runner_bundle_id=WDA))` で起こすと XCTest のエラー 104（テストの本体が見つからない）。SideStore で入れた WDA は本体がアプリの一番上（`App.app/WebDriverAgentRunner`、.xctest なし）にあるので、環境の `XCTestBundlePath` と構成の `testBundleURL` をそこに向けて直すと起きた（5 秒）。WDA の `USE_IP` をトンネルの iPhone 側の住所にして、トンネルの口だけで待たせた。WDA への HTTP は `rsd.create_service_connection(8100)` で送る（pymobiledevice3 の WdaServiceClient は RSD でも usbmux を使うので使えない）
  - 19:02 カオルが Wi-Fi を切った（`tailscale ping` が携帯の IPv6 に替わり、家の住所の 62078 は届かない）→ 19:03:20 WDA からホームボタンを押した返事は 200。10 秒ごとの見張り（WDA の status・XCTest で画面の大きさ・testmanagerd）は 19:16:57 に台本が終わるまで全部 200（モバイル回線で約 15 分）
  - 画面でホームに戻ったかは確かめていない（台本に画面を撮る仕組みがなく、モバイル回線では新しいつながりを張れないので別の道からも撮れない）
  - 見つかった不具合：長い待ち（Start-Sleep 240）の pc_powershell を途中で止めると、そのあと約 15 分、pc_powershell が 140 秒で時間切れになり続けた（pc_status・pc_files は動いた。19:22 に戻った）
- **19:17 カオルの判断でここでやめた**：外から使うには家の Wi-Fi でつながりを張ってから出る必要があり、切れたら外から張り直せない。車につながるかも分からないので、メリットが無い。**残すのは今までどおりの家の Wi-Fi での操作だけ**
  - 片付け（19:23〜19:25。カオルの了承）：PC の試しの台本と記録（devkit\pymd3-tests）・試し用の道具（devkit\downloads\probe）・RemotePairing の合鍵（.pymobiledevice3 の remote_….plist）を取り置きへ。PC の Tailscale はログアウトしてアンインストール（%LOCALAPPDATA%\Tailscale と入れたときの記録も取り置きへ。C:\ProgramData\Tailscale は管理者だけの場所で、道具からは動かせなかった）
  - このセッションからは GitHub のブランチ・リリース・タグを消せない（403）→ Claude が PC のブラウザにページを開き、カオルが消した（19:26〜19:29。ブランチ `stage/wda-tailscale`・リリースとタグ probe-71〜73。ls-remote で残りなしを確かめた）。C:\ProgramData\Tailscale も管理者の窓からカオルがごみ箱へ（消えたのを確かめた）。iPhone の Tailscale のアプリはカオルが消す
  - 分かったことで残す価値があるもの：PC の起こし方・寝かせ方（上）、Wi-Fi に入り直したあと Apple のサービスが iPhone を見失ったら Appleデバイス のアプリを開き直す、ロック中でも道具は止まらない
- 作る前に確かめること：PC がロック中でも claude-hands が動くか（上）・VPN 越しに iPhone につながるか・Claude が作業している間 PC が寝ないか・外から家の中へ入る安全な通り道

## 2026-12-06 昼：OneDrive の鍵（rclone の設定）を「無くなった」と取り違えた → 手順書に本当の場所を書いた

- 家のスマートリモコン（RS-WFIREX4）の記録を OneDrive に移すとき、`rclone` が「Config file … not found」と言い、`%APPDATA%\rclone` が空に見えた。Claude は「鍵が無くなった・サインインし直しが要る」とカオルに言ってしまった（**間違い**）
- 本当は：rclone の設定は最初から Claude のアプリ（ストア版）の振り分け先 `AppData\Local\Packages\Claude_pzs8sxrjxfjjc\LocalCache\Roaming\rclone\rclone.conf` にあった。今朝から PC の道具が振り分けの外で動くので見えないだけ。同じ日の別のセッション（操作研究）でも同じ取り違えをして、そちらで原因を突き止めていた（stage/research-1 の OPERATIONS 7-0）が、main の 3-5d には書いていなかったので、また間違えた
- 直したこと：OPERATIONS 3-5d に本当の場所と「必ず `--config` を付ける・サインインし直さない」を書いた。ASK-DESIGN の鍵の表も直した。`--config` を付けて copy・check（0 differences）が通るのを確かめた
- **まだ確かめていないこと（カオルと決める）**：
  - pc-88 の「14 日たった devkit\downloads を OneDrive へ」（capacity.go の rcloneHasOneDrive）は `%APPDATA%\rclone\rclone.conf` を見ているので、今は OneDrive に送れず取り置きに回っているはず
  - box-closed.ps1 で箱から見えなくしたのは `%APPDATA%` の方。振り分け先（LocalCache\Roaming）の鍵が箱から見えないかは確かめていない

## 2026-12-05 夜：md 類を整理した（新しいセッションが迷わないように）

- カオル「md 類を整理して。新しいセッションがちゃんと理解できるように」
- **OPERATIONS.md の頭に「md の地図」**：どの md が何で、いつ読むか。設計の md より PC.md・MCP.md が正。古い道具の名前（pc_disk・iphone_tap など）は今の pc_check・pc_do・iphone_do の中の手
- **LOG.md を月で分けた**：12 月からをここ（50 KB）、11-24〜11-30 を [log/2026-11.md](log/2026-11.md)（288 KB）に。ほかの md の「LOG.md の 11-xx」は log/2026-11.md に直した。stage/research-1 を main に入れるときの合わせ方は OPERATIONS 8 章の 20
- **設計の md の頭に「今の状態」**：ASK-DESIGN・LINK-DESIGN は「まだ作っていない」と書いてあったが、11-27〜29 に全部作っていた → 直した。RESEARCH-DESIGN は新しい版が stage/research-1 にあること、IPHONE-API-DESIGN はどこまで作ったか
- **CHECK-ALL.md**：済んだものを外し、日にちの決まった確かめ 2 つ（12/6 朝の容量の点検が新しい OneDrive の名前で動いたか・12/8 21:00 のロック中の自動更新）を足した
- **PC.md・MCP.md**：11-29 にまとめる前の道具の名前（pc_disk・pc_ui_do・pc_keys・pc_open・iphone_tap など）が「よく使う流れ」などに残っていた → 今の名前に。スイッチが足りないときに「.bat を押して」と頼む書き方を、why 付きで窓を出す（11-30 カオル）に直した
- OPERATIONS.md の 1-1 に devkit\sim・WSL・OneDrive の行を足し、もう無い「OneDrive\デスクトップ」の行を外した。README.md のフォルダの表を今に（switch-window・hands-window・research・sim）
- CLAUDE.md は変えていない（「最初にやること」の 1・2 のままで、地図は OPERATIONS.md の頭にある）

## 2026-12-05 夜：手順書（OPERATIONS.md）を今の形に詰めた

- カオル「CLAUDE.md は読み取れる量か？大丈夫なら手順書を適切に調整して」→ 測った：CLAUDE.md 3 KB（問題なし）。新しいセッションが全部読む OPERATIONS.md が 59 KB で、使わなくなった手順と済んだ作業の一覧が 3 割ほどあった
- 変えたこと（今の手順は消していない）：
  - 古いやり方（go.bat・plan.json・go.bat で DevKit を入れる。旧 3-2〜3-5）を [GOBAT.md](GOBAT.md) に移した。今は iphone_ の道具と `iphone_lc_install`
  - 8 章「未検証・これから」を「残りの作業」にして、済んだもの（1〜13 など）を外した。番号は CHECK-ALL.md から指しているので残りはそのまま。今日の残り（23 CI の順番・24 CoatPulse・25 のぞく窓）を足し、20 操作研究は stage/research-1 で作業していることを書いた
  - 1-1 の表から、もう無いもの（Docker・アンインストールした開発の道具・古い Outlook のデータ・古い .bat・デスクトップの鍵の写し）を外した（経過は 2026-11-25）
  - 全体の形の図・3-1（つながりは pc_status・iphone_status で見る）・3-6（消すのは pc_trash）・2 章の 4〜5（iphone_lc_install・iPhone の道具）を今に合わせた
  - 3-5b・3-5c・3-5d の番号は記録や引継ぎから指しているので変えていない
- 59 KB → 44 KB

## 2026-12-05 夜：OneDrive の一番上を「バックアップ」と「移したデータ」の 2 つに分けた

- カオル「一番上をバックアップと移したデータの 2 つにして、そこから枝分かれにしてほしい（見にくい）」→ 形をカオルが選んだ
- 今の一番上：`1_バックアップ（PC の控え）`（中に `PC-Backup`）・`2_移したデータ（本体はクラウドだけ）`（`01_仕事`〜`05_電子書籍`・`Videos`・`ドキュメント`・`claude-hands`）。Microsoft のアプリが使う場所（個人用 Vault・アプリ・Attachments・Microsoft File Share・Microsoft Copilot Chat ファイル）は動かさずに一番上に残した
- やり方：PC-Backup は **PC の OneDrive のフォルダの中で** `1_…` を作って移した（同期のフォルダの中の移動なので、上げ直しにならない）。ほかは PC に出ていないので rclone の `moveto` でクラウドの中だけで移した（どれも終わりのコード 0）。空になった `PC-移したデータ` は `rclone rmdir`
- 毎時の写しの台本 `devkit\backup\copy-onedrive.ps1` の `$dst` を `OneDrive\1_バックアップ（PC の控え）\PC-Backup` に変えた。すぐ 1 回動かして確かめた：結果 0・新しく写したのは 2 件だけ（上げ直しにならない）・一番上に PC-Backup が作り直されない。クラウドの `1_バックアップ（PC の控え）` は 2676 件・134 MB
- 見る入口：PC の OneDrive のフォルダの一番上に「OneDrive 移したデータを開く.url」（`2_移したデータ…` が直接開く。最初はデスクトップにマイファイルを開くものを置いたが、カオルの頼みで場所と開く先を変えた。前のものは取り置きへ）。前に間違えて OneDrive の一番上にできていた .url は取り置きへ
- 道具：容量の点検の行き先（`onedrive:2_移したデータ（本体はクラウドだけ）/claude-hands/downloads-auto/<年-月>/`）と PC-Backup の大きさを測る場所を新しい名前に直した（pc-90。19:42 にカオルが入れ替え、常駐役・拡張機能とも 0.1.90+cfd8bb9 で動くのを確かめた。容量の点検は 20 時間おきなので、新しい行き先で動くのは次の点検（12/6 朝 4 時半ごろ）から。入れ替え用に落とした pc-90 は取り置きへ）。devkit\installers\README.txt の行き先も直した

## 2026-12-05 夜：入れ替え（pc-88・mcp-68）の確認と、Ubuntu を詰めて C に戻した

- カオルが pc-setup.bat と .mcpb 2 つを入れた。PC の道具 0.1.88+bae5773・iPhone の道具 0.1.68+7076b5f で動くのを確かめた
- 箱の中から rclone の鍵（%APPDATA%\rclone\rclone.conf）・Modal（.modal.toml）・Kaggle（.kaggle）が **見えない**（UnauthorizedAccess）のを pc_try で確かめた
- iPhone：覚えた関数（設定のファイルの `iOSの版()`・`自動ロック()`）を台本から呼べた（ファイル名.関数 ではなく **関数の名前だけで呼ぶ**。`設定.iOSの版()` は ReferenceError）。ホーム画面の左右のなぞりも通った。18 手 20 秒（設定の画面を開く待ち 3.5 秒・なぞり 2 回で 4.5 秒）
- シミュレーター：17 Pro の端末 `main` を消した（カオル了承）。overlay の作業フォルダ（root の持ち物）が残ったので `wsl -u root rm -rf --one-file-system …/a64prefix-main.workdir` で消した。端末は `iphone16e` だけ
- Ubuntu を詰めた：fstrim（39.5 GiB）→ wsl --shutdown → diskpart（`attach vdisk readonly`・`compact vdisk`。ALLOW と Windows の確認はカオル）。**ext4.vhdx 55.7 GB → 38.3 GB、C の空き 289 → 305 GB**（今日の始め 273 GB から +32 GB）
- 入れ替え用に落とした pc-88・mcp-68 は、GitHub から取り直せるので取り置きへ

## 2026-12-05 夕：容量の整理（OneDrive へ移す・rclone）と、シミュレーターを iPhone 16e に

- カオル「インストールしたもの以外は OneDrive へ。よく使うものは PC、たまに使うものは OneDrive、終わったものは消す。OneDrive は 1 TB あるので使う」→ ASK-DESIGN の容量の決まりに「置き場所の決め方」を足した。OneDrive のいちばん上は **PC-Backup（控え）と PC-移したデータ（移したもの・本体はクラウドだけ）** の 2 つに大別（カオルの頼み）
- **rclone v1.76.0**（winget）を入れて OneDrive につないだ（サインインはカオル）。この OneDrive には隠れた領域（driveId が b! で始まる）が 4 つあり、rclone が最初にそれを選んで「ObjectHandle is Invalid」で失敗 → Graph の /me/drive で本体の id を確かめて drive_id を設定し直して直った（OPERATIONS 3-5d）
- 移したもの（`PC-移したデータ/claude-hands/`、9.7 GB）：datasets（sf2-rec 7.5 GB・modal の ds.zip と重み・eyebench・hands-train・kaggle-out・hands-kernel）・installers（devkit\installers 全部・Sandboxie）。modal の `ds.zip.part-*`（ds.zip を小分けにしただけの重複 1.6 GB）は送らなかった。rclone check で差 0 を確かめてから PC の元を消した（カオル了承）。古い版の道具の取り込み（fix-83・link-1/2・tools30・mcp-26/27）と空のログは取り置きへ。Xcode_27.2.xip（2 GB・取り直せる）は消した
- Ubuntu の中：SDK の二重の控え（~/.cache/xtool の darwin…xtoolsdk 5.1 GB）・xtool を作った作業くず（~/.cache/omarchy-apple-dev 2.5 GB）・**iOS の元イメージ（runtimes/…/bundle の .dmg 7.8 GB。外しても起動できるのを確かめてから）** を消した。55 GB → 42 GB。fstrim で 28.9 GiB を返した
- **C の空き 273 GB → 289 GB**（Ubuntu を詰める compact vdisk はまだ。管理者の確認が要るのでカオルが PC の前にいるとき）
- 取れる iOS のシミュレーター用は 27.2（24B8117）まで。**27.2.1 は無い**（次は 27.3 ベータ）。カオルの実機（iPhone 16e・27.2.1）に合わせ、端末 `iphone16e`（iPhone 16e・27.2）を作った
- **起動がりんごマークで止まった件**：16e も、昼に起動できた 17 Pro も、りんごマークのまま 20 分以上。中の部品（appstored・assetsd・homed など 15 個前後）が CPU を使い続けるのに、端末の記録は増えない（空回り）。CPU を 8 → 14 本・機能を軽く（下）しても同じ。**起動を速くする控え（~/.cache/x86sim/jc-24B8117・4.5 GB）をよけたら 2 分でホーム画面** → 控えが壊れていた（昼の起動を何度も途中で止め直した・見張りの再起動が重なったときに書きかけが残ったと見ている）。控えは消し、起動のたびに作り直される。また壊れたら同じく消す
- **前もっての変換（AOT）**：`x86sim aot update` が「nothing to pre-translate yet」になるのは、`aot` が既定で `~/.cache/x86sim/jitcache` を見ていて、起動が控えを書く `jc-24B8117` を見ていなかったため（学習 0）。`aot --jc ~/.cache/x86sim/jc-24B8117 --device device-a64-iphone16e update` で 93 の記録から 1.7 GB の像ができた。**ところが像ができたあとの起動は、りんごマークのあと真っ黒で止まった**（入力の口 simhid.sock もできない）。AOT を切って（`~/.local/share/x86sim/x86sim.env` に `X86SIM_A64_AOT=0`・`X86SIM_AOT_AUTOUPDATE=0`・`X86SIM_NO_AUTO_AOT=1`）控えを空にし、3 回続けて起動：**1 回目 244 秒（控えを作る）・2 回目 35 秒・3 回目 35 秒**。この版（0.11.0）は AOT を使わない。起動の途中で止める（stop）と控えが壊れることがあるので、起動中は止めない
- `x86sim wait home` はホーム画面が出ても返らないことがあった → 画面撮り（`X86SIM_DEVICE=device-a64-<名前> x86sim screenshot`）の大きさで見る（りんごマークは約 22 KB、ホーム画面は数百 KB〜）
- 端末の機能（カオル了承）：preset lean に加え、ウォレット・地図・写真・ヘルス・位置を切った。残すのはキーボード・ファイル・試験（xctest）・Web Inspector。`x86sim.AppImage aot --device device-a64-<名前> features set <名前> on|off`（次の起動から）。"wallet" という文字が PC の道具のお金の守りに反応して ALLOW が要った
- .wslconfig：processors=14（18 本のうち。固まったのは CPU のせいではなかった）
- 道具：**pc-88**（14 日たった devkit\downloads は OneDrive の `PC-移したデータ/claude-hands/downloads-auto/<年-月>/` へ copy → check → 消す。だめなら取り置き。box-closed.ps1 に rclone・Modal・Kaggle の鍵）と **mcp-68**（台本のなぞり幅・覚えた関数の一覧・wdaSettings）を devkit\downloads に落とした。入れ替え（pc-setup.bat・.mcpb 2 つ）はカオル

## 2026-12-05 昼：xtool＋シミュレーター（x86sim）を PC の WSL に入れて、iPhone の画面が出た

- カオル「PC でやった方が効率がいい」→ PC の WSL に入れることに決めた（Modal・GCE・AWS・Codespaces などは比べたうえで見送り）
- WSL の設定（%USERPROFILE%\.wslconfig）：memory=10GB・processors=8・swap=4GB・defaultVhdSize=80GB（容量の上限）・autoMemoryReclaim=dropCache。**sparseVhd（消した分を Windows に戻す）は WSL 2.6.3 では「データが壊れるおそれがあるので無効」と出て使えない**（--allow-unsafe でしか入らない。入れない）。消した分を戻すのは、作業の終わりに fstrim → wsl --shutdown → diskpart の compact vdisk（管理者・PC の許可の窓）で手でやる
- Ubuntu-24.04 を `wsl --install -d Ubuntu-24.04 --no-launch`。利用者 iwata（パスワードなし・sudo なし。root の作業は `wsl -u root`）。/etc/wsl.conf に [user] default=iwata（反映は --terminate のあと）
- 中で確かめたこと：カーネル 6.6.87.2・systemd・利用者の名前空間の中で overlayfs が使える（root 不要の userns モード）・/dev/fuse・/dev/dxg あり。Vulkan の GPU は見えず CPU で描く（lavapipe）
- x86sim v0.11.0 の AppImage（sha256 OK）→ ~/x86sim。データは ~/.local/share/x86sim、キャッシュは ~/.cache/x86sim。コマンドは `x86sim.AppImage x86sim <cmd>`（check・runtime list/fetch・device create・start/stop・install・launch・tap・screenshot など。全部は devkit\sim\x86sim-help.txt）。`serve --bg` で 127.0.0.1:7380 に操作画面（Windows の Chrome から見られる。トークン付きの URL は記録しない）
- iOS 27.2（24B8117・8.3 GB）は `runtime fetch` で 2 分 10 秒で取れ、広げて約 14 分。ピークで Ubuntu の中 40 GB、広げ終わって 33 GB
- **x86sim の `account login` は不具合で必ず失敗する**（作業用フォルダ x86sim-account-<pid>-<秒> を同じ秒に 2 回 mkdir して EEXIST。ダミーの名前でも再現・strace で確認。パスワードの問題ではない）。代わりに、カオルの Chrome で developer.apple.com にサインイン → 開発者の規約（無料）に同意（カオルが押した）→ download/applications の「Xcode 27.2」の .xip（約 2 GB）。download/all は規約の同意後もお問い合わせのページに飛ばされる。`account verify-xip` で Apple の署名・中身 OK
- xtool の作成で 2 回失敗：(1) lzma.h が無い → liblzma-dev (2) Ubuntu 24.04 の libimobiledevice 1.3.0 が古い（idevice_events_subscribe が無い）→ libplist 2.8.1・libimobiledevice-glue 1.3.3・libusbmuxd 2.1.1・libtatsu 1.1.1・libimobiledevice 1.4.0 を公式の tar から /usr/local に作って入れ、apt の -dev を外した
- **PC が固まった件**：`wsl.exe` の呼び出しが返らなくなり、PC の道具の PowerShell（開きっぱなし）が詰まって、画面撮りも含めて全部止まった。カオルに Win+R で `wsl --shutdown` を頼んで戻った。それからは Ubuntu の呼び出しを Start-Process ＋ 時間切れ（WaitForExit）にして、出力は devkit\sim の txt に書かせて読む。また、wsl.exe の呼び出しが終わると Ubuntu ごと止まることがあり、`--bg` で裏に回した作業も一緒に止まった → 長い作業は隠した wsl.exe を開いたままにして前で動かす
- **12:02 ホーム画面が出た**（iPhone 17 Pro・iOS 27.2。初回はアイコンの絵が作りかけで灰色）。画像は PC の devkit\sim\first-home.png。`x86sim check` は「ready」（警告：メモリ 10 GB・GPU なしで CPU 描画）。初回は前もっての変換（AOT）が無いので遅く、起動の見張りが 181 秒で 1 回やり直した。ホーム画面のあとで `aot update` をかけたが「nothing to pre-translate yet」（学習の記録が 0 件。JIT の控え jc-24B8117 は保存された）。前もっての変換の正しいかけ方（ハブの Pre-translate のページか、何回か起動して学習をためるか）は次に調べる。終わりの容量は Ubuntu の中 55 GB・C の空き 290 GB 前後。詰める操作（compact vdisk）は管理者が要るので、カオルがいるときにやる
- 開発の道具：`dev setup toolchain --xip` で Swift 6.4.2・xtool・iOS／Simulator 27.2 SDK・pymobiledevice3・CocoaPods・Apple のシミュレーター部品（CoreSimulator 1174.21）がそろった。Ubuntu の中は 52 GB
- カオルの Apple ID でのサインイン（xtool の実機への署名用）はしていない。実機に入れるときは SideStore の証明書とぶつからないかを先に確かめる

## 2026-12-05 朝：xtool＋シミュレーター（x86sim）の置き場を調べた（いったん止め）

- PC：C の空き 343 GB・メモリ 16 GB・Core Ultra 5 125H・GPU は内蔵の Intel Arc・Windows 11 Home・WSL 2.6.3 は入っていて使える（Linux はまだ無い）。x86sim の条件（Ubuntu 24.04・空き 45 GB・メモリ 8 GB 以上。GPU が無ければソフトで描画）は満たす。iOS 本体 8 GB＋Xcode 3 GB などで約 60 GB
- カオル「容量がでかすぎる。クラウドに移せない？」→ Modal で試した（tools/sim/x86sim_check.py・GPU なし・数円）：x86sim v0.11.0 の本体（267 MB）は取れて起動・設定も読めたが、Modal の中は gVisor で、overlayfs をつなげない（名前空間の中でも root でも失敗）。x86sim は中で Darling を使い overlayfs が要るので、Modal では動かないと判断。iOS 本体は取らずに止めた。Modal の Volume「x86sim」に本体だけ残っている（1 TiB まで無料）
- Google Cloud の仮想マシン（米国・スポット・e2-standard-4・60 GB）なら月 1,000 円前後の見込みと出したところで、カオルが「いったんやめ。PC の容量はまだいっぱいではないので、容量の増設を考える」。再開するときは、PC の WSL に入れるか、容量を増やしてからにする
- 注意：PC の道具で `wsl.exe` を呼ぶと箱で動いて「アクセス拒否」になる。WSL の有無はレジストリ（HKCU\Software\Microsoft\Windows\CurrentVersion\Lxss）と Get-AppxPackage で見る

## 2026-12-05 朝：CoatPulse（Swift 版）を iPhone に入れて確かめた

- ほかの repo（非公開 coatpulse）のアプリを LiveContainer に入れる手順ができた → OPERATIONS 3-5b。LiveContainer の「+」→ IPA ファイルから入れられた（人の手なし）
- `iphone_devkit` は 8765 番に聞くだけで、どのアプリかは見ていない → CoatPulse ののぞき窓も 8765 にして、作り物の振動で検知 → 記録 → 推定 → 基準まで確かめられた（中身は coatpulse の docs/LOG.md）
- LiveContainer の中では SwiftUI の fileImporter でファイルを選べない（LiveContainer の設定にも「ファイル選択を修正（旧式）」がある）。asCopy の UIDocumentPicker で直った
- 台本の `find({id:…})` は WDA が `identifier` を知らないので 500 になる（文字で探す）。道具の直し候補
- ホーム画面のアイコンは、カオルが「アプリクリップ（構成プロファイル）」を選んだ。プロファイルのインストールはカオル
- iPhone の組み立ては arm64 の Mac が混んでいたので Intel の Mac に。2 回目は 3 分で通った
- 独立したアプリだと無料の枠（3 つ）を使い切るので、カオルが「LiveContainer 版＋ショートカットのアイコン」に戻すと決めた → LiveContainer に入れ直し、データ（設定）を独立版から写し、ショートカット「CoatPulse Swift」（ホーム画面の名前 CoatPulse・同じ絵）を作った。押すと LiveContainer の CoatPulse がすぐ開き、切り替え画面は 1 枚。独立版は SideStore で Deactivate → Remove（カオル了承）。手順は OPERATIONS 3-5b
- アプリクリップのアイコンは切り替え画面に 2 枚（踏み台＋LiveContainer）残って消すのが面倒 → カオルが「独立したアプリにする」を選んだ。SideStore の My Apps の「+」で入れて、1 枚になった。無料の枠 3 つが満杯になった（WDA・LiveContainer・CoatPulse）。データは LiveContainer 側の CoatPulse から iphone_files で写した

## 2026-12-05 夜中 2：Pythonista の中身の調べと、CoatPulse（Coating Assist）の Swift 版（途中・続きは明日）

- カオル「Pythonista の中身を全部調べて、プログラムを 1 つ Swift 版に。候補を選んで」→ CoatPulse（Coating Assist V3）を勧めた → 「機能のアップグレードができれば何か実行して。最後にホーム画面にアイコン」
- **元のファイルは PC のバックアップから取った**：Manifest.db で Pythonista の CoatPulse.py と CoatingAssist_data.json を探して `devkit\iphone-mcp\export\` に出した（x.py）。終わったらこのフォルダの写しはごみ箱へ（カオル了承済み）
- **置き場所は新しい非公開 repo `coatpulse`**（カオルが選んだ。仕事のアプリの中身を公開しないため）。Claude のつなぎからは repo を作れない（決まった repo にしか触れない）ので、カオルが github.com/new で作った。中身は coatpulse の docs/LOG.md
- 分かったこと（非公開 repo の組み立て）：
  - Mac の無料枠は 1 分が 10 分ぶん（月 200 分 ≒ 組み立て 5〜6 回）。Linux の試験は 1 倍
  - Claude のつなぎからは、ワークフローの手動実行（dispatch）とタグの push ができない（403）。枝の push はできる → `ios-build` の枝に push したときだけ Mac で組み立てる形にした
  - arm64 の Mac（macos-latest）は混んでいて 15 分待っても取れず取り消された（枠は使わない）。Intel の Mac（macos-15-intel）はすぐ取れた
  - 非公開 repo の Releases のファイルは、サンドボックスから `gh api …/releases/assets/<id>`（Accept: application/octet-stream）で取れる
- iphone_lc_install は claude-hands の Releases しか見ないので、CoatPulse の最初の入れ方は、IPA を PC の export に置く → iphone_files で LiveContainer の Documents に置く → LiveContainer の「+」から選ぶ、の予定

## 2026-12-05 夜中：iPhone の台本（mcp-63）と、試しの道具を本物で動かす決まり（pc-86）

- カオル「PC つなげたのでやりますか。サンドボックスなどを使いループで開発をやり切って」→ docs/IPHONE-API-DESIGN.md の作る順番どおりに進めた
- **試しの道具 probe が PC の守りで止まった**：devkit\downloads の動くものは箱の外で動かさない（PC.md）。箱の中からは iPhone（127.0.0.1:27015）につなげない（`connectex: … forbidden by its access permissions`）。12/4 は同じ probe がこの守りに止められずに本物で動いていた（決まりに合っていなかった）。カオルに聞いて「自分の GitHub のものだけ許可」に決めた → pc-86：Releases の probe-N と中身（SHA-256）が同じで Defender でも見つからない exe だけ、ALLOW で本物で動かせる（tools/pc-mcp/ownrelease.go）。カオルが pc-setup.bat と拡張機能を入れ替えた
- **測った（probe -bench・USB）**：部品を丸ごと XML 0.53 秒（20 KB）・JSON 0.64〜0.69 秒（155 KB）。文字でねらって無いとき 0.08〜0.1 秒・あるとき 0.24〜0.45 秒。部品 1 個の文字・位置 0.08〜0.1 秒。WDA の画面 0.11〜0.14 秒。設定を開く 0.08〜0.1 秒（閉じてから開くと 1 秒ずつ）。**種類だけで見えるものを全部（StaticText 24 個）は 8 秒**（WDA が 1 個ずつ見えるかを調べる）→ 種類だけのときは見えるかを調べないことにした
- **iOS 27 の設定の行は Button**（Cell ではない。「情報」の中は Cell）。Wi‑Fi の「‑」は U+2011
- **台本（tools/iphone-mcp/script・goja）**を作り、probe -script で同じものを動かして確かめてから道具に入れた（mcp-63）：iphone_do の script・save・lib、goto（アプリ/文字/文字…・{fresh}）と地図（routes.json）、ロック待ちを 45 秒 → 5 秒
- **mcp-63 で確かめた（01:01〜）**：
  - goto("設定/一般/情報") から iOS の版を読むまで 5.3 秒（地図に「com.apple.Preferences 一般/情報」が残った）
  - 覚えた関数「設定」（iOSの版()・自動ロック()）を置いて呼べた。iOSの版() は 5.5 秒
  - 無い文字を押すと、止まった手・エラー・見えている部品の要約が返った
  - ロック：カオルに画面を消してもらい台本を呼ぶ → 5.3 秒で「ロックされています」→ プッシュ通知 → iphone_wait unlock → 44 秒で外れて、続けて 5.5 秒で読めた
- 比べた：設定を閉じて開き 一般 → 情報 → iOS の版を読む。1 手ずつの iphone_do（Claude が考える時間なしで続けて呼んで）31 秒、台本 4.9〜5.5 秒
- **遅いところ：画面の外の行を探すなぞり**。WDA の dragfromtoforduration は、なぞったあと画面が落ち着くまで待つので 1 回 1.9〜3.4 秒（1 回 21 秒の外れもあった）。試したこと：
  - WDA の待ちの設定（animationCoolOffTimeout 0.2・waitForIdleTimeout 0.5）：1.9 秒になった回と 21 秒の回があり、0/0 では押しても次の画面に進まなかった → 使わない
  - W3C の指の動き（/actions）：すぐ返るが、0.6・1 秒待っても惰性で動いている間に押すことになり、次の画面に進まなかった → 使わない（コードも戻した）
  - 今は 1 回 450 なぞる（前は 300）・見えなければ 0.6 秒で探し始める。iOS のスクロールの動きそのものの時間なので、これ以上は「設定の検索欄を使う」などアプリごとの近道（覚えた関数）で縮める
- stage に残っていて次の入れ替えで入るもの：なぞる幅・覚えた関数の一覧を一番外の関数だけに・wdaSettings（WDA の設定を読む・変える）
- 片付け：`devkit\downloads\probe` と `devkit\iphone-mcp\probe-js`（試しの文）は、次の試しでも使うので残した（downloads は 14 日で取り置きへ）

## 2026-12-04 夜：iPhone を外から API で呼ぶ設計を決めた

- カオル「Claude が iPhone をいじるのを高速化したい」「PowerShell みたいに」「コマンドで動かせるなら何でもいい。一番最適・最速な方法で」→ iPhone の道具の中で JavaScript の台本（goja）を動かし、覚えた操作を関数（アプリの API）として PC に貯める形に決めた。設計は [IPHONE-API-DESIGN.md](IPHONE-API-DESIGN.md)。PowerShell から呼ぶ案は、乗り継ぎと箱の中から iPhone に届かない問題でやめた
- そのほかに話して決め待ちのもの：知らせる方法（ntfy／有料の自前の通知）・最初に API にするアプリ・CI の順番の変更（今は DevKit の 1 周が 8〜11 分で、うちシミュレーターの試験が 5 分）・Swift の時期に xtool を試す

## 2026-12-04 朝：iPhone をケーブルなし（Wi-Fi）で・画面の動き・PC のバックアップから中を読む（試しの道具 probe で確かめてから道具に入れた）

- カオル「ぜんぶやろう」（go-ios で読めるもの・pymobiledevice3・画面なしで読む・Wi-Fi・動画）。「差し替えはこちらで、最小限で済むよう、サンドボックスなどを使ってそちら側でループで回して」→ 道具を入れ直さずに試すため、**試しの道具 probe**（tools/iphone-mcp/probe）を作り、stage の CI で Releases の `probe-N` に置いて PC に落として動かした（OPERATIONS.md 2-0）
- 自動ロック：12/2 10:29 に「なし」にしたまま iPhone が外れ、12/4 09:43（さし直したとき）まで戻らなかった → カオル OK で「操作中だけなし・5 分使わなければ戻す」に変えた（autolock.go）
- **go-ios で読めるもの**（ios.exe 1.3.2・usbmux のまま。トンネルなし）：電池（残り・充電の回数）・容量・落ちた記録・lockdown の値。トンネルが要るもの：動いているもの・画面・instruments。道具の iphone_info がもう持っている分がほとんど
- **pymobiledevice3 11.69.1**（GPL-3.0）を `devkit\pymd3` の venv に入れた（Python 3.14）。iOS 27.2.1 につながる。`backup2 backup --full` で PC にバックアップ（暗号化なし・4 GB・5 分 37 秒。始めると iPhone に「パスコードを入力」が出て、カオルが入れた）
  - 中を読む bkread.py：ショートカットは HomeDomain `Library/Shortcuts/Shortcuts.sqlite`（ZSHORTCUT・ZSHORTCUTACTIONS の手・ZUNIFIEDTRIGGER の引き金・ZSHORTCUTRUNEVENT の動いた記録）。シフト自動の 5 つの時刻が 12/2 20:00〜12/4 08:30 で全部うまく動いた記録、DevKitRefresh6 の 12/03 21:00 の記録を確かめた。Pythonista は `AppDomainGroup-group.pythonista`
  - カオルが決めた：PC のバックアップは**置いたまま**（2 回目から変わった分だけで速い）。repo・クラウドには出さない
- **Wi-Fi だけ（USB を抜いた）**：
  - usbmux に Network として出る（Wi-Fi 同期）。go-ios の lockdown（電池など）は Wi-Fi でも動く。go-ios の `tunnel start` は Wi-Fi ではトンネルを張らない（`tunnel ls` が空・instruments が使えない）。中を読むと、TunnelManager が Network の端末を飛ばしていた（「張れない」とある）
  - pymobiledevice3 は Wi-Fi でも同じ CoreDeviceProxy で root なしのトンネルを張れた（動いているもの 5 秒・画面 5 秒）→ go-ios の `ConnectUserSpaceTunnelLockdown` を TunnelManager を通さずに呼ぶと **go-ios でも張れた**（probe-51：トンネル 0.6 秒・画面 1.0 秒・WDA の起動 3.1 秒・WDA の画面 0.65 秒）
  - **画面が消えると切れる**：画面が消えている間は一覧に見えたり見えなかったり（100 秒で 2 回）、そのうち全く見えなくなる。画面をつけていれば見え続ける。トンネルを張ったまま画面を消すと、その場で一覧から消え、画面も撮れなくなった（10:34）
- **画面の動き**：WDA の MJPEG（9100 番）をトンネルの中で読んだ。Wi-Fi・30 枚/秒・大きさ 50% の設定で **29.2 枚/秒**（5 MB/秒）。USB・10 枚/秒・33% で 9.6 枚/秒（1 枚 92 KB）。WDA は USE_IP（トンネルの住所）で 8100 も 9100 もトンネルの口だけで待ち、PC から iPhone の Wi-Fi の住所へつなぐと 8100・9100 とも届かなかった（よい）。go-ios の `screenshot --stream` は 6 枚/秒で 0.0.0.0 で開くので使わない
- 道具に入れたもの（mcp-55）：
  - USB が無ければ Wi-Fi でつなぐ（USB を先に）。Wi-Fi で画面が消えて見えないときは、ロック中と同じに 45 秒まで待つ（LIVE に赤）。Wi-Fi の間に USB がさされたら USB でつなぎ直す。`iphone_status` に「つなぎ方」
  - `iphone_screenshot` seconds：動きを 8 枚（frames）並べた 1 枚の絵（probe で 784x840・123 KB を見て確かめた）。WDA がトンネルの口だけで待っているときだけ
  - `iphone_backup` local（PC にバックアップを取り始める）・local_status・local_shortcuts・local_files・local_cat。bkread.py は道具に埋め込んだ
  - 道具の数は 15 のまま
- **mcp-55 を入れて確かめた（10:57〜）**：版 0.1.55+ea5a733。USB で seconds=3 → 27 枚読んで 8 枚並べた絵（784x840）、WDA は「トンネルの口だけ」。local_shortcuts で 09:55 のバックアップから DevKitRefresh6（21:00・有効）とシフト自動（時刻 5 つ・有効）を読めた。**USB を抜くと、次の呼び出しで道具が自分で Wi-Fi につなぎ直した**（「つなぎ方」Wi-Fi・充電中が消えた）。USB のトンネルで動いていた WDA は「lost connection to testmanagerd」で止まったが、次の seconds=2 で Wi-Fi のトンネルの中に起こし直して 18 枚読めた。5 分で自動ロックが戻るのは、次に操作も可で使ったときに見る
- 片付け：go-ios の試しのトンネル（pid 12264）は止まっていた。カオル「要らないものはごみ箱へ」→ 試しの残り（`devkit\go-ios` の probe-*、`devkit\pymd3` の probe-wifi-shot.png と tools\、`devkit\downloads\probe`、iphone-backup.err.log）と前の版の claude-hands-iphone-mcp48.mcpb を取り置き（30 日）へ送った。`devkit\iphone-backup`（置いたまま）・`devkit\pymd3`（道具が使う）は残した

## 2026-12-02 昼 2：勤務のアラームとスリープの 5 つを 1 つ（シフト自動）にまとめた

- カオル「出勤する時間・退勤後の睡眠時の邪魔が入らないようにする機能を損なわなければ一つにまとめて」。12 月のカレンダー（2直 12/2〜4・休 5〜6・1直 7〜9・3直 10〜12・明け 13）と計算（基準日 2025-2-15・何日目＝日数 %12+1。12/2 が 8 日目）が合うのを確かめてから
- 前：出勤アラーム（0:00）・オートスリープ 2直（1:30）・オートスリープ 3直（8:30）・出勤アラーム 1直（20:00）・オートスリープ 1直（22:00）。どれも同じ「何日目」の計算を持っていた
- 新しいショートカット **シフト自動**（出勤アラームを複製して作った）：
  - 先頭に時刻を 5 つ（0:00・1:30・8:30・20:00・22:00 に。iOS 27 は 1 つのショートカットに時刻をいくつも付けられる。「または」でつながる）。通知はどれもオフ（前と同じ）
  - 何日目の計算は 1 回。今の時刻を「H」で書式設定した値を「時」という名前にした
  - 条件（すべて）：時=0 で 4〜6 日目 → 22:05 のアラームをオン／時=0 で 8〜10 → 14:05 をオン／時=1 で 9〜10 → さまたげ低減を午前 9:00 まで／時=8 で 5〜6 → 午後 16:00 まで／時=20 で 1〜2 → 6:05 をオン／時=20 で 12 → 6:05 をオン／時=22 で 1〜2 → 明日 06:00 まで
  - アラームとさまたげ低減の手は、前の 5 つから「コピー」→「下にペースト」で写した（設定はそのまま）。日の範囲も前と同じ（変えていない）
- 試した：14:05 の条件を一時的に時=12 にして、14:05 のアラームを切ってから動かす → 14:05 だけオンになった（6:05・22:05 は変わらない）。時=0 に戻して同じことをする → 14:05 はオフのまま（時刻で分かれている）。最後に 14:05 は元どおりオンにした（今日は 2直）
- 前の 5 つ：カオル「機能が同じなら消して。一応バックアップを残して」→ 共有 → オプション「ファイル」（共有先 全員）→「ファイル」に保存 で、iCloud Drive の `Shortcuts/控え-2026-12-02/`（PC では `iCloudDrive\iCloud~is~workflow~my~workflows\控え-2026-12-02\`）に 5 つの .shortcut（各 24 KB）を置いてから消した。戻すときはファイルのアプリでその .shortcut を開く。オートメーションは シフト自動 ×5・DevKitRefresh6・Run Timer の 7 つになった
- 編集のこつ（iOS 27）：
  - アクションの左のアイコン → コピー／上にペースト／下にペースト。If の見出しで「下にペースト」すると If の中に入る
  - If 文の終了で「複製」すると、同じ条件の If（その他の場合つき）がすぐ後に増える。If の見出しで「複製」すると、中に入れ子で増える（使わない）
  - 書式設定などの手を「複製」すると、その手のすぐ後に増える（末尾に足して動かすより楽）
  - 動かすつもりのない画面送りは、左の端（x=6）を速く（0.1 秒）なぞる。0.3 秒以上押してから動かすと手をつかんで動かしてしまう（取り消すで戻した）
  - 時刻の車を押すと数字のキーボードが出る
  - このショートカットの編集中、押すたびに 20 秒ほど待たされることがあった（ほかのショートカットでは 2 秒）

## 2026-12-02 昼：6 日ごとの自動更新のオートメーションが消えていた → DevKitRefresh6 に時刻を付け直した

- カオル「スマホのショートカットの内容を確認して、まとめて整理・効率化を検討」→ 全部読んだ（ショートカット 14・オートメーション 6）。読むだけ（取り消しが押せないままなのを見て、変えていないことを確かめた）
- **21:00 のオートメーションが無かった**。iOS 27 では、オートメーションは「ショートカットの先頭に付いた時刻（〜時に）」で、ショートカットとひとまとまり（出勤アラームなどは先頭に「0:00 に」が付いている）。朝 2 のオートメーションは古いショートカット `DevKitRefresh`（先頭に 21:00）から DevKitRefresh6 を呼ぶ形だった。今は `DevKitRefresh` が無く、オートメーションも一緒に消えていた。いつ・何で消えたかは記録が残っておらず分からない
- 直し：DevKitRefresh6 の先頭に時刻を付けた（エディタの下の検索で「時刻」→「オートメーション」の「時刻」。繰り返し 毎日・オートメーション オン・通知 オン・実行前に確認 オフ）。これで別のショートカットに頼らない
- 試した：時刻を 11:00 にし、PC で `devkit-refresh-last.txt` を 2026-11-26 にして（iPhone のファイルのアプリで 2026-11-26 に変わったのを見てから）待った → 11:00:02 に siriactionsd が時刻のきっかけで動かし（`Re-registering trigger after firing: WFTimeOfDayTrigger`）、BackgroundShortcutRunner が LocalDevVPN に接続（つながり済みで飛ばし）→ LiveContainer の Refresh All → 11:00:10 に profiled・misagent（プロファイルを入れた）→ ファイルが 2026-12-02（11:00）に書かれた。そのあと 21:00 に直し、オートメーションの一覧に「毎日、21:00 に DevKitRefresh6」が出た
- 時刻の選び方：時刻の車を押すと数字のキーボードが出る。数字は右から入っていく（2・1・0・0 で 21:00）
- 次に本当に更新するのは 12/8 21:00（画面ロック中でも動くかはそのときの記録で見る）
- 気をつけること：iOS 27 では、オートメーションの付いたショートカットを消すとオートメーションも消える

## 2026-12-02 朝 3：ロックに気づかずに止まるのをなくす（ロック待ち・自動ロックの止め。mcp-40〜48）

- カオル「開発をするさいロックしてるの気づかずにエージェントが止まってるのがいや」。パスコードのロックは外せない（WDA は iOS 15 から起動にロックの解除が要る・パスコードは Claude に渡さない）ので、「ロックさせない」「ロックしたらすぐ知らせて、外れたら続ける」にした。カオル OK
- 実機で確かめた（07:30〜07:33）：
  - 設定 → 検索「自動ロック」→「自動ロック、画面表示と明るさ」（部品は Button）→ 30秒〜なしの Cell。今の値は Button「checkmark」と同じ高さの行（4 分）。「なし」を押すと checkmark が動いた
  - サイドボタンでロック（07:30:57）→ 直後の iphone_info で PasswordProtected が「かかっている」。ログ `ScreenLockChange ... unlocked: no`・keybag Locking → 10 秒後 Locked。Face ID で外す（07:31:25）→ `Keybag state changed from Locked to Unlocked`。トンネル・WDA はロックの間も切れなかった
- 道具（mcp-40。tools/iphone-mcp の lockwait.go・autolock.go）：
  - 画面を使う手の前にロックを見て、かかっていれば LIVE に赤で出し 45 秒まで待つ。外れたら続ける。外れなければ Claude がカオルに PushNotification・SendUserMessage で知らせ、iphone_wait の unlock で待つ（MCP.md の「ロック」）
  - 操作も可の間は自動ロックを「なし」、操作も可でなくなったら元へ（MCP.md の「処理中にロックさせない」）
- 実機で通しで（mcp-42・44）：
  - ロック中に操作を始めた → 45 秒待って「ロックされています」→ PushNotification・SendUserMessage で知らせ、iphone_wait unlock で 40 秒後に外れた → 続けられた
  - 操作を始めた → 自動ロックを「なし」（元 4 分を控えた）・ホームに戻した。スイッチを切った → 15 秒以内に「戻した」
  - 途中でロック（08:27）→ 9 秒で外れたのを見つけたが、すぐ後の「設定を開く」が無視された。Face ID の直後はロック画面が残るため → 外れたらロック画面を WDA の unlock で閉じるように直した（mcp-44）→ 08:36 にロック → 12 秒で外れ、ロック画面を閉じて設定が開いた
  - 「戻した」のに「なし」のままだった → 実機で、設定アプリで 3 分にしてすぐ起動し直すと元の値に戻る（保存されない）と確かめた。戻したあと設定アプリが前に出たまま切れ、次の起動し直しで消えていた → 変えたらホームに戻して保存させ、開き直して確かめるように直した（mcp-45）
  - mcp-46 で通しで確かめた：スイッチを切る → 08:45:48 に 4分に戻した → そのあと iPhone が 4 分で自分でロックした → 08:57 にもう一度操作も可にしたとき、道具が設定から読んだ元の値が 4分（保存されていた）
  - 穴：道具を入れ直した直後など、iPhone につながっていないと戻さなかった（控えが残ったまま）→ 控えが残っていれば 2 分に 1 回つなぎに行って戻す（iPhone が外れていれば数えずに待つ）ようにした（mcp-48）。USB を抜いて入れ直し → オフ → さし直しで試した：09:03:29 につなぎに行ったが、入れ直しで同時に起きたもう 1 つの道具が iPhone を持っていて待ち → そちらが 09:03:34 につないで 09:04:04 に 4分に戻した。iphone_status は「道具は変えていない」
  - iphone_wait の unlock を 300 秒にすると、PC とクラウドのやりとりが 140 秒ほどで切れた → 最大 120 秒にした（外れなければもう一度呼ぶ）
- 作業場では Go の部品置き場に届かない（proxy.golang.org が止められている）ので、stage/lock-guard で CI に組み立てと試験をさせてから main へ入れた

## 2026-12-02 朝 2：6 日ごとの自動更新（ショートカット DevKitRefresh6）

- カオルの頼み「ショートカットで 6 日に 1 回で更新できるように」。iOS 27 のオートメーションの繰り返しは 毎日／毎週（曜日）／毎月／毎年（毎日は「毎 N 日」も選べる）。毎日動かして、ショートカットの中で日数を見る形にした（「毎 6 日」だと 1 回失敗したとき次は 6 日後で、期限に間に合わないため）
- ショートカット **DevKitRefresh6**（iPhone で作った）：
  1. Wi-Fi のネットワーク名を取得 → 値がなければ止める（SideStore はモバイル回線だけだと更新できない）
  2. iCloud Drive のショートカットのフォルダの `devkit-refresh-last.txt`（前に更新した日。yyyy-MM-dd）を取得（無くてもエラーにしない）
  3. 今日を yyyy-MM-dd にする
  4. ファイルがあれば、ファイルの日と今日の間の日数 → 6 より小さければ止める（日付だけで比べるので時刻のずれで 1 日ずれない）
  5. LocalDevVPN に接続（VPN を設定）
  6. Refresh All Apps（LiveContainer。実行時に表示はオフ）
  7. 今日の日付を `devkit-refresh-last.txt` という名前で上書き保存（更新が失敗するとショートカットはエラーで止まり、日付は書かれない → 次の日にやり直す）
- オートメーション：前の「火曜 21:00 に Refresh All Apps」を「**毎日 21:00 に DevKitRefresh6 を実行**」に変えた（通知 オン・実行前に確認 オフ）
- 試した（SideStore の記録と、PC の iCloud Drive の `iCloud~is~workflow~my~workflows\devkit-refresh-last.txt` を書き換えて）：
  - ファイルなし → 更新して 2026-12-02 を書いた
  - 今日（0 日）→ 何もしない／5 日前 → 何もしない／6 日前 → 更新／12 日前 → 更新
  - Wi-Fi を切って 12 日前 → 何もしない（エラーも出ない・日付も変わらない）
  - VPN を切って 12 日前（VPN の手を入れる前）→ 「not connected to VPN」でエラー・日付は変わらない → VPN に接続する手を足した → VPN が切れていても更新できた
  - オートメーションの再生から → 更新できた
- 初めのうちに出た許可の窓：「DevKitRefresh6 がテキストを出力」→ 常に許可、「DevKitRefresh が別のショートカットを実行」→ 許可。そのあとはもう出ない。iOS が DevKitRefresh6 の最後に「停止して保存済みのファイルを出力」を足していた（害はないので残した）
- PC から iCloud Drive のファイルを書き換えても、iPhone 側はファイルのアプリで開くまで古い中身のことがある（試しのときの注意）
- 片付け（カオル「いらないものはすててよし」）：PC に取った SideStore の記録の写し（devkit\iphone-mcp\files の ss1202・sslogs-1202）と、installers の古い WDA（PlugIns の形）・古い iPhone の道具（mcp-25）を取り置きへ。installers に wda-6 の ss.ipa と mcp-39 を置いた
- 残り：画面ロック中の本番の 21:00 で動くか（次に 6 日たつ 12/8 21:00 の SideStore の記録とファイルの日付で見る）

## 2026-12-02 朝：WebDriverAgent が SideStore で一度も更新できていなかった本当の理由と、作り直し

- 症状：12/1 18:25 に WDA の期限が切れ、オートメーション（21:00）でも手でも何度 Refresh しても EXPIRED のまま。LiveContainer は PC をつないだときしか戻らなかった
- **2026-11-25 の見立て「App ID の期限が来るまで Refresh は何もしない」は間違い**だった。今の SideStore（ddf08f58）の更新は、毎回新しいプロファイルを取って入れるだけで、App ID の期限は見ていない（無料のアカウントは取るたびに新しく作られる）。11/25 は installd の入れ直しの記録を探していたが、0.6 からの更新はアプリを入れ直さないので、もともと出ない（見る所が違った）
- 記録（ConsoleLogs の 12/1 21:00・12/2 05:11・05:43・06:15。アカウントの行を除いて読んだ）：毎回
  `AppManager.refresh: App Extensions in DB and Disk are matching: false / dbAppEx: ["com.facebook.WebDriverAgentRunner.xctrunner"]; diskAppEx: []` → `OperationError Code=1408 Failed to Refresh WebDriverAgentRunner-Runner`
- 12/1 21:00 と 12/2 05:43 は、**同じ Refresh All の中の LiveContainer の更新も同じエラーで失敗**していた（`Failed to Refresh LiveContainer`）。オートメーションは何も更新できていなかった
- 原因（ソースで確かめた）：入れるとき（InstallAppOperation.findOrCreateInstalledExtensions）は PlugIns の中の束を全部「拡張」として表に書く。更新のとき（AppManager._refresh）は AltSign の appExtensions（`.appex` だけ）を数えて表と比べる。11/24 の形（PlugIns/WebDriverAgentRunner。.appex ではない）だと、表 1 個・実物 0 個で必ず合わない。つまり **11/24 に入れたときから一度も更新できない形**だった
- 直し方：テスト本体を PlugIns の外（アプリの一番上 `WebDriverAgentRunner/`）に出し、PlugIns は空にする（make_ss_ipa.py）。入れるとき・更新のときとも拡張 0 個で合う。go-ios は「アプリ/PlugIns/<名前>」の形で場所を渡すので、名前を `../WebDriverAgentRunner` にする（iphone-mcp の既定・config.example.ps1）
- ldid は入れ子の束を場所に関係なく署名する（AltSign の entitlementProvider は .appex 以外に空を返す。11/24 の PlugIns の形と同じ扱い）
- 実機で確かめた（06:27〜06:31）：
  1. wda-6 の ss.ipa をカオルが SideStore の「＋」で入れた。署名・送る中身は PlugIns が空・テスト本体が アプリ/WebDriverAgentRunner、installation_proxy_install succeeded
  2. 道具 mcp-39（0.1.39、テスト本体の名前 ../WebDriverAgentRunner）で WDA が起動し、画面の部品が読めた
  3. 期限を待たずに My Apps の Refresh All（06:30）→ WDA・LiveContainer とも「Using existing App ID → 新しいプロファイル → misagent_install succeeded」。エラー 1408 は 0 件。画面は両方 7 DAYS
  4. ショートカット DevKitRefresh（オートメーションと同じ）でも同じく両方成功（06:31）。そのあとも WDA は動いた
- 残り：ロック中・LocalDevVPN が切れているときにオートメーションが動くかは、まだ確かめていない（次の火曜 21:00 の記録で見る）
- PC から外して試した（06:33〜06:35。カオルの手で）：USB が切れたのは 06:33:52（道具の server.log）。そのあと Wi-Fi ありで WDA だけ・LiveContainer だけ・Refresh All の 3 回とも misagent_install succeeded、エラー 1408 は 0 件。**PC は要らない**。前に「外すと LiveContainer も更新できない」と見えたのは、WDA のエラーに巻き込まれていたため
- Wi-Fi を切って 5G だけにすると（06:34:18 に SideStore の見ているネットの口が 3 → 2）、「Operation Failed: You do not appear to be connected to Wi-Fi, Bridge or a Wired network connection!」で止まる（記録には更新の始まりも出ない）。SideStore は iPhone 自身にプロファイルを入れるとき、Wi-Fi などの口を通して自分の iPhone に話しかけるので、モバイル回線だけでは更新できない
