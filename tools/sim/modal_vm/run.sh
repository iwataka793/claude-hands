#!/bin/bash
# Modal の VM の箱の中で動かす：x86sim で iPhone 16e を起動 → CityRank（Swift 版）を入れる → 写真（snap）を 3 枚撮る。時間を全部記録する
# 材料（Volume「x86sim」）：x86sim-0.13.3-x86_64.AppImage・parts/parts.tgz（applesim・xcrt・x86sim.env・geo-seed）・parts/fixture-f1.tgz・parts/CityRank-sim.app.zip
# 手順は cityrank の PC の snaps.sh（devkit\sim\cr）と同じ形
exec > /root/run.log 2>&1
T0=$(date +%s); t(){ echo "[$(( $(date +%s)-T0 ))s] == $*"; }
export HOME=/root
mkdir -p /root/x86sim /root/.local/share/x86sim /root/out
cp /data/x86sim-0.13.3-x86_64.AppImage /root/x86sim/ && chmod +x /root/x86sim/x86sim-0.13.3-x86_64.AppImage
tar xzf /data/parts/parts.tgz -C /root/.local/share/x86sim
# Apple の部品（applesim・Xcode から取ったもの）は入れない：入れると最初の起動で壁紙を描く部品（*Poster）が CPU 100% のまま止まり、
# 画面が真っ黒のまま（12-16 昼・AMD でも Intel でも）。無ければ x86sim 自前の画面操作で、起動・install・launch・写真は全部できる
rm -rf /root/.local/share/x86sim/applesim
# 持ち主を root に（PC の WSL で固めた部品は uid 1000 のまま。Darling は利用者の名前空間で動くので、持ち主が合わないと
# Apple の部品が読めず、画面操作の窓口（indigohid・simhid.sock）が立たない＝install が答えない。12-16 に 1 回つまずいた）
chown -R root:root /root/.local/share/x86sim
X=/root/x86sim/x86sim-0.13.3-x86_64.AppImage
$X x86sim --version >/dev/null 2>&1 || { export APPIMAGE_EXTRACT_AND_RUN=1; echo "FUSE で開けないので展開して動かす"; }
N="$X x86sim"
t "版"; $N --version; lscpu | grep -E "Model name" | head -1; nproc
t "check（AOT 抜き）"; $N check --no-aot
if [ -f /data/cache/runtimes-24B8117.ok ]; then  # 控えは保存が最後まで終わった印（.ok）があるときだけ使う
 t "iOS の本体を Volume の控えから"; tar xf /data/cache/runtimes-24B8117.tar -C /root/.local/share/x86sim; mkdir -p /root/.cache; [ -f /data/cache/jc-24B8117.tar ] && tar xf /data/cache/jc-24B8117.tar -C /root/.cache
else t "iOS の本体を Apple から取る"; $N runtime fetch 24B8117 2>&1 | tail -5; fi
du -sh /root/.local/share/x86sim/runtimes/* 2>/dev/null
t "check"; $N check 2>&1 | tail -30
t "端末を作る"; $N device create --model "iPhone 16e" cr16e 2>&1 | tail -3
P="$N --phone cr16e"
# 起動中の画面を 1 分ごとに残す（止まった時に何が出ていたかを見るため）
( for k in $(seq 1 30); do sleep 60; timeout 20 $P screenshot /root/out/boot-$k.png >/dev/null 2>&1; s=$(stat -c %s /root/out/boot-$k.png 2>/dev/null); echo "[$(( $(date +%s)-T0 ))s] 起動中の画面 $k 分 $s バイト"; [ -f /root/home-ok ] && break; done ) &
t "起動"; X86SIM_DEVICE=device-a64-cr16e timeout 3000 $N start cr16e --wait 2900 2>&1 | tail -5
# ホームの絵が出るまで（wait home は起動し直しの直後に前の絵で答えることがあるので、画面の大きさで見る）
for i in $(seq 1 180); do sleep 5; timeout 20 $P screenshot /tmp/h.png >/dev/null 2>&1; [ "$(stat -c %s /tmp/h.png 2>/dev/null || echo 0)" -gt 300000 ] && break; done; touch /root/home-ok; timeout 20 $P screenshot /tmp/h.png >/dev/null 2>&1; tail -3 $HOME/.local/share/x86sim/var/run-a64-cr16e/bootwatch.log 2>/dev/null | cut -c1-200
cp /tmp/h.png /root/out/home.png 2>/dev/null
t "ホーム画面（$(stat -c %s /tmp/h.png 2>/dev/null) バイト）"
uptime; free -m | head -2
B=io.github.iwataka793.cityrank
Q=$(ls /root/.cache/x86sim/jc-*/aot/queue.log 2>/dev/null | head -1); n0=$(grep -c "install CityRank.app: image" "$Q" 2>/dev/null); n0=${n0:-0}
t "アプリを入れる"; timeout 300 $P install /data/parts/CityRank-sim.app.zip 2>&1 | head -2
for i in $(seq 1 120); do Q=$(ls /root/.cache/x86sim/jc-*/aot/queue.log 2>/dev/null | head -1); m=$(grep -c "install CityRank.app: image" "$Q" 2>/dev/null); [ "${m:-0}" -gt "$n0" ] && break; sleep 5; done
t "アプリの訳し（AOT）終わり"
D=$(timeout 30 $P get_app_container $B data | tail -1); [ -d "$D" ] || { t "アプリの置き場が無い"; }
mkdir -p "$D/Documents/compare" && tar xzf /data/parts/fixture-f1.tgz -C "$D/Documents/"
echo "2026-12-14T05:35:11+09:00" > "$D/Documents/compare/at.txt"
# 写真ができたら次へ（アプリの記録は PC と違う場所に出るので、記録の行では待たない）
for c in "st0|-crSheet cast:2 -crSnapY 0" "st450|-crSheet cast:2 -crSnapY 450" "st900|-crSheet cast:2 -crSnapY 900"; do
  nm=${c%%|*}; ex=${c#*|}; rm -f "$D/Documents/snap-$nm.png"; s=$(date +%s)
  timeout 120 $P launch --terminate-running-process $B -crScreen cards -crScheme light -crAutobuild 1 -crSnap $nm $ex >/dev/null 2>&1
  for i in $(seq 1 300); do [ -s "$D/Documents/snap-$nm.png" ] && { sleep 1; break; }; sleep 1; done
  cp "$D/Documents/snap-$nm.png" /root/out/ 2>/dev/null
  t "写真 $nm $(( $(date +%s)-s )) 秒 $(stat -c %s /root/out/snap-$nm.png 2>/dev/null) バイト"
done
uptime; free -m | head -2
t "次の回のために本体と訳しの控えを Volume へ"
[ -f /data/cache/runtimes-24B8117.ok ] || { mkdir -p /data/cache && tar cf /data/cache/runtimes-24B8117.tar -C /root/.local/share/x86sim runtimes && tar cf /data/cache/jc-24B8117.tar -C /root/.cache x86sim 2>/dev/null && touch /data/cache/runtimes-24B8117.ok; }; sync; du -sh /data/cache/*
t "おわり"
