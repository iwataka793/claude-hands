# 道具（iphone_・pc_）が無いときの古いやり方：go.bat・plan.json

2026-12-05 に [OPERATIONS.md](OPERATIONS.md) の 3-2〜3-5 から移した。**今は使わない**：iPhone の確認・操作は iphone_ の道具（[MCP.md](MCP.md)）、DevKit の入れ替えは `iphone_lc_install`。
iPhone の道具が使えないときだけ、ここを読む。PC の `devkit\setup\` に go.bat / go.ps1 / config.ps1 が残っている。

## 2. 台本を置く（初回・更新時）

最初に、PC の go.ps1 / go.bat が repo と同じかを確かめる（`device_stage_files` で取って `cmp`）。違えば置き直す。

repo の `scripts/pc/` を PC の `%USERPROFILE%\devkit\setup\` に置く（2026-11-25 に Downloads\devkit-setup から移した）。このフォルダが get_device_info の connectedFolders に無ければ、先に `device_request_folder_access` で `~\devkit\setup` をつないでもらう。

1. `SendUserFile` で go.ps1 / go.bat を送る（file_uuid が返る）
2. `device_commit_files` で `<ユーザーフォルダ>\devkit\setup\go.ps1`（get_device_info の connectedFolders の下） などに書く（既にあるなら `force: true`）
3. 初回だけ：`config.example.ps1` を元に `setup\config.ps1` を作って置く（Claude が作れる。LiveContainer の bundle id は `ios apps --list` の LiveContainer の行だけを絞って調べる）
   - 値は PC の中だけに置く。公開 repo に書かない

.ps1 は「UTF-8（BOM 付き）＋ CRLF」でないと、Windows PowerShell 5.1 で日本語が壊れる。repo では `.gitattributes` で CRLF にし、BOM はファイルに入れてある。新しく作るときも同じにする。

## 3. 実行する（go.bat）

1. `plan.json`（下の plan.json）を作り、`SendUserFile` → `device_commit_files` で `setup\plan.json` に置く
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

## 4. plan.json の書き方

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

## 5. DevKit を LiveContainer に直接入れる（確認済み）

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
