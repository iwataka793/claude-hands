# 有線 LAN（ハブの中の ASIX）で PC を起こす試し

目的：PC をスリープにしても、外から LAN の合図（マジックパケット）で起こせるようにする（カオル 12-18）。
決め打ちをやめて、**寝ている間に取れる記録は全部取って、あとで Claude が全部読む**（カオル 12-18）。

## 道具
- `snapshot.ps1`：前とあとに、電源の設定・起こせる機器・LAN の詳細設定と省電力・USB と HID と Net の機器の電源の情報を丸ごと写す。after では sleepstudy と、試しの時刻からの Windows の全部の記録帳を書き出す
- `capture-start.ps1`：寝ている間の記録を 3 本始める
  - `wide.etl`：電源（Kernel-Power・Pep・Processor-Power・UserModePowerService）・USB（XHCI・USBHUB3・UCX）・LAN（NDIS・TCPIP・NCSI）・PnP・ACPI・Wi-Fi・DHCP・Winlogon・DWM（循環 2 GB）
  - `power.etl`：WPR の Power（カーネル側の部品の省電力・割り込み・タイマー）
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
