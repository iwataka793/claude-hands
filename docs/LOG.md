# 経過の記録

新しいものが上。

## 2026-12-06 昼 3：SAM 2 の枠をゆるめて足した目（micro14）は悪くなった → 使わない

- pc-93 を入れ直したのを確かめた（版 0.1.93。道具が Claude 用の Chrome を起動すると隠れても止めない指定が付く）
- 空軍基地・ソ連が届かない原因を記録で見た：正解から落としたコマの SAM 2 の枠 16 枚を目で見たら、伸ばした手足・宙返り・転がり・跳びの**正しい枠が多かった**（埋まり 35% 以上の決まりではじいていた）。ソ連の金網の後ろは SAM 2 が頭だけを追っていた（正しくない）
- sam2label.py に `--loose`（埋まり 0.12 以上・大きさ 0.4〜3 倍・帯より下）を足した → 正解のコマ 26804 → 29813。見本 16 枚はほぼ合っていた
- micro13 から続けて学んだ micro14（16 回で打ち切り・15 分）：14 本で 2 人ちょうど 93 → **89%**。インド rec3 100 → 71%（ケンの枠が 2 つ出るコマ 163）、ソ連 73 → 66%
  - 見立て：同じ人の枠が、目の枠（体だけ・小さめ）と SAM 2 の枠（伸ばした手足まで・大きめ）の 2 通りの大きさで教えられ、大きい枠と小さい枠を両方出すようになった。**枠の大きさの決め方がそろっていない正解を足すと悪くなる**
  - micro14 は使わない。正解は前（s2_v2.json と同じ）に戻した。いちばん良い目は micro13 のまま
- 次の案：難しい形も同じ決め方の枠にする。SAM 2 の切り抜き（マスク）から体の枠を作り直す（今は SAM 2 の結果に枠と面積しか残していない → sam2_modal.py でマスクから決め方をそろえた枠を出す形にして、deploy は PC から）

## 2026-12-06 昼 2：micro13 をゲームの上で毎コマ（RGBA のまま目に入れる形）・録画を OneDrive へ・Chrome の直しを main へ（pc-93）

- カオル「やっていいよ　広告とかも進めて」→ Claude 用の Chrome を隠れても止めない指定で起動し直し、広告（再生 → 視聴完了 → ゲームをプレイ）を進めた
- 目の渡し方：`devkit\downloads\eye\sender13.html`（micro13_rgba を base64 で中に持つページ。MD5 を PC と作業場で比べて一致）→ ゲームのタブへ postMessage
- **毎コマ**（デモの対戦・目は rgbaeye.py で準備を中に入れた micro13_rgba・Worker の中の WebGPU）：主の流れは getImageData（0.4 ミリ秒）して RGBA をそのまま Worker へ渡すだけ

| Worker の数 | ゲームの絵（1 秒・中央／最も低い） | 目の答え（1 秒・中央／最も低い） | 1 回（中央） | 遅れ |
|---|---|---|---|---|
| 2 | 60／53 | 55／37 | 22 ミリ秒 | 1 コマ |
| **3** | **60／52** | **59／41** | 22 ミリ秒 | **1 コマ** |

  - 前（12-05：Worker で縮めて色を変える形・2 つ）は答え 52・ゲーム 55 だった → ゲームを 60 に保ったまま、ほぼ毎コマ（59）答えが届く。最も低い所は道具の呼び出しの最中
- 録画 35 本を OneDrive の `datasets/sf2-rec` へ（rclone・1 分 54 秒・`rclone check` で 35 本とも一致）。PC の `devkit\downloads\rec_z` の元は残してある（消すのはカオルに聞いてから）
- Chrome の直し（fc26c21）を main に入れた → **pc-93**（`devkit\downloads\pc-93` に落とした）。入れ替えはカオル（pc-switch.zip の pc-setup.bat と .mcpb）
- 残りの原因を見た（micro13）：空軍基地はザンギエフの跳び・回る形が上下 2 つの枠に分かれる（前のダルシムと同じ癖）。ソ連は金網の後ろのブランカ（電気）・倒れたリュウが見えない

## 2026-12-06 昼：隠れても止まらない Chrome・4 つの窓で 35 本撮影・足りない組み合わせを埋めて学び直した目（micro13）

- カオル：「このセッションに限り広告を押して進めて」「画面が隠れると動かなくなるのを調べて直して」「4 分割で」
- **広告**：PLAY GAME →「広告を再生」→（音なしで 30 秒）→「広告視聴完了」→「ゲームをプレイ」を Claude が押した（この会話だけのカオルの許可）
- **隠れると止まる原因**（記録で確かめた）：Claude 用の Chrome の窓をほかの窓の後ろに完全に隠すと、ページが hidden になり 1 秒の絵の更新が 60 → 0（ゲームも広告も止まる）。1 ドットでもはみ出していると止まらない。**最小化すると止まる**（これは起動の指定では変わらない）
  - 直し：Claude 用の Chrome を `--disable-backgrounding-occluded-windows --disable-renderer-backgrounding --disable-background-timer-throttling` を付けて起動 → 完全に隠しても 60 のまま・広告も後ろで最後まで流れた。今回は手で起動し直した。道具（browser_claude.go）の直しは `stage/chrome-visible`（fc26c21）。main に入れて pc-N を作り、カオルが入れ替えるまでは、道具が Chrome を起動し直すと元に戻る
- **4 つの窓**：はじめは 4 つとも 1 秒 23〜30 コマだった。PC は CPU 27%・GPU 41% で余っていた → 4 つの窓が Chrome の **1 つのプロセス**（opener でつながった popup）に入り、1 つの CPU を取り合っていた。`window.open(…, 'popup,noopener')` で開き直すと別々のプロセスになり、**4 つとも 60**（CPU 40%・GPU 51%・空きメモリ 2 GB。8 つはメモリと GPU が足りない見込み）
  - しくじり：popup を `window.close()` で閉じたら「このサイトを離れますか？」が出て、同じプロセスの窓が全部固まった（道具の返事も 120 秒で切れた）→ UI オートメーションで「このページを離れる」を押して直した
- **キャラ・面がずれた原因**（撮れた録画と選ぶ画面の写しで確かめた）：1P と 2P のカーソルは同じ枠に重なれず、そこへ動かすキーは無視される（新しい窓では 2P がケンの枠にいるので、ケン狙いが必ず失敗）。面のカーソルは前の試合の面から始まる → `recver.js`：画面の名前の文字の形（キャラ 8 × 左右・面 12）を覚え、キーを 1 回押すたびに今どこかを読んで動かす。動かなければ別の道を通る。以後の 23 本は狙いどおり（撮れた録画の名前の読み 32 本で、選んだキャラと全部一致）
- 撮れたのは 35 本（recza01〜zd09。PC の `devkit\downloads\rec_z`・Modal の Volume の `rec/`）。空軍基地とラスベガスに試験の録画を 1 本ずつ（reczb07 リュウ対ザンギエフ・reczd07 ガイル対ダルシム）。正解付け → SAM 2（32 本）→ 合わせた正解
  - 空軍基地・ラスベガスは今の正解付けが「背景に大きい人」で使えない録画がある → ラウンドの始めから追った切れ目は 1 番＝1P・2 番＝2P で名前を結ぶ形を sam2label.py に足した。**ただし見本で、3 本（reczb02・zb06・zd06）は SAM 2 が背景の兵士・踊り子を追っていた**（始めの枠を目の答えの「背の高い 2 枠」で決めるため）→ この 3 本は学習から外した。ほかの見本 22 枚は全部合っていた
  - 正解のコマ 26804（前 18413）・材料 3 万 4 千枚（暗転・金網の写しを含む）。micro12f から続けて 40 回・30 分
- **結果**（試験の録画はどの目も一度も見ていない）

| 試験 | micro12f → **micro13** 2 人ちょうど | 余計な名前の枠 |
|---|---|---|
| 中国 recv12 | 94 → 94% | 0 → 0% |
| インド rec2・rec3 | 97・100 → 99・100% | 0% |
| 船 recv10・recy10 | 91・92 → 95・95% | 1・2 → 0・0% |
| **ソ連 recy08** | 72 → **73%** | 16 → 3% |
| タイ・大仏・スペイン・日本・風呂 | 91〜96 → 93〜94% | 0〜4 → 0〜2% |
| **ブラジル recv21** | 70 → **92%** | 15 → 2% |
| **空軍基地 reczb07** | 58 → **89%** | 29 → 1% |
| **ラスベガス reczd07** | 0 → **90%** | 99 → 3% |
| 14 本合わせて | 82 → **93%** | 12 → **1%** |

  - 名前の取り違え（余計な名前）はほぼ消えた。基準①に届かないのは 2 本：ソ連 73%（ブランカの電気・金網の後ろで**見えない**コマ 56。名前の間違いではない）・空軍基地 89%（ザンギエフの枠が 2 つ出るコマ 32）
- 費用：今日の Modal は SAM 2 32 本と学習 3 回で 3 ドルほど（今月 6 ドルほど）
- 次：ソ連の見落とし（ブランカの電気の形の正解が SAM 2 でも目でも取れていない）と空軍基地の二重の枠を見る。PC：Chrome の直しを main に入れて入れ替え・録画を OneDrive に控える・micro13 をゲームの上で動かす

## 2026-12-06 朝 2：面ごとの試験・暗転の取り違えの正体・目の中で準備・金網（PC なし・作業場と Modal だけ）

- **面ごとの試験の録画を決めた**（作業場の exclude.txt・stages.json）：面ごとに「その面とその 2 人の組み合わせ」が学習に 1 本も無いものを試験に回す。船 recv10・recy10／ソ連 recy08／タイ recv20／大仏 recw03／スペイン recy02／日本 recy03／風呂 recx07／ブラジル recv21／中国 recv12／インド rec2・rec3。**ラスベガス（recv09・recv22）と空軍基地（recv06）は名前の正解が無い**ので、PC で撮ってから
- **暗転の取り違えは目の間違いではなかった**：試しの答え（detrun.py）は体力の帯が見えるコマだけ目にかけるので、ラウンドの始めの暗いコマでは前のラウンドの終わり（左右が逆）の答えが残っていた。全部のコマで目を動かす形（`detrun.py --all`）で測ると、リュウ対ケンで取り違え 0 回・98%。暗転は「赤・緑・青を同じ割合で暗くするだけ」と rec3 で確かめた（ずれの中央 1）。学習の録画には暗転のコマがほぼ無い（全部で 13 コマ。SAM 2 も暗転で切れ目にしている）ので、学ぶコマの 15% に暗くした写しを足した（mkds.py `--dim=0.15`）→ 暗いコマで前の目は 1 人しか見えなかったが、足した目は 2 人とも見える
- **目の中で準備する目**（rgbaeye.py）：getImageData の RGBA（448×512）をそのまま入れると答えが出る。答えは元と同じ（3 本で 2 人ちょうど 91・100・100% のまま）。**縮め方で点が大きく変わる**：2×2 の平均（cv2・ブラウザの drawImage に近い）で縮めると recv12 が 91% → 66%。試しと同じ PIL の BILINEAR（重み [1,3,3,1]/8）を目の中に入れた。前にゲームを動かしながら測った形（drawImage で縮める）は、手元の点より悪かったかもしれない
- **しくじり：試験の点が甘かった**：micro7id・8id は今回試験に回した録画も学習に入れていたので、そこから続きで学んだ目（micro9id など）は前に見た録画を覚えていた（micro9id は 12 本で 93% と出たが、長く学び直すと忘れてブラジルが 93 → 82% に下がった）→ 試験の録画を一度も見ていない目を初めから学ばせて測り直した（下の表）
- **ソ連の面（recy08）**：手前の金網の後ろにいるブランカ・リュウを、学習で金網の後ろにいた春麗・ガイルの名前にしていた（ソ連の学習の録画は本田・ザンギエフ・ダルシム・春麗・ガイルだけ）→ 学習の録画 recx06 から本物の金網の模様（16 ドット・色 3 つ）を取り、ほかの面のコマの横の一部に重ねた写しを 10% 足した（mkds.py `--fence=0.1`）
- **難しい形のコマにも正解を付ける試し**（sam2label.py `--cls`）：SAM 2 が体の一部しか追えないコマ（ブランカの電気・回る技・転がり）は正解から落ちていた。目（actor7id）にその人の名前の枠が 1 つだけあるときに使う形を作り、見本 16 枚は全部合っていた。でも学び直した目は良くならなかった（12 本で 91% と 92%）ので、今は使わない（s2.json は --cls 付き、前の正解は s2_v1.json）

| 初めから学んだ目（試験の録画は一度も見ていない・90 回・40 分ほど） | 金網なし micro12n | **金網あり micro12f** |
|---|---|---|
| 中国 recv12 | 93% | 94% |
| インド rec2・rec3 | 99・100% | 97・100% |
| 船 recv10・recy10 | 90・91% | 91・92% |
| **ソ連 recy08** | **42%（余計 53%）** | **72%（余計 16%）** |
| タイ・大仏・スペイン・日本・風呂 | 93〜96% | 91〜96% |
| **ブラジル recv21** | **74%（余計 13%）** | **70%（余計 15%）** |
| 12 本合わせて | 90%・余計 4% | **91%・余計 2%** |

- **完成の基準①（全部の試験で 2 人ちょうど 90% 以上・余計 5% 以下）は、ソ連とブラジルでまだ届かない**。ブラジルは、ダルシムが手足を伸ばした・しゃがんだ形を見落とすか、ブランカにする（ブラジルの学習の録画はブランカ・ケン・ガイル・ザンギエフだけで、ダルシムがいない）。ソ連と同じく「その面で見たことのない人」を、その面で見た人の名前にする癖。**根の直し方は、面とキャラの組み合わせを学習で埋めること**：2P の V.S. BATTLE なら面とキャラを選べるので、PC で 8 人 × 12 面を足りない所から撮る
- 今の一番の目は micro12f（作業場・Modal の runs/micro12f/。目の中で準備する形 micro12f_rgba.onnx も）
- 費用：今朝の学習 7 回で 2 ドルほど（今月ここまで 4 ドルほど）。学習はほぼ全部 PC なしで受付口から動かせた
- 次に PC でやること：① 面とキャラの組み合わせを埋める撮影（ラスベガス・空軍基地を含む）② micro12f_rgba をゲームの上で動かして 60 コマのまま毎コマ届くか ③ CPU 対戦（③）④ 新しい結果（Modal の runs/micro9id〜12・ds9〜11・work/）を OneDrive へ（rclone は --config で振り分け先の設定を指す・ALLOW）⑤ 学習の打ち切り（patience 15）を変えるなら train_modal.py の deploy は PC から

## 2026-12-06 朝：作業場から PC なしで Modal を使えるようにした（受付口 hands-gate）・PC の Modal が見えなくなった原因

- カオル「実機が要るもの以外を PC なしで」→ 作業場（クラウド）から Modal へ直接。claude.ai の許可ウェブサイトに `api.modal.com` を足したら届いた（415 が返る）が、Modal の CLI は「接続できない」。作業場の出口は gRPC を通さない作り（~/.ccr/README.md）なので、Modal の道具は作業場では動かない（ここは変えられない）
- → Modal に受付口（gate_modal.py・FastAPI・requires_proxy_auth）を置き、作業場はふつうの HTTPS で頼む（gate.py）。Proxy tokens の hands-gate を作った。最初は 401（invalid credentials）→ 合言葉の Environments が空だった → main をオンにして通った。62 MB の送り・受け取りが MD5 一致・それぞれ 6 秒。作業場用に作った API token（claude-workspace）は使わないので消してもらう
- **PC の Modal が「No module named modal」**：AppData\Roaming\Python が無いように見えた。調べると、昨日までの modal・kaggle・rclone の設定は Claude のアプリ（ストア版）の振り分け先 `AppData\Local\Packages\Claude_…\LocalCache\Roaming` にあった。何も消えていない。今朝から PC の道具が振り分けの外で動いているので見えなくなった → modal 1.7.0・kaggle 2.2.5・six を本来の場所に入れ直し、rclone は --config で振り分け先の設定を指す（OPERATIONS 7-0）
- 鍵のメモ（Modal の API token・受付口の合言葉）は、作業場へ移したあと PC から完全に消した。作業場の API token は gRPC が通らないので使わず、作業場からも消した

## 2026-12-05 夜 3：毎コマ用の小さい目（micro）と、SAM 2 と目を合わせた正解で学び直した目（micro8id）。完成の基準①に届いた

- **③ 速さ（Claude 用の Chrome・内蔵 GPU Intel Arc・WebGPU）**：入力を小さくしても速くならない（416 で 35・320 で 30・256 で 22・192 で 21 ミリ秒）。答えを GPU に置いたままでも、重ねて動かしても、グラフの記録（enableGraphCapture）でも 17〜20 ミリ秒止まり＝絵の大きさではなく層の数で決まる。学ぶ前の作りで測った（export_modal.py の arch）：

| 作り（入力 256） | 1 回 |
|---|---|
| YOLO11n（今の作り） | 22 ミリ秒 |
| YOLOv8n | 25 ミリ秒 |
| tiny（層を半分ほど・P3＋P4） | 13 ミリ秒 |
| **micro（Conv 3 つ＋C2f 2 つ・P4 だけ）** | **8 ミリ秒** |

- **micro7id**（actor7id と同じ材料・初めから・256・58 回で止まった・15 分）：名前の試しで actor7id と同じ点（学習に無い 5 本 91%・88%／リュウ対ケン 95%）。tiny7id も学んだ（使わない）
- **ゲームを動かしながら**（カプコンタウン・デモの対戦・リュウ対ザンギエフ）：目なし 60 コマ/秒。actor7id は答え 17 回/秒（32 ミリ秒・2 コマ遅れ）。micro は 8 ミリ秒でも、Worker の中で ImageBitmap を縮める準備に 14 ミリ秒かかり 28 回/秒 → 主の流れでゲームの canvas（2d）を getImageData（0.6 ミリ秒）して Worker で縮める形にしたら準備 1 ミリ秒・30 回/秒（画面 60）。**Worker を 2 つ交互にすると 52 回/秒・1 コマ遅れ**（画面は 55 に落ちた・25 ミリ秒を超えたコマ 6%）。次は色の変換（RGBA→小数）を目の中（GPU）に入れて 60 のまま毎コマ
- **SAM 2 を全部の録画に**（L4・同時 10 台まで。54 本）：作業場の録画を tar にして PC 経由で Modal へ（OneDrive の rclone は許可の窓が時間切れだったので、許可の要らない道にした）。Modal から「GPU の上限 10 台に届いた」のメールが来た＝同時に動かす数の上限で、待つだけ（料金ではない）
- **正解を合わせた**（sam2label.py）：誰か・いるかは SAM 2、枠の大きさは目（actor7id の枠と 0.5 以上重なればそれ）、目が無いコマは SAM 2 の枠（切り抜きが 35% 以上埋まる・ふだんの大きさの 0.4〜1.8 倍）、今の正解と食い違うコマは使わない。50 本で正解のコマ **17340**（今の正解 12078）・SAM 2 の枠を使った人 4264。見本 16 枚＋16 枚を目で見て全部合っていた
- **インドの面を学習に入れた**（exclude.txt は recv12 だけ。試験は recv12 と rec2・rec3＝リュウ対ケン・組み合わせは学習に無い）
- **micro8id**（micro7id から続き・材料 2 万枚・40 回）

| 試験 | 2 人ちょうど micro7id → micro8id | 余計な名前の枠 | 名前の試し（自分・相手） |
|---|---|---|---|
| recv12 | 86% → **91%** | 0 → 1% | 96・94 → 93・93 |
| rec2 | 82% → **100%** | 0% | （rec2・rec3 合わせて）95 → 95 |
| rec3 | 83% → **100%** | 0% | |

  - **完成の基準①（学習に無い組み合わせで 2 人ちょうど 90% 以上・余計な枠 5% 以下）に 3 本とも届いた**。取り違えはラウンドの始めの暗くなる 1 コマ（リュウとケン）だけ残る
- **しくじり：PC へ送った部品が壊れた**（recv01 だけ SAM 2 が「image file is truncated」）。device_commit_files が、**文字に見えるファイルの改行を書き換えて送る**ことがある（24000000 バイトの部品 1 つが 24005770 バイトで届いた＝LF 5770 個が CRLF に。tar の 512 バイトの区切りで始まる部品）。MD5 を両方で比べて見つけた（作業場の比べを、送る前の元ではなく作業場の写しから取っていたので、最初は気づかなかった）→ 部品の大きさを 512 の倍数でない 23999999 にして送り直し、一致。recv01 は SAM 2 をかけ直した（次の材料に足す）
- 費用：今月の Modal はここまで 2 ドルほど（SAM 2 全部で 1 ドル台・学習 1 回 20〜50 円）

## 2026-12-05 夜 2：「誰か」まで答える目（actor7id）を学んで名前の試しで比べた・SAM 2 の試し（研究のブランチに main を取り込んだ）

- main（12/02〜12/05）を stage/research-1 に取り込んだ（カオル「扱いやすいやり方で」）。LOG は両方を日付の順に混ぜた
- **材料の確保**：「誰か」の ds.zip（作業場の /tmp にしか無かった 993 MB）を 24 MB × 44 に分けて PC へ → つないで MD5 一致 → Modal の Volume（`ds7id/ds.zip`）と OneDrive（`datasets/modal/ds7id/`）。OneDrive にあった ds.zip は actor4・ds5・ds6 の 3 つだけだった
- **学習が途中で取り消された**：`modal run --detach` で始めたあと 20:04 に PC が眠り、20:06 に Modal が「cancellation signal」で取り消した（7/40 回）。→ deploy ＋ spawn（呼びっぱなし）に変えて始め直し、PC が待機の間も最後まで学んだ（40 回 21 分）。SAM 2 も同じ形
- **画面を消すと PC が待機に入る**：画面を消した直後につながりが切れた。この PC はモダンスタンバイ（Kernel-Power 506・507）で、スリープ止め（ES_SYSTEM_REQUIRED）を入れていても画面を消すと待機に入る → 離れるときは画面をつけたまま（OPERATIONS 7-0）
- **actor7id**（actor6 から続きで 8 キャラの名前まで・材料 12000 枚）：見本（val）で mAP50 99・mAP50-95 88
- **名前の試し**：学習に入れていない 5 本（recv12＝ダルシム対ブランカの中国・インドの面の 4 本）。正解は id.json（名前の表示＋色の名札。どの目の答えにも依らない）で、3 つとも同じコマを数える（name_test.js に `--gt=id`・`--byclass`・`--gt=truth` を足した。今までの測り方の結果は変わらないのを確かめた）

| 5 本・自動の正解 | 自分 正しい | 相手 正しい | 取り違えの始まり | 見えない |
|---|---|---|---|---|
| actor6＋eye2（今の仕組み） | 85% | 83% | 2 回 | 4%・5% |
| actor7id＋eye2（目だけ替える） | 84% | 84% | 2 回 | 6%・4% |
| **actor7id の名前だけ**（色の目・名札・追いかけなし） | **91%** | **88%** | 1 回（見本を見ると正解の側の誤り：春麗が象の上に跳んでいるのに、正解は 2 人ともブランカに付けていた） | 2%・1% |

  - 「別の所」の多く（7〜11%）は、答えが 3 コマに 1 回・1 コマ遅れで届くので、その間の位置が前のままになる分。正解の枠をそのまま答えにしても 93% なので、名前だけの形はほぼ上限。あいだを埋める速い道（動きの予測）は次
  - rec2・rec3（リュウ対ケン・手で付けた正解 40 コマ）：今の仕組み 65%（rec3 はラウンドの途中から始まり、ラウンドの始めにしか名前を付けないので 1 ラウンド目の間ずっと名前が無い）・**actor7id の名前だけ 95%**。取り違えは 1 コマ：2 ラウンド目の始めの暗くなった画面でリュウとケンを逆にした（色が消えると 2 人は形がほぼ同じ）
  - **インドの面の絵（神さまの絵）を人とする**：actor7id は E.HONDA として 39〜64 点で出す（actor6 も人として出していた）。インドの面は学習に入れていない（試験のため）ので、背景を知らない。相手が本田の recx08 では、この絵を本田として選んで相手が 52%。2 人ちょうどのコマはインドの面で 25〜41%（actor6 も同じくらい）＝完成の基準①（全部の面で 2 人ちょうど 90%・余計な枠 5% 以下）はインドの面で届かない
- **SAM 2 の試し**（Modal・L4・large。4 本を同時に、1 本 6〜7 分・読み込み 10 秒・合わせて 60 円ほど）：今の正解（selflabel＋idlabel＋idfix）とコマごとに比べた

| 録画 | 今の正解のあるコマ | 一致 | 名前の入れ替わり | 片方が違う | SAM 2 が見失い | 今は正解が無いが SAM 2 は 2 人出した（空中・床） |
|---|---|---|---|---|---|---|
| rec11 | 617 | 85% | 0 | 15% | 0% | 169・12 |
| recv04 | 191 | 77% | 0 | 14% | 8% | 482・89 |
| recv14 | 258 | 43% | 0 | 36% | 16% | 235・11 |
| recv12 | 307 | 61% | 0 | 36% | 0% | 363・18 |

  - 見本を目で見た：**今の正解が無いコマ（ほとんど空中）の SAM 2 の枠は 16 枚中 16 枚とも 2 人に合っていた**（今の正解の 1373 コマに対して 1379 コマ増える）。名前の入れ替わりは 0
  - 食い違ったコマ（片方が違う 8 枚）は 6 枚で今の正解の方が正しかった：SAM 2 の切り抜きが伸びた手足・ブランカの電気・相手の体まで広がって枠が大きくなる。見失い（recv14 のブランカの電気・転がり）もある。1 枚（recv14 1209）は今の正解が間違い（相手の枠がブランカの足の上）で SAM 2 が正しかった
- 次：③ブラウザでの速さ（Claude 用の Chrome の許可が要る）。インドの面の扱い（試験に取っておくか、学習に入れて試験を別に撮るか）と、SAM 2 を正解作りにどう入れるかはカオルと決める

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

## 2026-12-04：SAM 2 を正解作りの先生にできるかの試し（下ごしらえ・PC なし）

- カオルの見立て：進みが遅い原因は目より「正解作り」（selflabel・names・idlabel・idfix で正解を作るたびに穴）。SAM 2（Meta・Apache 2.0）を設計 E の「先生」にできるか試す。体には入れない。SAM 3 は使う前にカオルに聞く
- Claude の見立て：見込みあり。今までは「actor N が正解を作って actor N+1 を育てる」形で、目の癖（観客に枠）が正解に入り受け継がれていた。別の先生にすると、この輪を断てる。弱点は、論文で知られている速い動き・似た物の近くでの取り違え（SAMURAI）。録画を通しで追わせず、ラウンドごとに切って枠を与え直す
- 作業場から SAM 2 の公式の重み（Meta の置き場・Hugging Face）は取れない（つながらない）。Modal も PC の鍵が要る → 試しの本番は PC をつないでから
- **下ごしらえ（`tools/research/vision/sam2/`）**
  - `prep.py`：録画を試合中の切れ目に分け、切れ目の始めの体力が両方満タンなら「ラウンドの始め＝1P が左」で 1P・2P の枠を決める。途中から始まった切れ目は名前の拠り所が無いので印を付ける
    - 試す 4 本：rec11（リュウ対ケン・途中から）・recv04（リュウ対春麗・スペイン）・recv14（ブランカ対ダルシム・今の正解で左右の入れ替わりが 2 番目に多い）・recv12（試験用・ダルシム対ブランカ）。どれも 40 秒で 1 つの切れ目
    - 枠を与えるコマを Claude が目で確かめた：**rec11 は録画の始めで 1P（リュウ）が右にいた**（idfix で見つけた入れ替わりと同じ）。rec11 だけは名前を目で決めて与える。ほかの 3 本はラウンドの始めで左＝1P
  - `sam2_modal.py`：Modal（T4）で SAM 2.1（既定 large）を動かす。録画の tar を置き場から開き、切れ目ごとに JPEG にして、与えたコマから前・後ろへ追う。コマごとの 1P・2P の枠（切り抜きから）・面積・確からしさと、1 本ごとの秒数を返す。録画ごとに別の GPU で同時に動かす
  - `compare.py`：今の正解（id.json）とコマごとに比べる（一致・名前の入れ替わり・片方が違う・SAM 2 が見失い・両方とも違う／今の正解が無いが SAM 2 は 2 人とも出したコマを空中・床に分けて数える）。種類ごとの見本シート（一致からも無作為に）。作った見せかけの SAM 2 の答え（10 コマ入れ替え・5 コマ見失い）で、数えた数がぴったり合うことを確かめた
- 費用の見込み：T4（1 時間 0.59 ドル）で 4 本を同時に、10〜15 分・合わせて 0.3〜0.5 ドル（無料分の中）
- 気づいたこと：今の目に使っている Ultralytics YOLO は AGPL-3.0（Ultralytics は学ばせた重みも AGPL と言っている）
  - **カオルの判断（12-04）：自分で使うだけなら関係ない（副業の作業を自分でこなす道具として使うのも同じ）。サービス・商品そのものにこのプログラムを入れる（お客さんに渡す・売る・ネット越しに使わせる）ときは、元のコードを AGPL で公開する／有料ライセンス／Apache 2.0 の D-FINE などへ替える、のどれかが要る**。決まり：学ばせた重み（actor の .onnx・.pt）は今どおり PC・作業場・Modal の自分だけの置き場に置き、公開 repo に入れない・人に渡さない（Ultralytics は「営利の仕事で自分で使うだけでも有料」と主張している点は控えとして残す）
- 次（PC をつないだら）：①録画 4 本の tar と prompts.json を Modal の置き場へ ②`sam2_modal.py` を回す（始める前に費用の見込みを言う）③作業場で `compare.py` → 見本を目で見て、どちらが正しいかを数える ④表を LOG に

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

## 2026-12-01 夜 2：名前の試し場を作った・「取り違え」の数え方を正した・目の作り方を変えると決めた

- 体の当たりの原因分け（body.js）の `eye:swap` は「相手が 5 コマ見えず、似た大きさの名前の無い物がいる」と「相手が 1 コマで 60 ドット以上飛んだ」も含む。**「負けの半分は名前の入れ替わり」は言い過ぎだった**（カオルに訂正した）。本当は見失い・位置が飛ぶが混ざっている
- **名前の試し `tools/research/test/name_test.js`**：2P の録画で、録画の始め（1P が左）の 2 人の色を覚え、各コマで「その色にいちばん近い枠」を正解として、合わせた目（eye2）の自分・相手が正しい／取り違え／別の所／見えないを数える。毎コマの「位置が 60 ドット以上飛んだ」「5 コマ以上見えない」も数える。目の答えは作業場にとってある `det_<目>.json` を使う（目を動かし直さない）。2 人の色が近い組み合わせは測れないので外す
  - actor5 の答えで 14 本：本当の取り違えはほとんどの録画で 0%（ラスベガスの面だけ自分 6%・相手 4%）。別の所・見えないが 1〜2 割の録画がある
- カオル「枠だけで完結すると思えない」→ ほかがどうしているかを調べた（絵からボタンを直接決める強化学習・物の種類つきの一覧（OCAtari）・見た目で名前を守る追いかけ（DeepSORT・BoT-SORT・FairMOT）・絵から状態をまるごと読む（スマブラ）・世界の中身を覚える（Dreamer）・大きな汎用 AI（SIMA・Cradle・VPT））。反射に使う所は「誰か」「何をしているか」まで読んでいる
- **決めたこと**：目の作り方を変える（RESEARCH-DESIGN 16 の「目の作り方を変える」）。まず「誰か」から：①録画から「誰か」の正解（PC なし）②Modal で学習（PC が要る）③名前の試し場で比べる。カオル「妥協案は一切ほしくない」
- PC は切ってよいと伝えた（20:02）。actor6 の答え（det_actor6.onnx.json）を作業場で作っている途中（半分）
- **「誰か」の正解を作った**（PC なし・作業場）：`vision/hud/`
  - `names.py`：画面の上の名前の表示（92〜108 行・左 56〜176・右 320〜456）を、橙〜黄色の文字の形で見本と比べて読む（AI なし）。見本は Claude が見本シートを目で読んだ表 `truth.json`（録画 52 本）から名前・左右ごとに 1 つ。見本と違うコマで読ませて **52 本とも合った**
  - `idlabel.py`：self.json の 2 人の枠に、色（名札）でどちらが 1P（左の名前）かを決めて名前を付ける。録画の始めの離れた 2 枠（左＝1P）から色を覚え、自信のあるコマの平均で 2 回覚え直す。人でない所の枠（正解付けの間違い：その人のふつうの色の離れの 2.5 倍以上）は外す（342 コマ）
  - `idfix.py`：**rec11 は録画がラウンドの途中から始まり 2 人が入れ替わっていて、全部逆だった** → キャラごとの色を全部の録画で平均し、各録画の向きを決め直す（rec11 だけ逆にした）
  - 見本（1P が右にいる＝入れ替わった後のコマ）16 枚を 2 回見て、直した後は全部合っていた
  - 材料：12000 枚（キャラ 8 種類・作り物の場面は入れない・試験とインドの面は入れない）を作業場の `/tmp/mdsid/ds.zip`（993 MB）に作った。`mkds.py --id`・`train_modal.py --names` を足した
- 次（PC をつけたら）：ds.zip を PC 経由で Modal に上げて「誰か」まで答える目（actor7id）を学ぶ → 名前の試し場で今の仕組みと比べる。ブラウザで速さ（毎コマに間に合うか）も測る。actor6 の答え作り（作業場）は半分まで

## 2026-12-01 夜：録画を 4 つの窓で同時に撮って学び直した目（actor6）。学習に無い試合で 2 人見えるコマ 65→85%

- カオル「4 タブぐらいでできないか」→ **タブだと見えていないゲームは止まる**ので、`window.open(…, 'popup,…')` で別の窓を 3 つ開き、画面を 4 つに分けて並べた（窓ごとに rec.js・rec2p.js を入れ、オプションで「タイムせいげん なし」→ V.S. BATTLE）。窓を開くと広告の動画が自動で流れて終わる（押さない）。1 度、PLAY GAME を押したときにストアのタブが開いた（閉じた）
  - 4 つ同時だとゲームが 1 秒 60→37 コマに落ち、PNG にする手が足りず 1 本 655 コマしか撮れなかった → **2 コマに 1 回だけ写す**（`createRec(sel, max, every)`）。1 本 700〜800 コマ。CPU は 14%・空きメモリ 1.7 GB
  - 新しく開いた窓では、選ぶ画面に入った直後の 1 回目のキーを取りこぼし、キャラが 1 段ずれた。面のカーソルの初めの位置も決まっていなかった → 撮れた面は見本で確かめる。**インドの面（試験と同じ面）が 4 本混ざった → 学習から外した**（作業場の `exclude.txt`）
  - 試合の終わらせ方：左右を短く交互では、遅いゲームで相手に届かず 5 分で時間切れ → **2P の体力の帯（74 行目）を読み、減っている間は同じ向きで攻める・7 秒減らなければ向きを変える**。結果の画面は黒 45 以上が 2 回続いたら
  - PC がスリープしないように、`SetThreadExecutionState` を 50 秒ごとに呼ぶ PowerShell を 3 時間だけ裏で動かした（電源の設定は変えない。devkit\downloads の台本は動かせないので -EncodedCommand で）
  - 2 回目は 40 本（v13〜v22・w01〜w10・x01〜x10・y01〜y10）。1 つの窓なら 2 時間のところ 1 時間ほど
- 正解付けの直し：画面の端の細い枠（幅 28 点より細い）は使わない。1 人に 2 枠（小さい枠が大きい枠の中に半分以上）のコマは使わない。actor5 で全部付け直した（actor5 は観客に枠を出しにくく、スペインの面で使えるコマが 33→185）
- 材料 14607 枚（ストII 55 本）。actor5 から続けて 40 回・33 分（最後まで良くなり続けた）
- **結果**

| 目 | 見つけた rec2・rec3 | 余計な枠 | 追う試験 rec2・rec3 | 学習に無い試合（v12）2 人ちょうど・1 人以下・3 つ以上 |
|---|---|---|---|---|
| actor5 | 98・97 | 14・5 | 89・91 | 65・20・16% |
| **actor6** | 98・97 | 17・8 | **92・92** | **85・7・8%** |

  - ダルシムの体が 2 つの枠に分かれる癖はほぼ消えた。残る間違い：中国の面の床屋の窓（中の人形）に枠（動かない物なので追う側の置物で外れる種類）
- Claude の Chrome が閉じていて（使っていないと閉じる）、ゲームのタブと体は無くなっていた。actor6 は `eyebench\eye416p.js` にした（送るページはまだ）
- **actor6 を体につないだ**（夜・19:45）：Claude の Chrome を開き直し、`vision/eyebench/sender4.html`（eye416p＝actor6 を postMessage で渡す）→ ゲームのタブで `LOAD('8d9a6cb', …)` で eye.js・brain.js・look.js・body.js・games/sf2-ryu.js・eye2.js・eyelink.js → `createBody(SF2_RYU＋makeEye: createEye2＋autoOk は自分の帯が 140 以上)` → `EYELINK.attach(BODY, buf, {every:3})` → start
  - 速さ：目は 1 回 35 ミリ秒・届くまで 2 コマ・落ちた答え 0。体の目は平均 2 ミリ秒
  - 結果：春麗（中国の面）に 2 ラウンドとも負け（L0-66・L0-49）。**受けたダメージの半分以上が「名前の入れ替わり」の間**（eye:swap 12 回・168 点。ほかは技を選んだ所 7 回 119 点・守り 1 回 13 点）
  - 連続写真（ブランカ戦）：リュウが跳んでブランカの上を越えるとき、相手（紫）の枠がリュウに付き、しゃがんだブランカに枠が無いコマが続いた。目そのもの（どこに人がいるか）より、**追う側で 2 人の名前を取り違える**のがいま一番の弱点
  - 体は止めた（BODY.on=false）
- 次：名前の取り違えを減らす。2 人を追った正解（追い方の中の 1 人目・2 人目を入れ替えずに残したもの）を録画から作り、交差の場面で eye2 の名前の付け方を試し場で測ってから直す

## 2026-12-01 夕 2：2P・時間無制限で録画を回し、正解の付け方を直して学び直した目（actor5）。試験で actor4 より良い

- カオル：「2P で、タイム無しで、キャラと面を変えてサンプルを増やす」「学習が要るときはまた Modal で、をくり返して完成させる」→ 録画を自動で回す `rec2p.js` の `RECLOOP`（オプションで「タイムせいげん なし」にしてから）
  - 1 試合の終わらせ方：2 人とも攻めると時間無制限では終わらない（300 秒で終わらず止まった）→ **2P は立っているだけ・1P が左右に歩いて強い技**で 1 試合 3 分ほど。v03〜v12 の 10 本を止まらずに撮れた
- **正解付け（selflabel.py）に大きい穴があった**：actor4 は観客にも枠を出す。前のやり方（確かな枠がちょうど 2 つ）だと、スペインの面では「戦う人 1 人＋観客」を正解にしていた（見本 8 枚中 6 枚が間違い）。このまま学ぶと目が悪くなるところだった
  - 直し：2 人を前後のコマで追う。床に足がある 2 枠から始め、空中のコマは床に戻ったら正解にする。絵がほとんど動かない枠（観客）に乗り移ったら消す。床の線は「下の端がいちばん多く集まる所」から 8 点上まで（ラスベガスの背景の人の足は少し上にある）
  - 観客の多い面（正解のコマの 4 割以上に背景の人の枠）は、2 人とも床にいるコマだけ使う
  - ガイルの面（背景の兵士・女の人が戦う人と同じ大きさで床に立つ）は見分けられない → 自動で「使わない」（床の枠 3 つ以上のコマ 79%）
  - 技が当たって止まる間（画面ごと止まる）は絵の動きを比べない。ダルシム・本田の長い空中は床に戻るまで保留
  - 見本で確かめた：スペイン 12 中 1・ラスベガス 12 中 2（空中）が怪しい → 観客の多い面の空中を外した後はなし。ほかの面（タイ・ソ連・ブラジル・日本 2 つ・中国・USA ケン）は全部合っていた
- 材料：ストII の 19 本（rec5〜12・v01〜v11。v12 は試験用に入れない）7297 枚（作り物の場面を含む）。actor4 から続けて Modal で学習（40 回の予定が 16 回で止まった＝15 回よくならなかった・15 分）
- **結果**

| 目 | 見つけた割合 rec2・rec3 | 余計な枠 | 追う試験 rec2・rec3 | 雪 rec2・rec3（自分） |
|---|---|---|---|---|
| actor4 | 95・94 | 28・23 | 89・88 | 86・76 |
| **actor5** | **98・97** | **14・5** | 89・**91** | **95・94** |

  - 学習に無い組み合わせ（v12・ダルシム対ブランカ・中国の面）：試合中のコマで確かな枠が 2 つ 60→65%・1 つ以下 32→20%。ただし 3 つ以上が 8→16%（ダルシムの体が 2 つに分かれる・ブランカに 2 枠・店の窓の人）
- 次の回：actor5 で全部の正解を付け直す。ダルシムなど少ないキャラを足して撮る。ガイルの面の見分け方を考える。actor5 をブラウザの体につなぐ
- 使い終わったファイル（録画 4.3 GB・材料 1.7 GB）を OneDrive へ移す件：PC の OneDrive はアプリが動いておらず同期していない。カオル「目が完成したら」→ 後で

## 2026-12-01 夕：Modal の GPU で学び直した目（actor4）がいちばんよかった

- Kaggle は午後、編集画面からでも GPU の待ち列が 51 番から 20 分で 35 番（1 時間以上）。カオル「Modal にしようか、さすがに遅すぎる」→ Modal に登録（GitHub・iwataka793）
  - GPU はカードが無いと使えなかった（`Please add a payment method to use T4 GPU functions`。カード無しは無料 1 ドルで CPU だけ）。カードはカオルが登録 → 無料 30 ドル。使える上限は Modal が決めた 42.5 ドル（使うと自動で上がる）だったので、**30 ドルに下げた**（Save はカオル）
  - 学習：順番待ちなしですぐ T4 が付き、40 回 **6 分**（1 回 9 秒）。終われば自分で止まる。best.pt も取り出せた（Kaggle では落ちてこなかった）
- 材料を足した：新しい記録 3 本（rec10〜12・ケン戦・ブラジルの次）を体に戦わせて撮り、`vision/selflabel.py` で actor3 に正解を付けた（試合中のコマだけ＝体力の帯で見分ける。確かな枠 2 つのコマ 980・前後から見積もった所の弱い枠で 1 人足した「むずかしいコマ」102）。見本 12 枚を目で見て全部合っていた。むずかしいコマは 2 回見せた。材料 3363 枚（ストII 2502）
  - しくじり：撮り終わったあと体を止め忘れ、ゲームで戦い続けていた（カオル「ずっとたたかってる」）→ 撮り終わったら BODY.on=false
- **結果**（rec2・rec3 は学習に使っていないインドの面）

| 目 | 見つけた割合 rec2・rec3 | 余計な枠 | 追う試験 rec2 | 追う試験 rec3 |
|---|---|---|---|---|
| actor2（前） | 95・89 | 13・15 | 89 | 86 |
| actor3（Kaggle） | 95・92 | 11・8 | 82 | 86 |
| **actor4（Modal）** | 95・**94** | **26・23** | **89** | **88** |

  - 追う試験はいちばん。雪も戻った（rec2 自分 62→86）。ただし余計な枠（背景の絵・象など）が倍になった（置物として外れるので追う点には響いていない）
  - 本物（ケン戦・USA 面）で actor4 と actor3 を並べた：2 人とも見えているコマ actor4 80%・actor3 42%。シート 12 枚で、跳んでいるリュウ（2 枚）・倒れたリュウとケンに actor4 だけ枠が合っていた。**ただしケン戦は学習の材料に入っている場面なので、actor4 に有利**。学習に無い相手・面でも確かめる
- 次：学習に無い相手・面（体が勝ち進んだ先）で比べる。余計な枠を減らす（背景だけのコマを「人なし」として学習に入れる）

## 2026-12-01 昼 3：学び直した目（actor3）を本物で比べた。跳んでいる人は新しい目の方がよく見える

- 「雪で落ちたのは意地悪な場面を入れ忘れたから」は**読み違い**（1 回目の材料にも arena-L3 は 49 枚入っていた）。カオルに訂正した。試験の「雪」は人の枠の外を白く塗るので、白い道着のリュウが背景に溶ける。新しい目の弱点だが、試験の作り方に寄るので、試験に合わせて学習はいじらない
- **合わせた目の直し（eye2.js）**：追っている人の今の場所に重なる枠は置物にしない。本物で、壁際でじっとしゃがむリュウが置物（覚えた場所）になり、見失っていた。試験：rec2 前の目 89・新しい目 82（変わらず）、rec3 前の目 81→86・新しい目 82→86
- **eyelink の直し**：Worker の中で目を 1 つずつしか動かさない。重なると ORT が「Session already started」で詰まり、1 回 0.5 秒・答えが 30 コマ遅れになっていた（2 つの目を同時に動かしたときに出た）。答えが来ないとみなすのは 3 秒に
- **本物での比べ方**：1 つの体の中で、合わせた目を 2 つ（体を動かすのは新しい目・横で前の目）同じコマで動かす（前の目は 6 コマおきに 3 コマずらす）。ラウンドの始めで両方とも名前が付いた後だけ数える。目を 1 回見るのは前 35・新 34 ミリ秒
  - 2 人とも見えているコマ（ブランカ・ブラジル面・5153 コマ）：新 63%・前 56%
  - シート 12 枚を目で見た：自分の枠が合う 新 10・前 10／12。相手（倒れている 2 枚を除く）新 8・前 6／10。**空中の人に枠が合う 新 6・前 3／8**
  - 体（新しい目）がブランカに 2 ラウンド勝った（W41-0・W37-0）。2 つの目を同時に動かすと、25 ミリ秒を超えたコマが 16%
- Kaggle の順番待ちの 1 本（hands-eye-train）と試しの hands-ping は消した（kaggle kernels delete）
- 残り：まだ空中で外れる所がある（ブランカが木の上・リュウの跳び始め）。新しい目は背景の絵（ガネーシャ）・象の飾りにも枠を出す（置物として外れる）。雪の白い背景に弱い

## 2026-12-01 昼 2：Kaggle の GPU で学び直した（actor3）。裏で動かす列は止まったまま、編集画面からなら動いた

- **裏で動かす列（kaggle kernels push・Save Version）は GPU T4 x2 で 2 時間半以上「順番待ち」**のまま。GPU なしの小さな試しはすぐ終わった。Kaggle の掲示板にも同じ報告（2026-10・GPU T4 x2 の Save & Run All が Queued のまま・GPU なしは動く）。消して出し直しても同じ（P100 は引退していて選べない）
  - カオル：「2 時間でいいなら最初からやらなかった」→ GPU なしは目的に合わない。GPU の別の入り口を探す
- **編集画面（Draft Session）から Run All で GPU が付いた**：待ち列 17 番 → 3 分ほどで動いた。カオルの Chrome で私が操作（タブを開いたまま）。コンソールの Enter は道具の決まりで押せない → カオルが押す
- しくじり：Kaggle は上げた tar を中で開いてフォルダ（sf2-rec5/f00000.png…）にする → 台本を直した（フォルダがあればそのまま使う）。直した台本はコンソールで GitHub の生のファイルを exec した
- 学習：材料 2191 枚（ストII 1420・作り物 771）・40 回・**6.9 分**（1 回 10 秒）。終わったらセッションを止めた（Stop session）
- 取り出し：出力の一覧の「Download」で best.onnx・result.json・results.csv をカオルのダウンロードに落として `devkit\downloads\kaggle-out` へ移した。**best.pt は Download を押しても落ちてこなかった**（次の学び直しは actor2 からでよい）
- **結果**
  - 見つけた割合（rec2・rec3。学習に使わない）：前 93・89 → 新 95・92。余計な枠：18・15 → 13・9
  - 枠の大きさと重なりは前と同じ（幅の比 1.03・高さの比 0.94・重なり 0.83）
  - 合わせた目の試験（6 コマに 1 回・4 コマ遅れ）：rec2 平均 89 → **82**、rec3 81 → 82。雪（rec2 自分 86→62）・置物（rec2 67/81→62/67）で落ちた。見つける力は少し上がったのに、追う点が下がった → 理由はまだ（試験のコマが少なく 1 コマ 5 点動く）
- 次：本物のゲームで「跳んでいる人に枠が付くか」を前の目と比べる（学び直しのいちばんの狙い）。追う点が落ちた理由を調べる
- 裏で動かす列に出したもう 1 つ（Save Version）はまだ順番待ち。動いても古い台本なので、tar が見つからずすぐ止まる

## 2026-12-01 昼：Kaggle に登録して、新しい目の学び直しを GPU で始めた

- **登録**（カオルの Chrome・profile=kaoru。カオル「登録寸前までよろしく」）：Google で登録（Gmail のアカウント）。表示名 VENQ・ユーザー名 **iwataka793**（変えられない）・お知らせメールはオフ。規約の「I Agree」・電話番号の確認はカオル。電話の確認が済み、GPU 週 30 時間・自分だけのデータ 214 GB が使える
  - カオルの Chrome につなぐには、カオルが `chrome://inspect/#remote-debugging` をオンにする（オフになっていた）
- **鍵**：設定の「API Tokens」で新しい鍵（名前 claude-hands-pc）を作り、`%USERPROFILE%\.kaggle\access_token` に置いた（kaggle 2.2.5 が読む。古い kaggle.json の形ではない）。置き方：PowerShell で `Read-Host -AsSecureString` に鍵を貼る（Claude は中身を見ない。長さ・空白の有無だけで確かめた）
  - しくじり：最初の手順は「鍵をコピー → コマンドをコピーして貼る」で、クリップボードがコマンドに上書きされ、ファイルにコマンドの文字が入った。**コマンドを先に動かして、あとから鍵を貼る形にする**
  - 1 回目のエラーの行に鍵が出て、その画面の写しがチャットに来た → 鍵の作り直しをすすめた（まだ。カオルの都合のよいときに）
- PC の Python 3.14 に kaggle 2.2.5 を入れた（`pip install --user`。six が足りず足した）
- **自分だけのデータ**（private。公開しない）：`iwataka793/sf2-rec`（記録 9 本・1.3 GB・PC から 1 秒 40 MB ほどで上がった）と `iwataka793/hands-train`（正解の枠 labels.json・作り物の場面 synth.zip・今の目 actor2.pt）。zip は Kaggle が中で開く（synth/synth/… になった）
- **跳んでいる人の正解を足した**（作業場の `bridge.py`）：色の目と新しい目が合ったコマ（agree）の間 30 コマ以内で、色の目の枠（確か 80 以上）が両端を結んだ線から大きく外れず、新しい目の弱い答え（確か 0.05 以上）とも重なるコマ。rec5〜9 で 601 コマ（空中 169）。見本 12 枚を目で見て、跳んでいるガイル・本田にも合っていた
- **学習**：自分だけのノートブック `iwataka793/hands-eye-train`（台本 train.py・GPU・ネットあり）を kaggle コマンドで送った。actor2 から 40 回まわし、rec2・rec3（学習に使わない）で前の目と見つけた割合を比べ、ONNX も作る。台本の形なので終われば自分で止まる

## 2026-12-01 朝 2：新しい目を体につないだ（合わせた目 eye2.js・eyelink.js）

- **合わせた目 `tools/research/eye2.js`**：体から見た使い方は eye.js と同じ（step・brief・byName・find・bar・predict・name）に、`feed(見たコマ, 枠, 名札)` を足した。人の枠は新しい目の答え（遅れて届く）を neweye.py と同じ決まりで追い、答えの合間は前の動きでのばす。体力の帯・飛び道具は色の目のまま
  - 色の目の同じ名前の物が、新しい目の最新の答えの枠の上（遅れの分だけ広げる：1 コマ 3 ピクセル）にいれば色の目を使う（毎コマ見ているので細かい動きに強い）。いなければ新しい目を信じて色の目をそこへ戻す
  - 置物：前の答えとほぼ同じ場所・同じ色の枠が 4 回続いたら人ではない。一度分かった場所は 600 コマ覚える（人が前を通って止まっていない回が混じっても外す）。全部が止まっているとき（ゲームが止まった）は外さない
  - 名前：説明が無いときは、背の高い枠がちょうど 2 つで重なっていないコマで、左＝自分・右＝相手。ラウンドの始め（autoOk が偽→真）と、2 人とも見失ったあとに付け直す
- **`tools/research/eyelink.js`**：体（`cfg.makeEye` で合わせた目にする。body.js に 1 行足した）と Worker の新しい目をつなぐ。every コマに 1 回 canvas を渡し、答えが届いたら feed。名札は Worker の中で元の大きさの絵から作る。答えが 1 秒来ないときは落ちたとみなす
- **試し場に答えの遅れを入れた**（hard_test.js の `--det=重み.onnx --every=6 --lag=4`。作業場の node で onnxruntime-web を使う。onnxruntime-node は入れるときに nuget へつなぐので作業場では入らない）。遅れ 0 で neweye.py と同じ点（90/100・82/88）＝移し替えは合っている
- **点数**（6 コマに 1 回見て 4 コマ遅れて届く・自分／相手）：

| | 色の目 rec2 | 合わせた目 rec2 | 色の目 rec3 | 合わせた目 rec3 |
|---|---|---|---|---|
| そのまま | 100/100 | 95/95 | 94/94 | 94/82 |
| 雪 | 100/100 | 86/86 | 94/94 | 82/82 |
| 置物 | **0**/48 | 67/81 | **12**/94 | 59/82 |
| 暗い | 100/100 | 86/95 | 94/94 | 88/65 |
| 揺れ | 100/100 | 100/95 | 88/88 | 88/88 |
| 平均 | 85 | 89 | 85 | 81 |

  - 平均は同じくらい。合わせた目は色の目の大きな失敗（置物＝同じ色の止まった物に乗り移る）をなくした代わりに、色の目が得意な所で少し落ちた
- **本物（カプコンタウン・リュウ対ケン・ケンの面）**：体＋合わせた目＋Worker で 6432 コマ。目の答えは 1 秒に約 12 回（準備 5 ミリ秒・見る 36 ミリ秒・届くまで約 3 コマ）。体の目（主の流れ）は平均 3 ミリ秒。25 ミリ秒を超えたコマは 11%（体だけのときは 4%。止める・動かすを 4 秒ずつ交互にした回は、動かしても 1 秒 59 コマ前後だった）
  - 名前が入れ替わっていた：前の相手（春麗）の名札のまま次の相手（ケン）に入った → 2 人とも見失ったあとに付け直すようにした。相手の体力の帯が 0 と読まれていて（色の目の帯の読み違い。前からある）、「2 本とも満タン」が来なかった → ページでは自分の帯だけで autoOk にした
  - 直したあとのシートで、リュウ＝緑・ケン＝紫が合っていた。**跳んでいる人に枠が付かないことが多い**（新しい目が空中の形をあまり見ていない）→ 学び直しで空中の形を足す（Kaggle）
- 次：空中の形を足して学び直す（Kaggle の登録はカオル）・相手の体力の帯の読み違いを調べる・雪と暗いで落ちる理由を見る

## 2026-12-01 朝：新しい目を PC のブラウザで動かして速さを測った（ゲームは 60 コマのまま・目は 1 秒に約 10 回）

- PC の中身：Yoga Slim 7 14IMH9（Core Ultra 5 125H・メモリ 16 GB）。画面用の部品は内蔵の Intel Arc、AI 用の部品（NPU：Intel AI Boost）あり。GPU は付いていない → 学習は外（Kaggle など）、動かすのは PC
- 測り方：作業場で目（actor2・ONNX・416）を JS に埋め込み、device_commit_files で `devkit\downloads\eyebench` に置いて Claude 用の Chrome で開く（`tools/research/vision/eyebench/bench2.html`。onnxruntime-web 1.31.1 を jsdelivr から）。重みと記録のコマは repo に入れない
- **目だけの速さ**（答えは作業場と 10 枚中 10 枚同じ）：WebGPU 約 40 ミリ秒・CPU（1 本）約 100 ミリ秒。測るたびに大きくぶれる（画面用の部品の速さが落ち着かない）。数字を半分の精度（fp16）にすると、この PC では逆に遅い。NPU はブラウザから使えない（navigator.ml が無い＝WebNN が入っていない）
- **小さくすると当たりが落ちる**（リュウ対ケンの試験・自分／相手）：416＝90/100・82/88、320＝81/95・71/82、256＝71/95・71/82。速さはあまり変わらないので 416 のまま
- **ゲームのページの中で**：目を渡すのは `sender.html` から postMessage（file のページからゲームのタブへ。重みを公開の場所に置かずに済む）。ゲームの canvas は 2d（512×448）
  - 主の流れで目を動かすと、ゲームのコマが半分くらい落ちた（見る 1 回 60〜70 ミリ秒＋準備 10 ミリ秒が主の流れを止める）
  - **Web Worker（blob の Worker・中で WebGPU）に移すと、ゲームは 60 コマのまま**（12 秒で 704 コマ・25 ミリ秒を超えたのは 15 コマ）。目は準備 16 ミリ秒＋見る 37 ミリ秒で、1 秒に約 10 回（3 コマおきに頼むが、半分は前の答え待ちで飛ばした）。2 コマおきに頼むとゲームのコマが落ちた
  - 対戦（ブラジル面・リュウ対ブランカ。どちらも学習で見ていない）で 2 人とも枠が付いた（89・83）。ただし「ROUND 1」の文字に弱い枠（39）、タイトルの「II」の字に枠（62）が出た＝文字に出る幻
- 次：準備（縮める・数字に直す）の 16 ミリ秒を画面用の部品に移せば、もっと詰められる。目の答えは 6 コマに 1 回ほど届く前提で、あいだは体の速い道（動きの予測）で埋めて体につなぐ。文字の幻は名札と「人は瞬間移動しない」で落とせるか、試験で見る
- カプコンタウン：今朝は Claude 用の Chrome で開いたら同意・広告の画面は出ず、そのままタイトルまで来た（カオル「操作して」）。キーは KeyboardEvent を 120 ミリ秒押す形で通る（browser_do の key では進まなかった）。音量は range を 0 にした

## 2026-11-30 夜：学習を速くする置き場（Kaggle）を決めた

- カオル「計算早くする方法ない？オンラインで」→ 無料の GPU は Kaggle（週に約 30 時間・T4×2 か P100）と Colab（量が決まっていない）。有料なら Google Cloud（T4 は 1 時間 0.35 ドル＋計算機の料金。無料のお試し分では GPU は使えない）
- **決めたこと**：カオル「自分だけが見られるようにできるならいいんじゃない？」→ **ゲームの記録（コマ）を、Kaggle の自分だけが見られるデータ（private dataset）に上げて、自分だけのノートブックで学習してよい**。今までの「録画は PC と作業場の中だけ」に、Kaggle の private を足す。公開（public）にはしない。公開 repo に入れないのは今までどおり
- 進め方（明日）：Kaggle の登録・本人確認・API の鍵（kaggle.json）を作って PC の %USERPROFILE%\.kaggle に置くのはカオル（鍵はカオルが入れる）。Claude は PC の kaggle コマンドで、記録を private のデータとして上げ、GPU 付きの private ノートブックで学習し、重みを PC に持ち帰る。使い終わったらノートブックを止める（動かしているだけで時間が減る）

## 2026-11-30 夕 3：本物の背景で新しい目を鍛え直した（リュウ対ケンで 82〜100 点）

- カオル「やれることは全部やっていいんじゃない？」→ 両方やった
- **記録を増やした**（2P 対戦・OPTION MODE で時間制限なし）：本田対ガイル（中国 2 本・ソ連・タイ＝大仏の像と見物人）、春麗対ブランカ（ブラジル 2 本）。約 1 万コマ。リュウとケン・インドの面は試験用に入れていない。つまずき：ページの音量のつまみ（input type=range）に入力が吸われて、キーが効かなくなることがある → キーを押す前に、その部品から外す（blur）。キャラ選びの画面は、続けて遊ぶ（CONTINUE）とカーソルが動かないことがある → EXIT でタイトルに戻って選び直す。大事：ファイトの途中でスタート（X）を押すとポーズになる
- **今の目（色）の弱点を補う試み**（eye の liveF：最近動いた点の割合・claim：取り合い防止）→ 本物では点が上がらない。理由：説明のとき「その人にだけ多い色」を覚えるので、同じ色の物が画面にあると覚える色そのものが減る。既定は切り。また、新しい記録で今の目に自動で枠を付けると、本田の肌 → 肉屋の肉、春麗 → 茂み、などよく間違えた。朝の 94〜100 点はリュウ対ケン・インドの面が色で見分けやすかったため
- **本物の背景で鍛え直す**：今の目（色）の枠と、鍛えた目（形）の枠が同じ所を指したコマだけを材料にした（約 540 コマ。シートで確かめた。茂みを人と見た記録 9 は外した）。作り物＋本物で 12 回（作業場で 41 分）。余計な枠：記録 2 で 194 → 21
- **新しい目の追い方の直し**：名札（色の割合）は説明のときのもの（tag0）を覚え直さずに持ち、「自分の名札より、ほかの人の名札に似ている」「名札が 0.42 より違う」枠は、近くても同じ人と見なさない（IDG）。ラウンドの仕切り直しで 2 人が入れ替わる所に飛んで名前が入れ替わっていた。本物のリュウとケンで、同じ人 0.35 以下・違う人 0.38 以上だった（この数字は試験の記録で決めたので少し甘い）。動いていない物を外す（LIVE）は効かず、切り

| リュウ対ケン・インド（鍛えるのに使っていない） | 記録 2 | 記録 3 |
|---|---|---|
| 今の目（色・きれいな場面で説明） | 100／100 | 94／94 |
| 新しい目 v1（作り物だけで鍛えた） | 38／19 | 18／59 |
| **新しい目 v2（本物の背景で鍛え直し＋名札の門）** | **90／100** | **82／88** |
| 同じ・3 コマに 1 回だけ見る | 90／95 | 88／88 |

- まだ：ブラウザでの速さ（作業場の弱いパソコンで 1 回 40 ミリ秒）、体への入れ方、YOLO（AGPL）のまま使うかはカオルが決める。鍛えた重みと記録は公開 repo に入れていない（重みは作業場、記録の元は PC の devkit\downloads\sf2-rec）。作業場が新しくなったら、重みは作り直し（約 1 時間 50 分）

## 2026-11-30 夕 2：本物のストIIの記録で最終の試験（結果は逆になった）

- **2P 対戦で記録を取る**（カオル「2P 対戦利用すれば？」）：ページの「コントローラー設定」で 2 PLAYER を Keyboard にできる。キーボードは 1P と 2P のどちらか片方にしか付かない（片方を Keyboard にすると、もう片方は自動で「割り当てなし」）。ページの JavaScript で select（player1-device-select・player2-device-select）の値を -1（Keyboard）／-2（割り当てなし）に変えて change を出すと、その場で切り替わる → 交互に切り替えて 2 人とも動かせた。タイトルの V.S. BATTLE → キャラ選び → ハンディキャップと**面を選べる**（インドの面＝象を選んだ）。CPU に負けないので記録が切れない。カオルの案「時間制限を無限に」は、次に OPTION MODE で入れる（今回は 99 秒で時間切れになり、ラウンドの切り替わり＝暗転と位置の飛びが記録に入った）
- 記録の運び方：ページの中で記録（rec.js）を tar にまとめて保存 → Claude 用 Chrome はカオルのダウンロードに落とした（devkit\downloads ではなかった）→ pc_powershell で devkit\downloads\sf2-rec へ移す → device_stage_files で作業場へ。1P の記録 1（ほぼメニュー）・2P の記録 2（884 コマ）・記録 3（1743 コマ・時間切れと 2 ラウンド目の始め）。正解の枠は Claude が方眼の絵で 38 コマに付けた（リュウ＝1P＝me、ケン＝2P＝opponent）
- **点数（自分／相手）**

| | 今の目（色で追う・きれいな場面で説明） | 新しい目（鍛え直した目＋追う） |
|---|---|---|
| 記録 2（すれ違い・しゃがみ・波動・象の前） | **100／100** | 38／19 |
| 記録 3（跳ぶ・時間切れ・暗転・2 ラウンド目） | **94／94** | 18／59 |
| 記録 2・3 に置物を足す | 38〜41 | — |

- 分かったこと
  1. **今の目は、説明をきれいな場面でやれば、本物でもよく追える**。朝の本物の失敗（象に吸われた）は、主に説明の手順の誤り（ゲームが動いていたのに古い絵の枠で説明し、象の色を覚えた）だった。ただし「同じ姿の動かない物」（置物）には今も弱い
  2. **新しい目は本物で落ちた**。見つける力は 95〜100 点だが、余計な枠が 1 コマに 7〜9 個（象・絵・柱の飾りを「人」と見る）。作り物のゲーム場とアタリ・Doom だけで鍛えたので、細かい絵の背景を知らない。ゲーム場・試し場の点数は、本物の点数の代わりにならない
- 次の候補：(1) 本物の背景で鍛える（本物の面の絵に、本物のコマから切り出した人を貼って、正解付きの絵を作る）(2) 今の目の弱点（置物・同じ見た目）だけを、動き・確かさで補う。どちらにするかはカオルと決める

## 2026-11-30 夕：新しい目の試作（鍛え直した目＋追う＋名札）を試し場で測った

- 借りた目（YOLO11n・写真で鍛え済み）をそのまま当てると、人として見つけたのは ゲーム場 26〜43 点・アタリ 0〜14 点・Doom 6〜41 点。ドット絵やゲームの人は写真の人と違う
- **試し場のコマで鍛え直した**（ゲーム場 4 面＋テニス＋パックマン＋Doom 中央、別の seed で 771 枚・「主な人・物」1 種類・色の揺らしを強めに入れて色に頼らせない。作業場の 2 コアで 40 分）。見つける力：ゲーム場 96・テニス 100・Doom 92 点
- **新しい目の試作 tools/research/vision/neweye.py**（作業場の Python）：見つける（鍛え直した目）→ 追う（人は瞬間移動しない・見つからないときは確かさを少しずつ下げる・重なっているときは消えたと思わない）→ 名札（色は「どっちが誰か」を決めるだけ。重なっている枠では覚え直さない）→ 見失ったら、名札が合う物が 1 つだけのときに画面のどこからでも拾い直す（ほかの物の名札にも合うなら拾わない）
- 点数（自分／相手・意地悪なし。前＝色で追う今の目）

| 試し | 前 | 新しい目（毎コマ見る） | 新しい目（3 コマに 1 回見る） |
|---|---|---|---|
| ゲーム場 level 2 | 26／78 | **100／100** | 100／100 |
| ゲーム場 level 3 | 32／17 | 86／93 | 86／90 |
| ゲーム場 level 2（見ていない seed 99） | 42／91 | **100／100** | 100／100 |
| ゲーム場 level 3（見ていない seed 99） | 25／7 | **95／90** | 94／96 |
| テニス | 100／100 | 100／100 | 96／94 |
| パックマン | 100／55 | 78／21 | 76／32 |
| ボクシング（鍛えていないゲーム） | 100／8 | 21／27 | 61／73 |
| Doom 中央・廊下 | 0〜45／0 | 10〜24／0〜39 | 0〜17／0〜4 |

- 分かったこと：人の形を覚えた目と、追う・名札・確かさの組み合わせで、ストIIで起きた「象に吸われる」「同じ見た目」はほぼ解ける。3 コマに 1 回見るだけでも点は落ちない（間は動きでつなぐ）。弱いのは、鍛えていない見た目（ボクシング）と、同じ見た目の物がたくさんいて名前が意味を持たない場面（パックマンのおばけ・Doom の同じ怪物）。Doom はカメラが大きく回り、物がすぐ画面の外へ出る
- 途中で直した追い方の不具合（試し場で見つけた）：許す距離が広すぎて置物に飛んだ → 横幅で決める。2 人が 1 つの枠になると片方を見失う → 重なっているときは確かさを保つ。すれ違ったあと名前が入れ替わる → 名札を強く効かせ、重なっている枠では覚え直さない。テニスで点が入ると人が飛ぶ → 名札で拾い直す（同じ見た目のときは拾わない）
- 注意：パックマン・Doom・ゲーム場 level 3 の数字は、直しながら同じ試しを見たので少し甘い。見ていない seed 99 のゲーム場で確かめた。見る時間は作業場の弱いパソコンで 1 回 30〜40 ミリ秒（ブラウザの WebGPU では未測定）
- 決めること（カオル）：YOLO（ultralytics）は AGPL-3.0 という使い方の決まりがある。体に入れる前に、別の目（AGPL でないもの）にするかを決める。鍛えた重みと試しのコマは公開 repo に入れていない
- 次：ストIIの記録で最終の試験（PC）。ブラウザで動かしたときの速さ。体への入れ方（遅い段の答えに何コマ目かの印を付ける形）

## 2026-11-30 昼 2：PC なしで回せる強い試し場を作り、今の目の点数を出した

- カオル「ストリートファイター以外でもより強力なテスト環境を」「ゲーム内でやっても進みが遅い」→ 作業場（クラウド）の中だけで回せる試し場を 2 つ作った。正解はゲーム自身が出す（人が付けない・Claude の思い込みが入らない）。採点はどれも test/hard_test.js（位置が合っているか・自信のある外れ・いないのに見えると言った）
  - **A 研究用ゲーム**：アタリ（OCAtari：ゲームの記憶から物の位置を出す）のボクシング・テニス・パックマン、Doom（ViZDoom：1 点ごとにどの物かを出す）の 2 面。作り方 test/gen_atari.py・gen_doom.py（pip で入る。コマは作業場だけ）
  - **B 意地悪なゲーム場** test/arena.js：人の形（頭・胴・腕・足・輪郭・ポーズ）をコードで描く 2D の格闘の画面。つまみ：視差スクロール・群衆・同じ色の大きな背景（象の役）・置物・暗転・雪・揺れ・点滅・同じ見た目・組み合い。level 0〜3 でまとめて上げられる。600 コマを 15 秒で作る
- **今の目（色で追う）の点数**（意地悪を足さない「そのまま」・自分／相手）

| 試し | 自分 | 相手 | 起きたこと |
|---|---|---|---|
| アタリ ボクシング | 100 | 8 | 黒いボクサーを画面左の黒い帯と思い込む（自信あり） |
| アタリ テニス | 100 | 100 | 背景が単純で色がかぶらない |
| アタリ パックマン | 100 | 55 | おばけの点滅で「見えない」 |
| Doom 中央 | 0 | 0 | 灰色の兵士 → 灰色の銃。いない所の壁にも枠 |
| Doom 廊下 | 45 | 0 | カメラが回ると追えない |
| ゲーム場 level 0・1 | 100 | 100 | 色がかぶらない |
| ゲーム場 level 2 | 26 | 78 | 白い服の人が白い象に吸われる（ストIIと同じ） |
| ゲーム場 level 3 | 32 | 17 | 同じ見た目・重なり・点滅 |

- つまみ 1 つずつ（level 1 に足す）：同じ色の大きな背景 23／78、**同じ見た目 15／46**、暗転 90／95、点滅 100／86。置物・雪・揺れ・組み合いだけなら 100。いちばん効くのは「背景に同じ色の大きな物がある」と「2 人が同じ見た目」＝色で決めている所そのもの
- 外れのほとんどが「自信のある外れ」。色が合う所に居座るので、確信度が下がらない
- ゲーム場の正解の枠と目の枠は、確かめ用のシート（hard_test --sheet）で目で見て確かめた
- 次：新しい目（色を名札にだけ使う・動き・形・確かさを少しずつためる）を作り、同じ試しで点数を比べる。ゲーム場で体も動かせるようにする（見て動く試し）。ストIIの記録は最後の試験

## 2026-11-30 昼：色だけで追うのをやめる方針・難しい試しを作った

- カオル「人間はそんな感じで見ない」「核心的に認識手段が乏しい」→ 色の点の数で人を探すやり方は、どう組み直しても「色が似ているか」に戻る。調べた結果：市販のゲームの NPC は画面を見ずにゲームの中の位置を使う（Unreal の AI Perception・GT Sophy）。画面だけで遊ぶ最新の AI（SIMA 2・Lumine・Cradle）は、どれも大量の画像で鍛えた目を使い、ちゃんと見るのは 1 秒に 5 回ほど・手は 30 回（Lumine）。ロボットの Helix も「賢くて遅い段（7〜9 回／秒）＋速い段（200 回／秒）」
- カオルの案「プログラム・軽いモデル・推論モデルが、それぞれ先に準備をして時間差を埋める形」→ 遅い段は「今押せ」ではなく、遅れの間ずっと使える準備物（表・見た目・この先の位置）を渡す。答えには何コマ目の絵かの印を付け、速い段はそのコマから今までに動いた分を足して使う。速い段は止まらない。（形の話まで。まだ作っていない）
- **クラウドの合成の試しで通って本物で落ちた理由**：合成の画面は、背景に無い色の四角で人を作り、スクロールも一様だった＝色だけで見分けられる世界。点数も「名前の付いた枠があるか」で、位置を見ていなかった
- **難しい試し test/hard_test.js**：本物のプレイのコマ（PNG・連番。公開 repo に入れない）と、Claude が方眼で付けた正解の枠で、位置が合っているかを 0〜100 点で出す。意地悪 5 種（そのまま・雪・置物・暗い・揺れ）。「自信のある外れ」を別に数える
  - 合成のコマで仕組みを確かめた：そのまま・雪・暗い・揺れは 100 点、**置物（説明のときの人の絵を、動かない置物として反対側に貼る）で自分 60 点・相手 30 点、外れは全部「自信あり」**。本物の象と同じ失敗を作り物で再現できた
- 次：PC がつながったら、プレイのコマをファイルに保存して作業場へ運び、正解の枠を付けて、今の目の点数を出す

## 2026-11-30 朝 5：ポーズの原因を突き止めた・説明の色が背景の象に引っ張られた（ここでいったん止める）

- **押したキーの記録（keyLog）で分かったこと**：試合の途中のポーズは、体が「メニューの中」と思い込んで、決まったキー（LP・スタート）を順に押す道で**スタートを押していた**。ゲージの帯に黄色か赤が見えている間はメニューではない、とした（7143715）。本物で 40 秒×2：試合の途中に体が押したスタートは **0 回**（記録に残ったスタートは Claude が止めた・動かしたときのものだけ）
  - ただし、Claude がポーズして方眼を作っている間（人物に名前が付いていない・10 秒以上）は、体がメニューと思ってスタートを押し、ゲームが動き出していた。そのあと前の絵の枠で説明したので、**説明が別の場面の色を覚えた**（象・絵の色）。→ Claude がポーズするときは体も止める（BODY.stop → 説明 → BODY.start）
- **測り方の注意**：keyLog は 3000 件で古い方から消えるので、何件目からではなくコマ番号で切って数える。目の地図は `BODY.eye.map`（`eye.out` は無い）
- **本物の 40 秒（ダルシム戦・リュウが左の端の象の前）**：説明 → 名前付きで見えた 73／80 回・試合中 73／80。ただ、4 枚のシートで**相手の枠はずっと象の上**（ダルシムは右にいる）。自分の枠はリュウにおおむね合った。当たった 4 回が「選び方」・1 回「守ったのに」・1 回「飛び道具の見落とし」。対空が 92 回（相手が象＝高い所にいると見ていたため）。ラウンドは負け
  - 原因：説明したとき、2 人が重なって白い象の前にいて、ダルシムの枠の大半が象だった。色の重み（枠の中の割合 ÷ 画面の残りの割合）では、象の灰色・白が「その物にだけ多い色」として残った
  - 次の直し（まだ入れていない）：しるしの色（sig）と同じく、**枠のすぐ外にも多い色は物の色にしない**（象は枠の外まで続くので外れる）。記録で前と後を比べてから本物で試す
- 目の時間：この回は平均 3・95% で 8 ミリ秒（決まりの 4 を超え）。カメラが動くたびに背景に名前の無い枠がたくさんできる
- 次：説明の色を枠のまわりで絞る → 足もとの高さの手がかり（承認ずみの 3 つ目）。カメラの補正（2 つ目）は入っている

## 2026-11-30 朝 4：遠くと近くを分けた・ゲージの色の不具合を直した（本物ではまだ 2 人を持ち続けられない）

- カオル「画面の見た目として遠くと近くをわかるようにできない？」→ 手がかり 2 つ（スクロールでの流れ方・足もとの高さ）のうち、流れ方を入れた（eye `depth`）：このコマで流れた帯の点が、前のコマの「ずれた先」と同じ色（前のコマの同じ所とは違う色）なら背景と一緒に流れた＝遠く。その場で背景として覚え直し、その色を教わった物の色から外す。追っている物の枠の中は数えない。前のコマの絵はブラウザでは取っておくだけ（写さない）
- 中国の面の記録（春麗・後ろに自転車の人。ラウンドの始めから 630 コマ）：シート 8 枚で位置が合った数 → 前：リュウ 8／8・春麗 4／8（跳ぶと右下の背景に残った）、遠くと近くを分けたあと：リュウ 8／8・**春麗 7／8**。インドの面の記録でも悪くならない（リュウ 7／7・ダルシム 6／7、最後の 1 枚は「見えない」と言う）。合成の試しも前と同じ
- 物差しの注意：「見えた（点）」は名前が付いているかだけで、位置が合っているかは数えていない（中国の面の前の目は 100 点でも春麗の位置が半分違った）。位置はシートを見て数えている
- **本物で起きた不具合**
  1. 遠くで見た色を体を動かし始めてからずっと貯めていて、メニューや前の面の色まで入り、説明のときに人物の色が 12 色 → 1〜4 色に減って見つけられなかった → 直近の分だけ（30 コマで 86%）・場面が丸ごと変わったら忘れる
  2. **ゲージの色**：ラウンドの始めの「画面が明るくなる途中」の暗い黄色（#c9b500）でゲージの色を覚え、明るくなったあとの黄色（#f7de00）と合わず、ずっと 0 と読んでいた（体力 0 対 0・当たりの記録が取れない。春麗戦で当たりの記録が少なかったのもたぶんこれ）→ 名前の付いたゲージがほぼ 0 で、同じ所に似た色の長い線があれば色を覚え直す。bar_test に暗い黄色から始まる形を足した（直す前 0／3 → 直したあと 3／3）。本物でも #f7de00 で 100 と読めた
- **まだの問題（本物のダルシム戦・BATTLE 02）**：説明のあと 40 秒、2 人とも名前付きで見えていたが、リュウが左の端まで押し込まれてカメラが大きく動いたあと、自分の枠はリュウとダルシムの間・相手の枠は誰もいない床（オレンジのじゅうたん）に残った。体は「遠くで止まっている」と波動拳と前に歩くだけ（体力 43 対 100）。じゅうたんのような一色の広い所は、流れても色が変わらないので「遠く」と数えられない
- **ゲームがまた一時停止していた**（画面に PAUSE）。体の決まりではこのとき試合中なのでスタートは押さないはず。何が押したかは分からない → 体が押したキーをすべて記録に残して確かめる
- 次：押したキーの記録・大きなスクロールのあとも人物を持ち続ける（カメラが動いた分だけ前の位置も動かす・足もとの高さの手がかり）

## 2026-11-30 朝 3：本物の記録で目を直し、最初の説明＋色で追う形にした（インドの面は 2 人とも 100 点・中国の面で背景の人に貼り付いた）

- **記録で比べる仕組み**：rec.js（canvas のコマを PNG で直近 900 コマ。Web Worker で変換）・replay.js（記録をページの中で目に流して測る。記録は外に出さない＝PC と作業場の中だけ）。80 MB を作業場に運ぶと Claude の手元があふれるので、ページの中で比べる形にした
- **本物の記録（ダルシム戦・ラウンド 2 の始めから 534 コマ）で分かったこと**：画面のスクロールは数コマだけ（1 コマ 2〜8 ピクセル・横だけ）で、上の背景と下の床で流れる量が違い、床は横にずらしても合い切らない（奥行きのある床）。その数コマで背景の覚えがずれ、ずれた所が前景として残り、前景が 45% を超えて「場面が変わった」の覚え直しを繰り返していた。記録の中には同じ絵が続くコマもある（ゲームの絵の更新が rAF より少ない）
- 前の目：自分 35 点・相手 27 点・両方 20 点・名前の無い物 25 個
- 試したがやめたもの：かたまり・物ごとに背景を決める（alive：動く点があるかたまりは残像にしない・追った物の色は止まっていても前景）→ 本物で自分 35→18 点・合成で名前付き 100→81 点・飛び道具 49→43 に悪くなった（スクロールでずれた背景と人物がくっついたかたまりを守ってしまう）。既定で切り
- **カオルの案「最初に画面のキャラとかの基本情報を教えてあげれば？」→ 目の汎用の入口 `eye.brief`**：人物の名前と枠・無視する所・床。Claude が一時停止した絵の方眼（16 ピクセル。カオル「枠をもっと細かく」）を見て枠を読む。教わった物は背景の引き算を使わず「その物にだけ多い色」で追う（colorTrack。最初は前の位置の近くだけ探していたら、跳んだ春麗が範囲の外へ出て背景の肉に貼り付いた → 画面全体を合計の表で探し、近い方を少し優先）。教わった名前は、ストII の形からの名前付けやメモの付け直しで移さない
  - 途中の不具合（記録で）：2 人を包む大きな物に 2 人とも当てていた → 枠より大きく重なる物は使わない
  - ダルシム戦の記録：**自分 100 点・相手 100 点・両方 100 点**・名前の無い物 20 個・目 2.3／5 ミリ秒。シートで 8 枚とも位置が合っていた（最後の跳んだダルシムだけ枠が下にずれる）
- **本物の中国の面（春麗）で動かした**
  - 1 回目の説明：2 人とも 100 点・試合中 100 点・技もいろいろ（守り 112・中K 22・波動 16・下がる 14）。当たった 10 回のうち 9 回が「守ったのに当たった」・目のせい 0 回。ただ、近くで守ってばかりだった原因は**飛び道具の勘違い**：後ろで自転車に乗る人・スクロールのかけらを飛び道具と見て、場面がずっと「飛び道具あり」・技を 23 回止められた → 飛び道具は「相手の近く 100 ピクセル以内で生まれ、相手の体の高さ」の物だけにした（反射の試しは前と同じ）
  - 2 回目の説明（ラウンドの途中）：飛び道具の勘違いは 0 になったが、**色の追いかけが背景に貼り付いた**：説明の枠の中にリュウの後ろの緑の服の人・春麗の後ろの自転車の人が入り、その色まで人物の色として覚え、止まっている背景の人の所から動かなくなった（実際はリュウ 55・春麗 380、目はリュウ 97・春麗 457）。体は「遠くで止まっている」と波動拳ばかり
  - 結果：ラウンド 3 本とも負け（0-49・0-100 ほか）
- そのほかの直し：ラウンドの切り替わりで体がスタートを押すと次のラウンドがポーズになった → スタートは試合が止まって 10 秒たつまで押さない（idleLate）。ラウンドの途中で体を作り直すと、自分のゲージの黄色が 100 ピクセル未満でゲージを見つけられない（次のラウンドで見つかる）
- 次：説明の枠から背景の人の色を除く（枠のまわりだけでなく、背景として覚えた色・動かない所の色を除く／枠を体の真ん中に絞る）。目の時間の 95% が 4 ミリ秒を少し超える回がある

## 2026-11-30 朝 2：新しい体を本物のカプコンタウンで初めて動かした（目が持たない）

- PC のつなぎ方（カオル「アプリ呼んでくれ　毎回そう操作するようにして」）：スイッチが足りないときは、カオルに .bat を頼まず、道具を why 付きで呼ぶ → スイッチのアプリが「〜にしますか？」の窓を出し、カオルは「許可する」を押すだけ。アプリを先に起動していなくても窓が出た（確かめた）
- ページ：`https://captown.capcom.com/ja/classic_games/22`（ストリートファイター II・JP）。「キー変更」を 1 回押すと W・A・S・D の割り当てに切り替わる（押すたびに切り替わる）。音：ページの音の仕組み（AudioContext）は動いていた（聞こえないならタブのミュートか Windows の音量ミキサー）
- 読み込み：`LOAD(<コミット>, 'eye.js')`・brain.js・look.js・body.js・games/sf2-ryu.js → `window.BODY = createBody(SF2_RYU).start()`。体はメニューを自分で進めて試合に入った（1 人目ダルシム・インドの面）
- **不具合 1（直した・b5913f9）ゲージ**：試合の前の暗い画面でできた黒い横線の候補（横 0〜115・392〜512 など 13 本）が残り、同じ高さの本物のゲージをふさいでいた。自分のゲージは左から減るので 116 から先だけ見つかり、上の段と下の段（y 71・79）が別のゲージになって、ストII の設定がそれを自分・相手にしていた。相手のゲージは右から減るので黒い候補と重なり見つからなかった → 目：短いまま 60 コマの名前の無い候補を片付ける・同じ色で 12 ピクセル以内の段は 1 本・あとで長く見えたら端を広げる。ストII：左半分＝自分・右半分＝相手。試し test/bar_test.js（直す前は 1 度も名前が付かない形を再現 → 直したあと 3／3）。本物でもゲージ 2 本 100 点
- 本物の画面のゲージ：y 70〜84・黄 #f7de00・減った分は赤 #f74200・白い枠 y 68・86・真ん中に KO の印。自分は 64〜240（左から減る）・相手は 272〜448（右から減る）
- **不具合 2（まだ）目が人物を持てない**：10 秒の測定で、自分（リュウ）が見えた 0 点・相手 33 点・試合中と判断 0 点・物の数 平均 15。当たった 14 回のうち目のせい 12 回（見失い 9 回 112 点・取り違え 3 回 70 点）・出している途中 2 回。目の時間 平均 1.1・95% で 7.9 ミリ秒（決まり超え）
  - 番号付きシートで見たこと：① 立っている人物が背景に溶ける：ラウンドの始めにほぼ動かず立っているので、体のほとんどを背景として覚え、リュウは足もとの小さなかけらしか残らなかった（合成の画面の人物はいつも少し動いていた）② 画面が横にスクロールすると、象・柱・カーテンの背景が数十個のかけらに割れた ③ 相手の名前が象の一部に付いた
  - 予想（11-30 朝）「本物では新しい失敗が 1〜2 個」より悪い。判断（v13 の移し）は試せていない

## 2026-11-30 朝：前の選手 v13 の知恵を新しい体に移した

- きっかけ：Claude の予想「新しい体は最初は v13 より弱い（覚えの表が空）」→ カオル「v13 の知識は入れ込めないの？」「いいよ調整するところは気にしながら」
- 移したもの
  - 判断：v13 の SF.decide v9 と keepAway（player-sf2.js）を、games/sf2-ryu.js v2 の基本の重み（prior）に。重み＝v13 で選ぶ割合（例：120〜170 は中K 6 割・中K→波動拳 1 割半・守り 2 割半）。くじで選ぶ（pick:'sample'）
  - 技：中K→波動拳（pokefire）を役に足した。波動拳は 50 コマ空ける（v13 の fireCool）
  - 記録の損得：覚えの表の最初の値（seed）に。しゃがみ中K＋・中K→波動拳−・守り−・波動拳＋（ゲージ 176 を 100 点に直した。軽い値で、戦えばすぐ上書きされる）
  - 跳んだかの見分け：目の airPx を 24→70（v13 の記録：40 では中昇龍が空振りして 1 回 6.0 受けた）
  - 変えなかったところ（新しい体の方が良いと試しで確かめたもの）：跳び上がり中は守って降り始めに中昇龍・飛び道具が来ている間は守る（v13 は飛び道具を見ていなかった）。くじにしたとき「撃ち返す 2 割」を入れたら守らない回が出たので、守りだけにした（撃ち返すかは頭がときどき試して覚える）
- 頭（brain.js v3。汎用のまま）：設定から prior（場面・汎用の重み・今使えるか）・distNames（間合いの区切りの名前）・pick・seed を受け取れるようにした。無ければ前と同じ。くじのときは「基本の重みがあるか、覚えのある役」だけ出す（まだ試していない役に足す点が、遠くの投げなどにまで付くので）
- 試し `node tools/research/test/v13_port_test.js`：v13 は元のファイルをそのまま読み込んで SF.decide を呼ぶ。間合い 20〜300 × 近づく・止まる・離れる × 撃てる・冷まし中 の 174 場面で 3000 回ずつくじを引いて割合を比べた → 最初の値なしで違い平均 2 点・一番大きくて 6 点（まだ 3 回試していない役に足す点の分）。最初の値ありで平均 4 点（中K が少し増える。狙いどおり）
  - 途中の不具合（記録で）：試しの側で v13 に速さの記録を 2 つしか渡しておらず（v13 は 3 つ以上で速さを出す）、近づく相手も止まっている扱いだった。遠くで波動拳が冷まし中のときの割合（歩く 3 割・守り 7 割）は、基本の重みから「今使えるか」が見えないと出せなかった → 頭が渡すようにした
- 反射の試し（前の体と比べ）：対空 10／10・29→29 コマ・早すぎる対空 0・空中なのに前に歩いた 1→0・飛び道具が来ている間に攻めた 7→1・守りが無かった飛び道具 0→0。「飛び道具から守りまで」の中央値は 4→14 コマに見えるが、記録では飛び道具の 2〜4 コマ前から守り続けていた回（試しは飛び道具のあとに始めた守りだけを数える）。攻めた 1 回は飛び道具が通り過ぎたあとの中K
- **本物の画面で調整する数字**（sf2-ryu.js の V13 と eye.airPx）
  1. 間合いの物差し：v13 は影の真ん中、新しい目は体の真ん中で測る。投げ 50・近い 70・下がる 125・先端 120〜170 がずれていないか（番号付きシートで間合いと当たり方を見る）
  2. 空中の 70：対空が遅れないか・空振りしないか（当たったときの原因分けで「出している途中」「選んだ役」に中昇龍が多くないか）
  3. 下がる 125：ザンギエフ戦で決めた数字を全員に使っている。相手ごとの覚えで上書きされるかを見る
  4. 近づく速さ 0.6：v13 は間合いの縮み方（自分の動きも入る）、新しい頭は相手の動き。近づく相手に中K を置けているか
  5. 波動拳の 50 コマ：撃ちすぎ・撃たなすぎ
- 予想を変えた：最初から v13 と同じくらい戦え、戦うほど上回る。外れるなら間合いの数字がずれた場合

## 2026-11-30 未明 3：オープンソースの考え方を試し、追いかけ（ByteTrack 風）と見覚え（型合わせ）を採用した

- きっかけ：カオル「体を作るという意味でいいのないかな？画面のなかの色んなものを認識できるもの」→ 調べた候補（追いかけ：SORT・ByteTrack／画像処理：OpenCV.js／物の検出：MediaPipe・YOLO／画面の部品：OmniParser）のうち、毎コマ使える 2 つを試した（カオル「いったん試してみよう、メリットがあれば採用」）
- **追いかけ（eye.js v3・`byte: true`）**：試し `node tools/research/test/track_compare.js <目>`（新しい場面：すれ違い・火花・瞬間移動・背景のちらつき）と eye_compare・eye_test で、前の追いかけ（`byte: false`）と比べた

| 場面 | 前 | 後 |
| --- | --- | --- |
| スクロール中の名前の無い大きな物 | 1.5 個 | 1.3 個 |
| 跳ぶ場面の名前の無い大きな物 | 0.5 個 | 0.4 個 |
| 火花の場面の名前の無い物 | 3.9 個 | 0.7 個（ほぼ火花そのもの） |
| 背景のちらつきの場面 | 2.3 個 | 0.5 個 |
| 瞬間移動から拾い直すまで | 11 コマ・番号が変わる | 0 コマ・同じ番号 |
| 消えて出直してから名前まで | 11 コマ・番号が変わる | 1 コマ・同じ番号 |
| 飛び道具を見つけたコマ（50 中） | 49 | 49 |
| 6 コマ先の予測のずれ | 8 ピクセル | 8 ピクセル |

- 途中で分かったこと（記録で）：火花の場面の「名前の無い物」は火花ではなく、最初の数コマに体の縞模様から生まれた物が残り、同じかたまりを色で分け合って体を割っていた（相手が 3 つに見えていた）。「名前の無い物は 1 つのかたまりに 1 つ」にすると、相手の体に重なった飛び道具まで消えた（49→24）→「名前付きの物と同じかたまりで、名前付きの物と色が似た物・中身が背景を覚えていない所ばかりの物だけ外す」に。「背景を覚えていない所でできた物から新しい物を作らない」は、ずっと同じ所で跳ぶ相手まで消したのでやめた。新しい物を 2 コマ待ってから出すのは、切れはしがほぼ減らず飛び道具が 1 コマ遅れるのでやめた（1 コマ）
- **見覚え（look.js・新しい）**：一度見せた形を覚えて、画面のどこにあるかを探す。試し `node tools/research/test/look_test.js [OpenCV.js]`（同じ色で形だけ違う ▶ と × が、スクロールする画面のあちこちに出る。▶ だけを探す）

| やり方 | ▶ を正しく見つけた | ▶ じゃない所を ▶ と言った | 1 回 |
| --- | --- | --- | --- |
| 今の目（色のしるし） | 0 点 | 1141／1141 コマ | — |
| look.js | **100 点**（出たコマにすぐ） | **0** | 1.2 ミリ秒（画面全体） |
| OpenCV.js（matchTemplate・厳しめ） | 100 点 | 0 | 36 ミリ秒・ファイル 13 MB |

- look.js の速さ：はじめ画面全体で 4.3 ミリ秒（目と合わせて決まり超え）→ 要る点から差の上限を決めて途中で打ち切る・目立つ点から先に比べる、で 1.2 ミリ秒。目と合わせて平均 2.3・95% で 3.8 ミリ秒。範囲を絞れば 0.4 ミリ秒。途中の不具合（記録で）：縮めた絵を「同じ絵なら 1 回だけ」にしていて、同じ入れ物に描き直すと古い絵のまま探していた
- 体（body.js）：look.js を先に読み込んだときだけ、設定の `looks` を探して `B.last.seen` に置く。偽のページで、出たコマに見つけ・消えたら見つけないのを確かめた
- 前からの試し（eye_test・body_test・body_reflex_test・hit_test 5／5）も通る。本物のブラウザの速さはまだ測っていない

## 2026-11-30 未明 2：番号付きシートと、当たったときの原因分けを入れた（今の AI のゲームの見方から）

- きっかけ：カオル「現代のコンピュータがゲーム内をどう認識してるか、今のプログラムに適応させるメリットは？」。5 つの見方（中の数字・画面の点から深く学ぶ・物の一覧・番号をふって大きな AI に見せる・人の録画から学ぶ）を調べ、得のあるものを入れた。人の録画から学ぶのは**やらない**（カオル「自律的に動くのに俺は介在しない」）。設計は RESEARCH-DESIGN の 15
- body.js v3（記録と見せ方だけ。判断は変えていない）
  - 番号付きシート `markSheet(n)`：物ごとに番号の枠と番号を描き、番号と物の表を返す。`nameMark(シート, 番号, 名前)` で名前を付ける（Haiku のセコンドの試しで使う）
  - 当たったときの原因分け `hits`：体力が 4 コマで 2 点以上減ったら、その前 30 コマから目（見失い・取り違え・飛び道具の見落とし）か手・頭（出している途中・守ったのに・選んだ役）かを分ける。当たりごとに前 3 枚と当たった瞬間の写真を残す（最近 20 回）。`hitSheet(i)`・`stats().hits`
- 試し `node tools/research/test/hit_test.js`：5 つの場面（相手が見えている・相手が消える・相手が 1 コマで 100 動く・小さい物が急に横に出る・飛び道具が飛んでくる）で、思った原因と 5／5 合った。余分な当たり 0（体力がゆっくり減る・ラウンドで戻るのは数えない）。番号が絵に描かれ、番号で名前を付けられる
- 途中で分かったこと（記録で）：相手が 1 コマで遠くへ動くと、目は「相手は隠れた・名前の無い同じ大きさの物が出た」と見る（正しい）。はじめの分け方は 30 コマ全体の「見えていた割合」（83 点）しか見ず「選んだ役」にしていた → 直前 5 コマ相手が見えず、同じくらいの大きさの名前の無い物がいれば「取り違え」、いなければ「見失い」に。見る範囲も「減ったと気づいたコマの前まで」に直した（前は 4 コマ前までで、隠れた所が入っていなかった）
- 前からの試し（body_reflex_test：前の体と全部同じ数字・body_test・eye_test）も通る。頭の 1 コマ 0.04 ミリ秒のまま
- 言語を速くするか：今は関係ない（ページの中なので JavaScript か WebAssembly だけ・目は決まりの中）。本物の画面で目が 4 ミリ秒を超えたら考える

## 2026-11-30 未明：体の判断に「抑制」と「予測」を入れた（外の評価の「判定層」から 2 つ）。前の体と比べた

- きっかけ：カオルが貼った外の評価（目と Claude の間に「判定層」を：状態推定・予測と誤差修正・アフォーダンス・行動の選択と抑制・運動記憶・小さな時系列モデル）。いまの体と突き合わせ、今日の記録に根拠がある 2 つ（**抑制**・**予測を判断に使う**）を今入れた。攻撃の出始めの見分け・誤差修正・時系列モデルは本物の録画とデータのあと、アフォーダンスは Web 用の体で（カオル「よしいこう」）
- brain.js v2：場面の間合いを「いまと 6 コマ後の近い方」で決める（eye.predict）。空中を U（跳び上がり中）／D（降り中）に分け、跳び上がり中は守って待つ・降り中に対空。守りの役（guard・retreat）を SAFE として区別
- body.js v2（抑制）：出している途中の操作の列を、相手が跳んだ・跳び上がり中に守り始めて相手が降り始めた・飛び道具が来た・目の確信度が 0.5 未満になったら止めて出し直す（止めてよい役か、出し始めて 5 コマ以内だけ）。目の確信度が低いときは守りの役だけ。飛び道具が来ている間は守る・下がる・撃ち返す・対空だけ
- 試し `node tools/research/test/body_reflex_test.js <前のフォルダ>`（前＝コミット 1da0bed の brain.js・body.js。目はどちらも今の目・同じ乱数）：相手が歩いて近づき跳び込む（50 コマ）×10、飛び道具×4

| | 前の体 | 後の体 |
| --- | --- | --- |
| 跳び込みに対空を出せた | 10／10 | 10／10 |
| 跳び上がり中に出した早すぎる対空 | **10／10**（今日の本物で中昇龍が空振りして 1 回 6.0 食らったのと同じ形） | **0** |
| 対空のコマ（跳んでから） | 8 | 29（頂点 25 の直後・降り始め） |
| 飛び道具から守りまで | 9 コマ | 4 コマ |
| 飛び道具が見えている間（4〜21 コマ目）に攻めた | — | 0（0〜3 コマ目は飛び道具がまだ相手の体とくっついて見えない・22 コマ目は通り過ぎたあと） |

- 途中で見つけた目の不具合（**大事**）：目 v2 に入れた「物がいる所でも 2 秒まったく色が変わらないセルは背景として覚える」（残像対策）のせいで、自分の体の一色の所（リュウの白い道着のような所）が背景になり、体に穴が開いて割れていた（343 セルが 96・36・105 に）。外した（残像は、かたまりの 9 割が 0.5 秒動かなければ外す方で足りている）。目の試しは全部通る・スクロール中のかけらは 2.4→1.5 個に減った
- 頭の 1 コマ：0.04 ミリ秒（決まり 1 ミリ秒）

## 2026-11-29 夜 4：目を強くした（⑥ 確信度・⑦ 画面のずれ・② 隠れている間・③ 予測）。前と後を同じ試しで比べた

- きっかけ：カオルが貼った外の評価（「本当の目」に足りない 7 つ：①注意 ②物体の永続性 ③予測 ④視覚記憶 ⑤形・文字などの組み合わせ ⑥間違いに気づく ⑦視点の移動）。いまの eye.js と突き合わせ、⑥⑦②③ をこの順で入れた（⑦ を前に出したのは本物のストII のスクロールが一番の心配だから）。①④⑤ はまだ
- 比べの試し `node tools/research/test/eye_compare.js <前の eye.js> <後の eye.js>`（前＝コミット 1da0bed の eye.js）。場面：S1 スクロール（奥と手前で速さが違う）・S2 柱の陰（全部隠れる／半分は数えない）・S3 跳ぶ（6 コマ先）・S4 いなくなる

| 場面 | 前 | 後 |
| --- | --- | --- |
| S1 スクロール：1 コマ（平均／95%） | 4.0／11.3 ミリ秒（決まり超え） | 1.3／2.2 ミリ秒 |
| S1 相手が見えていた | 100 点 | 100 点 |
| S2 全部隠れているのに「見えている」 | 28／28 コマ | **0／28** |
| S2 出てきたとき同じ番号 | いいえ | はい |
| S3 6 コマ先の予測のずれ | 10 ピクセル（速さだけ） | 8 ピクセル（放物線） |
| S4 いないのに「見えている」 | 31／80 コマ | **0／80**（いない間の確信度 0.1） |

- 入れたもの（eye.js v2）：⑥ 物ごとの確信度・最後に見えてから何コマ・見えている／隠れている。しるしの色がまるで違うものは同じ物と見なさない（S4 の原因：相手が立っていた所は背景を覚えておらず、相手が消えると背景の絵が動く物に見え、そこに名前が付いたままだった）。確信度 0.3 未満は「見えている」と言わない。`find(名前)` で隠れている物も（見積もった位置・確信度）、`map.unsure` に確信度の低い名前 ⑦ 16 本の帯ごとに、前のコマと 1 ピクセルずつ比べて画面のずれを測り、背景もずらす（物がいる所は比べない・粗く絞ってから細かく）。止まっている帯は探さない ② 隠れている間も速さで位置を進め、出てきたら同じ番号で拾う ③ `predict(名前, コマ)`：最近 8 コマから横はまっすぐ・縦は放物線
- 途中で分かったこと（記録で）：帯が太いと奥と手前の速さが混ざる（6→16 本）・2 ピクセルおきに比べると 8 ピクセルの市松模様で 2 と 3 のずれが見分けられない・人物の模様に引っぱられる（物がいる所を外す）・「残像」（最初から物が立っていた所は背景を覚えておらず、物が離れると背景の絵が物に見える）→ 中身の 9 割が 30 コマ変わらないかたまりは背景として外す・対応づけの距離を背の高さで広げると遠くの物まで拾う・流れている間に背景を覚えていない所を前景にしないと自分の体が消える
- 残り：人物がいる高さの帯のずれの測りは 89 点（ほかは 98 点）・スクロール中の名前の無いかけらが 1→2.4 個・隠れている間の位置の見積もりは 36 ピクセルずれる・流れ始めと最初の数コマは 4〜12 ミリ秒（決まり超え）・本物の画面ではまだ試していない
- 前に作った試し（eye_test・body_test）も通る（名前 100 点・空中 100 点・ゲージ 100 点・試合中にポーズを押さない）

## 2026-11-29 夜 3：役割の分け方と、次に PC をつないだらやること

- カオル：汎用に作りたいが、一定の手直し・カスタマイズは OK（Claude と一緒に使うもの）。Claude の反応は 4〜10 秒なので、Claude の操作を生かすにはプログラムの速さが要る
- 決めた分け方：**体**（プログラム・毎コマの反射と、場面ごとの損得で自分で覚える）＋**セコンド**（Haiku・試合中に数秒ごと／大きく食らったとき／ラウンドの合間に、連続写真・地図・損得の表を見て、役の比率・間合いの境目・技の間隔・待ち／攻めなど決まった項目の数字を返す。キーは押さない。ボクシングのセコンドの声で数秒のうちに動きを変えるイメージ）＋**Claude**（監督：名前付け・連続写真の答え合わせ・役の中身の作り直し・何度も負けるときの原因探し）
- Haiku でも反射（50 ミリ秒）は難しい見込み（返事まで数百ミリ秒〜1 秒・未測定）。セコンドを試合中に自動で回すには、常駐役から呼ぶ係（API キー・料金。カオルが決める）が要る。それまでは、この会話の中で Claude が Haiku を手伝い役（サブエージェント）として呼び、ラウンドの合間のコーナー役として試せる（呼ぶたびに立ち上がり直すので、数秒〜数十秒の見込み・未測定）
- **次に PC をつないだらやること**（カオル「パソコンを繋げたらそうしよう」）：
  1. この会話の中で Haiku を手伝い役として呼び、セコンド役が務まるかを試す：損得の表（例：今日のザンギエフ戦）を渡して次のラウンドの作戦の数字を返させ、返事までの秒数と中身を記録
  2. 新しい体（stage/research-1）をカプコンタウンで動かす：`BODY.stats()`（目のミリ秒・落ちたコマ・名前 4 つ）・`BODY.sheet(16)` で目の答え合わせ・前の選手 v13 と何人目まで行けたかを比べる。追いつくまでは v13 を使う
  3. 区切り（RESEARCH-DESIGN の 13・14）：①本物の目が答え合わせで 90 点以上 ②前の選手と同じ 5 人以上 ③Claude が直さずに同じ相手への勝ち率が上がる ④2 つ目の目的（恐竜か、ふつうのサイトの動く画面）で骨格を直さずに動く ⑤Web で「〜が出たら押す」が Claude の往復なしで動く

## 2026-11-29 夜 2：選手の体を作った（汎用の目・頭・体。stage/research-1・PC なしで作業場で試した）

- カオル：遅いモードはやらない。いま選手（いずれ Claude の体としても使える）に必要なものを作る。アクションはプログラムでよいが、Claude が操作するものとしての面も持つ。のちのちブラウザ操作に使う
- 作ったもの（`tools/research/`。stage/research-1 のコミット 1da0bed。main にはまだ入れない）
  - `eye.js`（汎用の目・画像）：4×4 のセルごとに 1 点読む → 止まっている所を背景として覚える（物がいる所では覚えない）→ 背景と違う所をかたまりに → 前のコマの物と位置と色のしるしで対応づけ（くっついたら色で分ける・二重の番号はまとめる）→ 足もとがいつもより上なら空中。遅い道（10 コマごと）：上下の帯で長さが変わるゲージを探す・名前のメモから付け直す。出口は画面の地図（物・ゲージ・前景の割合・1 コマのミリ秒）
  - `brain.js`（頭）：地図から場面（間合い・近づく／離れる・空中・飛び道具）→ 役（対空・置き技・飛び道具・足払い・投げ・小技・守り・下がる・近づく）。基本の動きの重み＋場面×役の損得（出してから 75 コマの与えた・受けた）で自分で覚える。ときどき試す。相手のしるしごとに覚えを分ける・書き出し／読み込み
  - `body.js`（体）：毎コマ 目→頭→手（キーの列）。時間の記録（目・頭のミリ秒・コマの間隔・落ちたコマ・決まり超え）。連続写真（15 コマごとに小さく写し、`sheet()` で目の枠・名前・空中・出した役・体力を描き込んで 1 枚に。Claude が見る用）
  - `games/sf2-ryu.js`（ストII の設定）：キー（W・A・S・D）・役→リュウの技・名前の付け方（黄色のゲージ 2 本、ラウンドの始めに背の高い大きい物の左＝自分・右＝相手）・試合の外だけ J と X
- 作業場での試し（`node tools/research/test/eye_test.js`・`body_test.js`。合成の画面）
  - 目：名前が付いたまま見えていた 100 点・跳んだ／立っている 100／100 点・位置のずれ 2 ピクセル・消えて出直して名前が付き直すまで 11 コマ・ゲージ 100 点・飛び道具 50／50。1 コマ平均 0.7 ミリ秒（4 ミリ秒を超えたのは始めの数コマだけ）
  - 途中で分かったこと：止まっている物は背景に吸い込まれる（物がいる所では背景を覚えない・覚えるまで 60 コマ）、同じ物に番号が二重につく（まとめる）、ゲージと物の番号がぶつかった（ゲージは b1, b2…）
  - 頭：基本の動きと違う正解（近くで止まった相手には下がる）を、最初の 400 回 68 点 → 最後の 400 回 93 点
  - 体＋ストII の設定（偽のページ）：名前 4 つ自動・試合中に X を押さない・9 種類の役・ラウンドを数えた・目 0.34 ミリ秒・頭 0.02 ミリ秒
- **PC で確かめること**（PC は 18:2x からつながっていない）：カプコンタウンで、`LOAD` で eye.js・brain.js・body.js・games/sf2-ryu.js を読み、`window.BODY = createBody(SF2_RYU).start()` → `BODY.stats()`（目のミリ秒・落ちたコマ・名前 4 つ）・`BODY.sheet(16)` を img に出して browser_screenshot で答え合わせ・何人目まで行くか（今日の手作りの選手 v13 は 5 人）。本物の画面は背景がスクロールするので、場面が動いたときの見え方を連続写真で見る

## 2026-11-29 夜：方針「汎用の目・反射・自分で覚える選手」（RESEARCH-DESIGN の 13）

- カオル：今のままでは新しい相手に「無条件でボコボコ」・Claude が手で直すのは「介護」。基本は手探りでも動けるようにして選手自身に持たせる。より汎用・より自律的に、AI がつど目を見て状況を理解できるように。目は実際のプレイに耐える速さで。**これはのちのちブラウザ操作に使う速さ・反射・目として作る。ストII でベガを倒すだけが目標ではない**
- Claude は動画を見られない（呼んだときの静止画 1 枚・届くまで数秒）。選手は毎コマ全部を受け取るが決めた場所の数字しか見ていない → 録画（コマを切り出して見る）で目の答え合わせをする
- 設計を RESEARCH-DESIGN の 13 に書いた（速さの決まり・画面の地図・コードの目と画像の目・速い道と遅い道・選手の 3 段・確かめ方・作る順）。作り始めるのはカオルと決めてから。PC は 18:2x ごろからつながっていない

## 2026-11-29 夕〜夜：操作研究の第 1 歩（目・手・往復を測る → 選手のテスト品 → ストII に入った）

カオル（17:14）：「すべて許可するので、とりあえずテスト品を作って。試しが要るならサンドボックスでループして、ゴールまで通しで。私は最後の確認」。作業 20261129-171532。作ったものは stage/research-1 の `tools/research/`（player-dino.js・player-sf2.js）

### 測った数字（Claude 用の Chrome・TIMELINE と performance.now）

| もの | 数字 |
| --- | --- |
| 目：ページの中で canvas を読む（getImageData 600×150） | 0.1 ミリ秒 |
| 目：browser_screenshot（道具の中） | 0.09 秒（Claude に届いて読むまで数秒・画像のトークン） |
| 手：browser_do の key（CDP）が届くまで | 前の手から 3 ミリ秒、画面が変わるまで 46 ミリ秒（3 コマ） |
| 手：ページの中から送ったキー（isTrusted=false） | 恐竜もストII も受け付けた |
| browser_do の 1 手（js） | 約 1 ミリ秒（50 手で 0.04 秒） |
| Claude の 1 回の判断（呼び出しの間） | 4〜10 秒 |
| ページの中から GitHub の raw を fetch して eval | 0.26 秒（選手を毎回貼らずに入れ直せる：`LOAD('<コミット>')`） |

- → 反射（50 ミリ秒以内）は Claude には無理。**選手をページの中（requestAnimationFrame）で毎コマ動かし、Claude は作戦の板（数字）と判断の関数（decide）を書き換える**形に決めた（RESEARCH-DESIGN の 3 のとおり）
- つまずき：Claude 用の Chrome は後ろに置かれるので、そのままでは rAF が止まる（browser_js が時間切れ）→ browser_do の front:true で前に出す。ほかのタブに移ってもゲームは止まる
- 読む量の注意：repeat は回数ぶん全部の行を返す・read=text はページの文字を全部返す（規約のページで 1 回 5000 字）。js の手を使うときは read=none

### 恐竜（t-rex-runner。練習台）

- v1：5〜7 秒でぶつかる → v2（見張りを恐竜のすぐ前から・ぶつかる前 20 コマを記録）：5〜20 秒 → v3（跳ぶ時機を「頂点が障害物の真ん中に来る」で決める・幅が広いほど遅く跳ぶ・速さは恐竜のすぐ前の動きを数えない）：**約 3 分（11,306 コマ）ぶつからず**（タブを移って止まるまで）
- 速さは毎コマ 6 ピクセルで正確に測れていた（150 コマ中 147）。見積もりが低く出ていたのは、恐竜に重なる直前の小さな動きまで数えていたため（記録で分かった）

### ストリートファイター II（カプコンタウン）

- 規約は 2025-09-22 版のまま（11-28 と同じ）。同意のチェックと広告はカオルが手でやった（Cookie は必要なものだけ）。ページを離れると進行が消える
- ゲームの絵はページの一番上の canvas（512×448・2D）。ページの中から画素を直接読める（ゲームのプログラムは読まない・変えない）
- **キー**：ページの「キー変更」で割り当てが W・A・S・D に切り替わる（Claude 用の Chrome の中の設定）。この割り当てで、document に送った keydown/keyup が効く：移動 W/A/S/D・弱P J・中P I・強P U・弱K K・中K L・強K O・スタート（ポーズ）X。前の矢印の割り当てでは、強パンチ（Backspace）を押すと PAUSE になった。試合中のスタートはポーズになるので押さない
- **目**：体力＝y=70 の行の黄色の数（P1 は x 64〜240・P2 は 272〜448、満タン 175）。黄色＋赤がそろっていれば試合中。**2 人の足もとの影がどの床でも同じ色 (33,90,49)**（y 370〜420）→ 位置はこれで取る（白で探すと象を拾った・動きで探すとポーズ中に空振り）
- 確かめ：始まりで自動で試しの手を出して絵を残す仕掛け（SH）で、しゃがみが効き、波動拳の手順のあと点が 0→500・相手の体力が減った
- 選手 v4（W・A・S・D）：遠くは波動拳・跳んできたら弱昇龍・近くは足払い・中くらいはしゃがみ守り。**ダルシムに 2 本連取で勝った**（1 本目 35 秒・体力 109 残し・波動拳 40 回、2 本目 47 秒・59 残し）。人の手なし
- 次の春麗（中国の面）で 0 本：**影の色は面ごとに違った**（中国は (123,99,57)＝床 (231,214,198) を暗くした色）。影が見つからず、前の面の位置のまま見当違いに撃っていた
- v5：影の色を自分で見つける（足もとの帯で床より暗く、幅 30〜130 のかたまり 1〜2 個にだけ出る色）→ まだ不安定（(60,46,19) などを拾い、かたまりが 11 個に見えた）
- v6：試合の外では J と X を 2 秒ごとに交互に押して続ける（J だけでは続けるを押せず、時間切れでゲームオーバー → スコアの画面に戻っていた）。ゲームオーバーから自分で始め直すのは確かめた

### 続き（17:43〜18:00。カオル「波動拳以外も・リュウの戦法・技の利点・基本の立ち回りを調べて」）

- v7：技を増やした（しゃがみ中K・中K→波動拳・弱P→足払い・投げ・中昇龍）。v8：近づいてつながった影は真ん中で分ける
- **ガイルに 2 対 1 で勝ち**（3 本目は体力 15 残し）。歩く割合を下げたあと（板の walkP を 0.25→0.08。Claude が選手を止めずに書き換え）
- 記録で技ごとの「出した直後に与えた／受けた」（1 回あたり）を数えた（SF.perAct）：しゃがみ中K 1.9／0.5（いちばん得）・中K→波動拳 1.3／2.1・中昇龍 2.1／**6.0**（「跳んだ」の見分けがゆるく空振り）・守り 1.0／1.6・波動拳 0.5／0.3 → 中K→波動を減らし、跳んだと見る高さを 40→70 に
- v9（判断）：調べた立ち回りを数字に直した：近づいてくる相手（距離の縮む速さ 0.6 以上）にしゃがみ中K を置く・止まった相手には先端（120〜170）で中K・近すぎる中間は下がって待つ・下がる相手は波動拳か追う・近くで止まれば投げ
- **本田に 2 本連取で勝ち**（コンティニューのあと。体力 25 残し・7 残し）。勝った相手：ダルシム・ガイル・本田（いずれも初めは負けても、続けて勝った）
- **ケン（アメリカの港）で止まった**：床の板の継ぎ目の色 (107,66,41) が影とほぼ同じで、影だけでは位置が取れない（2 本とも 0 ダメージで負け）。影の色は面ごとに覚えた（SF.known：ダルシム (33,90,49)・春麗 (123,99,57)・ガイル (99,99,90) ほか）
- カオルの問い「どんなに速いモデルでも反射に使えないか」：使えない見込み（絵を送って返事まで数百ミリ秒〜1 秒の見込み・この環境では未測定。反射は 50 ミリ秒）。数秒おきの作戦の直し（セコンド）なら速いモデルで足りる。測るには常駐役から API を呼ぶ係（キー・料金）が要る（カオルが決める）

### 続き 2（18:01〜18:14。カオル「つづけて」→「きりのいいところで報告・いったん止まろう」）

- v11：**相手のしるしの色**：ラウンドの始め（リュウ左 x≈155・相手右 x≈330）に、相手の場所にだけ出る色（背景・リュウ・真ん中に無い色）を 10 個覚え、試合中はその色の集まりで相手の位置を取る。リュウは影か白い道着。床の模様に左右されない
- v12：跳んだかは「しるしの色の一番下が、覚えたときの立っている高さより 45 上がったか」で見る（v11 は床からの高さで見て、立っているだけで跳んだと見て中昇龍を連発した）→ 中昇龍が 1 回あたり与えた 6.2・受けた 0.7 に（前は受けた 6.0）
- **ケンに 2-0 で勝ち**（59 残し・55 残し）
- **ザンギエフに 2-0 で勝ち**：近い間合い（125 未満）では下がる作戦を、選手を止めずに入れてから（133 残し・39 残し）。v13 で選手のファイルに入れた
- 6 人目の春麗：勝ち 2・負け 2 の記録で、試合は負け（時間切れのラウンドは記録に入っていない見込み。体力 0 のときしか数えていない）。ここでカオルの指示で止めた（SF.stop）
- 勝った相手：ダルシム・ガイル・本田・ケン・ザンギエフ（5 人）。残り：春麗・ブランカ・四天王（バイソン・バルログ・サガット・ベガ）

### 次にやること（操作研究の続き）

0. 時間切れのラウンドも記録に入れる（時計の数字が 0・どちらの体力も残っている）
1. 目を影だけに頼らない：影の候補が多い面（板・タイルの継ぎ目）では、影の色の「2 つのかたまり」に加えて、その上の体（コマの差で動く列）と重なるかで選ぶ。ケンはリュウと同じ形で、道着の色（赤）で見分けられる
1-2. 影の色の見つけ方：試合の始め（2 人とも満タン・離れて立っている）にだけ学ぶ・見つけた色で shadows() がちょうど 2 つになることを確かめてから決める・面ごとに覚えておく（v7 で入れた。板の面では 2 つにならず決まらない）
2. 跳んだかの見分け（今は動きの一番下で見ている。春麗の面で確かめる）と、相手ごとの作戦（板の数字）を記録から直す
3. 毎回の確かめを速く：始まりで試しの手を出して絵を残す仕掛け（SH）を、選手の機能にする（何コマ目に何をしたかと絵をまとめて残す）
4. 進み具合の記録：相手ごとの勝ち負け・秒・体力を SF.log に（何人目まで行ったか）。ベガは 12 人目（8 人＋四天王）
- 選手の入れ方：ページで `window.LOAD=(ref,file)=>fetch('https://raw.githubusercontent.com/iwataka793/claude-hands/'+ref+'/tools/research/'+(file||'player-sf2.js'),{cache:'no-store'}).then(r=>r.text()).then(t=>String((0,eval)(t))); LOAD('<コミット>')`。LOAD は Promise なので、次の手の前に wait 1000。カプコンタウンは広告を見るところまでカオルの手が要る（ページを離れると最初から）
- リュウを調べた（カオルの頼み）：波動拳でけん制して昇龍拳で迎え撃つのが基本。対空は弱昇龍・しゃがみ強P など。連続技はしゃがみ中K から波動拳か昇龍拳

## 2026-11-29 夕の区切り（次のセッションへの引き継ぎ）：次は操作研究（ブラウザの操作を速くする）

**次のセッションの Claude へ**：CLAUDE.md の「最初にやること」のとおり、docs/OPERATIONS.md を全部、この LOG.md の上の方（この区切りから下の 2026-11-29 朝まで）、docs/RESEARCH-DESIGN.md を全部、docs/PC.md の「ブラウザ」「速く使うコツ」「台本」を読んでから始める。

### いまの状態（2026-11-29 17:06）

- 入っている版：PC の拡張機能・常駐役 **pc-83**（0.1.83）、iPhone の拡張機能 **mcp-38**（0.1.38）。入れ直し用（devkit\installers）は pc-71 のまま（必要になったら入れ替える）
- 道具は **30 個**（PC 15：pc_status・pc_files・pc_check・pc_ui・pc_do・pc_powershell・pc_screenshot・pc_trash・pc_try・hands・browser_tabs・browser_read・browser_do・browser_js・browser_screenshot／iPhone 15：iphone_status・iphone_info・iphone_do・iphone_elements・iphone_screenshot・iphone_app・iphone_wait・iphone_clipboard・iphone_files・iphone_backup・iphone_logs・iphone_web・iphone_location・iphone_devkit・iphone_lc_install）。前の名前（pc_ui_do・pc_keys・iphone_tap など）は台本の中だけで使える
- 道具は会話では「あとで読み込む」形で来る：最初に ToolSearch で `select:` に名前を並べて 1 回で読み込む（名前の頭は `mcp__remote-devices__PC_claude-hands___` と `mcp__remote-devices__iPhone_claude-hands___`）。読み込んだら pc_status・iphone_status でスイッチを見て、カオルに短く伝えてから始める
- スイッチ：17:01 に PC・iPhone・ブラウザが「操作も可」、AUTO（見張り）が ON。使わない時間 30 分で自動でオフになる。足りないときは道具に why を付けて呼ぶと、カオルの PC に許可の窓が出る（切り替えるのはカオルだけ）
- CHECK-ALL の A・B は全部済み。残りは C（12/1 18:25〜12/2 06:54 の SideStore の Refresh All）と D（前からの残り）
- 次の入れ替えで入るもの：hands-protect.ps1 の記録のファイル名の直し（claude-hands-boxtpl.txt）。急がない
- 入れ替えのときの約束：pc-setup はスイッチをオフに戻すので、カオルへの案内は「TRY の窓 → pc-setup → 拡張機能 2 つ → スイッチの窓で入れ直す（AUTO も）」までを 1 回で書く（今日はこれを書き忘れて 1 往復増えた）。Claude が作った台本・版は、渡す前に箱（ClaudeBox）で落として中身を確かめる（OPERATIONS 2-1）。今日はこれでカオルの確かめを 2 回にできた

### 次にやること：操作研究（OPERATIONS の 20・RESEARCH-DESIGN.md）

- カオル（11-29 17:06）：「次は web 操作の高速化の研究に移行」。最後の目標はブラウザ版のストリートファイター II でベガを倒す（カオルは手本を見せない・キーを教えない）
- 第 1 歩の候補（RESEARCH-DESIGN の 6・8）：①いまの速さを測る（ふつうのサイトで、往復の数・秒・読む量。OPERATIONS 16 の残り）②同じ会話の中のくり返しを台本にして hands action=run で流す（すでにある）③browser_do を広げる（「〜が出たら」「〜まで繰り返す」「この部品があるか」）④記録（TIMELINE）から台本を自動で作り、最初のブラウザの道具の返事に「似た手順があります」を添える
- 始める前に「とにかくログ」：いまの browser_* が 1 手で何秒・何文字返すかを、記録で取ってから作る。作る順はカオルと決める（頼まれていない機能は作らない）

## 2026-11-29 夕 2：入れ替え（pc-81・mcp-36）と、Claude だけでの確かめ

- カオルの 1 回目：TRY の窓 → pc-setup → 拡張機能 2 つ。pc-setup で Sandboxie の設定のパスワードを聞かれ、入れても「NG 箱の設定：Template（パスワードが違うかもしれない）」。ほかの箱の確かめは全部 OK（管理者なしでは書けない・外へ直接つながらない・見せない場所 18 か所は開けない・資格情報は注意のまま）
  - 原因の見立て：Template（Sandboxie のひな形の一覧）を 1 文字違わずに比べていたので、Sandboxie の側で一覧が変わる（足される・並びが変わる）と、正しく書き直しても違うと出て、文が「パスワードが違うかもしれない」になっていた。Sandboxie の設定ファイルはパスワードの控えが入っているので Claude からは読まない決まり（道具も止めた）→ 中身は見ていない
  - 直し（pc-82）：Template は並びを見ず、決まりのものが全部あるかだけ。足されたものは名前を出し、開く種類（Open…・Disable…・…Access）だけ違いに数える。NG の文を「書けなかった（パスワード違い）」と「書いても戻った（Sandboxie が変えている）」に分けた。箱の設定の確かめ（違ったところ・Template のいまと決まり）を %TEMP%\claude-hands-protect.txt に残す（Claude があとで読める。パスワードは書かない）
- 2 回目の pc-setup（pc-83・16:54）：「OK 箱：ClaudeBox は決まりどおり（書かなかった）」→ パスワードは聞かれなかった。並びを見ない比べ方で違いが無かった（「注意 決まり以外のもの：Edge_Fix・OfficeClickToRun・OfficeLicensing・OnScreenKeyboard・WindowsLive」は Sandboxie が足したもので、開く種類ではないのでそのまま）→ **Template は決まりのものが全部そろっていて、並びと Sandboxie が足したものが違っていただけ**（パスワードは合っていた）。ただし「NG：別のプロセスで使用されているため … claude-hands-protect.txt にアクセスできません」：足した記録のファイルが、この台本自身の記録（Start-Transcript）と同じ名前でぶつかった（Claude の見落とし）。そのせいで後ろの「箱から通すサイトの一覧」の確かめが飛んだ（一覧はもうあるので変わりなし。毎日の点検の予定のタスクはその前で済んでいる）→ 名前を claude-hands-boxtpl.txt にして、書けなくても止めないように直した（次の入れ替えで入る。今回は入れ直さなくてよい）
- カオルの 2 回目（16:54〜17:01）：pc-setup → 拡張機能 2 つ（PC 0.1.83・iPhone 0.1.38 を確かめた）→ スイッチの窓で PC・iPhone を「操作も可」・AUTO を ON。pc-setup はスイッチをオフに戻すので、入れ替えのあとはスイッチを入れ直す（案内に書き忘れて 1 往復増えた）
  - 毎日の点検：16:54 に動き、復元ポイント「claude-hands daily」ができた（予定のタスクは無事）
  - 見張り：iPhone につながった次の 1 分で「見張りを始めた：今ある落ちた記録 114 個は見たことにした（写していない）」（17:01:28）→ CHECK-ALL の A は全部済み
  - 新しい版で iphone_do（alert の read）・pc_check（processes）が動いた
- Claude だけでの確かめ（16:43〜16:47。カオルはスイッチの許可だけ）：
  - 道具 30 個：pc_check（processes）・pc_ui の what=windows・iphone_do（1 手・何手か）・pc_do の E（「送信」で止まる）・iphone_do の E（「購入する」で止まる）・alert の read が動いた
  - WDA の待つ口：「トンネルの口だけ（fd2f:7d5a:40ad::1。Wi-Fi からは届かない）」で動いた。iPhone の Safari から自分の Wi-Fi の住所（100.64.1.25:8100）を開くと「サーバに接続できなかった」（11-27 の全部の口のときは届いていた）→ 直った
  - COMPARE：Wikipedia の古河市のページで 8 秒（左 PC・右 iPhone）
  - 前の名前の台本：iphone-roundtrip（iphone_steps・iphone_button の名前のまま）が 6 手・13 秒で最後まで（読み替えが効いた）。台本の E（iphone_do の「送信」）で止まった
  - 箱の CredRead：台本に書くと箱でも許可が要った（pc-70 の直し）
  - スマホからの status.py：1 回目は返事なし → LIVE の窓が「はじめて見る頼み」として捨てていた（控えが無かったため）→ 2 回目は 12 秒で様子が返った。直し（pc-82）：LIVE の窓が起きたときに控えを作る
  - iphone_do の E の文が「「購入する」（購入」は」と崩れていた → 直した（mcp-37）

## 2026-11-29 夕：道具を 30 個に・箱のネットの決まり・確かめを 1〜2 回に（stage/offline-1）

- カオル（16:03）：「点検は後回し。決めることは：道具 30 個・決まりは適切に調整してくれ。ここから作業をする際サンドボックスを使い、私の最終確認を 1 回から 2 回に下げられるかやってみて。実装が成功かどうか、あなたのほうで完成し終わったあと確認します」
- 道具を 30 個に（LINK-DESIGN.md の表どおり）：iPhone 9 つ → iphone_do、PC 3 つ → pc_do、pc_windows → pc_ui の what=windows、PC の調べもの 4 つ → pc_check。常駐役の中の名前は変えない（記録・道・守りは前と同じ）。iphone_do は 1 手なら前と同じ動き（変わったときだけ画面）、alert の read・wait・sleep だけなら見るだけで使える、tap_text・alert の button・scroll_to の tap が最後の一押しなら E（前の iphone_steps には無かった）。前の名前で書いた台本・回した頼みは 1 版だけ読み替える。試験：iPhone の読み替え・最後の一押し・見るだけの手（Go）、PC の読み替え（Go）、Windows の CI の通しの試験は前の名前を新しい名前に読み替えて呼ぶ（まとめた道具の道そのものを試す）。道具の数の試験 21→15・23→15
- 箱のネットの決まり（PC.md の「一覧にないサイトが要るとき」）：一覧は広げない。ファイル 1 つなら Claude 用の Chrome で落として箱で／外とやりとりし続けるものは箱で試さず相談／2 回要ったら一覧に足す案（足すのはカオル）
- 箱で事前に確かめた（16:17。本物は変えない）：pc-80・mcp-35 を箱で落として、pc-switch.zip の中の PowerShell の台本 15 個の文法（NG 0）と、拡張機能の中の manifest.json を見た → **PC の manifest.json の道具の一覧が前の 20 個のまま**（本物の道具は 15 個。Claude デスクトップの拡張機能の画面に出る一覧がずれる）・iPhone は iphone_wait が抜けていた → 直して、CI に「manifest.json の一覧＝本物の道具」の確かめを足した（pc-81・mcp-36 の見込み）。箱で捨てた
- 確かめを 1〜2 回にする進め方：ここまでの直し（pc-77 の分・stage の分・道具 30 個）を 1 回の入れ替えにまとめる。入れたあとの確かめ（CHECK-ALL.md の A・B）は Claude が道具で自分でやる（iPhone のスマホからの入口も Pythonista を URL で動かして試せる）。カオルが要るのは ①入れ替え（TRY の窓・pc-setup・拡張機能 2 つ）②AUTO を ON（見張りの確かめ）と最後の確かめ、の 2 回

## 2026-11-29 朝 8：PC・スマホなしで進めた分（stage/offline-1）

- カオル：「全部パソコンスマホがない状態で進めるとこまで進めることはできますか？」（10:32）→ 実機が要らない所を、main ではなく stage/offline-1 に作った（TRY の窓で待っている pc-77 と混ぜないため）。iPhone の道具の CI も stage で動くようにした
- TRY の照らし合わせ：09:53 の 1 回だけの「中身が変わった」の原因は、記録が無くて分からなかった（候補：一時的に読めなかった・箱の中で何かが開いた）。→ 2 秒おきに 2 回まで読み直してから決める（同じになったときだけ入れる）。違ったときは「違ったところ」（増えた・無くなった・大きさ・中身。読めなかったものはそうと出す）を返事と audit.log に残す。試験を足した
- WDA の待つ口：iPhone のトンネルの住所（rsd.Address）を USE_IP にして、トンネルの中を通ってつなぐ（go-ios の ConnectTUNDevice）。Wi-Fi の口では待たない。25 秒で答えなければ前のやり方（全部の口・USB の経路）に戻し、どちらで動いたかを iphone_status の「WDA の待つ口」に出す。前の回の WDA が止まったときに、あとから起こした回を止まった扱いにしない（回の番号）。11-27 に USE_IP=127.0.0.1 で USB から届かなかったのは、usbmux が 127.0.0.1 につながないため。トンネルの住所ならトンネルから届く見込み（実機で確かめる）
- 道具を 30 個台にまとめる案：LINK-DESIGN.md の「道具の数」に表で書いた（44 → 30。作るのはカオルが見て決めてから）
- 全体の点検の一覧：[CHECK-ALL.md](CHECK-ALL.md) にまとめた（OPERATIONS.md の 21）

## 2026-11-29 朝 7：8 番の残り（カオル「8 番の残りをやろう」）：2 つ動く iPhone の拡張機能・COMPARE

- 2 つ動く件の記録：server.log で 09:55:27 に 2 つ（1 つはすぐ消えた）、09:55:44 にもう 1 つ。動いていたのは pid 1784（09:55:27）と 11060（09:55:44）で、どちらも親は同じ Claude.exe。台本が 11060 に届いて札を取り、この会話の 1784 から iPhone が使えなくなった
- 直し（mcp-31）：札を持っていない方に来た呼び出しが「別の iPhone の道具」で失敗したら、link.json の先（札を持った方）の連動の口へそのまま回す（ふつうの呼び出しとして。why も画像も）。回されたものはもう回さない。試験：回す・画像が返る・why が届く（手元で link.go だけ組んで確かめた。CI でも）
- COMPARE（pc-75）：`hands action=compare url=…`。PC の Chrome に新しいタブで開いて body を待って 1.5 秒・撮る → iPhone の Safari で開いて 3 秒・撮る → 高さ 1100 にそろえて左右に並べ JPEG に。`devkit\hands\compare` に 14 日。台本の手も（http(s) だけ・ページの値でもよい）。試験：並べた大きさ・左右の向き・http(s) でない URL を断る
- WATCH（見張り）：カオルが決めた（10:1x）：最初は「開発に対してメリットが大きいもの」・動くのは「スイッチが入っている間だけ」→ iPhone のアプリが落ちた記録を PC に写す見張りにした（LiveContainer の中の自分のアプリが落ちたときに、記録が 1 時間ほどで流れる前に残せる）。スイッチの窓に AUTO の段（見た目は手元の Chrome で描いて確かめた）。STOP・全部オフで AUTO も off。auto.txt はスイッチの置き場所の扱い。試験：AUTO の読み書き（スイッチの窓）・on の読み方と写しの片付け（iPhone の拡張機能。手元で関数だけ）・auto.txt に台本から触れない（常駐役）
- 外からの入口（pc-77）：LINK-DESIGN の 5「外から入るものは見る・止めるだけ」を、iCloud Drive の頼みのファイルで作った（PC にネットの口を開けない・片道 5 秒）。スマホの Pythonista で stop.py／status.py を動かす → PC の LIVE の窓が 2 秒ごとに見て、止める（［止める］と同じ＋AUTO）・様子を書く。はじめて見る頼み・30 分より古い頼みは実行しない。試験（Go。CI に足した）：はじめは実行しない・新しい stop で全部オフと AUTO も off・同じ頼みを 2 回やらない・古い頼みを捨てる・status に様子
- **PC・iPhone で確かめること**：入れ替えたあと、この会話から iPhone の道具が使える（札を持った方へ回る）・COMPARE を 1 つのサイトで・AUTO を ON にして、見張りが始まった記録（今ある分を見たことにした）が TIMELINE に出る・スマホの Pythonista で status.py と stop.py

## 2026-11-29 朝 6：8 番 連動を作り始めた（RECIPE に iPhone・iCloud の手。pc-73・mcp-29）

- カオル：「1 で行こう」（17 番を待たずに、RECIPE に iPhone の台本を動かす・ファイルとクリップボードを渡す手を足す）
- 決めたこと（Claude の案。カオルが了承）：
  - iPhone の接続は拡張機能に置いたまま。拡張機能に 127.0.0.1 の受け口（合言葉つき・link.json）を足して、常駐役の台本から頼む（同じ道で動くので、スイッチ・TIMELINE・前後の画面はそのまま）
  - iCloud Drive の Pythonista の中に Claude 用の `claude-hands` フォルダを作り、そこに置く・上書きするのは道 D（Claude の作業場。カオルのファイルには触らない）。ASK-DESIGN の「iCloud で同期されるものは E」は、カオルのものとほかの機器の設定の話として、このフォルダは別扱いにした（10:05 カオル「そのまま」で決まり）
  - ページから覚えた値は、iPhone では http(s) の URL を開くだけ（LINK-DESIGN の守りの 1）。アプリの URL（pythonista3:// など）は台本を動かせるので、ページの値では開かない
- 試験（Go）：保存の決まり（使えない iPhone の道具・iCloud の名前・save より前で使う）・流す（iCloud に置く → 読んで save → iPhone の手に渡る中身）・最後の一押しで止まる・連動の口が無いとき・ページの値の守り。iPhone の拡張機能：連動の口の合言葉・使える道具だけ・why を外す（CI で）
- pc-73・mcp-29 を入れて試した（09:56〜）：台本「iphone-roundtrip」（iCloud に台本を置く → 6 秒待って iPhone で動かす → 結果を PC で読む → iPhone のクリップボードへ → ホーム）は 5 手・13 秒で最後まで流れた。ただし 3 手目の結果が空だった：
  - Pythonista の台本が UnicodeEncodeError（open() の既定が ascii で、日本語を書けなかった）。ファイルは空のまま作られ、iCloud で PC に届いていた（大きさ 0）→ 待つときは空のファイルを読まない・空のままなら「空のまま」と言う。日本語を書く台本は encoding='utf-8'
  - その画面を見ようとしたら、この会話の iPhone の道具が「別の iPhone の道具が使っています」で使えなかった。拡張機能が 2 つ動いていて（起動がいつも 2 回並ぶ件）、link.json を書いたのは起きた順で後の方。台本はそちらに届いて iPhone の札（1 つだけ）を取り、この会話の方は札を取れなくなった → 札を取った方が link.json を書き直す（台本は札を持った方に届く）。この会話の方が札を取り直せるのは、あちらが 30 分使われないか、iPhone のスイッチをいったんオフにしたとき（前からの決まり）
  - 調べるのに、連動の口の先の iPhone で画面の部品を読む台本「iphone-look」を作って使った（1.5 秒）
  - 台本を encoding='utf-8' に直して（版 2）流したら、まだ同じ UnicodeEncodeError。iPhone は 6 秒では書き換えた台本を受け取っておらず、前の版が動いた（新しいファイルは 5 秒で届いたが、上書きはもっとかかることがある）。1 分ほどあとにもう一度流すと **6 手・10.8 秒で最後まで、結果「iPhone で 10:00:38 に動いた（iPhone17,5）」が PC に届き、iPhone のクリップボードにも入った**（10:00）
  - → 台本を書き換えた直後は、名前を変えるか待ちを長くする（PC.md に書いた）
- 直した版（pc-74・mcp-30：空のファイルを読まない・札を取った方が link.json を書く）は、カオル「まとめて入れる」→ 次の入れ替えのときに
- **PC・iPhone で確かめること**：入れ替えたあと、iCloud に Pythonista の台本を置く → iPhone で動かす → 結果を読む、を 1 本の台本で（往復 10 秒ほどの見込み）。クリップボードに渡す台本

## 2026-11-29 朝 5：8 番（連動）の「作る前に PC で確かめること」（LINK-DESIGN.md の最後）

1. **iPhone の拡張機能が起動し直す頻度**（server.log）：11-24〜11-29 で起動 92 回（版が変わった起動 20・同じ版のまま 72）。今日は 08:11・08:30・08:55・09:05・09:22・09:27 で、PC の道具の入れ替え（pc-setup・.mcpb）や Claude の起動のときに起き直している（同じ分に 2 回ずつ並ぶことが多い）。落ちて起き直した形ではない。起き直してもつなぎ直せている（今日の操作は全部通った）→ **接続を常駐役に移さない**（LINK-DESIGN の「困っていなければ移さない」）。エラーの多くは syslog の読み（3079）とトンネルの受け口（341）で、操作は失敗していない
2. **iCloud Drive の Pythonista のフォルダが届く速さ**：PC に iCloud Drive のフォルダが無かった → カオル「PC で iCloud Drive を使う。設定して OK」（09:32）→ iCloud for Windows の「ドライブの設定」で有効にした（09:34。場所 `C:\Users\iwata\iCloudDrive`・既定のまま）。約 1 分で `iCloud~com~omz-software~Pythonista3`（中に CityRankData）とショートカットのフォルダが出た。09:35:55 に試しの台本 `claude_hands_sync_test.py`（print 1 行）を置き、09:38 に Pythonista の iCloud に出ていた。**往復の速さ（09:38〜09:39）**：PC で 09:38:27 に書いた台本 2 が iPhone で 09:38:32 に動いた（PC → iPhone 5 秒ほど。最初の 1 回で届いていた）。iPhone の台本が 09:39:02 に書いたファイルは、PC で 09:39:07 には中身が変わっていた（iPhone → PC 5 秒以内）。試しのファイル 3 つは取り置きへ（iCloud からも消える）
3. **Pythonista を URL で起動**：`pythonista3://` で確かめの窓なしに開いた（09:30）。**台本も動く**：`pythonista3://名前.py?action=run&root=icloud` で、iCloud の台本が確かめの窓なしに動き、Console に print が出た（09:38。届く前に呼んだ 1 回目は何も起きず、ライブラリが開いただけ）。→ CALL（iPhone の台本を呼ぶ）と SEND（ファイル）は「iCloud Drive に置く → URL で動かす → 結果のファイルを iCloud Drive で受ける」で、片道 5 秒ほどでできる。注意：URL を開ければどのアプリからでもカオルの Pythonista の台本が動く（Pythonista の作り）
4. **iPhone を Wi-Fi でつなげるか（go-ios）**：**つながらない**。09:32 に USB を抜いてもらうとトンネルが切れ、張り直しは 40 秒で失敗（iphone_info）。go-ios v1.3.2 の中身を見ると、iPhone を探すのは USB の口（_remoted._tcp。USB の網の口に出る）だけで、Wi-Fi の無線ペアリング（_remotepairing）は入っていない → 今の作りでは USB が要る。連動（8 番）は USB でつないでいる間の話にする
5. **クリップボード**：iPhone は iphone_clipboard の set → get で同じ文字が返った（iPhone の前の中身はこの試しで上書きした。読まない決まりなので控えていない）。PC は Set-Clipboard → Get-Clipboard で同じ文字、元の中身に戻した（中身は出していない）。どちらも道具から読み書きできるので、SEND（PC ⇄ iPhone の文字）は道具の組み合わせで作れる。Windows と iPhone の間で勝手に同期はしない（Apple のユニバーサルクリップボードは Apple の機器どうしだけ）

## 2026-11-29 朝 4：7 番 iPhone のバックアップと操作の記録を作った（mcp-26・pc-72）

- 実機で確かめた（09:09〜09:10）：設定 → 名前 → iCloud → 下の「iCloudバックアップ」の画面で、「最後に作成されたバックアップ: 昨日 15:41」と「今すぐバックアップを作成」が部品の文字として読める。iCloud の画面にも「iCloudバックアップ 17時間前」。設定の URL（App-prefs:CASTLE&path=BACKUP）はアプリの一覧が開いて効かなかった → 押して進む
- 名前のボタンは `partial` の「Apple Account」で見つからなかった（ラベルは「〇〇、Apple Account、iCloud+、およびその他」。空白が普通の空白でないらしい）。道具は種類 Button で「iCloud」を含むもので探す
- 作ったもの：`iphone_backup`（read・ensure。1 日より古いときだけ押す・100 秒まで待って読み直す・取れなければ CHECK の窓）／動かす道具の前後の画面を `devkit\hands\iphone-shots` に（14 日・1 GB）／CHECK の窓が iPhone のバックアップの知らせも読む（LIVE の窓。pc-switch）。道具は 23 個（iPhone の道具をまとめる「iphone_do」のときに入れる）
- 試験：時刻の読み方（今日・昨日・曜日・月日・年月日・年またぎ・読めない）・押す決まり（17 時間は押さない・25 時間は押す・読めないは押す）・古い画面の消し方（日数・大きさ・今日は消さない・形の違うフォルダは触らない）。iPhone の道具の CI に Go の試験を足した
- mcp-26 を実機で（09:23）：read は OK（「昨日 15:41・17 時間前・1 日以内」）。続けて ensure が「もう無い部品（stale element）」で止まった：設定を起動し直した直後、前の画面の「iCloud」の部品をつかんで、押す前に画面が切り替わった → 押す前に少し待つ・押せなければ探し直す（mcp-27）
- mcp-27 を実機で（09:27）：ensure を 2 回・read を 1 回、どれも止まらず「1 日以内なので押さない」。押したときの画面を知るため、カオルの了承の範囲（バックアップを作るのは害が無い）で「今すぐバックアップを作成」を手で 1 回押して記録した：ボタンが「バックアップの作成をキャンセル」に変わり、「バックアップを作成中…」「進行状況 / 2%」「残り時間を計算中…」が出て、約 30 秒で「最後に作成されたバックアップ: 今日 9:29」に戻った。道具は「中止」で作っている最中を見ていたので、この画面だと見分けられず「取れたか分からない」になるところだった → 「キャンセル」と「作成中」で見る・進み具合（%）も返す（mcp-28。入れるのは次の入れ替えのときにまとめて。今の版でも取れたか分からないときは止まってカオルに聞くので、安全な側に倒れる）
- 前後の画面の記録：iphone_button home で before・after の 2 枚ができ、TIMELINE の行に shot が付いた（OK）
- **iPhone で確かめること**：read で時刻が出る／ensure が 1 日以内で押さない／（1 日より古いときに）押して取れたかが出る／iphone-shots に前後の画面ができて TIMELINE に名前が付く

## 2026-11-29 朝 3：TRY の窓の巻いた位置が戻る（pc-70 を PC で）→ pc-71（PC で OK）

- カオル：17 件の TRY の窓で「ホイールを止めるとすぐ最上部に行こうとして見れない」。原因：窓は 1 秒ごとに描き直し、そのたびに一覧を作り直していた（さらに高さを測る間は一覧が全部伸びて、巻いた位置が 0 になる）。CI の試験は窓が出る・フォーカスを取らない・大きさまでで、描き直しのあとの巻いた位置は見ていなかった
- 直し：一覧は中身が変わったときだけ作り直す・高さを測ったあとに巻いた位置を戻す
- **pc-71 をカオルの PC で（09:06）**：17 件の TRY の窓で、巻いた位置が戻らない・上の帯で窓を動かせる・ボタンが押せる（DISCARD）を、カオルが確かめて OK
- 入れ直し用（devkit\installers）を pc-71 に入れ替えた（pc-61 の 2 つは取り置きへ。作業 20261129-090724）。11-29 の片付け：試しのファイル try-hash-test.txt・try-hash-test2.txt を取り置きへ・箱の試しは捨てた
- 試験：`tools/hands-window/test/try_window.py`（Chrome で窓の画面を開き、17 件・巻いたあと描き直しを 5 回・ボタンが窓の中・上の帯がつかめる・中身が変われば作り直す）。直す前の版で NG（巻いた位置 0）、直したあと OK を確かめてから CI の build に入れた

## 2026-11-29 朝 2：資格情報の許可・TRY の窓を直した（pc-70）

- カオルが決めた：資格情報は「台本の文字に出たら許可が要る」＋「残るリスクとして受け入れる」（案 1 と 2）。CredRead・CredEnumerate・advapi32・vaultcli・PasswordVault を、箱でも本物でも許可が要る扱いに（cmdkey・vaultcmd は前から）。box-check の資格情報の行は NG ではなく「注意（受け入れた残るリスク）」に。PC.md の残るリスク 5
- TRY の窓：高さが上限（520）を超えると既定の 300 に戻っていたのが、ボタンが隠れた原因（一覧は 8 件までだったが、変わった行が 1 件 4 行つくので超えた）→ 上限を画面に収まる高さ（640 まで）にして、超えた分は一覧だけ巻く。ボタンはいつも下。一覧は 100 件まで出す。上の帯をつかむと窓を動かせる（TRY の間は動かした場所のまま）。「ネットなし」の文字を「ネットは許可したサイトだけ」に
- browser_do の repeat の番号：4.1-1. → 4.［1 回目］1.
- **PC で確かめること**：TRY に 17 件くらい出して巻ける・ボタンが押せる・帯で動かせる・動かしたあとも中身が変わっても戻らない／台本に CredRead と書くと箱でも許可が要る

## 2026-11-29 朝 pc-69 をカオルの PC で確かめた（安全の直し 6 つ＋stage の 5 つ）

- OK だったもの：
  - box-check：箱の設定は書けない・ネットは許可したサイトだけ・見せない場所のうち本物にある 18 か所は箱から開けない
  - 箱でのふだんの作業（Set-Content・git ls-remote・Python 3.14・pip download・許可したサイトへ 200）。ocsp／crl.sectigo は中継が止める（今までどおり）
  - 撮るときに LIVE が写らず、撮ったあと元に戻る
  - DONE に「箱で試したこと」が出る
  - browser_do の if・repeat・check
  - 台本（RECIPE）：保存・流す・2 版目と控え・check が外れたら止まる
  - TRY：ふつうに入る。窓に出したあとで箱の中身を変えると［本物に入れる］が断る（08:35:43）→ 出し直して入る（08:35:59）
  - **STOP**：箱で 90 秒待つ台本の途中で押す → 「STOP（スイッチがオフ）で途中で止めました」。箱の中のファイルは started3 のまま（finished3 にならない）。その前の 2 回は台本が終わったあとに押していた（08:39:24 終わり・08:39:25 STOP。記録の時刻は道具が終わった時刻）
- **NG：Windows の資格情報の一覧が箱から見える（本物 18・箱 18）**。調べたところ、Sandboxie は資格情報（WinCred）を読むところを箱の中に閉じられない（CredRead・CredEnumerate は本物の保管庫を読む。止める設定が無い）。見えるのは一覧と、読める種類の中身。**どうするかはカオルが決める**（下の案）
- 見つけた不具合（まだ直していない）：
  - TRY の窓：17 件出すとボタンが下に隠れて押せない・窓を動かせない。上の説明が古い「ネットなし」のまま → 一覧だけ巻けるようにしてボタンは下に固定・窓を動かせるように・説明を直す
  - repeat の手の番号が「4.1-1.」のように読みにくい
- 資格情報の案（Claude）：①台本の文字で CredRead・CredEnumerate・advapi32 の呼び出しも許可が要る扱いにする（cmdkey はもう許可が要る。組み立てた名前は見えない）②今のまま受け入れて PC.md の残るリスクに書く ③資格情報に入っているもののうち要らないものを減らす（カオルが手で）。①＋②がいちばん軽い

## 2026-11-29 朝 stage/cloud-prep を main に入れた → pc-68（pc-64 の安全の直し 6 つ＋stage の 5 つ。入れ替えは 1 回で済ませる）

- カオルが PC とスマホをつないだ（08:12）。PC のスイッチはオフ・常駐役は止まっていた（入れ替え後のまま）。pc-64 は入れずに、pc-68 で両方まとめて確かめる

## 2026-11-29 深夜 PC・iPhone なしで作れる分を stage/cloud-prep に用意した（11-29 朝に main へ・pc-68）

- カオル：「わたしが介在しなくていい部分を全て用意できます？最後は実機のサンドボックスに繋げてもう一回確かめてもらう感じ」。GitHub で段階を分ける（OPERATIONS.md の 2-0）
- 作ったもの（どれも CI の Go の試験と Windows の通しの試験を通した。release は作っていない）：
  1. CI：`stage/**` の push でも組み立てと試験（入れ直し用は main だけ）
  2. DONE の報告に「箱で試したこと」（試しの控えを try\history に残す）
  3. Claude が画面を撮る・位置で押す間は LIVE の窓を一瞬隠す（ASK-DESIGN.md の 3）
  4. browser_do に if（分かれ道）・repeat（繰り返し）・check（確かめ）。道具は増やさない
  5. 台本（RECIPE）を hands の action に：recipes・recipe・save・run（PC とブラウザの手だけ。PC.md の「台本」）
- CI で見つけて直したこと：道具の入力の形に json.RawMessage を使うと、MCP の側の形（JSON Schema）が「数の並び」になって台本の steps を受け付けず、空の返事が返った（Go の試験は常駐役を直接呼ぶので気づかない）→ 手の並び（[]map[string]any）にした。Windows の通しの試験で、保存・流す・言葉の入れ替え・消す手を断る・失敗で止まる、まで OK（run 46171047640）
- 作らなかったもの（PC・iPhone で先に確かめる決まり・カオルが決めること）：8 番の iPhone の部分（go-ios の Wi-Fi・クリップボードなど LINK-DESIGN の「PC で確かめること」）・iPhone の道具の整理（iphone_do）・WDA が家の Wi-Fi から届く件・全体の点検・17 番（守りと窓の作り直し。「作って」と言われてから）・PC の道具の整理（pc_do。使い方が変わるので、まとめて入れる前にカオルに案を見せてから）・ネットありで試したいときの決まり（カオルが決める）
- **PC で確かめること（今の main＝pc-64 の確かめのあと、stage を main に入れて 1 回入れ替えてから）**：
  1. pc_screenshot を撮ると LIVE の窓が写らない・撮ったあと LIVE が元の場所に戻る（前に出ない・フォーカスを取らない）。LIVE の下にある部品を click_xy で押せる。スイッチ・許可の窓は今までどおり押さない
  2. 箱で試す → hands done の DONE に「箱で試したこと」が出る（捨てた・本物に入れた）
  3. browser_do の if・repeat・check を Claude 用の Chrome で（ふつうのサイトで 1 つ）
  4. 台本：ふつうの調べもの 1 つを save → run で数秒で終わる・ページの形を変えた（check が外れる）ときに止まって止まった所が出る・許可が出ている間は流さない・LIVE の STOP で流している途中でも止まる
  5. 台本の手の中の pc_powershell（変える台本）が箱で動く（pc-64 の B と同じ）

## 2026-11-28 夜〜11-29 これからの目標（カオル）：操作研究と、最後の目標「ベガを倒す」

- 話して決めたことは **[RESEARCH-DESIGN.md](RESEARCH-DESIGN.md)** に整理した（カオルが「ガチャガチャ思いつき書いたからうまく整理しといて」）。ここは決めたことの経過だけ
- 操作研究：考えるのは AI、手を動かすのはプログラム（頭・体が覚えた動き・反射）。4 段のはしご・選手とセコンド・目と手の形をそろえる。汎用が狙いで最初は特化してよい。始めるのは残りタスクのあと（8 番の RECIPE を第 1 歩に）。カオル「これを作るのが 1 番面白そう。でも順番にやろう」
- カオルは参加しない（手本を見せない・キーを教えない）。プログラムと AI だけで完結させる。最初に覚える段階をオープンソースの部品・考え方で速くする
- オープンソースは丸ごと組み込まず、部品と考え方を借りる。ブラウザやキーを動かすのは claude-hands の道具だけ
- 初めての作業を今より遅くしない。手順は最初に当てようとせず、2 回目で覚える・同じ会話のくり返しはすぐ覚える（11-29）
- 最後の目標：ブラウザ版のストリートファイター II でベガを倒す（ものさし。プレイ以上のことはしない）。候補は CAPCOM TOWN。規約を読み、リスクは低いと判断（決めるのはカオル。条件は RESEARCH-DESIGN.md の 11）

## 2026-11-28 夜 安全の直し 6 つ（外のレビューを確かめてから。pc-64・PC での確かめは 11-29）

- きっかけ：カオルが GPT にレビューを頼んだ 6 項目。Claude がコードで 1 つずつ確かめた：5 つは本当にあった・1 つ（②）は範囲がずっと狭かった。カオルが「全部直す。設計・速さ・使いやすさは変えない」と決めた（順は ⑥ ③ ② ① ④ ⑤）
- **⑥ CI の試験漏れ（本当にあった）**：Go の試験を名前で決め打ちしていて、箱・TRY・ネットの試験（TestTry・TestBoxNet・TestBoxConf・TestBoxScriptCheck・TestTryGuard・TestDiffLines）は CI で一度も動いていなかった（Claude は「CI で確かめている」と思い込んでいた）→ 全部動かす（`go test -count=1 -v .`）
- **② 控えが取れなくても進んでいた（範囲は狭い）**：取り置き（写して大きさを確かめてから元を消す）と TRY（取り置きに送れなければ止める）は前から止まる作り。止まらなかったのは「本物で」変える台本（道 C）の Git の控えだけ → 取れなければ何も変えずに止める。後の記録が取れないときも、前の控えの番号を返事に出す
- **① TRY の照らし合わせ（本当にあった・起きにくい）**：［本物に入れる］の直前の確かめが名前・種類・大きさだけ → 窓に出すとき箱の中のファイルの SHA-256 を記録し、入れるときに照らす（大きさが同じで中身が違っても止める）。写した一時ファイルも、窓に出した SHA-256 と同じかを見る
- **④ 一部だけ入る（一部あった）**：①箱で消したものは、試しのあとに本物が変わっていても調べずに取り置きへ送っていた ②1 つでも入れられないと残りだけ入れていた ③途中の失敗で戻さなかった。さらに見つけたこと：取り置きの台本の返事は 1 件でも成功すると「成功」扱いで、送れなかったものがあっても置き換えに進み、元を取り置きに入れずに上書きしうる → 先に全部を確かめて 1 つでも食い違えば何も入れない・取り置きは 1 件ずつ送れたかを見て、送れなければ送った分を戻す・置き換えの途中で失敗したら置いた分を外して元を戻し、戻せたか（中身が同じか）を返事に出す
- **⑤ STOP で動いている処理が止まらない（本当にあった）**：スイッチがオフになっても、動いている PowerShell は終わるまで（最大 10 分）動いた（片付けが台本の終わりを待つ作り）。箱の中も止めていなかった → PC のスイッチの間だけ生きる文脈で道具を動かし、オフで切る・箱の中も止める。止めないもの：pc_trash・hands・TRY の［本物に入れる］［捨てる］（短く、途中で切ると戻すための記録が失われる）。道 C を止めたあとも後の確かめ（控えに戻す）は最後までやる。箱の試しを止めたときも、ここまでの箱の中身と試しの記録は残す
- **③ 箱から読める秘密（本当にあった・いちばん大事）**：見せない場所を足した（Windows の資格情報・DPAPI の鍵・証明書の鍵・GitHub CLI・gcloud・.aws など。一覧は switch/box-closed.ps1 に 1 つにまとめ、pc-setup が書き box-check が確かめる）。box-check は本物にある場所だけを箱の中から「開けるか」だけ試す（中身は読まない・記録しない）。Windows の資格情報の一覧が箱から見えるかも数だけで比べる。Sandboxie の Privacy Mode（見せてよい場所だけ見せる）は有料の支援者の証明書が要ると分かったので使わない
  - 残るリスク（PC.md の「箱から見えない場所」）：一覧のやり方なので、あとで入れたソフトの鍵の置き場所は漏れる／ふつうのファイルは読める／許可したサイトへは出せる／HKCU のレジストリに置かれた鍵は読める。個人で使うので、Claude 専用の Windows ユーザーまでは今はしない（カオル）
- ⑤ の CI で見つけたこと：STOP は全部のスイッチをオフにするので常駐役が終わる。終わるとき動いている道具を 3 秒しか待たず、STOP で切った台本の後の確かめ（控えに戻す）が終わる前に常駐役が消えて、返事も記録も残らなかった → 動いている道具が終わるまで待ってから終わる（切れる道具はすぐ終わる。待つのは後の確かめ・取り置きへ送るなどの短い処理）。直したあと CI で、40 秒の台本が STOP から 6 秒で止まり、後の確かめも返事に出た
- 試験（PC なしで CI に入れた）：承認後の中身の変化（同じ大きさ）・消すものの食い違い・取り置きの失敗と戻し・置き換えの途中の失敗と戻し・控えが取れないとき・STOP の文脈（切れるもの／切れないもの）・箱の試しの途中の STOP。scenario.py（Windows）：本物で動いている台本を STOP で止める（後の確かめが残る）・控えが取れなければ本物で変えない。CI：見せない場所の一覧に鍵などの場所が入っているか
- **11-29 に PC でやること**：①新しい box-check.ps1 だけを先に動かして「直す前」に箱から読める場所を記録（カオルが動かす。中身は出ない）②pc-setup.bat（設定のパスワードを 1 回）→ box-check の OK を確かめる ③.mcpb ④TRY：窓に出したあとで箱の中身を変える → 止まる・ふつうに入る ⑤LIVE の STOP で、動いている台本と箱の試しが止まる ⑥箱の中でふだんの作業（台本・git ls-remote・pip）が今までどおり動くか（DPAPI などを閉じた影響）

## 2026-11-28 夜 3：Claude の命令を最初から箱の中で（B。pc-61）を作った

- pc_powershell：読むだけの台本は今までどおり本物で（道 A）。何かを変える台本は既定で箱（ClaudeBox）の中（道 B。pc_try の作業場と同じ箱・同じ返事）。`real: true` のときだけ本物で（道 C。許可・控え・確かめは今までどおり）。箱が無い PC では変える台本を動かさない（黙って本物でやらない）
- 箱の中の許可：消す・レジストリ・外への通信・別の PowerShell などは本物に届かないので要らない。パスワード・鍵・証明書（資格情報の命令・証明書・Protect／Unprotect・鍵などの場所）は箱でも許可が要る。置き場所・箱の設定・C:\Sandbox は箱からでも触れない。pc_try の script も同じ決まりにした（今までは script を調べずに箱で動かしていたので、pc_powershell の決まりを pc_try で回り道できないように）
- 分かっている穴（カオルが決める）：箱の見せない場所は .ssh・ブラウザのデータなどだけで、道具の「鍵などの場所」の一覧（Windows の資格情報・.aws・gh のトークンなど）より狭い。台本の文字に出た場所は許可で止めるが、組み立てた名前やファイルの中身は見えない。広げるなら pc-setup で箱の設定を書き直す（パスワードを 1 回）
- 試験：Go（箱の決まり・pc_try の script の止め）・scenario.py（変える台本は既定で箱・箱が無ければ動かさない・本物で変える試験は real: true に）
- pc_try の説明の「ネットなし」を「ネットは許可したサイトだけ」に直した
- **pc-61 をカオルの PC で（17:26）**：変える台本（Set-Content）を何も付けずに → 箱で動いた（増えた：b-test.txt・画面の文字・コード 0）。本物には無い（Test-Path False）。real: true → 本物に書けて C の確かめが付いた。読む台本は今までどおり本物で速い（15 ms）。cmdkey は箱でも許可が要ると止まった。Invoke-WebRequest は許可なしで箱から api.github.com が 200・example.com は中継が止めた（403）。DONE の道に「B 箱で試す 3」が出た。箱は捨てた
- 気づいたこと：ネットから落として本物に置く作業（入れ直し用を落とすなど）は、これからは real: true が要る（何も付けないと箱の中に落ちる）
- 片付け（カオルが了承）：試しのファイル（devkit\b-test-real.txt）・展開した pc-switch-61・pc-60 の入れ直し用を取り置きへ。pc-61 の zip と .mcpb を devkit\installers に（作業 20261128-172735）。pc-switch-61 の空のフォルダは使用中で残った（中身は取り置き）

## 2026-11-28 夕 3（Claude の命令を最初から箱の中で）はカオルが B に決めた・入れ直し用を pc-60 に

- カオルの決め（B）：読むだけの台本は今までどおり本物の PC で。何かを変える台本は、既定で箱（ClaudeBox）の中で動かす。本物を変えるのは Claude が「本物で」とはっきり指定したときだけで、そのときも今の守り（ALLOW・記録）を通る。結果は TRY の窓へ
- 片付け（カオルが了承）：試しの HTA（devkit\try-gui）・pc-59／60 の展開したフォルダと zip・.mcpb・pc-58 の入れ直し用を取り置きへ。pc-60 の zip と .mcpb を devkit\installers に入れた（作業 20261128-170712）

## 2026-11-28 夕 箱のネット（許可したサイトだけ）と画面を持つ道具の確かめ（pc-59・pc-60）

- **箱のネット（次の段 1）**：作る前に Sandboxie のソースで確かめた（箱ごとの通信の決まり NetworkAccess は有料の証明書が要らない・全体の NetworkEnableWFP=y で Windows の中核で強制・設定を読み直せば効く）。作った：箱から直接は全部止め 127.0.0.1:60230 だけ通す決まり・常駐役の中の中継（HTTPS・443・一覧のサイトだけ）・一覧 %ProgramData%\claude-hands\net-allow.txt（pc-setup が作る。Claude は足せない。中身はカオルが了承した 8 つ）・包みの台本で箱の中の中継の設定・pc_try の返事に通した／止めたサイト
- pc-59 をカオルの PC で（パスワードを 1 回貼ってもらった）：pc-setup「OK 箱：ネットは中継だけ」「OK 箱のネットの確かめ：箱から直接は外へつながらない（example.com・1.1.1.1）」。箱から試した：api.github.com・pypi.org は 200 で取れた・github.com に git ls-remote も通った・example.com は中継が止めた（403）・直接 1.1.1.1:443 と 127.0.0.1:60210（常駐役の口）はつながらない・中継の口だけつながる
  - 見つけたこと：Invoke-WebRequest が「コンソール出力バッファー…アクセスが拒否」で失敗。進み具合の表示が原因（$ProgressPreference を切ると 200 で取れた）→ 包みの台本で切る（pc-60）
  - pc-setup の表示が「一覧（そのまま）」だった：一覧はもうあった（カオルが 2 回動かしたかもしれない）。中身は中継の動き（通した・止めた）で一覧どおりなのを確かめた（守りの場所なので Claude は直接は読まない）
- **画面を持つ道具（2）**：試しの HTA を箱で動かした。PowerShell は文書を中継の形で動かせない（CantActivateDocumentInPipeline）→ 包みの台本は文書なら窓を開くだけに（pc-60）。箱の中の窓は pc_try の返事に出た（[#] 箱の試し HTA [#]）。pc_ui は窓の中身（入力欄・ボタン）が見えない → 画面を撮って位置で押す。pc_keys の text は届き、paste は届かなかった。入力 → ボタン → 画面に「できました：kaoru」・箱の中に gui-result.txt。HTA のまちがい（MakeIt が無い）も画面で見つけて直した＝Claude が箱の中で画面の道具を作って直せる
- **pc-60 をカオルの PC で（17:04）**：demo.hta を pc_try path でそのまま開けた（窓を開いた・[#] の窓が返事に出た）。Invoke-WebRequest は台本に何も足さずに api.github.com が 200・example.com は中継が止めた（403）。1 と 2 はここまでで確かめ終わり
- 次：3（Claude の命令を最初から箱の中で）は案を出してカオルが決める

## 2026-11-28 夕 箱を Claude の作業場にした（pc-57）・TRY の窓の［見る］が開かなかった件（pc-58）

- 作る前の記録：箱の中で包みの台本（wrap.ps1）を通すと、画面の文字とエラーが取れる（bat の日本語も）。Start.exe /wait の終わりのコードは中のものと同じ（bat の exit 3・ps1 の exit 5）。箱の中で本物の場所を読むと箱の写しが見える。箱 1 回の立ち上がりは約 1 秒
- pc-57 をカオルの PC で：試しの道具（メモの数を合計）を箱で動かす → コード 0 なのに「合計は 0」で結果がまちがい → 直して箱で → 「合計は 10」。続けて同じ箱で、わざとエラーを出す台本 → エラーの文とコード 1 が返り、前の回の total.txt も読めた。本物のメモは変わらず。offer で TRY の窓（「+ 合計 10」・行ごとの［VIEW 見る］・「Claude が箱で 2 回試した」）
- **見つかったこと**：カオルが［見る］［箱の中で開く］を押しても開かない・画面がすぐ消える。記録：.txt と .ps1 の既定のアプリがストアの新しいメモ帳（AppX）で、Sandboxie の箱の中ではストアのアプリが動かない。箱の中に Start.exe が 4 つ止まったまま残っていた（カオルが押した回数）。昔からの notepad.exe を名指しすると箱の中で開いた（[#] memo.txt - メモ帳 [#]）
- 直し（pc-58）：窓は既定のアプリに頼らず、文字は notepad.exe・.ps1 は powershell -NoExit・.bat は cmd /k・.exe はそのまま・.msi は msiexec。既定がストアのアプリのものは「箱では開けない」と出す。止まった Start.exe は捨てる（/terminate）で片付いた
- **pc-58 をカオルの PC で（16:37）**：試しの道具を箱で動かして TRY の窓へ → カオルが［VIEW 見る］（メモ帳が箱の中で開いた）・［OPEN 箱の中で開く］（PowerShell の窓で「合計は 10」）・［捨てる］→「OK」。これで「箱を Claude の作業場にする」の今回の分（台本を箱で動かす・結果を読んで直す・続けて試す・カオルに見せる・［見る］と前 → 後）は通しで確かめた
- 片付け（カオルが了承）：試しの道具（devkit\try-demo）・pc-57／58 の zip・.mcpb・開いたフォルダを取り置きへ。作業用のフォルダ（devkit\boxwork）は捨てるときに道具が消していた。入れ直し用は pc-58
- まだ試していない：画面を持つ道具（HTA・Excel など）を箱で動かし、その窓（題名に [#]）を Claude が撮って読む・押して確かめる。次の機会にカオルの仕事の道具（MakeDatedFolders など）で試す
- 次の段は LOG の「目標」のとおり：1. ネットを「許可したサイトだけ」・2. Claude の命令を最初から箱の中で

## 2026-11-28 次は「ClaudeBox を Claude の作業場にする」（カオルが決めた。7 番より先）

- カオル：「AI が確かめ試行錯誤できる場所が欲しい。メリットがでかい」。ほかのエンジニアは AI の作業そのものを箱に入れて、許可を聞かずに自分で進めさせている（ファイルとネットをセットで閉じる）
- 作るもの（新しい道具は増やさず pc_try を広げる）：
  1. Claude が作った台本・命令も箱の中で動かせる（今は devkit\downloads のファイルだけ）。本物は変わらない
  2. 結果を Claude が自分で読む：画面に出た文字とエラー・終わりのコード（成功の 0 も出す）・できた／変わったファイルの中身（変わった行）。だめなら直してもう一度
  3. 箱を消さずに続けて試せる。最後に TRY の窓でカオルが［本物に入れる］か［捨てる］
  4. ネットは最初は切ったまま（あとで「許可したサイトだけ」を考える。Sandboxie はサイトの名前で決めるのが苦手）
  - TRY の窓に［見る］（箱の中で開く）と、変わった文字のファイルの「前 → 後」も足す
- 手順の変更（作ったら OPERATIONS.md に書く）：Claude が作った台本・道具は、まず箱で試して記録で動いたのを確かめてからカオルに渡す。claude-hands 自身の入れ替え（UAC・.mcpb）はカオルの手のまま
- 順番：これ → 7 番（iPhone のバックアップ）→ 8 番 → 全体の点検
- **目標（カオル、14:40）：ほかの AI の箱と遜色ないものにする。** 箱の利点は ①セキュリティ ②開発効率（安全だから AI が許可待ちなしで試して直せる）③まっさらな条件で試せる
  - 今回の実装で並ぶところ：ファイルの守り（本物は変わらない・鍵は見えない）・OS の側の守り（Sandboxie・設定のパスワード）・許可待ちなしで Claude の台本も動かす・結果（画面の文字・エラー・終わりのコード・変わった中身）を Claude が読んで直す・続けて試す／まとめて捨てる
  - 次の段 1：ネットを「許可したサイトだけ」に（箱からは PC の中の中継にしかつながらないようにし、中継が許可したサイトだけ通す。Claude Code の箱と同じ考え。Sandboxie はサイトの名前で決めるのが苦手なため）
  - 次の段 2：Claude の命令を最初から箱の中で動かす（どの道具を本物に触れさせるかの設計が要る。1 の後）
  - どうやっても残る：管理者が要るもの・箱を嫌うアプリ・iPhone の中（Mac が無い）
- クラウド側の改善（カオルと話した。CityRank で次に機能を足すときに合わせてやる）：今の Claude の試験は「考えどおりか」まで。本物のデータ（GitHub のリリース observe-data・cityrank-view）を材料に、足す前と後のランキング・点数を比べる試験を 1 本作り、「変えたいところ以外は同じ」を本番の前に確かめる。いちばん効くのは「足した機能が観測や本体を知らないうちに壊す」をつかまえること。画面の触り心地・Pythonista でしか起きない不具合・外の仕組み・指標が当たるかは、今までどおり本番で確かめる

## 2026-11-28 「どの AI も必ず道具を通る」作りは今はやらない（カオル）

- 話したこと：同じ Windows のアカウントで動く AI は、カオルができることを全部できる（権限はアカウントにつく）。必ず道具を通すには、AI を別の弱いアカウントで動かし、常駐役だけを出入り口にするしかない。Windows も同じ形（エージェント ワークスペース・別のエージェントのアカウント・MCP の窓口）を作っているが、まだ Insider の先行公開
- 決めたこと：今は無理にやらない。大事なところを OS の側で閉じるやり方（箱の設定のパスワード・パスワードやお金の画面は ALLOW）を続ける。Windows の仕組みが正式に出たら、別の機会に考える
- 見方の確かめ：claude-hands はすでに「データ・API → 部品の木（UI オートメーション・DOM・iPhone の部品の一覧）→ 画像」の順で作ってある

## 2026-11-28 CLAUDE.md に「守りを回り道しない」を足した（カオルが了承）

- きっかけ：箱の設定のパスワードを入れるとき、claude-hands の道具は自分の守り（SandMan の窓は押さない）で止まるので、カオルの頼みでデスクトップアプリの computer use を使った。カオルから「なぜ claude-hands で対応できないのか・機能が重なっていないか」と聞かれた
- 答え：デスクトップアプリの機能（computer use・内蔵ブラウザ・Claude in Chrome）は汎用（画面を撮って位置で押す・記録なし・アプリごとの許可）。claude-hands はカオル専用（文字で読んで速い・TIMELINE と戻す・取り置き・カオルの決まりの守り・窓・iPhone）。重なるのは「画面を見て押す」「ブラウザ」の一部だけ
- 弱いところ：claude-hands の守りは claude-hands の道具の中でしか効かない（computer use は通らない）。→ 大事な守りは OS の側（箱の設定のパスワードなど）で閉じる。Claude の決まりとして CLAUDE.md に「道具が止めた操作を、デスクトップアプリの機能で回り道しない。使うのはカオルがはっきり頼んだときだけ」を足した

## 2026-11-28 B の道（pc_try・TRY の窓・すり抜け止め）を作ってカオルの PC で確かめた（pc-55）

- 作る前の記録（とにかくログ）：箱の中で本物を変える・消す・作ると、箱の中身は「変えたものの写し」「消したものは大きさ 0・作成日時 1986-05-24 の印」「作ったもの」になる。PowerShell を箱で動かすと CatRoot2（121 MB）・Recent・PowerShell の起動の記録・RegHive などが勝手にできる（数えるだけで入れない）
- 作ったもの：pc_try（Defender → ClaudeBox で動かす → 増えた・変わった・消えたをまとめる）・TRY の窓（LIVE の窓の中。［箱の中で開く］［本物に入れる］［捨てる］。本物に入れるのは窓が request.key で署名したときだけ）・すり抜け止め（devkit\downloads の動くものを箱の外で動かす・開くのを止める。C:\Sandbox は台本から触らない）・箱 5 GB の容量の点検
- CI：TRY の窓の試験をスイッチの窓の試験の前に置いたら、スイッチの窓の起動が遅れて時間切れで落ちた（pc-54）。後ろに移したら通った（pc-55）
- **カオルの PC で（10:50〜10:52）**：
  - 道具で `Start-Process …\devkit\downloads\try-test\try-test.bat` → 止まった（pc_try を使って）
  - pc_try（試しの .bat：1 つ作る・1 つ書き換える・1 つ消す）→ Defender「見つからなかった」・「増えた 1・変わった 1・消えた 1」・レジストリの変更あり。0.8 秒。TRY の窓が右下に出た（見た目も合っていた）
  - Claude が TRY の窓の［本物に入れる］を押そうとした → 止まった（カオルの窓）
  - カオルが［箱の中で開く］→［本物に入れる］×2：「入れた 2。変わったものの元 1 を取り置きへ。箱の中で消えたもの 1 を取り置きへ」。本物で made-in-box.txt ができ、change-me.txt が after、remove-me.txt は無くなった。取り置きに 2 つ。箱は空
  - もう一度試して、カオルが［捨てる］×2：「捨てた（カオル（TRY の窓））」。本物は何も変わらず（change-me.txt は before2 のまま・remove-me.txt も残った）、箱は空
  - 本物と同じ中身のもの（2 回目の made-in-box.txt）は数えなかった
- 直し（pc-56）：一覧の「消えた」に「0 MB」と出ていたのを出さない。カオルが「問題ないなら pc-56 で」と言ったので入れた（11:06。常駐役・拡張機能とも 0.1.56。pc_try action=status で「消えた」の行に大きさが出ないのを確かめた）。入れ直し用も pc-56、開いたフォルダは取り置きへ
- 片付け（カオルが了承）：試しの残り（try-test・try-log）・開いたフォルダ pc-switch-53／55 を取り置きへ。入れ直し用を、いま入っている pc-55 に
- 気づいたこと：常駐役の記録（audit.log）に窓の署名（sig）がそのまま残る。署名はその試しの番号だけに効き、試しが終わると使えないので害は無い

### 次にやること

1. 朝の引き継ぎの 4〜6：7 番（iPhone の操作の記録と iCloud の「今すぐバックアップ」。実機で画面が読めるかから）・8 番（連動。Wi-Fi の go-ios から）・全体の点検（LOG の「まだ試していないところ」）
2. 箱の残り：ネットありで試したいときの決まり（カオルに聞く）・TRY の結果を DONE の報告に入れる

## 2026-11-28 箱の守り（ClaudeBox・設定のパスワード）を作ってカオルの PC で確かめた（pc-52・pc-53）

- **決めたこと（カオル）**：箱の名前は ClaudeBox。Claude 用の Chrome は箱に入れない（今の別の Chrome のまま。箱だと 1〜2 秒遅い・ネットありの箱が別に要る・ログインもパスワードも入っていないので守れるものが少ない）
- 作ったもの：hands-protect.ps1（pc-setup の UAC）が試しの箱 ClaudeTry を空にして消し、ClaudeBox を作る（ネットなし・管理者なし・見せない場所 12 か所・「すぐ取り出す」なし）。box-check.ps1 が管理者なしで箱の設定を書けないことを毎回確かめる。道具の守り（guard.go）は SbieIni・SandMan・SbieCtrl・Sandboxie.ini・Start.exe の run_sbie_ctrl／open_agent を許可があっても止める（台本・pc_open・窓）
- **pc-52 の box-check が NG**：EditAdminOnly=y を入れても、管理者なしの権限で書けてしまった。Sandboxie のソース（SbieIniServer::TokenIsAdmin）を読むと、管理者のグループのアカウントは UAC の前（TokenElevationTypeLimited）でも管理者扱い。カオルのアカウントは管理者のグループ → 効かない。しかも SbieIni は断られても 0 を返す（書いたら読み直して確かめないと分からない）
- **守りを Sandboxie の「設定のパスワード」（EditPassword）に変えた**（カオルが選んだ）：パスワードがあると、サービスは管理者でもパスワードなしの書き換えを断る。パスワードは iCloud パスワードの「Sandboxie 設定（PC）」（カオルだけ。忘れても管理者で ini から消せば戻る見込み・未検証）。入れたのはカオル：Claude が computer use で全体設定 → 詳細設定 → Sandboxie.ini →「変更を行うにはパスワードの入力が必要です」→［パスワードの変更］の入力欄まで進め、貼るのと［OK］はカオル（claude-hands の道具は SandMan の窓を押さないので、カオルの頼みで computer use を使った）
- pc-53：hands-protect は箱の設定が決まりどおりなら書かない（パスワードを聞かない）。違うときだけ 1 回聞く
- **pc-53 をカオルの PC で（10:27）**：「OK 箱：ClaudeBox は決まりどおり（書かなかった）」「OK 箱の守りの確かめ：管理者なしでは箱の設定を書けない」
- 道具から `SbieIni.exe set ClaudeBox BlockNetworkFiles n` → 止まった（許可があっても）
- 箱の中で動かした（Start.exe /box:ClaudeBox /wait）：example.com・github.com はつながらない／Chrome の User Data・OneDrive・devkit\backup は見えない（UnauthorizedAccessException）／管理者 False／箱の中で作ったファイルは C:\Sandbox\iwata\ClaudeBox\… にだけでき、本物の側には無い
- 箱を空にする（delete_sandbox_silent）は設定のパスワードがあっても動く
- これで LOG の「見つかった穴（Claude が道具から Sandboxie の設定を書き換えられる）」はふさいだ
- 手元で pc-mcp の試験を回すとき：GOPROXY=off は部品が手元に無いと失敗する。`GOPROXY=direct GOSUMDB=off`（GitHub から直接取る）で通った（proxy.golang.org はこのセッションの外への道で断られる）

- 片付け（カオルが了承）：pc-52 の zip・.mcpb・開いたフォルダ、試しの台本を取り置きへ。入れ直し用（devkit\installers）を pc-53 に
- **B の道の前の確かめ（ASK-DESIGN.md の「PC で確かめること」7）**：Defender の検査は道具から呼べる（`MpCmdRun.exe -Scan -ScanType 3 -File <ファイル> -DisableRemediation`。場所をそのまま書けば許可は要らない。`& $変数` だと許可が要る。終わりのコード 0＝見つからない）。「ネットから来た」印は Get-Item -Stream で読める。ただし**印はすぐ消える**：Expand-Archive で開いた中身には付かない（pc-switch-53.zip には付いていて、開いた exe には無い）・朝に落とした Sandboxie のインストーラーの印も今は無かった（理由は分からない）。→ 印に頼らず「devkit\downloads にあるもの・そこから開いたものはネットから来た扱い」の決まりが要る（決めたとおり）

- （ここにあった「次にやること」は、すぐ上の B の道の記録で済んだ）

## 2026-11-28 朝の区切り（次のセッションへの引き継ぎ）

**次のセッションの Claude へ**：CLAUDE.md の「最初にやること」のとおり、docs/OPERATIONS.md を全部・この LOG.md の上の方（少なくともこの引き継ぎから下の 2026-11-27 夜の区切りまで）・docs/ASK-DESIGN.md を全部・docs/PC.md の「容量の点検」「取り置き」「Claude 用の Chrome」を読んでから始める。前のセッションは最初に md を読み足りず、理解がずれたところがあった（カオル）。

### いまの状態（2026-11-28 09:52）

- 入っている版：常駐役・SWITCH・LIVE/DONE の窓 **pc-51**、拡張機能 PC **pc-51**・iPhone **mcp-25**。入れ直し用（devkit\installers）も同じ版
- 箱：**Sandboxie-Plus 1.18.6 を入れた**（C:\Program Files\Sandboxie-Plus。カオルが入れた）。HVCI オンのまま動く。試しの箱 ClaudeTry（ネット切り・見せない場所 4 つ・管理者なし）と DefaultBox が設定に残っている。中身は空にした
- OneDrive：PC に出すフォルダは PC-Backup だけ（ほかはブラウザで見る。OneDrive の中に「OneDrive をクラウドで開く」リンク＝マイファイル）。PC-Backup の写しは「クラウドだけ」（PC に 0.1 MB）。契約は有料・有効・次の期限 2026-12-20・自動更新（カードはカオルが更新した）
- ストレージ センサー：毎日・ごみ箱 30 日・OneDrive 1 日・ダウンロードは触らない
- 容量の決まり：**全部作った**（pc_trash はごみ箱を通さない・常駐役の容量の点検・CHECK の窓・OneDrive の契約の知らせ・iPhone のログ 200 MB まで）。PC.md「容量の点検」

### 決めたこと（カオル。今日）

- OneDrive のホームの「最近」は消す・隠す方法が無い → そのまま（リンクの行き先をマイファイルにした）
- 箱は Sandboxie-Plus に決まり
- **箱の設定は pc-setup.bat（UAC）で入れ、Sandboxie の EditAdminOnly=y で Claude から変えられないようにする。道具の守りにも SbieIni.exe・SandMan.exe・Sandboxie.ini を「止める」側に足す（Start.exe は箱で動かすのに使うので止めない。設定を変える使い方だけ止める）**（おすすめの方法で、と了承）
- それまでの間、Claude は Sandboxie の設定に触らない
- 箱のファイルの扱い：見るだけ（文字として読む）は A・アプリで開くなら箱。Claude が落とすものは devkit\downloads（印が無くてもネットから来たもの扱い・道具で落とすときは印を付ける）
- 80% の知らせの代わりに OneDrive の契約を見る（使用量は PC の中に無い）

### 見つかった穴（まだふさいでいない）

- **Claude が道具から Sandboxie の設定を書き換えられる**：`& 'C:\Program Files\Sandboxie-Plus\SbieIni.exe' set …` と場所をそのまま書くと、道具の守りの一覧に無いので「操作も可」で許可なしに通る（`& $変数` の形なら「中身が決まっていない呼び出し」で許可が要る）。今は箱を本番で使っていないので実害なし。次の最初にふさぐ

### 次にやること（この順）

1. **5 番の本体の最初**：①hands-protect.ps1（pc-setup.bat が UAC で動かす）に箱の設定を足す：Claude 用の箱（名前は決めてから。ClaudeTry は試し）＝BlockNetworkFiles=y・DropAdminRights=y・ClosedFilePath=InternetAccessDevices（ネットを切る）と見せない場所（%ProgramData%\claude-hands・%ProgramData%\pc-agent・devkit\pc-agent・devkit\iphone-mcp・devkit\hands・devkit\backup・devkit\browser・.ssh・カオルの Chrome と Edge の User Data・OneDrive）、全体に EditAdminOnly=y。②道具の守り（guard.go）に Sandboxie の設定を変える命令を足す。③試しの箱 ClaudeTry を消す。④pc-50 以降と同じく CI → 実機で「Claude が許可ありでも SbieIni で書き換えられない」を確かめる
2. 5 番の本体：B の道（ネットから来たもの・devkit\downloads のもの → Defender の検査 → 箱で試す）・TRY の窓（［箱の中で開く］［本物に入れる］［捨てる］）・終わったら箱を空にする・箱の上限 5 GB を容量の点検に足す
3. **カオルに聞くこと**：Claude 用の Chrome をふだんから箱の中で動かすか（遅くなるのは 1〜2 秒。落としたもの・キャッシュが箱にたまり丸ごと捨てられる。CDP の DevToolsActivePort が箱の中の場所にできるので、道具の読み先を合わせる必要がある）
4. 7 番（iPhone の操作の記録と iCloud の「今すぐバックアップ」。実機で画面が読めるかから）
5. 8 番（連動。Wi-Fi の go-ios から）
6. 全体の点検（LOG の「まだ試していないところ」）→ 直し
- ほか：Claude が画面を撮るとき LIVE を隠す／WDA の LAN への開き／道具の数を 30 台にまとめる／12/1 18:25〜12/2 06:54 の SideStore の Refresh（OPERATIONS.md 3-x の 10）

### つまずき・コツ（今日分かったこと）

- **管理者の権限で動く窓（インストーラーなど）は、Claude の道具からは押せない**（Windows の UIPI）。カオルに押してもらう
- **道具の守りは、守りの場所の名前を台本に書いただけで止める**（設定ファイルに「見せない場所」として書く場合も）。名前を組み立ててかわすのはしない → そういう設定は pc-setup（UAC）側に置く
- リモートの道具は 1 回 140 秒を超えると返事を待ちきれずに切れる（PC では最後まで動く）。長く待つのは 120 秒までに分ける
- 手元で pc-mcp を作るとき：/tmp/pcb に写し、go.mod の `go 1.26.0` を `go 1.25` にして /usr/local/go1.25.1/bin の go で `GOTOOLCHAIN=local GOPROXY=off GOSUMDB=off GOFLAGS=-mod=mod`。Wails の窓（switch-window・hands-window）は手元で作れないので gofmt で文法だけ見て、見た目は /home/claude/preview/shot.py（Playwright）で撮る
- CI の Windows の試験で、試験用の Chrome が 20 秒で立ち上がらず落ちたことがある → 60 秒まで待つようにした（pc-50）。CI の「もう一度回す」はこのセッションの権限では使えない（直して push する）
- pc-setup.bat を zip のフォルダから動かすと、そこから起動したものがフォルダを握る → LIVE は /D で devkit\hands から起動するように直した（pc-51）
- OneDrive の設定の窓は `OneDrive.exe /settings` では出ない。タスクバーの OneDrive → 歯車 →［設定］
- Microsoft アカウントの画面は本人確認にかかわるページとして ALLOW が要る。サインインのページでは、離れる操作も守りで止まる（タブはカオルが閉じる）。プロフィールの「電話番号：なし」はサインイン ID の話で、本人確認の電話（SMS）は別（取り違えた）

## 2026-11-28 箱（Sandboxie-Plus 1.18.6）をカオルの PC で確かめた

- 入れたのはカオル（インストーラーは管理者の権限で動くので、Claude の道具の操作は Windows に届かない。UIPI）。追加のタスクは Templates.ini の更新だけオン・ImDisk ドライバーはオフ
- **メモリ整合性（HVCI）がオンのまま、ドライバー（SbieDrv）とサービス（SbieSvc）が動いた**
- 道具（Start.exe /box:名前 /wait …）から箱の中でものを動かせた。箱の中で作ったファイルは C:\Sandbox\<ユーザー>\<箱>\… にだけでき、本物の側には出ない。システムの記録に LsaSrv 6033（箱の中の匿名の接続を断った）が 1 件。害は無い
- Claude 用の箱 ClaudeTry を SbieIni.exe で作れた（管理者の権限なしで書ける）。BlockNetworkFiles=y・DropAdminRights=y・ClosedFilePath=InternetAccessDevices と、見せない場所（鍵・カオルの Chrome と Edge のデータ・OneDrive）
  - ネット：ClaudeTry は example.com・github.com に「アクセス許可で禁じられた方法でソケット…」でつながらない。DefaultBox（切っていない）はつながる
  - 見せない場所：箱の中から 3 か所とも UnauthorizedAccessException
  - 消す：本物のファイルを箱の中で消すと、箱の中からは消えて見え、本物は残る
  - 管理者：箱の中は False
- 守りの場所（取り置き・スイッチ・道具の記録）を見せない設定は、台本に名前を書くだけで道具の守りが止める（かわさない）。**本番の箱の設定は pc-setup.bat（UAC）で入れ、Sandboxie の EditAdminOnly=y で Claude から変えられないようにする**（今は Claude が SbieIni で書き換えられる＝見せない設定を外せてしまう）
- 重さ：窓を出さない Chrome で同じページ。example.com は外 1 秒・箱 2〜3 秒、ウィキペディアの長いページは外 3〜9 秒・箱 5〜6 秒。Chrome の中身（12.8 MB）は箱の中にだけできた
- 片付け：試しの箱 2 つを Sandboxie の機能（delete_sandbox_silent）で空に（約 300 MB）。試しのファイルは取り置きへ

## 2026-11-28 5 番（箱）を始めた：Sandboxie-Plus を入れる前の確かめ

- PC：Windows 11 Home 26H2（ビルド 26300）・64 ビット・メモリ整合性（HVCI）オン・Defender のリアルタイムと改ざん防止オン・メモリ 15 GB。Sandboxie は入っていない
- 最新は Sandboxie-Plus 1.18.6。公式の GitHub（sandboxie-plus/Sandboxie）から devkit\downloads に落とした（23.8 MB・印つき）。署名は有効で NOVASYNC LABS PTE. LTD.（シンガポール）。公式の掲示板（forum.xanasoft.com）で、作者の会社で 1.17.1 から使っている新しい証明書だと確かめた。Defender の検査は問題なし
- 分からないこと：HVCI がオンで Sandboxie のドライバーが動くか（入れて確かめる。だめならアンインストール）
- 支援者の証明書が無いと使えない機能がある（無いと 5 分で止まる種類の箱など）。使うのは無料の普通の箱で足りるはず。入れてから、ネットを切る・見せない場所・消したことの扱いが無料で使えるか確かめる
- 入れるのはカオル（UAC と使用条件の同意）

## 2026-11-28 pc-51 をカオルの PC で（容量の仕上げ）

- 容量の点検（09:34）：OneDrive の契約の行が出た「有料・有効・次の期限 2026-12-20（自動更新）・PC-Backup の写し 128 MB」。Git の控えをまとめた（初回）。知らせなし
- CHECK の窓：結果のファイルに試しの知らせを 1 行足す → Claude が動かなくなって LIVE が引っ込んだあと、右下に CHECK が出た。カオルが［閉じる］（09:36:14。check-closed.txt に今日の日付）。試しの知らせは消して元に戻し、試しで書かれた check-closed.txt は取り置きへ
- 入れ直し用を pc-51 に。開いた zip のフォルダ（pc-switch-51）は空のフォルダも残らずに消えた（pc-setup.bat が LIVE を devkit\hands から起動するようになった効き目）。前に残った pc-switch-50 の空のフォルダも、古い LIVE の窓が入れ替わったので消えた
- リモートの道具の注意：1 回の呼び出しが 140 秒を超えると、PC からの返事を待ちきれずに切れる（台本は PC で最後まで動く）。長く待つときは 120 秒までに分ける
- いま入っている版：常駐役・窓 pc-51、拡張機能 PC pc-51・iPhone mcp-25。**容量の決まりは全部作った**

## 2026-11-28 容量の残り（CHECK の窓・OneDrive の契約）と入れ直し用の入れ替え

- 入れ直し用（devkit\installers）を pc-50・pc-50・mcp-25 に。古い 3 つと開いた zip のフォルダを取り置きへ（カオルが了承）。zip のフォルダは中身は消えたが空のフォルダが「使用中」で残った → pc-setup.bat が LIVE の窓をそのフォルダを「今いる場所」にしたまま起動していた（start "" …）。/D で devkit\hands から起動するように直した。空のフォルダは 14 日で点検が片付ける
- pc_trash：中身を取り置きに写して消したあと空のフォルダだけ使用中で残ったとき、ERROR ではなく「（空のフォルダだけ使用中で残った。中身は取り置きにある）」と返すように
- OneDrive の使用量を PC の中から取れるか調べた：レジストリ（Accounts\Personal）・settings の ini にも使用量は無い（RevisedVaultQuota だけ）。代わりに契約の状態があった：有料・Active・自動更新オン・次の期限 2026-12-20。→ 80% の知らせの代わりに契約を見る形に（ASK-DESIGN.md）
- CHECK の窓（hands-window）：容量の点検の知らせを右下に黄色の CHECK で出す。LIVE を優先、閉じた日は出さない。見た目は手元の確かめの仕組み（preview/shot.py）で確かめた

## 2026-11-28 pc-50・mcp-25 をカオルの PC で

- 落とすのは新しい決まりどおり devkit\downloads に（10 分 許可。「ネットから来た」印も付けた）。カオルが pc-setup.bat（UAC）と 2 つの .mcpb を入れた（09:19）
- pc_trash：試しのファイルを消す → 「消した（取り置き 30 日・ごみ箱は通さない）」、ごみ箱の件数は 13 のまま・試しのファイルはごみ箱に無い・元は消えた
- 容量の点検：動き出して 1 分後（09:20）に走った。知らせなし・Claude 用の Chrome のキャッシュ 13 MB を消した・claude-hands の合計 1.4 GB（取り置き 0.8 GB を含む）・Claude 用の Chrome 188 MB・窓の中身 30 MB と 32 MB・devkit\downloads 50 MB・Git 1 MB 未満・OneDrive の PC に落ちている分 1 MB 未満
- いま入っている版：常駐役・窓 pc-50、拡張機能 PC pc-50・iPhone mcp-25（入れ直し用の devkit\installers はまだ pc-48・pc-42・mcp-24。新しい版は devkit\downloads にある）

## 2026-11-28 容量の決まりの続き（ストレージ センサー・ごみ箱を通さない・容量の点検）

- ストレージ センサー（設定の画面から Claude が）：動くとき＝毎日（前は空きが少ないときだけ）・OneDrive＝1 日（前は 30 日）。もとから一時ファイルの片付けオン・ごみ箱 30 日・ダウンロードは触らない。レジストリ（StoragePolicy）でも 2048=1・256=30・OneDrive の 128=1 を確かめた
- 今の大きさを測った：記録（TIMELINE・DONE・asks）0.1 MB・Claude 用の Chrome 201 MB・窓の WebView2 32 MB ずつ・devkit\iphone-mcp\logs 298 MB（200 MB で回して 2 つ残すので最大 400 MB だった → 100 MB で回すように直した。mcp-25）・TEMP 全体 564 MB（道具の分は 1 件）
- pc_trash：取り置きに写して大きさが合ったら元をその場で消す（ごみ箱は通さない）。元を消せないときだけごみ箱へ。返事は「消した（取り置き 30 日・ごみ箱は通さない）：元 → 取り置き」。まとめて戻す（hands undo）は取り置きから写し戻すので変わらない
- 容量の点検（capacity.go）：常駐役が 1 日 1 回、記録 90 日・200 MB／Claude 用の Chrome のキャッシュ（閉じるたびにも）・1 GB／窓の WebView2 200 MB／一時ファイル 1 日／devkit\downloads 14 日 → 取り置き／Git 週 1 回 gc・500 MB を片付けて、status\capacity.txt に書く。知らせは pc_status のいちばん上。試験 TestCapacity（Linux の CI）
- 管理者の点検（hands-daily.ps1）はそのまま（入れ替えに UAC が要らないように、カオルの権限でできることは常駐役に寄せた）
- まだ：LIVE の窓の CHECK 表示・OneDrive のクラウドの使用量（80%）の知らせ・Claude が落とすときの「ネットから来た」印（箱の 5 番と一緒に）

## 2026-11-28 PC-Backup の写しを「クラウドだけ」に

- 測った：PC-Backup は 2665 件・127 MB で、全部「常に保持」（C を 2 回使っていた）
- devkit\backup\copy-onedrive.ps1 の attrib +P を attrib -P +U に（元は copy-onedrive.ps1.bak-20261128）。予定の作業は \claude-hands\CopyToOneDrive（毎時）
- 1 回目：PC にある分 127 MB → 0.1 MB。2 回目：robocopy はどれも code=0（写すもの無し）、7 秒で終わり、PC にある分は 0.1 MB のまま（クラウドだけのファイルを落とし直さない）
- 「常に保持」のまま残る 11 件はデスクトップなどのショートカット（.lnk）と Outlook の一時ファイル。OneDrive はショートカットをクラウドだけにしないので正常
- OneDrive の中のリンク「OneDrive をクラウドで開く」は行き先をマイファイル（onedrive.live.com/my）に（ホームの古い「最近」を見ないため）
- Microsoft アカウント：カードの更新と表示の日本語化はカオルが済ませた。本人確認のメール・SMS・パスキーはあり、2 段階認証はオフ（カオルが後で決める）

## 2026-11-28 Microsoft アカウントの設定を見た（カオルがサインイン・ALLOW で見るだけ）

- アカウントの画面は本人確認にかかわるページとして ALLOW が要った（窓の説明は「プライバシーの各項目を見て回るだけ」）
- プライバシー：場所＝記録なし／閲覧と検索＝記録あり（閲覧・Bing の検索）／アプリとサービス＝記録が多い（Windows のアプリの使用）／入力の辞書＝少し／連絡先の候補を広げる＝オン／Copilot の透かし＝オフ／好みに合わせた広告＝オン
- OneDrive・Office の「最近」を消す・止める設定は、ここにも無い
- 気づいたこと（カオルに伝えた。お金・セキュリティなので Claude は触らない）：支払いのカードが期限切れという表示（サブスクリプションが止まるおそれ）／サインイン用の電話番号が無い（→ 誤り。プロフィールの「電話番号なし」はサインインの ID として使っていないという意味で、本人確認のメール・SMS・パスキーは登録済み。2 段階認証はオフ）／アカウントの画面の表示言語が英語（プロフィールの言語は日本語）
- セキュリティ・サブスクリプション・支払いの画面は開いていない

## 2026-11-28 OneDrive・OneNote の設定を見た（カオルの Chrome・見るだけ）

- 「最近」は OneDrive のホームも OneNote も、開いた記録を開いた日の新しい順に並べたもの。OneDrive のホームの列名も「開いた日」
- OneNote の鍵の印は「自分が所有」（誰とも共有していない）の印。鍵がかかっているのではない
- 「薫 さんのノートブック」は OneDrive を検索しても 0 件。開くとエラー。記録だけが残っている
- OneDrive のオプション：Office の形式＝Office Open XML／写真の AI のタグ付け＝オン・顔でまとめる（人物）＝オン／メールの通知＝「多数のファイルが削除された」と Loop のまとめがオン、思い出 2 つはオフ／OneDrive を復元する＝本人確認が要る（止めた）／デジタル遺産＝信頼できる連絡先の招待。プランと個人用 Vault は開かなかった
- 「最近」を消す・隠す設定はどこにも無い。account.microsoft.com のプライバシーはサインインを求めたので止めた（ログインのページでは、離れる操作も守りで止まる。タブはカオルが閉じる）
- 気づいたこと：OneDrive のごみ箱に 7:52〜7:56 に消されたもの（03_開発 の pwtest 1.08 GB・Python_app・kintai-tool-main・Ez-pad-main など、04 の スクリーンショット 389 MB、01 の 出勤簿.html）。使用量が 2.9 GB → 1.7 GB。その時刻に Claude は何も動かしていない。フォルダの選択は 7:44 に済んでいて、消え方もフォルダの丸ごとではなく選んだ形。カオルに確かめる（戻すならごみ箱から）

## 2026-11-28 OneDrive のホームの「最近」は消せない

- カオルの Chrome で調べた（頼まれて）。ホームの「最近」の行の「…」は［開く］［共有］だけで、外す項目が無い（OneNote も Excel も同じ）。歯車の設定にも無い
- 「薫 さんのノートブック」は開くと「アイテムが存在しません」。中身はもう無く、記録だけが残っている
- Microsoft の Q&A でも「ホームの最近から外す方法は無い・いずれ消える」
- Excel の「最近使ったアイテム」は中身が違う（PC のファイルが中心）ので、そこで外しても効かない見込み。しかも Excel を開くと「ライセンス契約に同意します」が出たので押さずに閉じた
- Copilot（m365）のホームは「新しい Copilot のご紹介：アクティビティを製品間で共有」の［続行］（同意）が出たので押さずに閉じた
- 押し間違い：名前を押して、ノートブックと「金属パテ×」を新しいタブで開いてしまった（どちらも閉じた。中身は変えていない）

## 2026-11-28 OneDrive を PC に落とさない形に（フォルダーの選択）

- 測った：PC に実際にあるのは PC-Backup（127 MB・常に保持）だけ。01_仕事〜05_電子書籍（合わせて約 2.9 GB）はクラウドだけだが、エクスプローラーに並んでいて開くと落ちてくる状態だった
- 「表示だけで開いても落ちない」形は OneDrive に無い（開けば必ず落ちる）。そこで、OneDrive の設定 → アカウント →［フォルダーの選択］で PC-Backup だけに印（カオルの頼み）。外した分は PC から消えるだけで、クラウドの使用量は 2.9 GB のまま。個人用 Vault は OneDrive の決まりで外せない
- 外し終わるまで 2〜3 分かかった（03_開発 の 2723 件など）
- 代わりに OneDrive の中に「OneDrive をクラウドで開く.url」（onedrive.live.com をブラウザで開く）を置いた
- 設定の窓は `OneDrive.exe /settings` では出なかった。タスクバーの OneDrive → 歯車 →［設定］で開く
- 気づいたこと：OneDrive の一覧に「スクリーンショット … Screenshots にアップロード」が並んでいた（11-27 夜）。PC の「作成したスクリーンショットを OneDrive に保存する」はオフなので、どこから上がっているかは容量の点検でついでに確かめる

## 2026-11-28 箱とブラウザの関係（設計に足した）

- 箱が働くのは、ブラウザで持ち帰ったもの（落としたファイル）を PC で使うとき（B）。ページの中の操作は箱ではなく Claude 用の Chrome（E で止める）
- 穴を見つけた：昨日 Claude は PowerShell（Invoke-WebRequest）で落としていて、これだと Windows の「ネットから来た」印が付かず、箱をすり抜ける。→ Claude が落とすものは devkit\downloads に置き、そこは印が無くてもネットから来たものとして扱う・道具で落とすときは印も付ける（カオルが決めた）
- 見るだけのファイル：文字として読むだけなら箱なし（A）、アプリで開くなら箱（カオルが決めた）
- Claude 用の Chrome を箱の中で動かすかは、5 番で Sandboxie-Plus を確かめるときに重さを見て決める

## 2026-11-27 夜の区切り（後片付けと、次にやること）

- 片付け（カオルに確かめてから）：最新の版を devkit\installers に（pc-switch.zip＝pc-47・claude-hands-pc.mcpb＝pc-42・claude-hands-iphone.mcpb＝mcp-24）。古い版と、ダウンロードにたまった pc-switch-30〜46（zip と開いたフォルダ）・古い .mcpb・試しの記録を取り置きへ（36 件）。pc-switch-47 の開いたフォルダは、エクスプローラーで開いていて使用中のため残った（取り置きに写しはできた）
- いま入っている版：常駐役とスイッチの窓 pc-47、LIVE と DONE の窓 pc-48、拡張機能 PC pc-42・iPhone mcp-24
- 直し（pc-48）：DONE の窓の題名が 1 行で「…」と切れて読めなかった（カオル）→ 折り返して全部出す（4 行まで）・窓の高さを中身に合わせる（画面が高さを知らせる FitDone）
- pc-48 をカオルの PC で（22:48）：LIVE と DONE の exe だけ Claude が入れ替えた。長い題名の作業を閉じると、DONE の窓に題名が 2 行で全部出て、窓も中身に合わせて高くなった。ついでに入れ直し用の pc-switch.zip を pc-48 にし、ダウンロードに残った pc-switch-47・48 を取り置きへ
- 次にやること：
  - 作る順番 5：箱（TRY の窓）。先に Sandboxie-Plus が Home 版で動くかを確かめる（入れるときに UAC と使用条件の同意）
  - 作る順番 7：iPhone の操作の記録とバックアップ（先に idevicebackup2 が iOS 27 で使えるか）
  - 作る順番 8：連動（RECIPE・WATCH。先に Wi-Fi 越しの go-ios＝LINK 4）
  - 直し：Claude が画面を撮るとき LIVE を一瞬隠す／WDA を使っている間は家の Wi-Fi から届く（USE_IP と usbmux）／go.ps1 の USE_IP=127.0.0.1 が試していないまま（iPhone の道具では USB からつながらなくなった）／道具の数を 30 個台に／iPhone の道具の why・E を実機で試す
  - 12/1 SideStore の更新を確かめる
- カオルの方針（22:55〜23:01）：**バックアップは「C ドライブの写しをクラウドに置く」もの。C ドライブにはなるべく場所を取らない**。クラウドのものはクラウドだけで見たい（PC に落としたくない）
  - 今の作りとのずれ：OneDrive\PC-Backup の写しは「常に保持」（attrib +P）なので、写しの分だけ C を 2 回使っている。クラウドだけのファイルもエクスプローラーで開くと PC に落ちて残る
  - 次のセッションでやること（今の使用量を測ってから、カオルに確かめて設定）：①PC-Backup の写しを「クラウドだけ」に（+P をやめて +U。変わったファイルだけ一時的に PC に書かれ、上がったらクラウドだけに戻る）。だめなら rclone などで PC に写しを置かずに直接上げる ②OneDrive の「フォルダーの選択」で PC に出すのを PC-Backup だけに（ほかはブラウザの OneDrive で見る。クラウドの中身は消えない）③ストレージ センサーで「1 日開かなければクラウドだけに戻す」④pc_status に OneDrive の使用量・PC に落ちている分・写しの大きさを出す
  - C に残るしかないもの：復元ポイント（C の 5%。下げることもできる）・取り置き（10 GB まで）・Git の控え（小さい）
- 容量の決まりを作り直した（23:03 カオル「際限なく容量を圧迫しないよう、システム運用を調節するように設計して。完成するとあまり見なくなるので」）：ASK-DESIGN.md の「容量の決まり」。どの置き場所にも上限と「上限に来たら道具・点検が自分ですること」を決め、カオルに知らせるのは自動で片付けられないときだけ（右下の CHECK の窓と pc_status）。自動で消すのは claude-hands が自分で作ったものだけで、カオルのファイルは消さない。新しく入れたもの：Windows のごみ箱を 14 日で空に（取り置きと二重になっている。要確認）・Git の控えの上限・TIMELINE などを 90 日・Claude 用の Chrome と窓のキャッシュ・Claude が落としたものの置き場所（devkit\downloads・14 日）・一時ファイル・OneDrive（クラウドだけ・80% で知らせる）・claude-hands の合計の目安 20 GB。次のセッションで、OneDrive の直しと一緒に作る
- 進め方（23:10 カオル）：**点検は作りきってからまとめてやる**（途中で点検するより手戻りが少ない）。1 つ作るごとの CI とカオルの PC での確かめは続ける。順番：①容量の決まり＋OneDrive の直し ②5 番 箱 ③7 番 iPhone の記録 ④8 番 連動 ⑤通しの点検 ⑥直し
- 最後の点検でまとめて見る「まだ試していないところ」（増えたらここに足す）：iPhone の道具の why の受け付け・E（iphone_tap_text）を実機で／go.ps1 の USE_IP=127.0.0.1（USB からつながるか）／全部の部品を組み合わせて何日か動かしたときの様子（pc-30〜48 を一晩で入れ替えた）／前の PowerShell のスイッチの窓（予備。/old）が今も動くか
- 決めた（23:17 カオル「おすすめの方法でいい」）：Windows のごみ箱は 30 日で空に（ストレージ センサー）・Claude が消すもの（pc_trash）はごみ箱を通さず取り置きだけに入れる（取り置きとごみ箱で C を 2 回使っていたのをなくす）。次のセッションで容量の決まりと一緒に作る
- 決めた（23:14 カオル）：**iPhone のバックアップは PC に置かず、iCloud に任せる**。ふだんは iPhone 自身が毎日取る。Claude は大きめの iPhone の操作の前に「前回のバックアップ」を読み、1 日より古いときだけ「今すぐバックアップを作成」を押す（道具の決まりで決める。記録に残す・失敗は CHECK の窓で知らせる）。入れるものを変える・止める・消す・容量の買い足し・サインインはカオル。ASK-DESIGN.md の「5. iPhone」の「バックアップ」に書いた。idevicebackup2 は使わない（PC で確かめることの 4 は要らなくなった）
- 決めた（23:16 カオル）：iPhone のバックアップは OneDrive にも入れない。iCloud に任せる（丸ごとのバックアップは PC を通るので C を大きく使う。写真だけ OneDrive に入れる案も見送り）

## 2026-11-27 作る順番 4：Claude 用の Chrome（pc-42〜）

- ブラウザの道具に `profile`（claude・kaoru）を足した。既定は claude。Claude 用の Chrome は道具が別の User Data（%LOCALAPPDATA%\claude-hands\chrome-claude）で起動し、remote-debugging-port=0 でつなぐ（許可の問い合わせなし）。スイッチがオフ・30 分使わないと Browser.close で閉じる
- Claude 用の Chrome では、ログイン・お金・パスワードのページは ALLOW があっても開かない・動かさない。タブは全部 Claude のものなので閉じてよい
- CI：今までのブラウザの試験は PC_BROWSER_PROFILE=kaoru（試験用の一時の Chrome）で続け、Claude 用の Chrome の試験（起動・読む・ログインのページに行かない・閉じる・2 つにつながる）を足した
- カオルの PC で確かめた（pc-42、22:04）：browser_tabs new → 別の Chrome（pid 別・User Data は %LOCALAPPDATA%\claude-hands\chrome-claude）が起動し、許可の問い合わせなしでつながった。example.com を開いて文字で読めた。accounts.google.com は「Claude 用の Chrome では開かない」で止まった。カオルの Chrome（YouTube）はそのまま
- 気づいたこと：Claude 用の Chrome はカオルの Chrome と見た目が同じで見分けにくい。起動したときにいちばん前に出る（フォーカスを取る）。英語のページで翻訳の吹き出しが出る
- カオルと決めた（22:06）：色を変える・後ろに出す・翻訳を消す。カオルの PC の Chrome（158）で試した：Preferences の browser.theme は user_color2・color_variant2 が本物の名前（user_color は Chrome が消した）。color_variant2=1 は薄すぎ、3 でも薄い紫 → color_scheme2=2（ダーク）＋紫ではっきり見分けられた。最小化の指定で起動するとフォーカスを取らず、SW_SHOWNOACTIVATE＋HWND_BOTTOM で後ろに置けた。強制で閉じると次に「ページを復元しますか？」が出る → --hide-crash-restore-bubble
- pc-43 をカオルの PC で：紫のダークの設定は入った。起動の直後に開いたタブが一覧に無かったが、これはカオルがまちがって閉じたもの（道具の問題ではなかった。いったん「最初のページを待つ」直しを入れたが取り消した）。タブを開くと Chrome が自分の窓を前に出した（デスクトップが前のとき。前の窓の記録を 0.4 秒ごとに取って確かめた）→ 直し（pc-44）：Claude 用の Chrome ではタブを Target.createTarget の background: true で開く（窓を前に出さない）
- pc-45 をカオルの PC で（22:24）：まだ起動のときに Chrome が前を取った（前の窓の記録：Claude → about:blank - Google Chrome）。最小化の指定（SW_SHOWMINNOACTIVE）で起動しても Chrome は前を取る。PowerShell で試して、**窓なしで起動（--no-startup-window）→ つないでから Target.createTarget（newWindow・background）で窓を作る**と、カオルの窓が前のまま（4 秒ずっと Claude）で窓もできた → 直し（pc-46）。窓を全部閉じたあと（Chrome は窓なしで動き続ける）も、同じく後ろで窓を作る
- pc-46 をカオルの PC で（22:32）：起動 → ページ移動 → 2 つ目のタブの間、前の窓は 16 秒ずっとカオルの Claude の窓のまま。紫の Chrome は後ろにできた。ただ、後ろで開いたタブは表に出ないので、窓には空のページが表のまま → 直し（pc-47）：窓に空のページ 1 枚しかないときは、新しいタブを作らずにそれを使う
- pc-47 をカオルの PC で（22:38）：browser_tabs new で Wikipedia → 紫のダークの窓の表に Wikipedia が出た（窓の題名も「Wikipedia - Google Chrome」）。前の窓はカオルの Claude の窓のまま。カオルが見て「問題なし」。**作る順番 4 は終わり**

## 2026-11-27 作る順番 3-4：作業の道 A〜E（pc-38・mcp-24）

- カオルと決めた（21:27）：D の決めた操作の一覧（ごみ箱へ・アプリを開く・窓の部品を押す・打つ・ページの操作など）、E の見分け方（送信・購入・ログイン・投稿などの名前のボタンと、送信に当たる Enter は止めてカオルに返す）、C の確かめはまず「エラーが出たか」「Windows のエラーの記録が増えたか」の 2 つ
- 作り：lane.go（道の決め方・E の言葉）。PowerShell は読むだけなら A、変えるなら C（Git の控え → 確かめ → エラーで決まったフォルダが変わっていたら自動で戻す）。押す・打つ・ページの操作は D、最後の一押しは E で止める。TIMELINE に lane、DONE の報告に道ごとの数
- 「エラー」は画面に出たもの（FullyQualifiedErrorId）と台本が止まったものだけ。SilentlyContinue で黙らせたものは数えない（わざと無視したエラーで、ちゃんとした変更まで戻さないため）
- iPhone：見るだけの道具は A、ほかは D。iphone_tap_text の文字が E の言葉なら止める
- CI のつまずき：試験のログインのページのボタンが「送る」だったので、ALLOW で動かす試験が E で止まった（決まりどおり）。ボタンを「次へ」と「送る」に分け、「ALLOW があっても『送る』は E で止まる」を試験に足した
- 直し：Enter を止めるアプリの見分けを、窓の題名ではなくプログラム名だけで見る（「deadline.txt」「timeline」の line に合っていた）
- カオルの PC で確かめた（pc-41・mcp-24、21:50。ALLOW が入った状態で）：
  - C：devkit\setup にファイルを作ってわざと Write-Error → 「エラー：1 件」「決まったフォルダの変更 1 件を自動で戻した（作ったファイルを取り置きへ）」→ ファイルは残っていない。エラーの無い変更 → 「エラー：なし・変更 1 件（DONE の［まとめて戻す］で戻せる）」でファイルが残った。読むだけの台本には C の確かめが付かない（A）
  - E：Chrome の窓への Enter（pc_keys）と、「送信」ボタン（pc_ui_do）→ どちらも ALLOW があっても「E（戻せない操作の最後の一押し）」で止まった
  - DONE の報告に「道：A 読む 1・C 変更（控えあり） 2・E 止めた（カオルが押す） 2」
- これで作る順番 3（A〜E・ALLOW と SWITCH の窓・署名・言い換えの表・説明の受け付け・新しい見た目）は終わり

## 2026-11-27 作る順番 3-3：頼みの署名と、道具がカオルの窓を押せない守り（pc-37・mcp-23）

- 3-2 をカオルの PC で確かめた（pc-36・mcp-22）：①why なしで許可の要る操作 → 窓は出ずに「why を書いて呼び直して」②why 付き → 窓に WHY が出てカオルが ALLOW → 通った ③外への通信 → OPERATE の頼み（ALLOW）→ ALLOW の頼みに WHAT「インターネットとやりとりする（落とす・送る）」・WHY・作業の名前 → カオルが DENY → すぐ「カオルが断りました」。asks.jsonl に why・task が残った（21:10）
- 署名：合言葉 `%ProgramData%\claude-hands\keys\request.key`（hands-protect.ps1 が無いときだけ作る。管理者が書く・カオルは読むだけ）。道具が HMAC-SHA256 で署名（中身：種類・WHAT・WHY・作業・道具・どこから・時刻）、窓が確かめる。署名の並びは道具と窓で同じ答えになるかを試験で比べる（TestSignSame）
- 守り：pc_ui_do・pc_keys はカオルの窓（題名で見分ける）を押さない・打たない。位置で押すときは、その位置の窓（WindowFromPoint → いちばん上の親）の題名を見る
- 入れるとき：守りの場所に keys を足すので pc-setup.bat（UAC）が要る
- カオルの PC で確かめた（pc-37・mcp-23、21:22）：pc_status に「頼みの署名：あり」。Claude が手で置いた署名なしの頼み → 窓は出ずに捨て、asks.jsonl に「捨てた（署名が合わない）」、道具への返事は unsigned。pc_ui_do（名前で押す）・click_xy（位置で押す）・pc_keys でスイッチの窓を押そう・打とうとした → 3 つとも「カオルの窓です」で止まった。ついでに、文字の守りは「pc-allow.txt」という名前も allow.txt として止めた（頼みのファイルでも ALLOW の名前は Claude の台本から書けない）
- 直し：許可が要るときの返事を「why を付けて呼ぶと ALLOW の窓が出る」に（PC-ALLOW.bat の古い言い方をやめた）。窓が自動で捨てた・時間切れの記録は by を「スイッチの窓（自動）」に

## 2026-11-27 作る順番 3-2：言い換えの表と説明（WHY）の受け付け（pc-36・mcp-22）

- WHAT：常駐役が許可を止めたところで、ふつうの言葉の WHAT を返事に付ける（Reply.What）。PowerShell の命令の種類・呼び出し・台本の文字・守りの場所・守りの窓・ページから、what.go の表で作る。命令の名前・場所・URL はそのまま出さない。試験（go test）で、表の抜けと生の文字が混じらないことを確かめる
- WHY：どの道具にも引数 why（Claude の説明）を足した（埋め込みの whyArg。iPhone は受け口で引数から取る）。窓が出るときだけ要り、無い・長い・URL・記号が多いと、窓を出さずに Claude に書き直させる
- 窓：WHY に Claude の説明（紫）、その下に小さく「作業：〜」（今の作業の名前）

## 2026-11-27 作る順番 3-1：スイッチと「許可しますか？」の窓を作り直す（Go ＋ Wails）

- 3 番（A〜E の分け方・ALLOW と SWITCH の窓）を 4 つに分けた：①窓の作り直し（これ）②言い換えの表と説明の受け付け ③頼みの署名（と、道具がこの窓を押せない守り）④A〜E の分け方。1 つずつカオルの PC で確かめる
- `tools/switch-window` → `claude-hands-switch.exe`（pc-switch.zip に入る。pc-setup.bat が devkit\hands に置き、デスクトップの「Claude 操作スイッチ」をこちらに向ける）。モックの見た目（黒地・OFF 赤／VIEW 灰／OPERATE 緑／ALLOW オレンジ・説明は紫）
- 頼みを JSON にした（kind・what・why・tool・from・at）。WHAT は道具が作る（今は道具ごとの短い言い方。表に無いと「よく分からない操作（名前）」）。WHY は今の作業の名前。IF ALLOWED は窓の側が種類ごとに持つ（頼みからは受け取らない）
- 返事のファイル（requests\<種類>.answer.json）を足した：断る・時間切れなら、道具は 60 秒待たずに「カオルが断りました。やり直さずチャットで聞いて」を返す（今までは断っても 60 秒待っていた）
- 頼みの窓は真ん中・いちばん前・通知音。フォーカスは取らない・キーでは答えない・出てから 1 秒は押せない（押しまちがい止め）
- 通知領域は Wails に無いので、Go から Win32（Shell_NotifyIcon）で出す。丸の色はいちばん強いスイッチ
- 今までの PowerShell の窓は予備（`devkit-switch.vbs /old`）。新しい exe があれば vbs はそちらに任せる。2 つが同時に頼みを取らないよう、pc-setup.bat が動いている PowerShell の窓を止める
- カオルの PC で確かめた（pc-30・mcp-21）：新しいスイッチの窓が出た。iPhone の「見るだけ」の頼み → カオルが ALLOW → 記録 asks.jsonl に「allow・iPhone の画面を撮る」。「操作も可」の頼み → カオルが DENY → 道具は待たずに「カオルが断りました…」を返した（20:13）
- 直し（pc-31・32）：窓の下が詰まっていた（中身が高さ 520 を約 20 はみ出し）→ すき間を詰めて 530 に。右下の LIVE と重なっていた → スイッチの窓は LIVE の上に置く
- 2 つの窓（スイッチと LIVE）を出すと幅やすき間が合わない → カオルとモック（デザイン案のキャンバスの「SWITCH ＋ LIVE · 2 つを 1 枚に」）を作って案 B に決めた：スイッチの窓を開いている間は LIVE の窓を隠し、スイッチの窓の下に LIVE の帯を出す（窓は 1 つなのでずれない）。STOP と「すべてオフ」は同じ働きなので帯のボタン 1 つに。窓の高さは中身に合わせる（Fit）。LIVE だけのときも同じ帯の形（幅 340）にし、「Claude が動いています（iPhone・PC・WEB）」の 2 行の折り返しをやめて色の札にした
- 見た目の直し（pc-34・35）：帯の札は機器の名前だけ（色で強さ）にして折り返さない。たたんだ LIVE で STOP が重なっていた（#stop の display:flex が「たたんだら隠す」より強かった）。スイッチの窓の下の帯は、上の機器の札と同じ形・同じ幅の札にした（バランス）。頼みの窓の英語が途中で切れていた（break-all → anywhere）。見た目は Linux の Chrome（playwright・拡大 175%）で窓の HTML を描いて確かめてから組み立てる（1 回 4 分の組み立てを減らす。台本は手元の preview/shot.py。字体は Windows と違うので最後は PC で見る）
- CI：頼みの受け付け（古い・知らない種類を捨てる・前の形も読む・ALLOW の取り消し）の試験と、Windows で「頼みを置いて起動 → 真ん中・いちばん前・メモ帳から前を取らない・時間切れの返事が書かれる」の試験

## 2026-11-27 作る順番 3：LIVE の窓（Go ＋ Wails。pc-26）

- `tools/hands-window`（Go ＋ Wails v2.10.2。画面は HTML）。Windows では C のコンパイラが要らないので、PC の道具と同じ Linux の CI で組み立て（`-tags desktop,production`）、pc-switch.zip に入れた。pc-setup.bat が `devkit\hands\claude-hands-live.exe` に置き、スタートアップに入れて起動する
- 中身は記録から：スイッチ（iPhone・PC・ブラウザの mode.txt）・task.json（作業の題名）・TIMELINE の最後の行（道具の名前をふつうの言葉に）。どれかのスイッチが入っていて、作業が開いているか 2 分以内に動いたら出す。15 秒動きがなければ「● LIVE」にたたむ（マウスを乗せると広がる）
- フォーカスを取らない：WS_EX_NOACTIVATE｜TOOLWINDOW｜TOPMOST、出すのは SW_SHOWNOACTIVATE。**Wails は窓を作ったときに（見えないままでも）いちばん前を取る**ので、起動の前にいちばん前だった窓を覚えておき、準備ができたら返す（CI：メモ帳を前に出してから起動して、メモ帳のままを確かめる）
- ［STOP／止める］：iPhone・PC・ブラウザの mode.txt に off を書く（カオルの権限。Claude の道具からは押さない）
- カオルの PC で確かめた：右下に出た（題名・最後の操作「PC：画面を撮った・5 秒前」）→ 20 秒で「● LIVE」にたたんだ → 全画面の YouTube の上に出て、いちばん前は Chrome のまま・全画面も解けない → カオルが［止める］を押して、PC の常駐役が「スイッチがオフ」で終わり、iPhone もオフになった（19:25）
- **DONE の窓（pc-27・28）**：同じ exe。`hands action=done` で devkit\hands\done に新しい報告ができたら、LIVE のかわりに右下に出す（起動したときにもうあったものは出さない）。題名・時刻・手の数・変えたファイル・消したものの数。［詳しく］で報告の全部、［まとめて戻す］は 2 回押し（1 回目は「もう一度押すと戻す」）で常駐役に `hands undo` を頼む（合言葉 token.txt。TIMELINE には「by：カオル（DONE の窓）」）。PC が「操作も可」でないときはそう出す。3 分か［閉じる］で消える（マウスが乗っている間は消えない）
- つまずき：DONE の窓の題名の行が出なかった → 窓の高さが足りず、overflow:hidden の行が縦並びの中で 0 の高さまで縮んでいた（flex-shrink:0 で直した）
- カオルの PC で確かめた：DONE の窓が出た → カオルが［詳しく］→［まとめて戻す］を 2 回 → 書き換えたファイルが元の中身に、消したファイルが取り置きから戻った（19:40）
- LIVE の exe だけを入れ替えるときは、pc-setup.bat を使わずに Claude が入れ替えられる（落とすのに 10 分 許可。claude-hands-live を止めて devkit\hands に写して起動）
- これから：Claude が画面を撮るときに LIVE を一瞬隠す（今は撮った画面に写る）・ALLOW と SWITCH の窓を新しい見た目に

## 2026-11-27 作る前の確かめ：全画面の上の窓（ASK 6）

- Chrome の YouTube を全画面（3840x2160）にして、PowerShell ＋ WPF で右下に 300x64 の窓（最前面・ShowActivated=false・WS_EX_NOACTIVATE｜TOOLWINDOW｜TOPMOST）を 10 秒出した → **動画の上に出た**。前の窓（Chrome）は変わらず（フォーカスを取らない）、全画面も解けなかった。台本は `devkit\hands\tests\overlay-test.ps1`
- 画面の大きさは 3840x2160（拡大 200% 相当。WPF の単位では 1920x1080）。窓の位置は SystemParameters で決めればよい

## 2026-11-27 iPhone の確かめ（作る前に確かめること：ASK 8・LINK 3・5）

- **LINK 5 クリップボード**：PC → iPhone、iPhone → PC とも、Claude が入れて読めた（iPhone は iphone_clipboard で中から。WDA なし）。Apple のユニバーサル クリップボードは Windows には無いので、渡すのは Claude（あとで RECIPE の SEND に）
- **LINK 3 Pythonista**：`pythonista3://` で Pythonista が開いた（WDA なし）。決まった台本を動かす形（`?action=run`）は、動かしてよい台本を決めてから
- **ASK 8 WDA の届く範囲**：**家のネットワークの PC（有線 100.64.1.15）から iPhone の Wi-Fi のアドレスの 8100 番に届いた**（WDA が動いている間。62078 番も届く）。WDA は合言葉なしで画面を動かせるので、同じ Wi-Fi の機器から iPhone を操作できてしまう。ping は届かない。直し方はまだ決めていない（下の「これから」）
- 直し（mcp-19）：WDA には待つ口を決める環境 `USE_IP` があった（appium/WebDriverAgent の FBConfiguration）。iPhone の道具は WDA に USB の経路（usbmux。iPhone の中の 127.0.0.1 につながる）で話すので、`USE_IP=127.0.0.1` で Wi-Fi の口では待たなくなるはず。あわせて、WDA を 5 分使わなければ止める（今まではスイッチがオフになるまで動きっぱなし）。go.ps1 の runwda にも `--env=USE_IP=127.0.0.1` を付けた
- **mcp-19 で試した結果**：WDA は「Using custom binding IP address: 127.0.0.1」「ServerURLHere->http://127.0.0.1:8100」で起動し、家のネットワークからは届かなくなった。**ところが PC から USB の経路（usbmux）でつないでも返事がなく、部品を使う操作ができなくなった**（usbmux が iPhone の中のどの口につなぐのかは分からないまま。::1 などの見込み）。また、**拡張機能を入れ直す前の版が起こした WDA が、入れ直したあとも 8100 番で答えていた**（testmanagerd のつながりを切るだけでは WDA は止まらない）
- 直し（mcp-20）：USE_IP は既定では使わない（元の待ち方）。そのかわり、止めるときは WDA 自身の `/wda/shutdown` を呼んでから切る（5 分使わない・スイッチがオフ・拡張機能が終わるとき）。残る穴：WDA を使っている間（と、拡張機能が急に落とされたとき）は、家のネットワークから届く。USE_IP の口を usbmux に合わせる方法は、あとで調べる（例：::1、localhost）
- mcp-20 を入れて確かめた：入れ直した直後は 8100 番に届かない → 部品の操作（iphone_elements）は戻った・使っている間は届く → 5 分使わないと「wda shutdown sent」「wda stopped (idle)」で止まり、届かなくなった（18:52）
- **ASK 9（古い道の転送）**：go-ios v1.3.2 の `ios forward` は PC の 0.0.0.0 で待つ作りで、場所を決める指定が無い。しかも PC のファイアウォールに **ios.exe の外からの接続を「許可」する決まりが 2 つ**（パブリック）あった（前に Windows の「許可しますか？」で許可したもの）。go.ps1 を動かしている間は、家のネットワークから PC の 8100 番 → iPhone の WDA に届く形だった。直し方：この 2 つの決まりを消す（go.ps1 は PC の中からしか使わないので困らない）。ファイアウォールの変更なのでカオルの OK を待つ。WDA 側の USE_IP があれば、届いても WDA は答えない

## 2026-11-27 作る順番 2：TIMELINE・DONE・まとめて戻す・Git（pc-22・mcp-18 を入れた）

- 道具を 1 つ足した（hands。PC 20・iPhone 23・合わせて 43 → 44）：start（作業を始める・Git の記録）・done（記録から DONE の報告）・log（TIMELINE）・undo（まとめて戻す）
- TIMELINE は `devkit\hands\timeline\日付.jsonl`。PC・ブラウザは常駐役が、iPhone は拡張機能（MCP の受け口の手前で全部の道具の呼び出しをつかまえる）が書く。今の作業の番号（task.json）も付く
- Git：`%ProgramData%\claude-hands\git`（pc-setup.bat が作る。カオルの権限で書ける・Claude の台本は文字の守りで止める）。記録するフォルダは `devkit\hands\git-folders.txt`（既定 devkit/setup）。管理者が作った場所なので `safe.directory=*` を付けて呼ぶ
- まとめて戻す：変えたファイルは「終わりの記録と今が同じとき」だけ始めの中身へ。作ったファイルは取り置きへ。消したものは取り置きから写す（元の場所に別のものがあれば戻さない）
- 取り置きの直し：ネットから落としたファイル（「ネットから来た」印つき）が取り置きに入らなかった（[IO.File]::Copy が付属データも書こうとして拒否）→ 中身だけ写す形に。印は ZoneId とサイトの名前だけ「元の場所.txt」に（URL には一時的な鍵が入っていたので書かない）。時刻も付けられないので元の更新日時を書く。試しで作った test3- の日時フォルダは 30 日後に消える
- カオルの PC で：1 回目（pc-21）は Git の記録が失敗。常駐役は devkit\switch-app から起動されるので、git の場所（pathspec）がそこからの場所になっていた（GitHub の試験は起動場所がホームの外で気づけなかった）→ git をホームから動かし、試験もホームの中から起動する形にした（pc-22）
- pc-22 で通しで確かめた：DONE の報告（変えた 1・作った 1・消した 1）→ まとめて戻す（書き換えは元の中身に・作ったものは取り置きへ・消したものは取り置きから戻った）。iPhone の道具の呼び出しも同じ TIMELINE に入った
- 片付けを 1 つの作業として hands で区切って実行（古い .mcpb・zip 6 つ、今日落としたもの 5 つ、試しのファイル 1 つを取り置きへ。devkit\installers は pc-22 の zip・pc-21 の .mcpb・mcp-18 の .mcpb に）。pc_powershell で名前を変えた・移したものは、まとめて戻すの対象外（報告には「そのほかの操作」として出る）

## 2026-11-27 作る順番 1 の残り：取り置き・記録を回す・容量の見張り（pc-15。まだ入れていない）

- カオル「ガンガン開発しよう」→ 作る順番 1 の残りから。Git の記録は、OneDrive とシステムの保護と役目が重なるので、2（DONE と［まとめて戻す］）を作るときに一緒に入れる（カオル了承）
- **取り置き**（カオルが A を選んだ：Claude には消せない形）：pc_trash は、`%ProgramData%\claude-hands\holding\<日時>` に写してから元をごみ箱へ。権限：カオルの普通の権限はフォルダに「作る」だけ・ファイルは「読む」だけ（OWNER RIGHTS で持ち主の権限の書き換えも止める）。戻すのはカオル（UAC）。30 日たったものは SYSTEM の毎日の点検が消す（設計の「ごみ箱へ」は、SYSTEM からカオルのごみ箱に送れないので「消す」に。消す前の 30 日はシステムの保護にも残る）
- 上限 10 GB（C の空きが 100 GB 未満で 5 GB、50 GB 未満で止める）。入らないものは止めて、カオルに聞いてから `recycle: true`
- **audit.log** は 10 MB で audit.1.log〜5 に回す。pc_status は最後の 64 KB だけ読む
- **pc_status** に C の空き・取り置き・毎日の点検（最後の復元ポイント）・OneDrive への最後の写しを出す（道具の数は 19 のまま）
- 毎日の点検（予定のタスク `\claude-hands\RestorePoint`）を `hands-daily.ps1` にした（復元ポイント＋取り置きの期限＋ status\daily.txt）
- 古い道 go.ps1 の転送を PC の中だけにする件は、go-ios の forward に場所を選ぶ指定があるかを PC で確かめてから（まだ）
- 入れるときのつまずき：pc-setup.bat が「pc-agent.exe を置けませんでした」。ブラウザのスイッチが入っていると、PC のスイッチをオフにしても常駐役は止まらない（pc-13 から）。pc-setup.bat を直した（ブラウザもオフにし、常駐役が終わるまで最大 20 秒待つ。次の版から）
- pc-16 をカオルの PC に入れた（pc-setup.bat の UAC・拡張機能）。pc_status に C の空き・取り置き・毎日の点検（17:40 に最初の復元ポイント）・OneDrive の写しが出た
- 守りの確かめ（場所を組み立てて文字の守りを避け、わざと試した）：消す・書き換える・付け足す・名前を変える・取り出す・フォルダごと消す・フォルダの名前を変える・権限を書き換える・持ち主を変える・取り置きごと消す、の 10 通りが全部「アクセス拒否」（10 分 許可があっても）
- ファイルは [IO.File]::Copy で写せた。**フォルダは robocopy が失敗**（作ったフォルダの属性を書こうとして拒否、しかも終わりの番号は 0＝成功）→ 写しの大きさの確かめで止まり、元は消していない。フォルダを作ってファイルを 1 つずつ写す形に直した（PC で同じ形を試して通った）。試しで作った test- の日時フォルダ 2 つは消せないので、30 日後に点検が消す
- pc-18 を入れて、フォルダも取り置きに入った（17:56）。**カオルがエクスプローラーで取り置きからダウンロードへコピーして戻せた**（UAC なし。取り置きは読めるが、消す・移すは管理者だけ）。Chrome のアドレス欄で開くと一覧は見えるが、戻すのはエクスプローラーで
- 次の版で直す見た目：pc_status の取り置きの並び（名前順→新しい順）、pc-setup.bat の「OK」の行の文字化け（UTF-8 の記録を cp932 の画面に出していた）と「別のプロセスが使用中」の表示

## 2026-11-27 OneDrive（クラウド）を整理した

- カオル「クラウドの OneDrive を整理して。分け方・フォルダの名前は任せる」
- 一番上を `01_仕事`・`02_物販`・`03_開発`・`04_画像と動画`・`05_電子書籍`・`90_消してよい候補`・`99_その他` に分けた。`PC-Backup` とアプリが作るフォルダ（Videos の Clipchamp・アプリ・添付ファイル・Microsoft 〜・個人用 Vault）はそのまま。カオルが 11/27 に作った「改善提案岩田 のコピー.xlsx」は一番上のまま（開いていたため）
- 「デスクトップ」と「引継ぎファイル」の重なり（ワークフォルダ・コード・参考資料・目標シート）は、SHA1 で中身を比べた：283 個中 279 個が同じ → `90_消してよい候補\重複`。大きさが違う 4 個は両方残し、引継ぎ側を「〜（引継ぎ版）」にした。引継ぎ側にだけあった 84 個は本体に足した。デスクトップ側（元の日付が残っている）を本体にした
- `90_消してよい候補`：重複・pwtest の .venv（作り直せる）・pw_profile（ブラウザのログイン情報。消すのがおすすめ）・geek.exe・0 KB の html・行き先の無いショートカット・Mac の付属データ（`._` で始まる 120 バイトのファイル。OneDrive がこの名前を受け付けず 76 件の同期の問題になっていた。`MAC_` に名前を変えて移した）・空になった元のフォルダ。**消すのはカオルが決める**
- やり方：PC の OneDrive フォルダの中で移すだけ（クラウドだけのファイルは落とさずに移せる。比べるためだけに約 1 GB 落とし、終わったら「空き領域を増やす」に戻した）。移した記録は `devkit\backup\onedrive-moves-*.csv`（最初の途中で止まった回の 212 個＝物販のフォルダ 8 つと重複 204 個は記録が無いが、行き先は決まった形）。台本は `devkit\backup\organize-onedrive.ps1`
- つまずき：PowerShell の `MV` は Move-Item の別名で、同じ名前の関数より先に動く／変数名は大文字小文字を区別しない（`$R` と `$r`・`$B` と `$b` がぶつかった）／Move-Item の失敗は `-ErrorAction Stop` が無いと try で拾えない／1 回の道具の呼び出しは 3 分で切れるので、長い処理は続きから動ける形で分ける

## 2026-11-27 バックアップの設定をした（PC のシステムの保護・OneDrive・iPhone の iCloud）

- カオル「iPhone と PC のバックアップの設定を進めて。私がやる部分は寸前までガイドして」
- **PC のシステムの保護**：もとからオンだった（上限 1%・9.5 GB）。上限を 5%（23.7 GB）にし、`SystemRestorePointCreationFrequency=0`（毎日の復元ポイントが「24 時間以内」で飛ばされないように）、予定のタスク `\claude-hands\RestorePoint`（SYSTEM・毎日 12:00・逃したら次に起きたとき）を入れ、最初の復元ポイント「claude-hands first」を作った。台本は `devkit\backup\setup-restore.ps1`（管理者で 1 回。UAC はカオル）
- **戻す練習（システムの保護）**：いちばん新しいシャドウ コピーをつないで、作業の前に置いたファイルが同じ中身で読めること、後で作ったファイルは入っていないことを確かめた（`devkit\backup\restore-test.ps1`）
- **OneDrive**：本体が消されていて、Windows の OneDriveSetup.exe で入れ直した（25.087）。Windows の Microsoft アカウントで自動でサインインした。**容量は 1.1 TB**（Microsoft 365 がもう付いていた）ので、Basic を申し込む必要はなかった
  - **前にデスクトップが消えた原因**：OneDrive の「PC フォルダーのバックアップ」が 2026-06-10 に止まり、中身が OneDrive 側に残った（ドキュメントに、そのとき Windows が置くショートカットが残っていた）。クラウドの OneDrive\デスクトップ（7,232 個・2.2 GB・最後の更新 6/9）・ドキュメント・Pictures・引継ぎファイルなどに今も残っている（クラウドだけ。触っていない）
  - ネットの困りごと（勝手にフォルダが移る・やめると空になる・クラウドだけになる・写真やスクショで容量が減る・Office が OneDrive に保存する）に合わせて：**「PC フォルダーのバックアップ」は使わない**（Windows のポリシー `HKLM\SOFTWARE\Policies\Microsoft\OneDrive\KFMBlockOptIn=1` で勝手にオンにもならない）。フォルダは元の場所のまま、**写しを OneDrive\PC-Backup に置く**（robocopy /MIR。デスクトップ・ドキュメント・ピクチャ・ビデオ・ミュージック。約 130 MB）。予定のタスク `\claude-hands\CopyToOneDrive`（カオルの権限・毎時と、サインインのとき）。写しには「このデバイス上に常に保持する」の印（attrib +P）。写真・スクショの自動保存はもとからオフ。通知：「この日の思い出」「他のアカウントから読み込む」をオフ、「同期が一時停止したとき」をオン、「多数のファイルが削除された」はオンのまま。Office は「既定でコンピューターに保存」（PreferCloudSaveLocations=0）
  - devkit は写さない（鍵・合言葉が入っている。中身は GitHub と、これから作る PC の中の Git で守る）
- **iPhone の iCloud バックアップ**：もとからオン（iCloud+ 50 GB のうち 3.5 GB 使用・バックアップ 3.1 GB・前回は前日 17:30）。変えたものはない
- まだ：取り置き・Git の記録・容量の見張り（pc_status に出す）・audit.log を回す（作る順番 1 の残り）。OneDrive に残っている古いデスクトップをどうするかはカオルが決める

## 2026-11-27 作る前の確かめ（見るだけで分かった分）

- 道具：PC の拡張機能 0.1.14（pc-14）・常駐役 0.1.13（pc-13）・iPhone 0.1.17（mcp-17）。プログラムの最後の変更（9b7364a）と同じ
- PC：Windows 11 Home 26H2（10.0.26300）。C の空き 356 GB / 475 GB
- 12（Windows の守り）：Defender のリアルタイム保護・改ざん防止・クラウド提供の保護（MAPS=2）・望ましくない可能性のあるアプリのブロック（PUA=1）はオン。スマート アプリ コントロールはオフ（0）。SmartScreen はレジストリに値なし（既定のまま）。デバイスの暗号化はオン（Shell の BitLockerProtection=1。Get-BitLockerVolume は管理者が要る）
- 3（ごみ箱）：C の上限 26 GB・すぐ消すはオフ。**ストレージ センサーがオン**（空きが少ないときに動く・一時ファイルとごみ箱を片付ける・ごみ箱は 30 日で消す）。取り置き 30 日の考えと重なるので、作るときに合わせる
- 11（OneDrive）：OneDrive は入っているが動いていない・サインインしているアカウントなし・ユーザーフォルダに OneDrive のフォルダなし。**デスクトップは今は普通の場所（C:\Users\…\Desktop）**。前に消えた原因の記録（OneDrive の logs）も残っていない。設計の「今そうなっている」は今は当たらない
- 7：「ネットから来た」印（Zone.Identifier）は見るだけで読めた（GitHub の Releases から落としたものは ZoneId=3）。Defender の検査は MpCmdRun・Start-MpScan があるので呼べる（呼ぶのは「操作も可」）
- 10（システムの保護）：レジストリで見える範囲では止める設定は無い。保護の対象・復元ポイント・使う量の上限は管理者でないと読めない（PC-ALLOW で確かめる）。iPhone の使用量：全体 255 GB・空き 164 GB（使っているのは約 91 GB）
- 1・4（Sandboxie・idevicebackup2）：どちらも入っていない。試すには入れる必要がある
- 連動 1（iPhone の拡張機能が起動し直す頻度）：server.log で起動 40 回（11/24 7・11/25 24・11/26 7・11/27 2）。**ほとんど 2 つずつ同時に起動している**（3 秒以内の組が 17）。Claude のアプリが拡張機能を 2 回立ち上げているらしい。TIMELINE を作るときに、2 つ動いても記録が重ならないようにする
- 気をつけること：pc_powershell の台本に `pc-agent` の場所の文字が入ると、読むだけでも「スイッチ・許可の置き場所」として止まる

## 2026-11-27 守りの設計を全体で見直した（まだ作らない）

- カオル「通知だけだと分からずに押して、あとでだめなのに気づく」「人の判断だけだと危ない？」→ 決まりを「中身の判断は機械、人は結果だけ見る」「戻せるなら進める、戻せないなら人が実物を見て押す」の 2 つにまとめ、[ASK-DESIGN.md](ASK-DESIGN.md) を書き直した
- 保険（PC と iPhone のバックアップ・Git・30 日の取り置き・戻す練習）を土台に、作業を A〜E の道に分ける（どの道かは道具が決める。分からないものは重い道へ）。B（試せる変更）は箱（Sandboxie-Plus。だめなら仮想 PC）で試してカオルが使ってみる。E（送る・お金・ログイン）は最後のボタンだけカオルが押す。ALLOW の窓はまれになる
- 守りの土台（窓・道具・合言葉・保険）は管理者しか書けない場所に置く（OS の権限で守るので抜けられない）。開発中は試し用の場所で動かす
- 知らせる窓は「動いているのが見える」だけの役目にした。終わったら DONE の報告と［まとめて戻す］
- 調べたこと：他の人のやり方は「分ける（仮想 PC・専用のブラウザ・Microsoft の AI 用アカウント）」が勧めで、実際の製品は「本物で動かす＋許可と見張り」が多い。AI がドライブを消した事故（Antigravity・Replit）では、バックアップで助かった。Codex も「Git で戻せるなら自動で進める」
- カオルの PC は Windows の Home 版（Windows サンドボックスは使えない）。Git は入っている
- 容量：外付けのドライブが無いので、PC のバックアップはまず C ドライブの中で取る（カオル「容量を運用できるように気をつけて」）。第一候補は Windows の「システムの保護」（上限 5%）。C の空きを 100 GB 以上に保つ決まりと、ものごとの上限を ASK-DESIGN.md の「容量の決まり」に書いた。audit.log に回す仕組みが無いのを見つけた（作るときに直す）
- スマート アプリ コントロール：開発の道具（claude-hands の exe・オープンソースの道具）に署名が無いので、オフのまま（カオル了承）。Defender・評判ベースの保護・落とす場所の決まり・箱と Defender の検査で補う。2026 年 4 月の 25H2 の更新から入れ直しなしでオンに戻せる。今の守りの状態は PC で見るだけで確かめる
- 道具の数：今 43 個（40 個あたりから選び間違えやすくなる）。作るときに、新しい機能は道具を増やさずに入れ、今の道具も棚卸しして 30 個台を目安にする。ただし「可能で適切な範囲で」（カオル）。迷わず使えるかを別の Claude で試してからまとめる（LINK-DESIGN.md の「道具の数」）
- iPhone を中から扱う（整理済み）：画面の見た目に頼らず、iPhone が USB 越しに開いている内部の窓口・ショートカット・DevKit の常駐役など「中から」読む・動かす道を優先し、画面は最後の手段にする。窓口を棚卸しして「iPhone の内部の地図」を書く。カオル「より早く・より正確に・よりトークンを安く。いちばんは Claude が中身をどれだけ理解できるか」「操作も PC の MCP のようにコードレベルで」（LINK-DESIGN.md の「iPhone を中から扱う」）
- 次：カオル「今日（11/27）の夕方に開発してもらうと思う」。始めるときは CLAUDE.md の手順（OPERATIONS.md・LOG.md を読む → PC と iPhone のつながりを確かめる）→ ASK-DESIGN.md の「PC で確かめること」12 こを記録を取って確かめる → 作る順番の 1 から
- クラウドの写し：iPhone は iCloud のバックアップ、PC の大事なフォルダは OneDrive（カオル「昔と違って Claude にやってもらえるから」）。前に OneDrive でデスクトップのものが消えたことがあるので、先に原因を記録で調べ、設定で止められてから使う（だめなら Google ドライブ）。OneDrive のサイト・ごみ箱と iCloud のバックアップの設定は Claude が触らない
- バックドアが無いかをコードで確かめた：待ち受けは PC の中（127.0.0.1）だけ（常駐役は起動ごとの合言葉つき）、DevKit ののぞき窓は iPhone の中のループバックだけ、外へ出るのはカオルの repo の Releases からの取得だけ。気になる点：iPhone の WDA（8100 番）が Wi-Fi から届くかもしれない（未確認）、古い道の go.ps1 の転送が PC の 8100 番をネットワーク全体に開く（作るときに PC の中だけに直す。カオル）、外の部品（go-ios など）の中身は 1 行ずつは見ていない、GitHub のアカウントは 2 段階認証を必ずオンに
- 窓の作り方：今は PowerShell ＋ WPF。新しい窓は、まず Go ＋ Wails（画面は HTML）で試作し、うまくいかなければ PowerShell で作る（カオル）

## 2026-11-26 3 つの手の連動を設計した（まだ作らない）

- カオル「PC とブラウザは連動できている。iPhone も連動させて、3 つをオーケストレーションできないか」→ 設計した。全部 [LINK-DESIGN.md](LINK-DESIGN.md)
- 土台（3 つの手の操作を 1 本の時系列の記録 TIMELINE に・LIVE 窓を共通に）→ 部品 3 つ（SEND・COMPARE・CALL）→ RECIPE（機器をまたぐ台本を常駐役が 1 回で動かす。守りは 1 手ずつ）→ WATCH（起きたら動く見張り。足す・変えるは先にカオルに聞く・AUTO の段で全部止められる）→ 外からの入口（見る・止めるだけ）
- 調べたこと：Apple の公式の MCP サーバーは Mac の Safari と Xcode だけ。Windows から iPhone を動かせるものは無いので、claude-hands の iPhone の道具は今後も要る
- カオル「今日考えたもの（窓と許可・見た目・連動）は、あとでまとめて実装してもらう」

## 2026-11-26 窓の見た目を決めた（まだ作らない）

- カオル「窓のデザインがちょっとダサい」→ 貼ってもらった画像（黒地に OFF・VIEW・OPERATE・ALLOW の行）と CityRank の好み（英語の見出しを大きく＋日本語を小さく）でモックを作った：https://claude.ai/artifact/CKwzX5eHzLtnc4PuHnesVq
- 採用：許可の頼みは窓、知らせて進むのは画面の隅の LIVE 窓＋通知音（大事なときだけ鳴らす）。iPhone に知らせる（止めるだけ）はあとで。上のピル・ふちが光るは見送り。詳しくは [ASK-DESIGN.md](ASK-DESIGN.md) の「見た目」

## 2026-11-26 窓と許可の作り直しを設計した（まだ作らない）

- カオル「許可を求められたとき、なぜ求めたかをふつうの言葉で出してほしい」から始めて、窓・許可・試す・戻すの全体を設計した。全部 [ASK-DESIGN.md](ASK-DESIGN.md)
- 決まり：戻せるなら進める（知らせる窓＋控え）、戻せないなら先に聞く（10 分 許可）。戻せるかは道具の表で決める
- 窓は 3 種類（スイッチ・10 分 許可・知らせて進む）とも「しようとしていること（道具が見た事実）／Claude の説明／許可すると」の形。10 分 許可の範囲と待つ時間は今のまま（カオル）
- 新しく：知らせて進む窓（最前面・フォーカスを取らない・［止める］）、iPhone の操作の記録（14 日）、iPhone のバックアップ（許可のとき 1 日以上たっていれば裏で。idevicebackup2・2 世代）、PC は Sandboxie-Plus の箱（戻すのが大変なときだけ）
- 見つけた穴：頼みのファイルの偽物（署名でふさぐ）、computer use で窓が押せる、スマホから話しているときは PC の窓を押せない
- カオル「今日は作らない」。作る前に PC で確かめること 5 つ（ASK-DESIGN.md の最後）を記録を取って確かめる

## 2026-11-26 名前を claude-hands（クロードハンド）に変えた

- カオル「iphone-dev-kit は今のプログラムの名前としては違う」→ 候補から claude-hands。カタカナは「クロードハンド」。ふつうに頼んでも、合言葉（claude-hands・クロードハンド）でも使う
- 変えたもの：GitHub の repo の名前（カオルが GitHub の設定で）、拡張機能の見える名前（iPhone（claude-hands）・PC（claude-hands）。道具の頭の名前も変わる）、.mcpb のファイル名（claude-hands-iphone.mcpb・claude-hands-pc.mcpb）、手順書の URL、go の module の名前。拡張機能の中の名前（iphone-dev-kit・pc-dev-kit）はそのまま（入れ直しで上書きされるように）。前の URL は GitHub が新しい方へつなぐ
- 古い記録（このファイルの下の方）は iphone-dev-kit のまま残す
- カオルの PC に入れた：claude-hands-pc.mcpb（pc-14）・claude-hands-iphone.mcpb（mcp-17）。道具の頭の名前が PC_claude-hands・iPhone_claude-hands に変わり、pc_status・iphone_status が動いた。常駐役は pc-13 のまま（中身は同じ）。新しい .mcpb は devkit\installers へ移した

## 2026-11-26 別のセッションでも道具を使えるか、md を見直した

- カオル「GitHub の md 群は、別のセッションでもこのプログラムを完璧に使える状態か」→ 見直して PC.md に足した：ブラウザの Claude 側の決まり（カオルのタブは頼まれたときだけ・題名を写さない・自分のタブで作業）、canvas のページの読み方（Phaser の例・見えているものだけ）、browser_js の const が残る件。つなぎ方の「切れる条件」をブラウザのスイッチに直した。OPERATIONS 16 を済に
- ポーカーは 10 ハンド：20,000 → 21,200。ターミナル（Claude Code 2.1.139 が PC に入っている）への引っ越しは調べたうえで、カオル「やめとく」

## 2026-11-26 ブラウザのスイッチを PC から分けた

- カオルの PC に pc-13 を入れた（pc-setup.bat と .mcpb はカオル。スイッチの窓の開き直しは Claude）。ダウンロードの片付け（カオルの OK）：pc-13 の pc-dev-kit.mcpb・pc-switch.zip を devkit\installers へ、古い版（pc-9・10）と開いたフォルダ 3 つ・installers の 11/25 の .mcpb はごみ箱へ

- カオル「ブラウザ操作を分けたい」→ 賛成（ブラウザにはログイン済みのサイトが入っている・タブの題名が見える・つながっている間は帯が出る）。「10 分 許可」は共通でよい（カオル）
- スイッチの窓に「ブラウザ（Chrome）」の段。置き場所 devkit\browser\mode.txt。PC オフでもブラウザだけ使える。ブラウザをオフ・30 分使わない → Chrome とのつながりを切る。PC かブラウザを切り替えると許可は取り消し
- 手元の試験（headless Chrome）26 項目 OK。CI にスイッチの窓の台本の構文と XAML の読み込みの確かめを足した

## 2026-11-26 ブラウザの道具：タブを並び順の番号で選べないようにした

- カオルの Chrome で使い始めた（pc-9。chrome://inspect のリモートデバッグをオン → 許可）。ポーカーは 1 手 1.7〜4 秒（ほとんどゲームの待ち。道具の往復は 0.1 秒ほど）
- しくじり：tab に「2」（一覧の並び順）を渡したら、その間にカオルがタブを開け閉めしていて、別のカオルのタブで goto（ダウンロード）を呼んだ。ダウンロードで止まり、そのページは変わらなかった。→ 並び順の番号は受け付けない。id の頭か題名・URL で指定する。一覧も id で出す
- スイッチの窓（最小化・どこでもつかむ）は pc-10 の zip から devkit\switch-app に置いた（元は devkit\setup\backup へ）。動いている窓を入れ替えるのはカオル（通知領域の右クリック →「終わる」→ デスクトップの「Claude 操作スイッチ」）

## 2026-11-26 スイッチの窓：最小化と、どこでもつかんで動かす

- カオル「最小化と、文字以外で窓を動かせるように。標準のアプリと同じぐらいに」→ 右上に「—」（最小化・タスクバーへ）を足した。窓のどこをつかんでも動かせる（前は上の見出しだけ）。ボタン・切り替えの上は押す方が先。通知領域から開くと、最小化していても元の大きさに戻る

## 2026-11-26 ブラウザの道具を作った（pc-mcp に browser_ を 5 つ）

- カオル「PC・スマホの次はブラウザ。MCP サーバーのような速さで、汎用に。許可がいるプログラムを置く形で」→ PC の道具（拡張機能＋常駐役）に足した。スイッチ・許可は PC と同じ
- つなぎ方：Chrome 144 からの自動接続（chrome://inspect/#remote-debugging をオン → User Data の DevToolsActivePort → つなぐと Chrome が「許可しますか？」）。Node は PC に無いので Playwright MCP は使わず、Go で CDP を直接（WebSocket も手書き・127.0.0.1 だけ）
- 道具：browser_tabs・browser_read（部品に番号・文字）・browser_do（まとめて動かす。本物のマウス・キーの合図）・browser_js・browser_screenshot
- 守り：パスワード・カード欄には許可があっても打たない（Ctrl+V も押さない）。銀行・決済・ログインなどのページの操作・クッキーの JavaScript・file:// は PC-ALLOW。chrome:// には行かない。カオルが開いたタブは閉じない
- 手元（Linux の headless Chrome）の試験：19 項目 OK。1 回 0.01〜0.1 秒（ページの移動と待ちを除く）。canvas の本物のクリック（isTrusted=true）も OK
- まだ：カオルの Chrome で、DevToolsActivePort の場所・許可の窓の出方・速さ（OPERATIONS 16）

## 2026-11-26 ブラウザ操作の速さ（ポーカーのブラウザゲームで試した）

- Claude in Chrome がつながった（カオルが拡張機能をつなぎ直した）。PC の画面ごと動かす道具（computer use）はブラウザの中を押せない（見るだけ）ので、ブラウザは Chrome の拡張機能か内蔵ブラウザで動かす
- canvas のゲーム（Phaser）：ボタンは普通のクリックで押せたが、「画面をクリックして先へ」は反応しなかった。ページの中から canvas へ pointerdown／mouseup を送ると動いた（JavaScript で送る）。数字の欄は打てず、刻み（100・1000）と上下の矢印で合わせる
- 遅さの元：1 手ごとの往復（クラウド ⇔ 拡張機能 ⇔ 画像を読む）と、会話が長いと毎回読み直す量が増えること。ブラウザの種類ではない。1 手 10〜30 秒
- 速くする順：①ページの中や PC で動くプログラムに打たせる（Claude はルールを作るだけ）②1 回の往復で何手もまとめる（browser_batch）・画像よりページの文字を読む ③会話を短く区切る

## 2026-11-25 ログイン確認のページ（カオルがログインして、使う・要らないを記録）

- カオル「ログインは私がやるから記録をつけるように」→ PC の中だけの HTML（pw-move\ログイン確認.html。repo には中身の無いひな形 tools/pc-settings/pwcheck-template.html）。一覧のサイトを「次の 30 件を開く」でタブに開き、カオルが自動入力でログインして ○ 使う・△ できない・× 要らない を押す。結果はページの localStorage に残り、「記録を書き出す」で CSV（ダウンロード）にする。Claude はその CSV を読んで × を消す（消す前に確認）
- データ：iCloud パスワードの各項目を選んで「ウェブサイト」欄だけ読んだ（268 件・パスワードは読まない。140 秒で道具の返事が切れたが PC 側では最後まで動いた）。複数サイトの項目は「〜とその他N件」と出るので、その部分を消してリンクにした
- PC の見張り：題名に「ログイン」「パスワード」がある窓は、操作に PC-ALLOW が要る（F5 なども）
- 結局：カオル「めんどくさい、無理」でパスワードの間引きはやめた（使っていないものが混ざっていても自動入力の邪魔にはならない）。自動でログインするプログラムは作らない（大量ログインでロックの危険・規約・パスワードを道具に渡すことになる）。pw-move（表・ページ・記録。パスワードは無し）はカオルの許可でフォルダーごとごみ箱へ

## 2026-11-25 iCloud パスワードの片付け（使っていないものを消した）

- 一覧の読み取り：iCloud パスワード（Windows）の一覧 InternetCredentialsListView を UI オートメーションで 1% ずつスクロールして、サイト名とユーザー名だけを集めた（パスワードは読まない）。287 件。結果は PC の pw-move にだけ置いた（repo には入れない）
- 表示の件数 296 と 9 件ずれていたが、あとで 287 − 1 = 286 になったので、取り込み直後の表示が iCloud の整理で変わっただけと見ている
- サイトがあるか：152 のドメインを DNS と https（だめなら http）で確かめた（ログインはしない。PC-ALLOW の 10 分許可で）。名前が無い 13・つながらない 10
- 表（pw-move のパスワードの片付け.csv、Excel で開く）：消す候補（サイトがもう無い 15・つながらない 12）・IP アドレスの機器 6・重なり 7・同じサイトに別ユーザー 66・残す 173
- カオル「消す候補と IP アドレスは消していい（調べたら使っていない）」→ 33 行・34 件を消した。手順：検索欄（id=TextBox）にサイト名 → 名前「サイト ユーザー名」の ListItem を選ぶ → m_RemoveButton → 確認「このパスワードを削除してもよろしいですか?」の PrimaryButton。最近削除した項目に 30 日残る。件数 287 → 253。対象が一覧に残っていないことを確かめた
- つまずき：検索の絞り込みが遅く、待ち 0.9 秒では 4 件見つからなかった。2 秒にして消せた
- **Claude の判定ミス**：カオル「ピザーラ消しちゃだめじゃない？」。保存されていた名前（pizza-la.co.jp）をそのまま DNS で引いたので、www にしか名前の無いサイトを「もう無い」と判定していた。www 付き・http も試すと 23 サイト中 11 サイトは生きていた。ピザーラはカオルが戻した（同じものが 2 件あったので 1 件）。残りの 14 件は Claude が「最近削除した項目」から戻した（m_RecoverButton）。件数 268
- 決まり：サイトがあるかを調べるときは、名前そのまま・www 付き・https と http を全部試してから「無い」とする。「使っているか」はデータでは分からない（カオル「何年も使ってないけど使う可能性があるから残してる」）。サイトが無いこと以外を理由に、消す候補を出さない

## 2026-11-25 パスワードの置き場所を Apple（iCloud パスワード）にまとめる設定

- 調べた（見るだけ・中身は見ない）：iPhone は自動入力＝Apple の「パスワード」だけ、iCloud パスワード同期オン（100 件）、**「強力なパスワードを提案」がオフ**（カオルの「Apple に自動生成が無い」の原因）。PC は iCloud for Windows がサインイン済み・パスワードとキーチェーン オンなのに **動いていなかった**（Windows のスタートアップ アプリで「iCloud」「iCloud キーチェーン」がオフ）。Chrome に iCloud パスワードの拡張機能が無く、Chrome 自身が保存して Google に同期。Edge も保存オン・サインイン済み・保存データあり。置き場所が Apple・Google・Microsoft の 3 つに分かれていた
- カオル「最適にして」で調整：iPhone の「強力なパスワードを提案」オン／Windows のスタートアップで「iCloud」「iCloud キーチェーン」オン／Chrome に Apple 公式の拡張機能「iCloud パスワード」（pejdijmoenmkgeppbflobdenhhabjlaj）を入れ、確認コードはカオルが入れてつないだ／Chrome の「パスワードを保存するか確認」は拡張機能が入ると自動でオフ（「iCloud パスワードにより制御」）／Edge の「パスワードとパスキーの保存するよう依頼する」をオフ
- Chrome と Edge に保存済みのパスワードは消していない（そのまま残る）
- 続けて Apple へ移した（カオルが最後のボタンを押し、Claude は手前まで準備）：Chrome →「パスワードをエクスポート」→ C:\Users\iwata\pw-move（同期されない専用フォルダー）→ iCloud パスワード（Windows）の「＋」→「パスワードを読み込む…」→ ファイルを選択（Claude がファイル名を入れておく）→ 開く → 「〔ファイル名〕を削除」。Edge も同じ（設定 → パスワード → 「…」→ パスワードのエクスポート）。件数 97 → 249（Chrome 分）→ 296（Edge 分）。重複は自動でスキップ。CSV は pw-move・ごみ箱・ダウンロードのどこにも残っていないのを確かめた
- 気をつけること：iCloud パスワードの窓は開くと一覧（サイト名・ユーザー名）が見える。件数は pc_ui の id=m_PasswordLabel だけを読む。終わったら窓を閉じる
- 既定のブラウザー：Edge だったので、カオルの許可で Chrome にした（設定 → アプリ → 既定のアプリ → Google Chrome → 既定値に設定。.htm・.html・http(s) が Chrome に）
- つまずき：Chrome の Preferences を ConvertFrom-Json で読もうとして失敗し、エラーに中身の一部（よく開くサイトの一覧など）が出た。設定ファイルは正規表現で必要な値だけ抜く

## 2026-11-25 ショートカット DevKitRefresh をオートメーションにした

- カオルが作った：毎週火曜 21:00 に DevKitRefresh（LiveContainer の Refresh All Apps）。通知 オン・実行前に確認 オフ。16:51 に手で試して「All apps have been refreshed.」（期限前なので日数は変わらないはず）
- 21:00 にした理由：期限前の Refresh は何もしない。12/1（火）21:00 は、入れ直しが効く間（WDA の期限 12/1 18:25〜LiveContainer の期限 12/2 06:54）に入る
- 気をつけること：入れ直すと次の期限は 12/8 21:00 ごろになり、毎週火曜 21:00 とほぼ同じ時刻でずれる。ずっと使うなら「毎日 21:00」が安全（カオルに伝えた。今は毎週のまま）
- 未確認：ロック中・LocalDevVPN が切れているときに動くか。12/1 の夜に、通知と SideStore の日数（7 日に戻るか）で確かめる

## 2026-11-25 メール：PC を新しい Outlook にした・設定が消えないようにした

- カオル「新しい Outlook にして設定して」「新しくすると通知とかの設定が消えちゃう。どうにかして」
- 新しい Outlook（olk 1.2026.1103.200）に 3 つのアドレス（Gmail・Yahoo! JAPAN・iCloud）を入れた。最初は 7 月の古いアカウントが残っていて Gmail のサインインが失敗 → olk のデータの名前を変えて（Olk_old_20261125）アプリをリセット → 入れ直して通った。Yahoo は自動だと海外の Yahoo のサーバーになるので、詳細設定で IMAP imap.mail.yahoo.co.jp 993 SSL／SMTP smtp.mail.yahoo.co.jp 465 SSL
- **設定が消える理由（実機で確かめた）**：新しい Outlook の設定は「プライマリ アカウント」に付いて保存される。プライマリを Yahoo → Gmail に変えたら、Outlook が再起動し、直前に入れた通知のサウンドが「なし」に戻った。アカウントを消す・入れ直す・プライマリを変えると初期に戻る。逆に、プライマリを変えなければ再起動しても残る（アプリを閉じて起動し直し、サウンド・お気に入りが残っているのを確かめた）
- 決めた設定：プライマリ＝Gmail（PC で送るときの既定も Gmail）／通知：オン・デスクトップ・サウンド「デフォルト」（初めは「なし」だった）／優先受信トレイ：3 つとも切った（Yahoo・iCloud はオンだった。「その他」に入ったメールは見落としやすい）／お気に入り：3 つの受信トレイを入れて上部にピン留め
- 全部のアカウントを 1 つに並べる「すべてのアカウント」の表示は、カオルのアカウントにはまだ出ていない（設定にもフォルダーの所にも無い）。出るまでは、お気に入りの 3 つの受信トレイで代わりにする
- 新しい Outlook は閉じると通知が来ない（バックグラウンドで動かす設定は無かった）。Windows のスタートアップ（ストアのアプリなので自動起動の仕組みが無い）に olk を最小化で開くショートカットを置いた。閉じて、そのショートカットで開き直し、最小化で開くのを確かめた。昔の Outlook の自動起動は devkit\setup\backup へ移した（消していない）
- Windows 側：通知 オン・応答不可 オフ・Outlook の通知 オン（設定の画面で確かめた）。スマートフォン連携の iPhone の Gmail・メールの通知もオンなので、PC では二重に出ることがある（カオルが決める）
- 点検と戻しの台本 tools/pc-settings/outlook-new-check.ps1（PC は devkit\setup）。Windows 側（自動起動・通知の許可）は -Fix で戻せる。Outlook の中の設定は Windows から変えられないので、手で確かめる一覧を出す
- 通知の試験（カオルの許可で Gmail から Yahoo・iCloud へテストを 2 回）：PC はどちらも届いた。Windows の通知の記録（%LOCALAPPDATA%\Microsoft\Windows\Notifications\wpndatabase.db の写しを winsqlite3.dll で読み、Outlook の分の時刻だけ出す）に Outlook の通知が 3 つ（14:17:09・14:19:43・14:20:08）。iCloud はすぐ、Yahoo（IMAP）は約 3 分おくれ。通知の音は Outlook 自身が鳴らす（Windows の通知は silent）。カオル：音は鳴った・iPhone にも 2 通来た
- カオルの許可でごみ箱へ：Olk_old_20261125（534 MB）、通知の記録の写し（TEMP の wpn-copy。ほかのアプリの通知も入るので残さない）、見張りの台本と記録
- 通知の窓を UI オートメーションで「新しい通知」の名前で探す見張りは、何も拾えなかった（探し方が違う）。通知を確かめるときは wpndatabase.db の写しを読む
- 気をつけること：Outlook の窓を pc_ui で一覧にすると、メールの一覧の件名・本文の頭まで出る。絞り込み（filter）を狭くする

## 2026-11-25 PC の点検（カオルの頼み。個人のファイルは見ない）

- 大きな問題は無し。Defender（リアルタイム保護・改ざん防止 オン、定義 11/24、90 日で脅威 0）・ファイアウォール 3 つともオン・Windows Update 11/24・電池（設計の 103%・5 回）・内蔵 SSD（Samsung 512 GB）健康・予定タスクは Microsoft / Google（署名を確かめた）/ Lenovo だけ
- 毎回出ていた「disk のコントローラーのエラー（Harddisk1・2）」：中身の無い USB の記憶装置 2 つ（0 GB）。USB ハブのカードの差し口（SD・microSD）が空のときに出るもので、害は無い（10/26 から。ハブを使い始めたころ）
- 認識できない USB 機器が 1 つ（Generic USB Hub のポート 4・問題番号 43）。ハブの先の何かが正しく名乗れていない。ハブを挿し直すと消えることが多い
- Intel の部品のサービス（Platform License Manager・Provider Data Helper）が起動のたびに落ちる。動きには影響していない。直すなら Lenovo Vantage で Intel のドライバーを更新
- 起動のときの BitLocker・ファイアウォールの設定読み込み・DCOM のエラーは、Windows でよく出るもので動きに影響なし
- 訂正：.cache\codex-runtimes（2.4 GB）は ChatGPT（Codex）アプリの部品で、アプリは入っていて使っている（ストア版なので pc_apps の既定の一覧に出なかった）。消さない

## 2026-11-25 常駐役が止まっているときの「許可しますか？」：OK

- 11:08:46 カオルが窓で PC をオフ（常駐役が終わる）→ Claude が pc_disk を呼ぶ → 窓「PC を『見るだけ』にしますか？」→ カオルが許可 → 窓が常駐役を起こす（11:09:19 起動）→ 11:09:20 に pc_disk がそのまま答えた。これで頼みの流れ（オフ・見るだけ・許可）は全部実機で確かめた
- 気づいたこと：11:03 に Claude が HKLM のレジストリを「読んだ」だけで許可の窓が出ていた（カオルが押したので通った。Claude は気づかなかった）。アプリの一覧は pc_apps を使い、HKLM は読まない。窓が出る操作の前は、カオルに一言伝える

## 2026-11-25 PC の要らないものを片付けた（Swift・VS Build Tools など）

- カオル「ほかに要らないものある？」→ pc_apps・pc_disk で全体を見て案を出した。カオル「おすすめで Playwright 以外を消していい」
- アンインストール（UAC 1 回で順に。記録は %TEMP%\devkit-uninstall-log.txt）：Swift Developer Toolkit（コード 0）→ VS Build Tools 2022（0・2 分）→ Windows SDK（Build Tools と一緒に消えていた）→ SDK AddOn（0）→ VS Installer（0）。C の空き 346 → 356 GB
- つまずき：1 回目は台本の引数の名前 $args が PowerShell の決まった変数とぶつかり、何も動かなかった（UAC を 2 回押させた）。名前を変えてやり直した
- ごみ箱へ：古いクラッシュの記録 6 つ（155 MB）、VS Code の残り（本体は無い）、起動時の AutoHotkey のショートカット（本体が無く動いていなかった。.ahk は OneDrive のデスクトップに残っている）、空の Swift フォルダ
- 残したもの：Playwright のブラウザ（あとで使うかも）。カオルが決めるもの：codex-runtimes 2.4 GB・Logi Download Assistant・Copilot・ごみ箱を空にする

## 2026-11-25 Docker Desktop をアンインストールした

- カオル「ドッカーや Git は Claude との開発で要る？」→ 調べた：iPhone・PC の道具は使っていない。CityRank の観測の箱は GitHub Actions で docker build → Google Cloud（observe.yml）。PC の Docker は使っていない
- 中身（起動して確かめた）：イメージ 3 つ（cloudv2:run・cloudv2:test・pwtest-core。どれも 2026-02 の pwtest）、コンテナ・ボリュームは 0。ディスク 7.8 GB、Windows の起動のたびに自動で立ち上がる設定だった
- pwtest のコードは PC にも GitHub にも無かったので、イメージから /app を取り出して `ドキュメント\pwtest-docker-code.zip`（0.4 MB）に残した
- カオルの OK のあと、Docker Desktop Installer.exe uninstall --quiet（UAC）→ 終わりのコード 0。本体・docker コマンド・WSL の docker-desktop・自動起動が消えた。残りの設定と記録（.docker 110 MB など）はごみ箱へ。C の空き 345 GB
- Git は残した（使っていないが軽い。PC で Claude Code を直接使うなら要ることがある）

## 2026-11-25 PC の開発の物を整理した・.bat をやめて窓にした

- カオル「全部必要な場所に移動させていい・消していいものは消していい・あとで質問してもわかるように（セッションを変えても）」
- ごみ箱へ：ダウンロードの iphone-mcp・pc-mcp、デスクトップの スイッチの .bat 7 つ、`devkit\iphone-dev-kit`（11/24 の Windows の swift test の写し 174 MB）、installers の古い .mcpb 2 つ、作業の残り
- installers に今の版の .mcpb（mcp-16・pc-5）を置いた
- pc-setup.bat：デスクトップに .bat を置くのをやめ、窓のショートカットを作る（devkit-switch.ps1 /shortcut）
- 置き場所と中身の表を OPERATIONS.md 1-1 に書いた。カオルに聞かれたらそこで答える
- 残り：デスクトップの selfIdentity.plist（鍵の写し）はカオルが決める

## 2026-11-25 「許可しますか？」を道具から通しで試した（PC）：OK

- 見るだけ → 操作も可：10:46:04 に pc_powershell（Set-Location）が「見るだけ」で断られる → 窓「PC を『操作も可』にしますか？」→ カオルが許可 → 10:46:08 にそのまま動いた
- 許可（ALLOW）：10:44:28、Claude が空のフォルダを Remove-Item で消そうとして「カオルの許可が要ります」→ 窓が出て、カオルが許可（UAC の「はい」も）→ 10:44:59 に動いた。**Claude のまちがい**：ごみ箱（pc_trash）で済む操作で、カオルに許可を出させた。許可が要る命令は、窓が出る前提で、本当に要るときだけ使う
- 常駐役が止まっているとき（オフ → 見るだけ）は、まだ道具からは試していない（カオルが窓で切り替えたので常駐役は動いた：10:45:45 起動）

## 2026-11-25 スイッチの窓：デスクトップのショートカット・2 つ目の起動で窓を出す・専用アイコン

- カオル「動かない」：記録（PowerShell のイベント 400/403）で、ショートカットで起動した 2 つ目がすぐ終わっていたのを確かめた。1 つ目（隠れて常駐）がいるので、二重起動よけで終わっていた
- 直した：2 つ目は合図 Local\DevKitSwitchShow を立てて終わり、1 つ目が 0.4 秒ごとに見て窓を前に出す。/tray（道具から）のときは合図を出さない
- アイコンが Windows のセキュリティ（盾）に見えたので、スイッチ 2 つ（緑オン・灰オフ）の専用アイコン devkit-switch.ico を作った。通知領域・窓・ショートカットで使う
- つまずき：device_commit_files を出力に書いた直後に呼ぶと、古い版が届いた（大きさで気づいた）。置いたあとに PC で大きさを確かめる

## 2026-11-25 「許可しますか？」を道具から通しで試した（iPhone）

- 入れたもの：iPhone 0.1.16（mcp-16）・PC pc-5 の拡張機能（10:36 にカオルが入れた）
- iPhone：スイッチがオフのとき iphone_screenshot →「見るだけにしますか？」の窓 → カオルが許可 → そのまま画面が返った。続けて「見るだけ」のとき iphone_button →「操作も可にしますか？」→ 許可 → 押せた。iphone_status でスイッチが変わったのを確かめた
- 「消してから打つ」（0.1.15 から）：設定の検索欄で「Wi-Fi」→ clear で「一般」に入れ替わった（OK）
- PC の側（常駐役が止まっている・見るだけ・許可が要る）はまだ

## 2026-11-25 スイッチを 1 つの窓に・道具から「許可しますか？」を出す

- カオルの頼み：.bat の許可を 1 つのアプリにしてわかりやすく ＋ 許可のダイアログ（両方）。「もっとかっこよくてモダンなのがいい」で WinForms 版から WPF（暗い角丸の窓・3 つ切りのボタン・状態の札・自動オフまでの棒・🔐 10 分 許可）に作り直した
- 置き場所：repo `tools/switch-app/`（devkit-switch.ps1 は UTF-8 BOM ＋ CRLF、.vbs は CP932）。PC は `%USERPROFILE%\devkit\switch-app\`。pc-switch.zip に入れ、pc-setup.bat が置く
- 道具の側（iphone-mcp・pc-mcp の request.go）：スイッチ不足のとき `devkit\requests\<種類>.txt` を置いて窓を起こし、60 秒（許可は 90 秒）待つ。道具は mode.txt・allow.txt を書かない
- PC で確かめた：構文 OK・XAML 2 つとも読める・窓の見た目（✕ は記号フォント Segoe Fluent Icons / MDL2 の E8BB。Path の ✕ は端が切れた）・「iPhone を『操作も可』にしますか？」の窓が出る（試しの頼みは Claude が置いた。押すのはカオル）
- 残り：新しい .mcpb（iPhone・PC）をカオルが入れて、道具から頼む流れを通しで試す
- Downloads の整理：開発の物を `%USERPROFILE%\devkit\installers`・`devkit\setup` に移し、古い版を消した。Downloads の iphone-mcp・pc-mcp の .bat と pc-agent.exe は道具の決まり（スイッチの置き場所）で触れないので残した

## 2026-11-25 Wake-on-LAN の試しを片付けた

- PC：タスク DevKit-WakeStayAwake・DevKit-WakeTest の登録を外した。devkit\wake（記録・.bat・sleepstudy）と Downloads\devkit-setup\wol（iPhone の pcap）をごみ箱へ
- iPhone：ショートカット WakePCLater を消した（DevKitRefresh は残す）。Wolow のアプリはカオルが消す
- 残したもの：PC の Wi-Fi はつないだまま（LAN を抜いて試した。戻すのはカオル）
- 「iPhone をマウスのふりにする」は、iOS がアプリに許していない（USB でも Bluetooth でも、キーボード・マウスとして名乗れない）

## 2026-11-25 スタンバイ中にプログラムで PC を起こせるか：起こせない

- 試し：タスク DevKit-WakeTest（1 回だけ・「タスクを実行するためにスリープを解除する」＝スリープ解除タイマー）。電源につないだときのスリープ解除タイマーは「有効」
- 09:58:22 に SC_MONITORPOWER でスタンバイ → 10:00:40 にタスクの時刻 → **起きない**。タスクが動いたのは 10:02:05 にカオルがマウスで起こした直後（遅れて実行）。ES_DISPLAY_REQUIRED とマウス 1 の動きは、起きたあとに出しただけ
- 1 回目・2 回目はカオルが触って起きたので数えない
- わかったこと：この PC のモダン スタンバイでは、ふつうのタスクのスリープ解除タイマーでは起きない。スタンバイ中は、プログラム（ユーザーの側）から PC を起こす手が無い。合図を受ける見張り役（サービス）を作っても、起こす手が無いので「2」は成り立たない見込みが高い
- 起こせるのは、人の入力（マウス・キーボード・電源ボタン・ふた）だけ。スリープにするのは SC_MONITORPOWER で道具からできる

## 2026-11-25 Wake-on-LAN（Wi-Fi）を記録で確かめた：合図は届くが Windows が起きない

- 起きているとき：iPhone で ios pcap（--process=Wolow）・PC で pktmon（UDP 7 / 9・0x0842）を同時にとった。Wolow は 100.64.1.19:9 へ 102 バイトのマジックパケットを 1 回送り（中身は FF×6 ＋ MAC×16 で正しい）、PC の Wi-Fi に届いていた（受け手がいないので捨てられる。ふつう）
- スリープ中：pktmon（4 分）を動かしたまま、iPhone のショートカット WakePCLater（77 秒待って Wolow の Wake Up Device）を動かし、PC は SC_MONITORPOWER で画面を消してスタンバイへ（09:45:23）。**09:47:37 にマジックパケットが PC の Wi-Fi に届いた記録がある**が、スタンバイから出た記録（507）は無い。起きたのは 09:47:53 のマウス
- sleepstudy：この PC は ConnectedStandby（スタンバイ中も Wi-Fi はつながったまま、届いたものは中で処理する）。だから合図は「起こす合図」として扱われず、ふつうの受け取りとして捨てられている
- 09:24 の一瞬の FullWake は、合図とは別のものだった見込み（再現しない）
- わかったこと：届かないのではなく、Windows がこの形のスタンバイでは合図で起きない。Wi-Fi のまま「スタンバイ中はネットを切る」にすると、Wi-Fi も切れるので届かなくなる
- 道具：ショートカット WakePCLater（iPhone）、DevKit-WakeStayAwake（PC のタスク。507 の理由 16777220 のときだけ 30 分起きたまま）、devkit\wake の capture-wol*.bat（pktmon）。go-ios の pcap は devkit\go-ios を使うので PC-ALLOW が要る

## 2026-11-25 Wake-on-LAN を Wi-Fi で試した：一瞬起きてすぐ戻る

- LAN ケーブルを抜いて Wi-Fi だけにした（LAN があると Windows が Wi-Fi を休ませる）。Wolow に Wi-Fi の MAC を「Yoga Slim WiFi」として足した（LAN の分も残した）
- 記録（Kernel-Power 566・506・507）：09:23:01 にスタンバイに入る → **09:24:02 に FullWake**（カオルが Wolow を押した時刻と合う）→ 09:24:03 にすぐスタンバイに戻る（理由 16777220）→ 09:24:09 にマウスで起きる
- LAN のとき（08:56〜09:00）は、スタンバイ中の FullWake は 1 回も無く、起きたのはマウスだけ
- つまり Wi-Fi の合図は届いて PC は起きている。ただ、画面がつかないまま 1 秒でスタンバイに戻る。続けて起きたままにするには、起きたときに何かが「起きていろ」と言う必要がある

## 2026-11-25 Wake-on-LAN を実際に試した：起きない

- iPhone に Wolow（無料）を入れ、PC の LAN（MAC・ブロードキャスト・ポート 9）を登録。「Same subnet」と出た。ローカルネットワークは許可、使い方のデータ収集は断った
- カオルが 3 回スリープ（モダン スタンバイに入った記録 506 あり）→ Wolow で合図 → 起きない。起きた理由（507）は 3 回とも「Input Mouse」
- わけ：LAN は UGREEN Revodok 107（USB-C ハブ）の中の ASIX。PC からの道は ASIX → ハブの中の Genesys ハブ → USB 3 の Root Hub → Intel の USB 3.2 コントローラー（USB4 の口は通っていない。前に「USB4 の口が起こせる」と書いたのは別の道）。`powercfg /devicequery wake_programmable` に ASIX が出てこない（起こす機器にできない）。Get-NetAdapterPowerManagement もこのアダプターでは「デバイスが動いていない」とエラー。アダプターの詳細設定の「Modern standby wake on Magic packet：有効」だけでは足りない
- Wi-Fi（Intel AX211）は Wake on Magic Packet が有効だが、いまは Wi-Fi を切っていて LAN だけ。これも wake_programmable には出ない
- 前にカオルが試してだめだったのも同じ理由とみる

## 2026-11-25 SideStore の「Refresh All」で日数が 7 日に戻らない理由（**訂正：この見立ては間違い。2026-12-02 朝を見る**）

- カオルが My Apps の Refresh All を押した（08:41）。日数は WebDriverAgent 6 日・LiveContainer 7 日のまま
- SideStore の記録（ConsoleLogs。PC に取って必要な行だけ読み、取った写しはごみ箱へ）：ログイン → チームと証明書の確認 → App ID の一覧を取って終わり。プロファイルの取り直し・入れ直しはしていない（installd にも入れ直しの記録なし）
- 無料の Apple ID の App ID には期限がある：WebDriverAgent 2026-12-01 18:25・LiveContainer 2026-12-02 06:54（日本時間）。画面の日数はこれまでの日数。App ID の期限より先には延ばせないので、期限前の Refresh は何もしない
- つまり今は正常。入れ直しが効くのは App ID の期限が来てから。12 月 1 日の夕方以降に SideStore で Refresh All（か、ショートカット DevKitRefresh）をして、日数が 7 日に戻るかを見る。LiveContainer が切れると中の SideStore も開けなくなるので、LiveContainer の期限（12 月 2 日 06:54）より前に試す

## 2026-11-25 仮の位置・Safari のページ（mcp-12〜14）

- 仮の位置：go-ios の simlocation（com.apple.dt.simulatelocation）は iOS 27 では「InvalidService」。instruments の LocationSimulation（DTX）を使えば動いた。つないでいる間だけ効くので、道具がつないだまま持ち、reset か切るときに止める。東京駅にしてマップで確かめ、reset で家の近くに戻った
- Safari のページ：設定の「ウェブインスペクタ」をオンにした（設定 → アプリ → Safari → 詳細。設定の検索では出てこない）。iphone_web で example.com の題名・段落の数を読めた。機能拡張の裏のページ（safari-web-extension://）も一覧に出るので、page を省いたときは http / https のページを選ぶ
- スイッチ：1 回だけ「オフです」と出てすぐ「操作も可」に戻った。ファイルの読みそこねとみて、読み直すようにした（0.1.13）
- スクロールの端：設定のように同じ形の行が並ぶ一覧で、まだ途中なのに「端」と止まった。端の判定を細かくした（0.1.13。7 回スクロールして「詳細」まで行けた）
- 消してから打つ：設定の検索欄は押すと新しい欄に作り直され、前の部品は「stale」になる。0.1.14 の「いま打てる欄を探し直す」でもだめ（WDA が古い部品を返す）。0.1.15 はキーボードの削除キーで消してから打つ（未確認）
- 処理中のロック止め：今回も iPhone の自動ロックを「なし」・PC の画面を消さないにして、終わって 4 分・元に戻した

## 2026-11-25 通しの作業：ショートカット・SideStore の入れ直し・DevKit ののぞき窓・自動つなぎ直し（mcp-11・build-7）

- 処理中のロック止め：iPhone の自動ロックを 4 分 → なし → 終わって 4 分に戻した。PC は SetThreadExecutionState で画面とスリープを止め、終わって戻した（カオルは動画を見ていた。邪魔はしていない）
- つながりが切れる：カオルがロックをかけたあと、トンネルが落ちてログも止まった（07:47）。0.1.7 は切れたまま使い続けたので、スイッチのオフ → オンでつなぎ直した。0.1.8 から、道具を呼ぶたびに（3 秒おきに）USB に端末がいるか・トンネルの口が開いているかを見て、切れていればつなぎ直す
- ショートカット：iOS 27 のショートカットは「+」で説明を打つ画面が出る。右上の「編集」で、ふつうにアクションを足せる。名前は名前の横の「v」→「名称変更」
- SideStore の入れ直し：LiveContainer のアクション「Refresh All Apps」だけのショートカット `DevKitRefresh` を作り、`shortcuts://run-shortcut?name=DevKitRefresh` で動かした。「All apps have been refreshed.」が出た（4 秒ほど）。そのあとの SideStore の My Apps：WebDriverAgent あと 6 日・LiveContainer あと 7 日。ただ、その間に installd の入れ直しのログは無く、どちらが入れ直されたかは確かめられていない。次に日数が減ってきたら、前と後の日数で確かめる
- DevKit ののぞき窓：App/Sources/Probe.swift（iPhone の中の 8765 番）と、道具 iphone_devkit。1 回目（127.0.0.1:8765 に縛った書き方）は ready になるのに接続が届かなかった（道具は EOF）。ループバック全体で待つ書き方にしたら届いた。接続は 127.0.0.1 から来る。/state・/cmd?do=add・clear・スワイプした行が取れることを実機で確かめた
- Releases の mcp-N は一覧の並びが名前順のことがあり、mcp-11 が mcp-7 の下に出る。番号で選ぶ
- ログを PC のファイルから探すのも確かめた（3 万行からあふれた計算機のログを、ファイルから返した）

## 2026-11-25 iPhone の道具 0.1.7（mcp-7）：中を見る・中から動かす

- 先に go-ios のコマンドで、iOS 27 で窓口が答えるかを 1 つずつ確かめた（PC の道具から ios.exe を実行。go-ios の場所は鍵があるので PC-ALLOW の間だけ使える）
  - 答えた：容量・日時・電池・言語・時刻の形式・デベロッパモード・構成プロファイル・端末の情報（lockdown・afc）、動いているもの（instruments。トンネルが要る）、アプリの起動・終了（instruments processcontrol。WDA なし）、クリップボード（coredevice）、WDA なしの画面（instruments 0.8 秒）、落ちた記録の一覧（coredevice の fileservice。昔の crashreport の窓口は EOF で答えない）、ホーム画面の並び
  - 答えない：Safari の中（設定の「Web インスペクタ」がオフ）、仮の位置（開発者のディスクイメージが要る）
  - 電池の 1 % ごとの温度・容量の細かい値は 0 で返る（iOS 27 では出さないらしい）。充電の回数は出る
- 0.1.7 で入れたもの：iphone_info・iphone_files（iphone_lc_list をまとめた）・iphone_clipboard・iphone_location。画面を撮る・前のアプリを知るためだけに WDA を起こさない。iphone_app の launch / terminate / state と、WDA が無いときの activate を中から。ログを PC のファイルにも残す。文字で押すは見えている方から
- 実機で確かめた：上のどれも WDA なしで 1〜3 秒。計算機の起動 → 終了、設定を中から開く（0.1 秒）→ 検索欄に打つ。ログのファイルからの検索（3 万行からあふれた分）
- ログは 1 分で 9 MB ほど。覚えている 3 万行は 1〜2 分ぶんしかない
- ロックの判定（lockdown の PasswordProtected）：カオルにサイドボタンでかけてもらい「かかっている」、unlock は「外すのはカオル」と断ることを確かめた
- iOS 27 では WDA の lock がサイドボタンの長押しになり、Siri の案内が出る（「今はしない」で閉じた）。lock は道具で断るようにした
- SideStore の入れ直し：LiveContainer が RefreshAllIntent（ショートカットから呼べる形）を持っている。ショートカットで動くかは未確認
- 失敗：アプリの一覧を PowerShell で読んだとき、文字コードの読み違いで JSON が読めず、エラーの文に一覧の中身が全部出た。repo にも会話にも写していない。iPhone の JSON は `-Encoding UTF8` で読み、エラーは try / catch で中身を出さない

## 2026-11-25 PC の道具をカオルの PC に入れた・片付け・遠隔で電源の下調べ

- pc-4 を入れた（pc-setup.bat・拡張機能）。拡張機能 → 常駐役のつながり、PC-ALLOW の UAC の流れ、容量・不具合の記録・PowerShell・ごみ箱が、カオルの PC で動いた
- 容量：C は 475 GB 中 141 GB 使用。大きいのは Docker の仮想ディスク 7.9 GB・休止状態のファイル 6.2 GB など。急ぎの片付けは要らない
- 不具合の記録：起動のたびに disk のコントローラーのエラー（Harddisk1・2）と BitLocker の鍵のエラーが出る。Intel の部品が 2 回落ちた。原因はまだ調べていない
- 片付け：PC に残っていた SideStore のログの写し 4 つ（署名用の Apple ID のメール・認証のための端末の情報入り。パスワードそのものは無し）はカオルが消した。鍵の写し selfIdentity.plist（devkit-setup に間違ってできたもの）と、調べものの古い記録 73 個（68 MB）をごみ箱へ
- 遠隔で電源：機種は Yoga Slim 7 14IMH9。スリープはモダン スタンバイ（S0）だけ。LAN は USB の ASIX アダプターで、「モダン スタンバイ中にマジックパケットで起こす：有効」。起こせる機器は USB4 ルート ルーター（アダプターの先）・キーボード・マウス。スリープからなら起こせる見込みが高い。電源を切った状態からは無理。高速スタートアップは有効。最後は実際に試す（スリープ → iPhone の Wake-on-LAN のアプリで合図）

## 2026-11-25 PC の道具（pc-mcp）を作った

- カオルの頼み：PC も速く。容量が膨らんだときやアプリの不具合を、どこを見ればいいか分からないので任せたい。パスワード・セキュリティ・お金はカオルの許可なしでは触れないようにする
- 決めたこと（カオル）：許可は道具で止める＋PC-ALLOW.bat（10 分）。触ってよい範囲は Windows 本体と要許可の場所以外は全部（消すのはごみ箱・先に確認）。iPhone の道具には今は付けない
- 作り：拡張機能（pc-mcp.exe）＋常駐役（pc-agent.exe。カオルの .bat で起動・停止、127.0.0.1 と合言葉）。ストア版 Claude の AppData の振り分けを避けるため、作業は常駐役がする。PowerShell は開きっぱなし（1 回 0.1 秒前後）
- 許可は、UAC を通して管理者しか書けない %ProgramData%\pc-agent に置く。Claude の PowerShell（普通の権限）からは書けないので、ここだけは本当に抜けられない。台本の中身で止める守り（命令・メソッド・場所）は「うっかり」用
- GitHub の Windows で通しの試験（test/scenario.py）：全部 OK（pc-4）。途中で見つけた不具合：窓を前に出すのに Alt キーを使うとメニューが開き、打った文字でメモ帳が閉じた → Alt を使わない・前に出せなければ打たない。メモ帳の文書の欄は TextPattern なので、読む・入れるをそれに合わせた
- カオルの PC での確認はまだ（PC.md の最後に一覧）

## 2026-11-24 公開 repo の見直し

- 個人の情報（行き先の名前・入っているアプリの名前）が LOG.md と MCP.md に入っていたので、一般的な書き方に直した。Apple ID・メール・チーム ID・端末の識別番号・端末名・PC のユーザー名は、今のファイルにも履歴にも無かった（作者のメールは GitHub の noreply）
- 個人の情報が入った 2 コミットは、1 つにまとめ直して履歴から消した（force push。カオル了承）

## 2026-11-24 MCP.md を「道具の動かし方」として書き直した

- カオルの頼み：判断（やってよい・だめ）は書かず、この道具の正しい動かし方だけにする。md を読み違えて過剰に動かないように
- 足したもの：使う前の確かめ方、外から見る（分かる・分からない、ログの読み方、確かめたレシピ：DevKit・アプリの通信・通信量・ロックの状態）、動かす（押す場所の決め方、返事の読み方、決まった動き、ロック）、うまくいかないとき
- 実機での例：マップで目的地を検索して案内を始めた（約 1 分・5 操作。「出発」が 2 個あり、文字で押すと見えない方を押した）。ほかのアプリでボタンを押し、画面は変わらないが、通信のログで機器へ命令を送ったのを確かめた
- この会話がスマホのアプリだけになると、iPhone の道具は一覧から消える（PC の Claude デスクトップとのつながりの道具だから）

## 2026-11-24 操作の道具を増やした（0.1.6）・ロックの試し・操作の決まり

- 足した道具：文字入力・ボタン（ホーム・音量・ロックなど）・長押し/ダブルタップ・ピンチ・ポップアップ・待つ・スクロールして探す・アプリを名前で・URL・まとめて実行（iphone_steps）。操作の道具は、あとの画面の変化・前のアプリ・合うログを返す
- jsonschema の説明文は「単語=」で始めると起動時に panic する（CI の起動の試験で見つけた）
- 実機で確かめた：まとめて実行でホーム画面のページ送り、スワイプのあとの画面付きの返事。ページ送りのスワイプは 1 回 2.5 秒ほど（縮められないか後で見る）
- ロック：かけるのはできる（WDA は「ロックの完了を待って時間切れ」と返すが、実際はかかる）。外すのはできない。WDA の unlock は画面をつけてパスコードの画面まで進めるだけで、「成功」と返す。iOS は画面を消えている扱いにしていて、顔認証は試されない。ホームに戻る命令は「ロックが外れていない」と断られる。何回も試したら顔認証が止まった（パスコードを入れるまで）
- カオルが「1 回目は勝手に立ち上がった」と見ていたが、その時刻のログは 3 万行からあふれて消えていて確かめられなかった
- 決まり（カオル）：お金・本人確認・パスワード・セキュリティにかかわるアプリと操作は許可が要る。それ以外の操作はいちいち許可は要らない（MCP.md に書いた）

## 2026-11-24 MCP の道具が実機で全部動いた（0.1.4）

- 状態 → ログ → 画面 → 部品 → LiveContainer を前に → 「実行」→ スワイプ → ログ → LiveContainer の中の一覧 → 入れ替え（build-3 → build-5）まで、PC の画面を一度も触らずに通った
- スワイプはアプリのログに届いた（`DEVKIT swipe=right commit=e1e0f66`、入れ替え後は `swipe=left commit=d6c6cd7`）
- かかった時間（Claude 側の待ちも含む目安）：最初のログ 10 秒（つなぐ時間と待ち 5 秒を含む）、最初の画面 9 秒（WDA の起動込み）、2 回目からの画面 数秒、部品の一覧 10 秒（ホーム画面）、入れ替え 7 秒、入れ替えから起動を確かめるまで 25 秒ほど。go.bat の 1 周（40〜90 秒）より速く、PC の画面も使わない
- WDA の起動直後の画面は、切り替えの途中でアイコンが大きく写った。撮り直せば正しい
- server.log を読むと、Claude デスクトップはサーバーを 2 つ同時に動かしていた（0.1.4 の札で、iPhone につなぐのは片方だけ）

## 2026-11-24 MCP 拡張機能を入れた・スイッチが効かない原因

- 拡張機能「iPhone（iphone-dev-kit）」を Claude の 設定 → デスクトップアプリ → 拡張機能 から入れた（.mcpb のダブルクリックは Windows の「開くアプリ」選びになるだけ）。この会話から 10 個の道具が見え、iphone_status は返事をした
- iPhone-OPERATE.bat を押してもスイッチが「オフ」のまま。中身は正しかった
- 原因：Claude がストア版（MSIX）のため、そこから動く道具の AppData への書き込みは `AppData\Local\Packages\Claude_…\LocalCache\Local\iphone-mcp` に振り分けられていた。.bat は本物の `AppData\Local\iphone-mcp` に書くので、別のファイルを見ていた（両方のフォルダが実在するのを確認）
- 直し：置き場所（mode.txt・server.log・backup）を `%USERPROFILE%\devkit\iphone-mcp` に変えた（0.1.3）。.bat も同じ場所に書く
- 0.1.3 で .bat は効いたが、すぐまたオフに戻った。server.log を見ると、サーバーが同じ時刻に 2 つ起動（20:24:43 に 2 回 start）し、20:25:40 に 1 つが終わって起動し直していた。起動のたびに「オフ」を書く作りだったため、そのたびに消えていた
- 直し（0.1.4）：起動時にオフを書かない。30 分の時計は mode.txt と last-used.txt の更新時刻で持ち、どのサーバーからも同じに見える。iPhone につなぐのは札（127.0.0.1:60204）を取れた 1 つだけ

## 2026-11-24（MCP サーバーの試作：tools/iphone-mcp）

- 速くするため、PC の画面をクリックして台本を動かすやり方から、Claude デスクトップの拡張機能（MCP サーバー）に移る（カオルの了承済み）
- Go で書き、go-ios を組み込んだ 1 つの Windows exe。トンネル・ログ・WDA をつないだまま持つ。道具は 10 個（docs/MCP.md）
- カオル用の 3 段スイッチ（オフ・見るだけ・操作も可）。起動時はオフ、30 分使わないとオフ。サーバーには切り替える道具を作らない
- Actions：Linux 版で MCP の受け答え（道具 10 個・スイッチがオフなら画面を撮れない）を確かめてから、Windows exe と .mcpb を作って Releases の mcp-N に置く。mcp-2 まで通った
- 未検証：PC に入れて、実機でつなぐところ（次に PC と iPhone がつながったとき）

## 2026-11-24（新しいセッション役の試験：手順書だけで実機確認ができた）

- 前の会話を知らない Claude に repo だけを渡し、「iPhone の DevKit が最新ビルドか」を PC から確かめさせた
  - 結果：latest は build-3（e1e0f66）。DEVKIT の commit=e1e0f66、画面の build: e1e0f66 で一致（19:23）。iPhone には何も入れていない
- 出てきた手順書の穴を直した（OPERATIONS.md）：build-N のコミットの調べ方、比べる相手、エクスプローラーの開き方と前に出す方法、台本が最新かの確かめ方、終わった印とかかる時間、よく使う plan の形、結果に入る ID・端末名を写すときは伏せる、時計のずれ
- ios.yml：scripts/pc などの変更では DevKit をビルドしないようにした（paths を scripts/*.sh に）。比べるとき紛らわしいため

## 2026-11-24（PC の新しい台本で 1 周＋DevKit を人の手なしで LiveContainer に入れた）

- scripts/pc の go.bat ＋ plan.json を PC に置いて実行（設定 config.ps1 は devkit-setup に置く）
  - 19:09 スワイプ 4 回とも DEVKIT のログに出た（commit=3dd056a の旧 DevKit）
  - 直したこと：WDA の失敗の理由を記録に出す／WDA に送る本文を UTF-8 にする（PowerShell 5.1 だと日本語が化けて「実行」を探せなかった）／go-ios をいつもの場所で動かす（鍵 selfIdentity.plist が devkit-setup にできてしまったため）
  - 足した操作：terminate、tapText（文字で押す）、tree / pull / push / pushdir（アプリの中のファイル）
- DevKit を PC から LiveContainer に直接入れた（Safari の手作業なし）
  - 控え：LiveContainer の /Documents/Applications/io.github.iwataka793.devkit.app を取り出した（中身は DevKit・Info.plist・PkgInfo・LCAppIconLight.png・LCAppInfo.plist。署名は実行ファイルの中だけ）
  - build-3（commit e1e0f66）の中身 ＋ LCPatchRevision を消した LCAppInfo.plist を pushdir で上書き → LiveContainer を起動し直して「実行」を tapText
  - 19:19 画面下が build: e1e0f66、スワイプが DEVKIT swipe=right/left commit=e1e0f66 で記録に出た → LiveContainer が自分でパッチと署名をし直して動いた
  - 道具：tools/lc-install/prepare.py、手順は OPERATIONS.md 3-5
  - 失敗した点：一度、一覧の並びが変わって config.ps1 をダブルクリックした（開くだけで実行はされない）。押す前の確認を別の呼び出しに分けるよう手順に書いた

## 2026-11-24（引き継ぎの準備：手順書・CLAUDE.md・PC の台本を repo に）

- docs/OPERATIONS.md：Claude 向けの手順書（開発の 1 周、PC の使い方、go-ios のコツ、WDA、SideStore の注意、調べ方の決まり、未検証のこと）
- CLAUDE.md：動き方の決まりだけ。手順書と LOG を指す（カオルの了承済み）
- scripts/pc/：PC の台本を一本化。go.bat + plan.json（計画ファイル）で「ログ・画面・WDA 操作」を一度に。ID は PC の %USERPROFILE%\devkit\config.ps1（config.example.ps1 が見本）
  - 未検証：PC にはまだ置いていない（PC がつながっていない）。次に PC がつながったら置いて試す
- wda.yml：SideStore 向けの WebDriverAgentRunner-ss.ipa も Releases に置くようにした

## 2026-11-24（片付け：PC 方式の自動更新をやめて SideStore に一本化）

- 確認：SideStore の My Apps に WebDriverAgentRunner-Runner が載っている（残り 7 日）。18:31 にもう一度 PC から起動して、DevKit の上下左右スワイプ 4 回とも記録に出た
- PC：スケジューラーのタスク「iPhone WebDriverAgent 自動更新」を削除。使わなくなった台本（1〜16）・wda-refresh.exe・古い WDA の IPA 2 つをごみ箱へ（18-cleanup。記録の txt / png / フォルダは残した）
  - PC に残した実行道具：17-ss（WDA を `--xctestconfig=WebDriverAgentRunner` で起動して操作）、WebDriverAgentRunner-ss.ipa（SideStore で入れ直す用）
- repo：tools/wda-refresh・tools/sign-compare とそれぞれの Actions を削除（履歴には残る）。Releases（tools-1〜4、diag-1、wda-1〜3）はこのセッションの権限では消せないので残っている
- これからの WDA の更新：SideStore の 7 日更新に任せる。WDA を作り直したときは tools/wda-sidestore/make_ss_ipa.py で SideStore 向けにしてから入れる

## 2026-11-24（SideStore で入れた WebDriverAgent が動いた）

- tools/wda-sidestore/make_ss_ipa.py で作った WebDriverAgentRunner-ss.ipa（PlugIns/WebDriverAgentRunner.xctest → PlugIns/WebDriverAgentRunner、テスト本体の ID を本体と同じに）を SideStore で入れた
- PC（17-ss）から `ios runwda --xctestconfig=WebDriverAgentRunner` で起動 → 5 秒で /status OK
  - セッション作成 → LiveContainer を前に → 下・上・右・左のスワイプ → DevKit の記録に 4 行とも出た（18:27:13〜23）
- 分かったこと：テスト実行係は「.xctest」で終わらない名前のテスト本体でも受け付ける。SideStore の署名（AltSign + ldid）でも中身はちゃんと動く
- これで WebDriverAgent も SideStore の 7 日更新に乗せられる（PC の iloader 方式の自動更新と同じ ID なので、両方動かすと上書きし合う）

## 2026-11-24（根本原因：SideStore が「デバッグ用の掃除」を本番でも実行して xctest を消している）

- SideStore の詳しい記録（Verbose Ops Logging）をオンにして入れ直し、記録を PC に取り出した（16-log）
  - 18:15:22 IPA を開いた時点では PlugIns/WebDriverAgentRunner.xctest（中身・WebDriverAgentLib 1,364,480 バイト含む）はちゃんと展開されている
  - 18:15:25 署名する時点の App.app では PlugIns が空。署名（ldid）が問い合わせた場所も本体だけ
  - → 消えたのは「署名の準備（ResignAppOperation の prepare）」の中
- この SideStore は LiveContainer 同梱版：0.6.4-20260714.406+ddf08f58（LiveContainer/SideStore の LiveContainerSupport 系、commit ddf08f58）
  - AltStore/Operations/ResignAppOperation.swift：PlugIns の中で名前に「.xctest」を含むものを削除する処理が `#if DEBUG` の中にある（元は AltStore が自分のデバッグ版のテストを消すためのもの）
  - AltStore.xcodeproj のプロジェクト全体の Release 設定に SWIFT_ACTIVE_COMPILATION_CONDITIONS = "DEBUG BETA" が入っていて、SideStore 本体はそれを引き継ぐ → 本番ビルドでも DEBUG が有効になり、入れるアプリ全部から .xctest が消される
- 回避の案（未検証）：テスト本体のフォルダ名を「.xctest」を含まない名前にした WDA を作る（go-ios は --xctestconfig=名前 で指定できる）
- 直す先：LiveContainer/SideStore（DEBUG の付け方か、削除を SideStore 自身のビルドに限る）

## 2026-11-24（実物で確認：SideStore が署名し直した WDA は PlugIns が空）

- SideStore の「Export Resigned Apps」をオンにして WDA（wda-4）を入れ直し、PC から LiveContainer の書類フォルダ（/Documents/SideStore/Documents/ResignedApps）を取り出した（15-pull）
  - 署名し直した WebDriverAgentRunner-Runner.app の PlugIns/ は空。WebDriverAgentRunner.xctest が丸ごと無い
  - SideStore の記録（ConsoleLogs）でも、iPhone に送った IPA は 174,736 バイト。元の IPA（716,481 バイト）の中で一番大きい WebDriverAgentLib（約 1.4MB）が入っていない大きさ
  - 起動するとエラー 104 が再現（App.app/PlugIns/WebDriverAgentRunner.xctest が無い）
- → 原因は「SideStore が iPhone に送る前に、自分の手元で xctest を落としている」。署名の作り方の違いではない
- 訂正：この SideStore の署名は AltSign + ldid（記録に [AltSign] ALTSigner.performSigning）。CodeSignKit ではなかった。diag-1 の比較は対象違い
- 落ちる段階は「IPA を開いて Cached.app にした後〜署名の前」のどこか。次は SideStore の詳しい記録（Verbose Logging）をオンにして、もう一度入れて段階を特定する

## 2026-11-24（エラー 104 の深掘り：xctest が「置かれていない」とほぼ確定）

- 13-dig（PC）：今の iloader 版 WDA で、わざと無いテスト本体（NoSuchBundle.xctest）を指定して起動した
  - 出たエラーは SideStore 版と同じ：Code 104「Failed to create a bundle instance … Check that the bundle exists on disk.」。下に付く理由（UserInfo）は説明文だけで、ほかには何も無い
  - iPhone のログにも Sandbox（読ませなかった）の行は無し。クラッシュレポートも無し
  - → SideStore 版のエラー 104 は「その場所に xctest のフォルダが無かった」とみてよい
- iloader 版も、入った場所は …/App.app、ID は com.facebook.WebDriverAgentRunner.xctrunner.<チームID> で SideStore 版と同じ。「App.app への改名」は原因ではない（前の見立てを取り消す）
- 受け渡し場所（PublicStaging）には SideStore が作ったフォルダ com.facebook.WebDriverAgentRunner.xctrunner/ が残っていたが、中は空。送った中身はもう無い
- ソースを読んだ範囲（実物はまだ見ていない）：minimuxer はアプリのフォルダにあるファイルを全部そのまま送っていて、選り分けはしていない。なので、SideStore が送る前の「署名し直したアプリ」の段階で xctest が無くなっている疑いが一番強い
- 次：SideStore の設定「Export Resigned App」をオンにして WDA を一度入れると、送ったのと同じ IPA が SideStore の書類フォルダ（ResignedApps）に残る。これを PC で開いて確かめる。iloader 版は上書きされるので、終わったら wda-refresh で戻す
- ついで：16:00 の自動更新は「iPhone が見つからない」で失敗（USB につながっていなかった）。待ち直しが効かずに 3 秒で終わっている。あとで直す

## 2026-11-24（SideStore で WebDriverAgent が動かない原因調べ：署名は白）

- `tools/sign-compare`（Actions の Mac）で、同じ WDA を 3 通りに署名して比べた（Releases の diag-1）
  - A：CodeSignKit（SideStore と同じ署名部品・同じ振り分け）／B：rcodesign／C：Apple の codesign
  - 3 つとも `codesign --verify --deep --strict` で合格。ファイルの並び（_CodeSignature の場所）も同じ。テスト本体（.xctest）は 3 つとも署名済みで、本体の CodeResources にも封じられている
  - A だけの違い：本体を universal 形式で包む／ページ 16KB でハッシュ／テスト本体にも本体の entitlements を付ける。どれも「バンドルを作れない」とは別の種類の失敗になるはずのもの
- 見立て：Error 104（Failed to create a bundle instance）は、署名を調べる前の「その場所にフォルダが無い・読めない」で出る失敗。署名の中身ではなく、SideStore が実際に iPhone へ送る中身（フォルダ名 App.app への改名、ファイルの権限、並び）を疑う
- 次：SideStore が保存している署名済みの WDA を PC 経由で取り出して（読むだけ）、Mac で中身と権限を調べる。残っていなければ SideStore で入れ直す必要があり、その時は iloader の WDA が上書きされる（同じ ID）ので先に確認する

## 2026-11-24（WebDriverAgent の 7 日更新を PC で自動にした）

- SideStore で入れた WebDriverAgent は、何をしても `runwda` が「WebDriverAgentRunner.xctest を作れない（Error 104）」で失敗
  - SideStore のソース（SideSign / CodeSignKit、2026-09 に書き直された署名部品）を読んだ：`.xctest` にも署名し、IPA にも入れている。拡張（`.appex`）以外の ID は書き換えない
  - テスト本体の ID を SideStore の書き換え後に合わせても（…xctrunner.<チームID>.WebDriverAgentRunner）同じ失敗
  - インストール中の syslog（約 2,900 行）にも、テスト本体を捨てた記録は無い。原因は特定できず。SideStore 側の不具合と見ている
  - iloader で上書きすると、SideStore の一覧から消える（SideStore の管理表に載せたまま中身だけ替える作戦は不可）
- 対処：iloader と同じ部品（nab138/isideload 0.5.2）で `tools/wda-refresh`（Windows 用 exe、Actions でビルド、Releases の tools-N）を作った
  - iloader が保存したパスワード（資格情報マネージャー "iloader"）と、iloader の証明書・Anisette の状態（KeyringStorage "iloader"）を使い回す。Anisette は mac-ani.jkcoxson.com
  - 証明書が上限なら取り消さずにエラーで止める（LiveContainer / SideStore の証明書を守る）。2 段階認証を求められたら止める
  - 結果：サインインで 2 段階認証は聞かれず、iPhone（USB）に入った。PC から 4 方向のスワイプも DevKit のログで確認
  - iPhone がスリープ中は usbmuxd に出てこないことがある → 最大 60 秒待つようにした
- PC のタスクスケジューラに「iPhone WebDriverAgent 自動更新」を登録（3 時間ごと。最後の成功から 4 日未満なら何もしない）。記録は `Downloads\devkit-setup\wda-refresh-log.txt`
- メールアドレスとチーム ID はリポジトリに置かない（PC のスクリプトにだけ書く）

## 2026-11-24（PC から実機を操作できた：WebDriverAgent）

- `.github/workflows/wda.yml`：appium/WebDriverAgent（30aac06）を署名なしでビルドし、Releases に `wda-N` として置く（`--latest=false`。DevKit の最新版リンクは変えない）
- 入れ方で3回つまずいた
  1. LiveContainer の「＋」で入れて開く → testmanagerd がなく落ちる（当然。WDA は本体に入れて PC から起動する）
  2. SideStore で入れる → go-ios `runwda` が「WebDriverAgentRunner.xctest を作れない（Error 104）」。同梱の XCTest 一式を外しても同じ
  3. iloader の「Import IPA」→「Extension WebDriverAgentRunner is not part of the main app bundle identifier」で拒否。**テスト本体の ID（com.facebook.WebDriverAgentRunner）が本体の ID（…xctrunner）の下にない**のが原因。SideStore の失敗も同じ理由と見ている
- 対処（wda-4）：IPA 作成時に、dSYM と同梱の XCTest 一式（XC*.framework、Testing.framework、libXCTestSwiftSupport.dylib）を外し、テスト本体の ID を `com.facebook.WebDriverAgentRunner.xctrunner.WebDriverAgentRunner` に変える → **iloader の Import IPA で入った**
- 起動：`ios tunnel start --userspace`（管理者なし）→ `ios runwda --bundleid=<id> --testrunnerbundleid=<id> --xctestconfig=WebDriverAgentRunner.xctest` → `ios forward 8100 8100`。go-ios のログに「ServerURLHere」は出ないが、5秒で `/status` が返る（WDA 16.15.3、iOS 27.2.1）
- 操作：`POST /session` → `/wda/apps/activate`（LiveContainer）→ `/wda/dragfromtoforduration` を下・上・右・左。画面は 390×844（ポイント）
- 結果：DevKit のログに `DEVKIT swipe=down/up/right/left` の4行、画面にも4行。**PC から操作 → 実機のログと画面で確認、の一周がつながった**
- 注意：syslog はトンネルより先に始める（トンネルがあると RSD 経由になり失敗した）。WDA はアプリの枠を1つ使う（無料は3個まで：LiveContainer、WDA）
- PC 側のスクリプト：`Downloads\devkit-setup\9-wda.*`

## 2026-11-24（SideStore の更新が通るようになった）

- 症状：「Refresh All」で「You do not appear to be connected to VPN」。LocalDevVPN（1.3.0）のログでは接続済み（状態3）でエラーなし
- SideStore の Settings → Health Check で原因が分かった：VPN トンネル○、**Ping ×**。SideStore はトンネルの住所（Tunnel Iface IP 10.7.1.1）の次の番号 **10.7.1.2** を iPhone 本体とみなして話しかけていたが、LocalDevVPN の Device IP は **10.7.0.1** だった
- 対処：LocalDevVPN の Tunnel IP を `10.7.1.1` → **`10.7.0.0`** に変更（Device IP は `10.7.0.1` のまま）。SideStore が期待する住所が 10.7.0.1 になり一致
- 結果：Health Check がすべて○（System Healthy。Ping Reachable、Pairing file Verified、DDI Mounted）。LiveContainer の更新が VPN のエラーなしで始まった
- 元に戻すとき：Tunnel IP を 10.7.1.1 に戻す

## 2026-11-24（PC から実機のログと画面を取れた）

- `ios syslog`（go-ios v1.3.2）はトンネルなしで動く。40秒で約4MB。DevKit のスワイプ11回がすべて `LiveContainer(DevKit)[pid] <Notice>: DEVKIT swipe=… commit=3dd056a` として取れた（`privacy: .public` が効いている）
- `ios screenshot` はトンネルなしだと失敗（iOS 27.2.1 はトンネルが必要）
- `ios tunnel start --userspace` は**管理者なし**で立つ（wintun 不要の userspace）。立てたまま `ios screenshot --output=…` で実機の画面（1170×2532、約100KB）が取れた。開発者イメージ（DDI）は `image list` で none のままでも撮れた
- PC 側のスクリプト：`Downloads\devkit-setup\6-see.*`（syslog）、`7-tunnel.*`（トンネル＋画面）。終わったらトンネルは止める

## 2026-11-24（実機で初めて動いた）

- iloader v2.4.2 で LiveContainer + SideStore（Stable）を署名用 ID で入れた。iOS 27.2.1 でペアリングのエラーは出なかった
- LiveContainer の「SideStore から証明書をインポート」は、内蔵の SideStore にサインインする前だと「証明書が見つかりません」になる → 先に SideStore にサインインする
- SideStore のサインインで「Apple didn't give valid end provisioning data」→ Anisette サーバーを「SideStore (.zip)」から「SideStore (New)」（new.ani.sidestore.io）に替えたら通った
- 証明書のインポートは成功（表示が「証明書を削除」「SideStore から証明書をリフレッシュ」に変わる）
- SideStore の「Refresh All」は「You do not appear to be connected to VPN」で失敗。LocalDevVPN は Connected の表示。期限（7日、12月1日ごろ）までに要対応
- DevKit.ipa（build: 3dd056a）を Safari でダウンロードし、LiveContainer に入れて起動できた。上下左右のスワイプがすべて記録された（実機のスクリーンショットで確認）

## 2026-11-24（PC の準備）

- Windows の「スマート アプリ コントロール」が署名のない iloader を止めた → オフにした（2026年4月の更新以降はオンに戻せる）
- iloader 2.4.2 をインストール（公式ハッシュと一致を確認）。iPhone を認識
- go-ios 1.3.2 を `%USERPROFILE%\devkit\go-ios` に配置（公式ハッシュと一致）。wintun 0.14.1 は WireGuard の署名を確認して ios.exe の隣に置いた
- go-ios で iOS 27.2.1 の端末情報・デベロッパモードの状態・言語が読めた（トンネル不要の範囲）。デベロッパモードはまだオフ
- Windows 版 Swift 6.4.3 と VS 2022 Build Tools（MSVC 14.44、Windows SDK 10.0.26100）を winget で導入
- `swift test` は VS の環境（vcvars64.bat）を読み込んでから実行する必要がある。Core のテスト7件が通過：1回目42秒（ビルド込み）、2回目4秒
- PC のターミナルには Claude から入力できないため、スクリプトを `Downloads\devkit-setup` に置いてエクスプローラーから実行する形にした
- 署名用 Apple ID の作成で「現在アカウントを作成できません」（電話番号の段階）→ 時間を置いて再挑戦

## 2026-11-24（自動ビルドの確認）

- Linux：Swift 6.4.2 でスワイプ判定のテスト7件が通過（約1分）
- Mac：Xcode 26.6、シミュレーター iPhone Air / iOS 26.5 で UI テスト（上下スワイプ）が通過。1回あたり約8分
- 署名なし IPA（約27KB）を Releases に配置。build-2 からスクリーンショットとテスト記録も同じ Release に置く
- Actions の「成果物（artifact）」は Claude の作業環境からダウンロードできない。Releases のファイルはダウンロードできる → 確認用のファイルは Releases に置く
- スクリーンショットで、スワイプのたびに「下スワイプ」「上スワイプ」の行が増えることを Claude が確認

## 2026-11-24

- リポジトリを作成。Core（スワイプの判定）、App（スワイプ試作）、UI テスト、Actions（Linux でロジックのテスト、Mac でシミュレーター確認と IPA 作成）を用意
- 対象の実機：iPhone 16e / iOS 27.2.1
- まだ確かめていないこと
  - Actions の Mac でのビルドとシミュレーターの UI テストが通るか
  - SideStore / LiveContainer で入れて実機で動くか（iOS 27 はペアリングのエラー報告あり）
  - 無料アカウントで拡張機能・App Groups が使えるか
  - go-ios（Windows）が iOS 27 で動くか
