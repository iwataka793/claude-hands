#!/bin/bash
# 箱 B：保存した起動済みの iPhone から始めて、ホームまでの時間・アプリを入れる時間・写真の時間を測る
exec > /root/run.log 2>&1
. /root/common.sh
[ -f /data/state/ok ] || { t "保存が無い"; exit 1; }
t "保存から戻す"; tar --zstd -xf /data/state/cr16e.tar.zst -C / && t "戻した"
for k in 1 2 3; do
  t "起動 $k 回目"; X86SIM_DEVICE=device-a64-cr16e timeout 600 $N start cr16e --wait 580 2>&1 | tail -1
  if home 240; then t "ホーム（$k 回目）$(stat -c %s /tmp/h.png) バイト"; break; fi
  t "$k 回目は真っ黒"; timeout 180 $N stop cr16e 2>&1 | tail -1
done
t "アプリを入れる"; timeout 300 $P install /data/parts/CityRank-sim.app.zip 2>&1 | head -1
Q=$(ls /root/.cache/x86sim/jc-*/aot/queue.log | head -1); for i in $(seq 1 60); do tail -3 "$Q" | grep -q "install CityRank.app: image" && break; sleep 3; done; t "訳し終わり"
D=$(timeout 30 $P get_app_container $B data | tail -1)
mkdir -p "$D/Documents/compare" && tar xzf /data/parts/fixture-f1.tgz -C "$D/Documents/" && echo "2026-12-14T05:35:11+09:00" > "$D/Documents/compare/at.txt"
for c in "st0|-crSheet cast:2 -crSnapY 0" "st450|-crSheet cast:2 -crSnapY 450" "st900|-crSheet cast:2 -crSnapY 900"; do
  nm=${c%%|*}; ex=${c#*|}; rm -f "$D/Documents/snap-$nm.png"; s=$(date +%s)
  timeout 120 $P launch --terminate-running-process $B -crScreen cards -crScheme light -crAutobuild 1 -crSnap $nm $ex >/dev/null 2>&1
  for i in $(seq 1 300); do [ -s "$D/Documents/snap-$nm.png" ] && { sleep 1; break; }; sleep 1; done
  cp "$D/Documents/snap-$nm.png" /root/out/ 2>/dev/null; t "写真 $nm $(( $(date +%s)-s )) 秒 $(stat -c %s /root/out/snap-$nm.png 2>/dev/null) バイト"
done
t "おわり"
