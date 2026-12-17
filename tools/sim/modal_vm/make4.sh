#!/bin/bash
# 箱 B の続き（restore.sh で起動済みの cr16e がある箱で）：iPhone を 4 台にする。x86sim の saved save は止まったので使わない。新しく 3 台作って、ホームまで起動し直しながら通す
# → 4 台そろったら止めて Volume の state4/ に保存 → 4 台を起動し直して 8 枚を同時に撮る・1 台で 8 枚と比べる
exec > /root/par.log 2>&1
export HOME=/root; T0=$(date +%s); t(){ echo "[$(( $(date +%s)-T0 ))s] == $*"; }
X=/root/x86sim/x86sim-0.13.3-x86_64.AppImage; N="$X x86sim"; B=io.github.iwataka793.cityrank
shot(){ timeout 20 $N --phone $1 screenshot /tmp/h-$1.png >/dev/null 2>&1; stat -c %s /tmp/h-$1.png 2>/dev/null || echo 0; }
homeof(){ local e=$(( $(date +%s)+$2 )); while [ $(date +%s) -lt $e ]; do [ "$(shot $1)" -gt 300000 ] && return 0; sleep 5; done; return 1; }
boot(){ X86SIM_DEVICE=device-a64-$1 timeout 600 $N start $1 --wait 580 2>&1 | tail -1; }
for n in b c d; do
  $N device create --model "iPhone 16e" cr16e$n 2>&1 | tail -1
  for k in 1 2 3 4 5; do boot cr16e$n; if homeof cr16e$n 240; then t "cr16e$n ホーム（$k 回目）"; break; fi; t "cr16e$n $k 回目は真っ黒"; timeout 180 $N stop cr16e$n 2>&1 | tail -1; sleep 10; done
  sleep 20; timeout 180 $N stop cr16e$n 2>&1 | tail -1
done
sleep 15; t "4 台を保存"; mkdir -p /data/state4 && rm -f /data/state4/ok
tar --sparse --zstd -cf /data/state4/cr16e4.tar.zst -C / root/.local/share/x86sim/var root/.cache/x86sim && sync && date > /data/state4/ok; ls -la /data/state4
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
t "比べに 1 台で 8 枚を順に"; s0=$(date +%s)
for c in "st0|0" "st450|450" "st900|900" "st1350|1350" "st1800|1800" "st2250|2250" "st2700|2700" "st3150|3076"; do snap cr16e ${c%%|*} "-crSheet cast:2 -crSnapY ${c#*|}" one; done
t "1 台で 8 枚 $(( $(date +%s)-s0 )) 秒"; uptime; t "おわり"
