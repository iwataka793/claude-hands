#!/bin/bash
# 新しい箱で：保存した起動済みの 4 台（Volume の state4/）から始めて、8 枚を 4 台で同時に撮る。全部の時間を測る
exec > /root/run.log 2>&1
. /root/common.sh
[ -f /data/state4/ok ] || { t "4 台の保存が無い"; exit 1; }
t "保存から戻す"; tar --zstd -xf /data/state4/cr16e4.tar.zst -C / && t "戻した"
shot(){ timeout 20 $N --phone $1 screenshot /tmp/h-$1.png >/dev/null 2>&1; stat -c %s /tmp/h-$1.png 2>/dev/null || echo 0; }
homeof(){ local e=$(( $(date +%s)+$2 )); while [ $(date +%s) -lt $e ]; do [ "$(shot $1)" -gt 300000 ] && return 0; sleep 5; done; return 1; }
boot(){ X86SIM_DEVICE=device-a64-$1 timeout 600 $N start $1 --wait 580 2>&1 | tail -1; }
t "4 台を起動"
for n in "" b c d; do boot cr16e$n & sleep 3; done; wait
for n in "" b c d; do homeof cr16e$n 300 && t "cr16e$n ホーム" || t "cr16e$n 真っ黒"; done
free -m | head -2; uptime
t "4 台にアプリを入れる"
for n in "" b c d; do ( timeout 300 $N --phone cr16e$n install /data/parts/CityRank-sim.app.zip 2>&1 | head -1 ) & done; wait; sleep 15; t "入れ終わり"
rm -f /root/dirs.txt; for n in "" b c d; do D=$(timeout 30 $N --phone cr16e$n get_app_container $B data | tail -1); echo "x$n $D" >> /root/dirs.txt
  mkdir -p "$D/Documents/compare" && tar xzf /data/parts/fixture-f1.tgz -C "$D/Documents/" && echo "2026-12-14T05:35:11+09:00" > "$D/Documents/compare/at.txt"; done
snap(){ local D=$(grep "^x${1#cr16e} " /root/dirs.txt | cut -d' ' -f2-); rm -f "$D/Documents/snap-$2.png"; local s=$(date +%s)
  timeout 120 $N --phone $1 launch --terminate-running-process $B -crScreen cards -crScheme light -crAutobuild 1 -crSnap $2 $3 >/dev/null 2>&1
  for i in $(seq 1 300); do [ -s "$D/Documents/snap-$2.png" ] && { sleep 1; break; }; sleep 1; done
  cp "$D/Documents/snap-$2.png" /root/out/$4-$2.png 2>/dev/null; echo "  $1 $2 $(( $(date +%s)-s ))秒 $(stat -c %s /root/out/$4-$2.png 2>/dev/null)"; }
t "8 枚を 4 台で同時に"; s0=$(date +%s)
( snap cr16e st0 "-crSheet cast:2 -crSnapY 0" par; snap cr16e st1800 "-crSheet cast:2 -crSnapY 1800" par ) &
( snap cr16eb st450 "-crSheet cast:2 -crSnapY 450" par; snap cr16eb st2250 "-crSheet cast:2 -crSnapY 2250" par ) &
( snap cr16ec st900 "-crSheet cast:2 -crSnapY 900" par; snap cr16ec st2700 "-crSheet cast:2 -crSnapY 2700" par ) &
( snap cr16ed st1350 "-crSheet cast:2 -crSnapY 1350" par; snap cr16ed st3150 "-crSheet cast:2 -crSnapY 3076" par ) &
wait; t "4 台で 8 枚 $(( $(date +%s)-s0 )) 秒"
uptime; free -m | head -2; t "おわり"
