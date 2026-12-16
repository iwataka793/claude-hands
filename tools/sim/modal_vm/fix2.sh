#!/bin/bash
# Apple の部品なし（x86sim 自前の画面操作）で、起動 → アプリを入れる → 写真 3 枚。時間を測る
exec > /root/fix2.log 2>&1
T0=$(date +%s); t(){ echo "[$(( $(date +%s)-T0 ))s] $*"; }
export HOME=/root; X=$HOME/.local/share/x86sim; N="$X/x86sim.AppImage x86sim"; P="$N --phone cr16e"; B=io.github.iwataka793.cityrank
timeout 180 $N stop cr16e 2>&1 | tail -1; mv $X/applesim $X/applesim.off; t "部品を外した"
t 起動; X86SIM_DEVICE=device-a64-cr16e timeout 900 $N start cr16e --wait 880 2>&1 | tail -1
for i in $(seq 1 60); do sleep 5; timeout 20 $P screenshot /tmp/h.png >/dev/null 2>&1; [ "$(stat -c %s /tmp/h.png 2>/dev/null || echo 0)" -gt 300000 ] && break; done
t "ホーム $(stat -c %s /tmp/h.png)"
t 入れる; timeout 300 $P install /data/parts/CityRank-sim.app.zip 2>&1 | head -2
Q=$(ls /root/.cache/x86sim/jc-*/aot/queue.log | head -1); for i in $(seq 1 60); do tail -3 "$Q" | grep -q "install CityRank.app: image" && break; sleep 3; done; t "訳し終わり"
D=$(timeout 30 $P get_app_container $B data | tail -1); t "置き場 $D"
mkdir -p "$D/Documents/compare" && tar xzf /data/parts/fixture-f1.tgz -C "$D/Documents/" && echo "2026-12-14T05:35:11+09:00" > "$D/Documents/compare/at.txt"
for c in "st0|-crSheet cast:2 -crSnapY 0" "st450|-crSheet cast:2 -crSnapY 450" "st900|-crSheet cast:2 -crSnapY 900"; do
  nm=${c%%|*}; ex=${c#*|}; rm -f "$D/Documents/snap-$nm.png"; s=$(date +%s)
  timeout 120 $P launch --terminate-running-process $B -crScreen cards -crScheme light -crAutobuild 1 -crSnap $nm $ex >/dev/null 2>&1
  for i in $(seq 1 300); do [ -s "$D/Documents/snap-$nm.png" ] && { sleep 1; break; }; sleep 1; done
  cp "$D/Documents/snap-$nm.png" /root/out/nohid-$nm.png 2>/dev/null; t "写真 $nm $(( $(date +%s)-s )) 秒 $(stat -c %s /root/out/nohid-$nm.png 2>/dev/null) バイト"
done
t おわり
