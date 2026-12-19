# 有線 LAN（ハブの中の ASIX）で PC を起こす試し

目的：PC をスリープにしても、外から LAN の合図（マジックパケット）で起こせるようにする（カオル 12-18）。
決め打ちをやめて、**寝ている間に取れる記録は全部取って、あとで Claude が全部読む**（カオル 12-18）。

## 道具
- `snapshot.ps1`：前とあとに、電源の設定・起こせる機器・LAN の詳細設定と省電力・USB と HID と Net の機器の電源の情報を丸ごと写す。after では sleepstudy と、試しの時刻からの Windows の全部の記録帳を書き出す
- `capture-start.ps1`：寝ている間の記録を 3 本始める
  - `wide.etl`：電源（Kernel-Power・Pep・Processor-Power・UserModePowerService）・USB（XHCI・USBHUB3・UCX）・LAN（NDIS・TCPIP・NCSI）・PnP・ACPI・Wi-Fi・DHCP・Winlogon・DWM（循環 2 GB）
  - `packets.etl`：届いた通信（合図を送る iPhone の IP だけ）
- `capture-stop.ps1`：全部止めて、tracerpt で CSV にする
- `switch-driver.ps1`：ASIX のドライバーを切り替える（12-17 に 4.22.1.0 にした。90 秒で網が戻らなければ自動で戻す）

どれも管理者で動かす（claude-hands の ALLOW のあと `-Verb RunAs`）。記録は PC の `devkit\downloads\lan-wake\<日付-回>` に置き、repo には入れない（MAC・IP・機器の識別番号が入るため）。

## 手順（1 回分）
1. C の空きを見る（数 GB 要る）
2. `snapshot.ps1 -Tag before`
3. `capture-start.ps1 -PeerIp <iPhone の IP>`
4. 本当のスリープに入れる（画面を消すだけにしない。今の設定では待っていても画面が消えるだけ）
5. 10 分以上寝かせる → カオルが wol_pc.py（Pythonista。120 秒後に 3 回送る）→ 起きなければ 2 分後にマウスで起こす
6. `capture-stop.ps1` → `snapshot.ps1 -Tag after -Since <始めた時刻>`
7. 全部読む：寝た・起きた理由、LAN が合図を待つ状態（D2・D3 と起こす設定）に入ったか、USB で「起きて」の信号がハブを通って来たか、合図が届いた時刻

## 回の予定
- 1 回目：今の設定のまま（スタンバイ中のネット接続 AC＝有効）
- 2 回目：「スタンバイ中のネットワーク接続」を AC だけ無効にして（カオルの OK を取ってから。終わったら戻す）

## 自動で眠らせて起こす（12-18 から）
- PwrTest（WDK の NuGet 版から取り出した pwrtest.exe・Microsoft の署名）の `/cs` で、PC を眠らせて決めた秒数で自動で起こす。人の手は要らない
- 要るもの：仮想の電源ボタンのドライバー（WDTF の button.inf・Microsoft の署名）。WDTF 全部は入れず、button だけを root\button の機器として入れた（ROOT\SYSTEM\0003。ROOT\BUTTON\0000 も同じドライバーで動いている）。外すときは pnputil /remove-device と /delete-driver
- PC での置き場所：`devkit\lan-wake\`（pwrtest.exe・台本・button-pkg）。TEMP は消えることがあるので置かない
- `auto-standby.ps1`：設定を 6 通りに変えながら自動で眠らせ、ASIX が休み（Dx）にいた長さを数える。終わると全部戻す
- `rep.ps1`：同じ設定（スタンバイ中のネット接続を切る）で N 回くり返す。記録の抜け（Events Lost）も数える
- `wolt.ps1`：決めた時刻に眠らせ（-At）、その間にスマホから合図を送って起きるかを見る
- 管理者が要る（claude-hands の ALLOW のあと -Verb RunAs）。1 回の許可で台本は最後まで動く

## 12-19 夜の 1 回の試しの判定（試しの前に書いた。あとから変えない）
- 形：スタンバイ中のネット接続を切る（AC=0）・マウスとキーボードで起きる設定を外す・PwrTest で 600 秒眠らせる（600 秒で仮の電源ボタンが起こす）・眠ってから 60 秒後から 30 秒ごとにスマホ（Pythonista の wol_sched.py）から合図
- 証拠：PC の電源の記録 506（眠った時刻）・507（起きた時刻と Windows が書く起きた理由）、スマホの wol-log.txt（合図を送った時刻）、NDIS の記録（LAN が休みに入った・戻った時刻）
- **LAN で起きた**＝507 が 600 秒より前で、理由が Power Button・Input Mouse・Input Keyboard・16777220（設定の変更）のどれでもなく、その直前 10 秒以内に合図を送っている
- **LAN では起きない**＝合図を送った間ずっと眠っていて、600 秒で Power Button で起きた
- **判定できない**＝上のどちらでもない（例：合図の前に別の理由で起きた・合図が送られていない・LAN が休みに入っていない）。そのときはそう書いて、やり直さない
- 結果は、判定に使った記録の行をそのまま並べて報告する
